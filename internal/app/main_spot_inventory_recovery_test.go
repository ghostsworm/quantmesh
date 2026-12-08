package app

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"quantmesh/config"
	"quantmesh/exchange"
	"quantmesh/execution"
	"quantmesh/order"
	"quantmesh/position"
	"quantmesh/storage"
	"quantmesh/utils"
)

type ownedSpotVenue struct {
	*runtimeJournalVenue
	free, locked  string
	changedFree   string
	balanceCalls  int
	accountOrders []*exchange.Order
	batch         *exchange.OrderFillBatch
}

func (*ownedSpotVenue) GetName() string       { return "Binance Spot" }
func (*ownedSpotVenue) GetMarketType() string { return "spot" }
func (*ownedSpotVenue) GetBaseAsset() string  { return "BTC" }
func (*ownedSpotVenue) GetQuoteAsset() string { return "USDT" }
func (v *ownedSpotVenue) SpotInventoryBalance(context.Context) (string, string, error) {
	v.balanceCalls++
	if v.balanceCalls > 1 && v.changedFree != "" {
		return v.changedFree, v.locked, nil
	}
	return v.free, v.locked, nil
}
func (v *ownedSpotVenue) GetAccountOpenOrders(context.Context) ([]*exchange.Order, error) {
	return v.accountOrders, nil
}
func (v *ownedSpotVenue) GetOrderFillBatch(context.Context, string, int64) (*exchange.OrderFillBatch, error) {
	return v.batch, nil
}

func TestRuntimeOwnedSpotInventoryRecovery(t *testing.T) {
	for _, tt := range []struct {
		name   string
		mutate func(*ownedSpotVenue, map[string]any, *storage.Order)
		want   bool
	}{
		{"BTC fee and scoped net inventory", nil, true},
		{"wallet has an extra satoshi", func(v *ownedSpotVenue, _ map[string]any, _ *storage.Order) { v.free = "0.24990001" }, false},
		{"wallet short", func(v *ownedSpotVenue, _ map[string]any, _ *storage.Order) { v.free = "0.2498" }, false},
		{"wallet changed during reads", func(v *ownedSpotVenue, _ map[string]any, _ *storage.Order) { v.changedFree = "0.2498" }, false},
		{"frozen BTC", func(v *ownedSpotVenue, _ map[string]any, _ *storage.Order) { v.free, v.locked = "0.1499", "0.1" }, false},
		{"working order on another pair", func(v *ownedSpotVenue, _ map[string]any, _ *storage.Order) {
			v.accountOrders = []*exchange.Order{{Symbol: "ETHUSDT"}}
		}, false},
		{"missing account orders", func(v *ownedSpotVenue, _ map[string]any, _ *storage.Order) { v.accountOrders = nil }, false},
		{"unverified terminal fee", func(v *ownedSpotVenue, _ map[string]any, _ *storage.Order) { v.batch.FeesComplete = false }, false},
		{"duplicate venue fill", func(v *ownedSpotVenue, _ map[string]any, _ *storage.Order) {
			v.batch.Fills = append(v.batch.Fills, v.batch.Fills[0])
		}, false},
		{"rounded dust", func(_ *ownedSpotVenue, slot map[string]any, _ *storage.Order) { slot["position_qty"] = 0.24989 }, false},
		{"slot price not bound to entry", func(_ *ownedSpotVenue, slot map[string]any, _ *storage.Order) { slot["price"] = 101 }, false},
		{"foreign durable owner", func(_ *ownedSpotVenue, _ map[string]any, o *storage.Order) { o.AccountScope = "other" }, false},
		{"pending fee supplement", func(_ *ownedSpotVenue, slot map[string]any, _ *storage.Order) {
			slot["pending_fee_supplement_count"] = 1
		}, false},
		{"pending slot order", func(_ *ownedSpotVenue, slot map[string]any, _ *storage.Order) { slot["order_status"] = "UNKNOWN" }, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			scope := execution.IntentScope{Account: "dedicated-fixture", Exchange: "Binance Spot", Market: "spot", Symbol: "BTCUSDT", Bot: "spot-grid-fixture"}
			venue := &ownedSpotVenue{runtimeJournalVenue: &runtimeJournalVenue{
				positions: []*exchange.Position{{Symbol: scope.Symbol, Size: 0.2499}},
			}, free: "0.24990000", locked: "0", accountOrders: []*exchange.Order{}}
			store, err := storage.NewSQLStorage(filepath.Join(t.TempDir(), "restored.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			if err := store.MigrateExecutionIntents(ctx); err != nil {
				t.Fatal(err)
			}
			writer, _ := newJournalRuntime(venue, scope)
			if err := writer.ConfigureIntentJournal(ctx, store, scope); err != nil {
				t.Fatal(err)
			}
			const cid = "spot-entry-fixture"
			opened, err := writer.PlaceOrder(&order.OrderRequest{Symbol: scope.Symbol, Side: "BUY", Price: 100, Quantity: 0.25, ClientOrderID: cid, StrategyType: "grid", ExposureKey: "grid:LONG:100"})
			if err != nil {
				t.Fatal(err)
			}
			last := &exchange.Order{OrderID: opened.OrderID, ClientOrderID: utils.AddBrokerPrefix("binance", cid), Symbol: scope.Symbol, Side: exchange.SideBuy, Quantity: 0.25, ExecutedQty: 0.25, AvgPrice: 100, Status: exchange.OrderStatusFilled}
			venue.liveOrders[opened.OrderID] = last
			if !writer.ObserveOrder(last) {
				t.Fatal("terminal ownership not reconciled")
			}
			if err := writer.SettleIntent(ctx, cid); err != nil {
				t.Fatal(err)
			}
			durable := storage.Order{OrderID: opened.OrderID, BotID: scope.Bot, Account: scope.Bot, MarketType: "spot", AccountScope: scope.Account, ClientOrderID: cid,
				Symbol: scope.Symbol, Side: "BUY", Exchange: scope.Exchange, Price: 100, Quantity: .25, FilledQty: .25, Status: "FILLED", CreatedAt: time.Now(), UpdatedAt: time.Now()}
			venue.batch = &exchange.OrderFillBatch{OrderID: opened.OrderID, ClientOrderID: last.ClientOrderID, Symbol: scope.Symbol, Side: exchange.SideBuy, TerminalStatus: exchange.OrderStatusFilled,
				OrderUpdateTime: time.Now().UnixMilli(), SourceRevision: "fixture-revision", ExecutedQuantityRaw: "0.25000000", Complete: true, FeesComplete: true, FillHistoryComplete: true,
				Fills: []*exchange.OrderFill{{OrderID: opened.OrderID, Symbol: scope.Symbol, Side: exchange.SideBuy, TradeID: "trade-1", QuantityRaw: "0.25", CommissionRaw: "0.0001", CommissionAsset: "BTC", CommissionKnown: true}}}
			slot := map[string]any{"price": 100, "position_status": "FILLED", "position_qty": 0.2499, "slot_status": "FREE", "order_status": "NOT_PLACED", "avg_buy_price": 100,
				"position_entry_order_id": opened.OrderID, "position_leg": "LONG", "last_filled_client_oid": last.ClientOrderID, "last_terminal_fill": map[string]any{"Quantity": 0.25, "Notional": 25}}
			if tt.mutate != nil {
				tt.mutate(venue, slot, &durable)
			}
			if err := store.SaveOrderFill(&storage.OrderFill{Exchange: durable.Exchange, MarketType: durable.MarketType, AccountScope: durable.AccountScope,
				BotID: durable.BotID, Account: durable.Account, Symbol: durable.Symbol, Side: "BUY", TradeID: "trade-1", OrderID: opened.OrderID,
				Price: 100, Quantity: 0.25, Commission: 0.0001, CommissionAsset: "BTC", TradeTime: time.Now()}); err != nil {
				t.Fatal(err)
			}
			// Background trade sync may write owner-less summary rows. They are
			// not evidence and cannot stand in for the durable fill above.
			durable.BotID, durable.ClientOrderID = "", ""
			if err := store.SaveOrder(&durable); err != nil {
				t.Fatal(err)
			}
			payload, err := json.Marshal(map[string]any{"version": 5, "bot_id": scope.Bot, "exchange": scope.Exchange, "market_type": scope.Market, "symbol": scope.Symbol,
				"direction": "LONG", "anchor_price": 100, "last_market_price": 100, "slots": []map[string]any{slot}})
			if err != nil {
				t.Fatal(err)
			}
			executor, _ := newJournalRuntime(venue, scope)
			book, err := configureRuntimeExposure(executor, func() (float64, time.Time) { return 100, time.Now() })
			if err != nil {
				t.Fatal(err)
			}
			cfg := &config.Config{}
			cfg.Trading.Symbol, cfg.Trading.MarketType, cfg.Trading.Direction = scope.Symbol, scope.Market, "LONG"
			cfg.Trading.BotID, cfg.App.CurrentExchange = scope.Bot, scope.Exchange
			cfg.Trading.SpotInventoryPolicy = config.SpotInventoryPolicyRestoreOwned
			spm := position.NewSuperPositionManager(cfg, &exchangeExecutorAdapter{executor: executor}, &positionExchangeAdapter{exchange: venue}, 2, 4)
			executor.SetOpeningGate(spm.OpeningGate(), "LONG")
			spm.SetGridRuntimeStateStore(&runtimeGridStateMemoryStore{version: 5, payload: string(payload)})
			if restored, err := spm.RestoreGridRuntimeState(); err != nil || !restored {
				t.Fatalf("load snapshot: restored=%v err=%v", restored, err)
			}
			spm.OpeningGate().Block("grid_runtime_state_reconciliation")
			spm.OpeningGate().Block("manual")
			err = bootstrapRuntimeExposure(ctx, executor, spm.OpeningGate(), venue, store, scope, book, spm, nil, false)
			if tt.want {
				if err != nil || !book.Initialized() || book.Snapshot(time.Now()).PositionQuantity != 0.2499 || spm.OpeningGate().HasBlock("grid_runtime_state_reconciliation") || spm.OpeningGate().HasBlock(runtimeExposureBootstrapBlock) || !spm.OpeningGate().HasBlock("manual") {
					t.Fatalf("exact owned restart failed: %v, snapshot=%+v", err, book.Snapshot(time.Now()))
				}
			} else {
				if err == nil || book.Initialized() || !spm.OpeningGate().HasBlock(runtimeExposureBootstrapBlock) {
					t.Fatalf("bad evidence accepted: %v", err)
				}
				if _, err := executor.PlaceOrder(&order.OrderRequest{Symbol: scope.Symbol, Side: "BUY", Price: 100, Quantity: 0.01, ClientOrderID: "reject-open"}); !errors.Is(err, execution.ErrOpeningPaused) {
					t.Fatalf("failure allowed opening: %v", err)
				}
			}
			if venue.sends != 1 {
				t.Fatalf("recovery submitted unexpected venue requests: %d sends", venue.sends)
			}
		})
	}
}
