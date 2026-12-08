package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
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

type spotOpeningRecoverySnapshot struct {
	runtimeGridStateMemoryStore
}

func (s *spotOpeningRecoverySnapshot) SaveRuntimeState(_ string, version int, payload string) error {
	s.version, s.payload = version, payload
	return nil
}

type spotOpeningRecoveryVenue struct {
	*ownedSpotVenue
	ackOnly bool
	timeout bool
	cancels int
}

func (v *spotOpeningRecoveryVenue) CancelSpotOpeningForRecovery(_ context.Context, symbol string, id int64, clientID string) error {
	v.cancels++
	live := v.liveOrders[id]
	if live == nil || live.Symbol != symbol || live.ClientOrderID != clientID {
		return errors.New("unexpected scoped cancellation")
	}
	if !v.ackOnly {
		live.Status = v.batch.TerminalStatus
		v.accountOrders = []*exchange.Order{}
	}
	if v.timeout {
		return context.DeadlineExceeded
	}
	return nil
}

func TestOwnedSpotCancellationRequiresExclusiveBot(t *testing.T) {
	target := config.SymbolConfig{ID: "owner", Exchange: "binance", Symbol: "BTCUSDT", MarketType: "spot", Direction: "LONG",
		SpotInventoryPolicy: config.SpotInventoryPolicyRestoreOwnedCancelOpenings}
	cfg := &config.Config{Bots: []config.BotConfig{{ID: target.ID, Exchange: target.Exchange, Symbol: target.Symbol, MarketType: target.MarketType}}}
	if err := validateOwnedSpotWalletConfig(cfg, target); err != nil {
		t.Fatalf("dedicated Bot rejected: %v", err)
	}
	other := cfg.Bots[0]
	other.ID = "another-owner"
	cfg.Bots = append(cfg.Bots, other)
	if err := validateOwnedSpotWalletConfig(cfg, target); err == nil {
		t.Fatal("a second Bot on the same wallet and symbol was allowed to coexist with startup cancellation")
	}
}

func TestOwnedSpotLegacyTerminalFillRecovery(t *testing.T) {
	type testCase struct {
		name        string
		orderQty    float64
		terminal    exchange.OrderStatus
		fillQty     string
		multiFill   []string
		commission  string
		feeAsset    string
		feeKnown    bool
		wallet      string
		preFillRow  *storage.OrderFill
		preApply    bool
		localPrefix float64
		activeQty   string
		allowCancel bool
		foreign     bool
		ackOnly     bool
		timeout     bool
		wantCancels int
		want        bool
	}
	for _, tc := range []testCase{
		{name: "filled entry never accounted locally", orderQty: .1, terminal: exchange.OrderStatusFilled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000", want: true},
		{name: "multi-fill filled entry", orderQty: .3, terminal: exchange.OrderStatusFilled, multiFill: []string{"0.1", "0.2"}, commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.29980000", want: true},
		{name: "canceled partial entry", orderQty: .2, terminal: exchange.OrderStatusCanceled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000", want: true},
		{name: "expired partial entry", orderQty: .2, terminal: exchange.OrderStatusExpired, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000", want: true},
		{name: "filled quantity below original", orderQty: .2, terminal: exchange.OrderStatusFilled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000", want: false},
		{name: "canceled consumes the whole order", orderQty: .1, terminal: exchange.OrderStatusCanceled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000", want: false},
		{name: "unsupported fee asset", orderQty: .1, terminal: exchange.OrderStatusFilled, fillQty: "0.1", commission: "0.0001", feeAsset: "BNB", feeKnown: true, wallet: "0.09990000", want: false},
		{name: "missing fee evidence", orderQty: .1, terminal: exchange.OrderStatusFilled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: false, wallet: "0.09990000", want: false},
		{name: "conflicting ledger row", orderQty: .1, terminal: exchange.OrderStatusFilled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000",
			preFillRow: &storage.OrderFill{Quantity: 0.05}, want: false},
		{name: "restart replay settles the unsettled intent", orderQty: .1, terminal: exchange.OrderStatusFilled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000", preApply: true, want: true},
		{name: "active partial becomes terminal", orderQty: .2, terminal: exchange.OrderStatusCanceled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000", activeQty: "0.1", allowCancel: true, wantCancels: 1, want: true},
		{name: "local partial matches venue prefix", orderQty: .2, terminal: exchange.OrderStatusCanceled, multiFill: []string{"0.04", "0.06"}, commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09980000", activeQty: "0.04", localPrefix: .04, allowCancel: true, wantCancels: 1, want: true},
		{name: "active venue cursor behind local partial", orderQty: .2, terminal: exchange.OrderStatusCanceled, multiFill: []string{"0.04", "0.06"}, commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09980000", localPrefix: .04, activeQty: "0.03", allowCancel: true},
		{name: "local cursor splits a venue fill", orderQty: .2, terminal: exchange.OrderStatusCanceled, multiFill: []string{"0.04", "0.06"}, commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09980000", localPrefix: .05, allowCancel: true},
		{name: "local partial requires opt-in", orderQty: .2, terminal: exchange.OrderStatusCanceled, multiFill: []string{"0.04", "0.06"}, commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09980000", localPrefix: .04},
		{name: "unfilled active order cancels", orderQty: .2, terminal: exchange.OrderStatusCanceled, wallet: "0", activeQty: "0", allowCancel: true, wantCancels: 1, want: true},
		{name: "active order fills during cancellation", orderQty: .1, terminal: exchange.OrderStatusFilled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000", activeQty: "0", allowCancel: true, wantCancels: 1, want: true},
		{name: "active opening requires opt-in", orderQty: .2, terminal: exchange.OrderStatusCanceled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000", activeQty: "0.1"},
		{name: "foreign order prevents all cancellations", orderQty: .2, terminal: exchange.OrderStatusCanceled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000", activeQty: "0.1", allowCancel: true, foreign: true},
		{name: "cancel ACK without empty account", orderQty: .2, terminal: exchange.OrderStatusCanceled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000", activeQty: "0.1", allowCancel: true, ackOnly: true, wantCancels: 1},
		{name: "terminal execution cannot regress", orderQty: .2, terminal: exchange.OrderStatusCanceled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000", activeQty: "0.15", allowCancel: true, wantCancels: 1},
		{name: "timeout then terminal proof on restart", orderQty: .2, terminal: exchange.OrderStatusCanceled, fillQty: "0.1", commission: "0.0001", feeAsset: "BTC", feeKnown: true, wallet: "0.09990000", activeQty: "0.1", allowCancel: true, timeout: true, wantCancels: 1, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const cid = "legacy-terminal-buy"
			ctx := t.Context()
			scope := execution.IntentScope{Account: "terminal-fixture", Exchange: "Binance Spot", Market: "spot", Symbol: "BTCUSDT", Bot: "terminal-grid"}
			venue := &spotOpeningRecoveryVenue{ackOnly: tc.ackOnly, timeout: tc.timeout,
				ownedSpotVenue: &ownedSpotVenue{runtimeJournalVenue: &runtimeJournalVenue{}, free: tc.wallet, locked: "0", accountOrders: []*exchange.Order{}}}
			store, err := storage.NewSQLStorage(filepath.Join(t.TempDir(), "terminal.sqlite"))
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
			placed, err := writer.PlaceOrder(&order.OrderRequest{Symbol: scope.Symbol, Side: "BUY", Price: 100, Quantity: tc.orderQty, ClientOrderID: cid, ExposureKey: "grid:LONG:100"})
			if err != nil {
				t.Fatal(err)
			}
			live := venue.liveOrders[placed.OrderID]
			live.Status = tc.terminal
			if tc.activeQty != "" {
				live.Status = exchange.OrderStatusNew
				live.ExecutedQtyRaw = tc.activeQty
				live.ExecutedQty = mustFillFloat(t, tc.activeQty)
				if live.ExecutedQty > 0 {
					live.Status = exchange.OrderStatusPartiallyFilled
				}
				venue.accountOrders = append(venue.accountOrders, live)
			}
			if tc.foreign {
				venue.accountOrders = append(venue.accountOrders, &exchange.Order{OrderID: 82, Symbol: "ETHUSDT"})
			}
			fillQties := tc.multiFill
			if len(fillQties) == 0 && tc.fillQty != "" {
				fillQties = []string{tc.fillQty}
			}
			fills := make([]*exchange.OrderFill, 0, len(fillQties))
			executed := new(big.Rat)
			for i, raw := range fillQties {
				fills = append(fills, &exchange.OrderFill{OrderID: placed.OrderID, Symbol: scope.Symbol, Side: exchange.SideBuy, TradeID: fmt.Sprintf("%d", i+9),
					Price: 100, PriceRaw: "100", Quantity: mustFillFloat(t, raw), QuantityRaw: raw,
					Commission: mustFillFloat(t, tc.commission), CommissionRaw: tc.commission, CommissionKnown: tc.feeKnown,
					CommissionAsset: tc.feeAsset, TradeTime: time.Now().UnixMilli()})
				qty, _ := new(big.Rat).SetString(raw)
				executed.Add(executed, qty)
			}
			venue.batch = &exchange.OrderFillBatch{OrderID: placed.OrderID, ClientOrderID: cid, Symbol: scope.Symbol, Side: exchange.SideBuy,
				TerminalStatus: tc.terminal, OrderUpdateTime: time.Now().UnixMilli(), ExecutedQuantityRaw: executed.FloatString(8), SourceRevision: "terminal-fill",
				Fills: fills, FillHistoryComplete: true, Complete: true, FeesComplete: true}
			slot := map[string]any{"price": 100, "position_status": "EMPTY", "position_qty": 0, "slot_status": "LOCKED", "order_status": "PLACED",
				"order_side": "BUY", "order_id": placed.OrderID, "client_oid": cid, "order_price": 100}
			if tc.preFillRow != nil {
				row := *tc.preFillRow
				row.Exchange, row.MarketType, row.AccountScope = scope.Exchange, scope.Market, scope.Account
				row.Account, row.BotID, row.Symbol, row.TradeID, row.OrderID = scope.Account, scope.Bot, scope.Symbol, "9", placed.OrderID
				row.Side, row.Price, row.Commission, row.CommissionAsset = "BUY", 100, mustFillFloat(t, tc.commission), tc.feeAsset
				row.TradeTime = time.Now()
				if err := store.SaveOrderFill(&row); err != nil {
					t.Fatal(err)
				}
			}
			if tc.localPrefix > 0 {
				slot["order_status"] = "PARTIALLY_FILLED"
				slot["position_qty"], slot["order_filled_qty"], slot["order_filled_notional"] = tc.localPrefix-0.0001, tc.localPrefix, tc.localPrefix*100
				slot["avg_buy_price"], slot["position_entry_order_id"] = 100, placed.OrderID
				slot["fee_client_oid"], slot["buy_fee"], slot["fee_asset"] = cid, 0.01, "USDT"
				slot["order_commission"], slot["order_base_fee_qty"], slot["base_fee_unfloored"] = 0.01, 0.0001, true
				rows, err := scopedLegacySpotEntryFills(scope, venue.batch)
				if err != nil {
					t.Fatal(err)
				}
				if err := store.SaveOrderFill(rows[0]); err != nil {
					t.Fatal(err)
				}
				fills[0], fills[1] = fills[1], fills[0]
			}
			if tc.preApply {
				rows, err := scopedLegacySpotEntryFills(scope, venue.batch)
				if err != nil {
					t.Fatal(err)
				}
				if err := store.SaveOrderFillsAtomic(rows); err != nil {
					t.Fatal(err)
				}
				slot = map[string]any{"price": 100, "position_status": "FILLED", "position_qty": 0.0999, "slot_status": "FREE", "order_status": "NOT_PLACED",
					"avg_buy_price": 100, "buy_fee": 0.01, "fee_asset": "USDT", "position_entry_order_id": placed.OrderID, "position_leg": "LONG",
					"last_filled_client_oid": cid, "last_terminal_fill": map[string]any{"Quantity": 0.1, "Notional": 10}}
			}
			data, err := json.Marshal(map[string]any{"version": 5, "bot_id": scope.Bot, "exchange": scope.Exchange, "market_type": scope.Market, "symbol": scope.Symbol, "direction": "LONG",
				"anchor_price": 100, "last_market_price": 100, "slots": []map[string]any{slot}})
			if err != nil {
				t.Fatal(err)
			}
			state := &spotOpeningRecoverySnapshot{runtimeGridStateMemoryStore{version: 5, payload: string(data)}}
			boot := func() (*order.ExchangeOrderExecutor, *execution.ExposureBook, *position.SuperPositionManager, error) {
				executor, _ := newJournalRuntime(venue, scope)
				book, err := configureRuntimeExposure(executor, func() (float64, time.Time) { return 100, time.Now() })
				if err != nil {
					t.Fatal(err)
				}
				cfg := &config.Config{}
				cfg.Trading.BotID, cfg.App.CurrentExchange = scope.Bot, scope.Exchange
				cfg.Trading.Symbol, cfg.Trading.MarketType, cfg.Trading.Direction = scope.Symbol, scope.Market, "LONG"
				cfg.Trading.SpotInventoryPolicy = config.SpotInventoryPolicyRestoreOwned
				if tc.allowCancel {
					cfg.Trading.SpotInventoryPolicy = config.SpotInventoryPolicyRestoreOwnedCancelOpenings
				}
				grid := position.NewSuperPositionManager(cfg, &exchangeExecutorAdapter{executor: executor}, &positionExchangeAdapter{exchange: venue}, 2, 4)
				executor.SetOpeningGate(grid.OpeningGate(), "LONG")
				grid.SetGridRuntimeStateStore(state)
				if ok, err := grid.RestoreGridRuntimeState(); err != nil || !ok {
					t.Fatalf("fixture restore=%v %v", ok, err)
				}
				grid.OpeningGate().Block("grid_runtime_state_reconciliation")
				grid.OpeningGate().Block(execution.OptionProtectionOpeningSourcePrefix + "fixture")
				err = bootstrapRuntimeExposure(ctx, executor, grid.OpeningGate(), venue, store, scope, book, grid, nil, false)
				return executor, book, grid, err
			}
			executor, book, grid, err := boot()
			if tc.timeout {
				if !errors.Is(err, context.DeadlineExceeded) || book.Initialized() || !grid.OpeningGate().HasBlock(runtimeExposureBootstrapBlock) {
					t.Fatalf("uncertain cancellation allowed bootstrap: %v", err)
				}
				executor, book, grid, err = boot()
			}
			if venue.sends != 1 || venue.cancels != tc.wantCancels || !grid.OpeningGate().HasBlock(execution.OptionProtectionOpeningSourcePrefix+"fixture") {
				t.Fatalf("unexpected venue actions or Put hold state: sends=%d cancels=%d sources=%v", venue.sends, venue.cancels, grid.OpeningGate().Sources())
			}
			if tc.want {
				if err != nil || !book.Initialized() || grid.OpeningGate().HasBlock(runtimeExposureBootstrapBlock) {
					t.Fatalf("startup recovery failed: %v", err)
				}
				lots, err := grid.OwnedSpotRecoveryLots(ctx)
				executedFloat, _ := executed.Float64()
				if executed.Sign() == 0 {
					if err != nil || len(lots) != 0 || !grid.GridRuntimeStateIsVerifiedEmpty() {
						t.Fatalf("zero-fill cancellation did not restore an empty grid: %+v %v", lots, err)
					}
				} else if err != nil || len(lots) != 1 || lots[0].EntryOrderID != placed.OrderID || lots[0].EntryExecutedQty != executedFloat {
					t.Fatalf("restored lot mismatch: %+v %v", lots, err)
				}
				key, keyErr := scope.Key()
				if keyErr != nil {
					t.Fatal(keyErr)
				}
				durable, found, err := store.LoadExecutionIntent(ctx, key, cid)
				var persisted struct {
					Settled, Unknown bool
					Order            *struct {
						Status      string
						ExecutedQty float64
					}
				}
				if err != nil || !found || json.Unmarshal(durable.Payload, &persisted) != nil || !persisted.Settled || persisted.Unknown ||
					persisted.Order == nil || persisted.Order.Status != string(tc.terminal) || persisted.Order.ExecutedQty != executedFloat {
					t.Fatalf("journal not settled with execution: %+v %v", persisted, err)
				}
				if ok, err := store.HasVerifiedExecutionOrderIDs(ctx, scope, lots); err != nil || !ok {
					t.Fatalf("fill ledger not verified: %v", err)
				}
				if tc.localPrefix > 0 {
					_, restartedBook, restartedGrid, err := boot()
					if err != nil || !restartedBook.Initialized() || venue.cancels != tc.wantCancels || venue.sends != 1 {
						t.Fatalf("replay changed venue or failed: %v", err)
					}
					restartedLots, err := restartedGrid.OwnedSpotRecoveryLots(ctx)
					if err != nil || len(restartedLots) != 1 || restartedLots[0] != lots[0] {
						t.Fatalf("replay changed the recovered lot: %+v, %v", restartedLots, err)
					}
				}
			} else {
				if err == nil || book.Initialized() || !grid.OpeningGate().HasBlock(runtimeExposureBootstrapBlock) {
					t.Fatalf("unproven fill batch accepted: %v", err)
				}
				_, err = executor.PlaceOrder(&order.OrderRequest{Symbol: scope.Symbol, Side: "BUY", Price: 99, Quantity: .01, ClientOrderID: "blocked"})
				if !errors.Is(err, execution.ErrOpeningPaused) {
					t.Fatalf("failure did not hold gate: %v", err)
				}
			}
		})
	}
}

func mustFillFloat(t *testing.T, raw string) float64 {
	t.Helper()
	var value float64
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		t.Fatal(err)
	}
	return value
}
