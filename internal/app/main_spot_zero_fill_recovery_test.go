package app

import (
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
)

func TestOwnedSpotLegacyZeroFillRecovery(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*ownedSpotVenue, map[string]any)
		want   bool
	}{
		{"known cancelled empty entry", nil, true},
		{"already saved slot tombstone", func(_ *ownedSpotVenue, s map[string]any) {
			s["last_filled_client_oid"] = "legacy-buy"
			s["order_id"] = 0
			s["client_oid"] = ""
			s["order_status"] = "CANCELED"
			s["slot_status"] = "FREE"
		}, true},
		{"non-empty raw fill", func(v *ownedSpotVenue, _ map[string]any) { v.batch.ExecutedQuantityRaw = "0.001" }, false},
		{"activity on another symbol", func(v *ownedSpotVenue, _ map[string]any) {
			v.accountOrders = []*exchange.Order{{Symbol: "ETHUSDT", OrderID: 44}}
		}, false},
		{"unknown execution batch", func(v *ownedSpotVenue, _ map[string]any) { v.batch.Fills = nil }, false},
		{"foreign CID at venue", func(v *ownedSpotVenue, _ map[string]any) { v.batch.ClientOrderID = "another-client" }, false},
		{"durable slot claim incompatible", func(_ *ownedSpotVenue, s map[string]any) { s["allocated_margin"] = 1 }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const cid = "legacy-buy"
			ctx := t.Context()
			scope := execution.IntentScope{Account: "zero-fill-fixture", Exchange: "Binance Spot", Market: "spot", Symbol: "BTCUSDT", Bot: "zero-grid"}
			venue := &ownedSpotVenue{runtimeJournalVenue: &runtimeJournalVenue{}, free: "0", locked: "0", accountOrders: []*exchange.Order{}}
			store, err := storage.NewSQLStorage(filepath.Join(t.TempDir(), "legacy.sqlite"))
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
			placed, err := writer.PlaceOrder(&order.OrderRequest{Symbol: scope.Symbol, Side: "BUY", Price: 100, Quantity: .01, ClientOrderID: cid, ExposureKey: "grid:LONG:100"})
			if err != nil {
				t.Fatal(err)
			}
			venue.liveOrders[placed.OrderID].Status = exchange.OrderStatusCanceled
			venue.batch = &exchange.OrderFillBatch{OrderID: placed.OrderID, ClientOrderID: cid, Symbol: scope.Symbol, Side: exchange.SideBuy,
				TerminalStatus: exchange.OrderStatusCanceled, OrderUpdateTime: time.Now().UnixMilli(), ExecutedQuantityRaw: "0.00000000", SourceRevision: "terminal-zero",
				Fills: []*exchange.OrderFill{}, FillHistoryComplete: true, Complete: true, FeesComplete: true}
			slot := map[string]any{"price": 100, "position_status": "EMPTY", "position_qty": 0, "slot_status": "LOCKED", "order_status": "PLACED",
				"order_side": "BUY", "order_id": placed.OrderID, "client_oid": cid, "order_price": 100}
			if tc.change != nil {
				tc.change(venue, slot)
			}
			data, err := json.Marshal(map[string]any{"version": 5, "bot_id": scope.Bot, "exchange": scope.Exchange, "market_type": scope.Market, "symbol": scope.Symbol, "direction": "LONG",
				"anchor_price": 100, "last_market_price": 100, "slots": []map[string]any{slot}})
			if err != nil {
				t.Fatal(err)
			}
			executor, _ := newJournalRuntime(venue, scope)
			book, err := configureRuntimeExposure(executor, func() (float64, time.Time) { return 100, time.Now() })
			if err != nil {
				t.Fatal(err)
			}
			cfg := &config.Config{}
			cfg.Trading.BotID, cfg.App.CurrentExchange = scope.Bot, scope.Exchange
			cfg.Trading.Symbol, cfg.Trading.MarketType, cfg.Trading.Direction = scope.Symbol, scope.Market, "LONG"
			cfg.Trading.SpotInventoryPolicy = config.SpotInventoryPolicyRestoreOwned
			grid := position.NewSuperPositionManager(cfg, &exchangeExecutorAdapter{executor: executor}, &positionExchangeAdapter{exchange: venue}, 2, 4)
			executor.SetOpeningGate(grid.OpeningGate(), "LONG")
			grid.SetGridRuntimeStateStore(&runtimeGridStateMemoryStore{version: 5, payload: string(data)})
			if ok, err := grid.RestoreGridRuntimeState(); err != nil || !ok {
				t.Fatalf("fixture restore=%v %v", ok, err)
			}
			grid.OpeningGate().Block("grid_runtime_state_reconciliation")
			err = bootstrapRuntimeExposure(ctx, executor, grid.OpeningGate(), venue, store, scope, book, grid, nil, false)
			if venue.sends != 1 {
				t.Fatalf("recovery sent venue orders: %d", venue.sends)
			}
			if tc.want {
				if err != nil || !book.Initialized() || !grid.GridRuntimeStateIsVerifiedEmpty() || grid.OpeningGate().HasBlock(runtimeExposureBootstrapBlock) {
					t.Fatalf("startup recovery failed: %v", err)
				}
				key, keyErr := scope.Key()
				if keyErr != nil {
					t.Fatal(keyErr)
				}
				durable, found, err := store.LoadExecutionIntent(ctx, key, cid)
				var persisted struct {
					Settled, Unknown bool
					Order            *struct{ Status string }
				}
				if err != nil || !found || json.Unmarshal(durable.Payload, &persisted) != nil || !persisted.Settled || persisted.Unknown ||
					persisted.Order == nil || persisted.Order.Status != "CANCELED" {
					t.Fatalf("journal not terminal: %+v %v", persisted, err)
				}
			} else {
				if err == nil || book.Initialized() || !grid.OpeningGate().HasBlock(runtimeExposureBootstrapBlock) {
					t.Fatalf("unproven order accepted: %v", err)
				}
				_, err = executor.PlaceOrder(&order.OrderRequest{Symbol: scope.Symbol, Side: "BUY", Price: 99, Quantity: .01, ClientOrderID: "blocked"})
				if !errors.Is(err, execution.ErrOpeningPaused) {
					t.Fatalf("failure did not hold gate: %v", err)
				}
			}
		})
	}
}
