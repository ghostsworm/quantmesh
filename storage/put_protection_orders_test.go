package storage

import (
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"quantmesh/config"
)

func putProtectionOrderTestGroup() config.OptionProtectionGroup {
	return config.OptionProtectionGroup{
		SchemaVersion: 1,
		ID:            "btc-put-budget",
		Mode:          config.OptionProtectionPaper,
		BotIDs:        []string{"grid-001"},
		OptionAccount: config.OptionProtectionAccount{
			Venue:          "deribit",
			Environment:    "testnet",
			SubaccountID:   9001,
			ContractFamily: "btc_linear_usdc",
		},
		Risk: config.OptionProtectionRisk{
			MinCoveragePPM:           500_000,
			TargetCoveragePPM:        600_000,
			MaxExposureSat:           20_000_000,
			MaxOverbuySat:            1_000_000,
			MinStrikeUSDCents:        8_000_000,
			MaxStrikeUSDCents:        9_500_000,
			MaxLimitUSDCMicrosPerBTC: 1_500_000_000, // 1500 USDC/BTC
			MaxSpreadPPM:             50_000,
			MaxEvidenceAgeSec:        300,
			MaxQuoteAgeSec:           60,
			ProtectionCutoffSec:      86_400,
			RenewAheadSec:            259_200,
			MinRemainingSec:          604_800,
			MaxRemainingSec:          2_592_000,
		},
		Budget: config.OptionProtectionBudget{
			MaxOrderUSDCMicros:   25_000_000, // 25 USDC
			MaxCycleUSDCMicros:   40_000_000, // 40 USDC
			MaxRollingUSDCMicros: 50_000_000, // 50 USDC
			RollingWindowSec:     2_592_000,  // 30d
		},
	}
}

func newPutOrderStore(t *testing.T) (*SQLStorage, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "put-orders.sqlite")
	s, err := NewSQLStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := s.MigratePutProtectionOrders(t.Context()); err != nil {
		t.Fatal(err)
	}
	return s, path
}

func TestPutProtectionOrderLifecycleBudgetUnknownAndSettlement(t *testing.T) {
	s, _ := newPutOrderStore(t)
	ctx := t.Context()
	group := putProtectionOrderTestGroup()
	now := time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC)
	expiry1 := now.Add(14 * 24 * time.Hour)
	expiry2 := now.Add(21 * 24 * time.Hour)

	// 0.02 BTC @ 1000 USDC/BTC + 50 USDC/BTC fee cap => 20 + 1 = 21 USDC = 21_000_000 micros.
	req1 := PutProtectionOrderRequest{
		AttemptID:    "att-1",
		PlanID:       "plan-1",
		Label:        "qm-put-att-1",
		Instrument:   "BTC_USDC-22DEC26-85000-P",
		Expiry:       expiry1,
		StrikeCents:  8_500_000,
		TimeInForce:  "good_til_cancelled",
		RequestedSat: 2_000_000,
		LimitMicros:  1_000_000_000,
		FeeCapMicros: 50_000_000,
	}

	// Single-order budget rejection: 0.03 BTC => 31.5 USDC > 25 USDC max order.
	tooBig := req1
	tooBig.AttemptID, tooBig.Label, tooBig.RequestedSat = "att-big", "qm-put-big", 3_000_000
	if _, err := s.ReservePutProtectionOrder(ctx, group, tooBig, now); !errors.Is(err, ErrPutProtectionBudgetExceeded) {
		t.Fatalf("expected single-order budget error, got %v", err)
	}

	o1, err := s.ReservePutProtectionOrder(ctx, group, req1, now)
	if err != nil {
		t.Fatalf("reserve order 1: %v", err)
	}
	if o1.ReservedMicros != 21_000_000 || o1.State != PutOrderStateSubmitting || o1.Revision != 1 {
		t.Fatalf("unexpected order 1: %+v", o1)
	}

	// Second order for same cycle: 21 + 21 = 42 > 40 USDC cycle cap -> rejected.
	reqCycleOver := req1
	reqCycleOver.AttemptID, reqCycleOver.Label = "att-cycle-over", "qm-put-cycle-over"
	if _, err := s.ReservePutProtectionOrder(ctx, group, reqCycleOver, now); !errors.Is(err, ErrPutProtectionBudgetExceeded) {
		t.Fatalf("expected cycle budget error, got %v", err)
	}

	// Mark order 1 OPEN with string remote order ID.
	o1, err = s.MarkPutProtectionOrderOpen(ctx, group.ID, o1.AttemptID, o1.Revision, "USDC-OPT-9001")
	if err != nil || o1.State != PutOrderStateOpen || o1.RemoteOrderID != "USDC-OPT-9001" || o1.Revision != 2 {
		t.Fatalf("mark open failed: %+v err=%v", o1, err)
	}

	// Partial fill: 0.01 BTC @ 950 USDC/BTC (9.5 USDC) + 0.30 USDC fee = 9_800_000 micros.
	fill1 := PutProtectionFill{
		AttemptID:     o1.AttemptID,
		RemoteOrderID: "USDC-OPT-9001",
		VenueTradeID:  "trade-1001",
		FilledSat:     1_000_000,
		PriceMicros:   950_000_000,
		FeeMicros:     300_000,
		ExecutedAt:    now.Add(5 * time.Second),
	}
	o1, replay, err := s.ApplyPutProtectionFill(ctx, group.ID, fill1)
	if err != nil || replay || o1.FilledSat != 1_000_000 || o1.SpentMicros != 9_800_000 || o1.ReservedMicros != 10_500_000 || o1.State != PutOrderStatePartial {
		t.Fatalf("partial fill failed: %+v replay=%v err=%v", o1, replay, err)
	}

	// Idempotent replay of exact same venue_trade_id must be a safe no-op.
	o1Replay, replay, err := s.ApplyPutProtectionFill(ctx, group.ID, fill1)
	if err != nil || !replay || o1Replay.Revision != o1.Revision || o1Replay.SpentMicros != 9_800_000 {
		t.Fatalf("idempotent fill replay failed: %+v replay=%v err=%v", o1Replay, replay, err)
	}

	// Conflicting fill with same venue_trade_id must fail.
	badReplay := fill1
	badReplay.FeeMicros = 400_000
	if _, _, err := s.ApplyPutProtectionFill(ctx, group.ID, badReplay); !errors.Is(err, ErrPutProtectionOrderConflict) {
		t.Fatalf("expected conflict on altered trade replay, got %v", err)
	}

	// Cannot finalize with mismatched verifiedFilledSat.
	if _, err := s.FinalizePutProtectionOrder(ctx, group.ID, o1.AttemptID, o1.Revision, PutOrderStateCanceled, 0, now.Add(10*time.Second)); !errors.Is(err, ErrPutProtectionOrderConflict) {
		t.Fatalf("finalized with regressed fill count: %v", err)
	}

	// Finalize CANCELED: releases only remaining 10.5 USDC reservation; 9.8 USDC gross spend stays counted.
	o1, err = s.FinalizePutProtectionOrder(ctx, group.ID, o1.AttemptID, o1.Revision, PutOrderStateCanceled, 1_000_000, now.Add(10*time.Second))
	if err != nil || !o1.Settled || o1.ReservedMicros != 0 || o1.SpentMicros != 9_800_000 || o1.State != PutOrderStateCanceled {
		t.Fatalf("finalize canceled failed: %+v err=%v", o1, err)
	}

	// Reserve order 2 in a NEW cycle (expiry2) and transition it to UNKNOWN (RPC timeout).
	req2 := req1
	req2.AttemptID, req2.Label, req2.Instrument, req2.Expiry = "att-2", "qm-put-att-2", "BTC_USDC-29DEC26-85000-P", expiry2
	o2, err := s.ReservePutProtectionOrder(ctx, group, req2, now.Add(20*time.Second))
	if err != nil {
		t.Fatalf("reserve order 2: %v", err)
	}
	o2, err = s.MarkPutProtectionOrderUnknown(ctx, group.ID, o2.AttemptID, o2.Revision)
	if err != nil || o2.State != PutOrderStateUnknown || o2.ReservedMicros != 21_000_000 {
		t.Fatalf("mark unknown failed: %+v err=%v", o2, err)
	}

	// While UNKNOWN exists, ANY new submission for this group is blocked, even past the rolling window!
	req3 := req2
	req3.AttemptID, req3.Label = "att-3", "qm-put-att-3"
	req3.Expiry = now.Add(45 * 24 * time.Hour)
	if _, err := s.ReservePutProtectionOrder(ctx, group, req3, now.Add(35*24*time.Hour)); !errors.Is(err, ErrPutProtectionOrderUnresolved) {
		t.Fatalf("expected unresolved UNKNOWN block, got %v", err)
	}

	// Budget status reflects active UNKNOWN order + reserved + rolling spend.
	status, err := s.ReadPutProtectionBudgetStatus(ctx, group.ID, group.Budget.RollingWindowSec, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if status.ActiveOrderCount != 1 || status.UnknownOrderCount != 1 || status.ReservedBudgetUSDCMicros != 21_000_000 ||
		status.RollingSpendUSDCMicros != 9_800_000 || status.TotalSpendUSDCMicros != 9_800_000 {
		t.Fatalf("unexpected budget status: %+v", status)
	}

	// Record expiry settlement for settled instrument 1 (25 USDC payout); payout must NEVER offset gross spend!
	already, err := s.RecordPutProtectionExpirySettlement(ctx, group.ID, req1.Instrument, expiry1, 25_000_000, expiry1.Add(time.Minute))
	if err != nil || already {
		t.Fatalf("expiry settlement failed: already=%v err=%v", already, err)
	}
	already, err = s.RecordPutProtectionExpirySettlement(ctx, group.ID, req1.Instrument, expiry1, 25_000_000, expiry1.Add(time.Minute))
	if err != nil || !already {
		t.Fatalf("expiry settlement replay failed: already=%v err=%v", already, err)
	}

	// Cannot settle instrument 2 while order 2 is still unsettled UNKNOWN.
	if _, err := s.RecordPutProtectionExpirySettlement(ctx, group.ID, req2.Instrument, expiry2, 0, expiry2.Add(time.Minute)); !errors.Is(err, ErrPutProtectionOrderConflict) {
		t.Fatalf("expected unsettled order settlement rejection, got %v", err)
	}

	// Re-check status: total settlement recorded separately, gross spend unchanged.
	afterSettle, err := s.ReadPutProtectionBudgetStatus(ctx, group.ID, group.Budget.RollingWindowSec, expiry1.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if afterSettle.TotalSettlementUSDCMicros != 25_000_000 || afterSettle.RollingSpendUSDCMicros != 9_800_000 {
		t.Fatalf("settlement altered gross spend: %+v", afterSettle)
	}
}

func TestPutProtectionOrderConcurrentBudgetReservationRace(t *testing.T) {
	s1, path := newPutOrderStore(t)
	s2, err := NewSQLStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()

	group := putProtectionOrderTestGroup()
	// MaxCycle = 30 USDC, MaxRolling = 30 USDC; each attempt reserves 21 USDC -> at most 1 may succeed!
	group.Budget.MaxCycleUSDCMicros = 30_000_000
	group.Budget.MaxRollingUSDCMicros = 30_000_000
	now := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	expiry := now.Add(14 * 24 * time.Hour)

	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for i, store := range []*SQLStorage{s1, s2} {
		wg.Add(1)
		go func(idx int, st *SQLStorage) {
			defer wg.Done()
			<-start
			req := PutProtectionOrderRequest{
				AttemptID:    "race-att-" + string(rune('1'+idx)),
				PlanID:       "race-plan",
				Label:        "qm-race-" + string(rune('1'+idx)),
				Instrument:   "BTC_USDC-22DEC26-85000-P",
				Expiry:       expiry,
				StrikeCents:  8_500_000,
				TimeInForce:  "good_til_cancelled",
				RequestedSat: 2_000_000,
				LimitMicros:  1_000_000_000,
				FeeCapMicros: 50_000_000,
			}
			_, err := st.ReservePutProtectionOrder(t.Context(), group, req, now)
			results <- err
		}(i, store)
	}
	close(start)
	wg.Wait()
	close(results)

	succeeded, budgetDenied := 0, 0
	for err := range results {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, ErrPutProtectionBudgetExceeded):
			budgetDenied++
		default:
			t.Fatalf("unexpected concurrent error: %v", err)
		}
	}
	if succeeded != 1 || budgetDenied != 1 {
		t.Fatalf("expected exactly 1 success and 1 budget denial, got succeeded=%d denied=%d", succeeded, budgetDenied)
	}
}

func TestPutProtectionOrdersMigrationUpAndDownSQLite(t *testing.T) {
	s, _ := newPutOrderStore(t)
	down, err := putOpeningMigrations.ReadFile("migrations/2026120801_put_protection_orders_sqlite.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	conn, err := s.db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	err = runSQLitePutOpeningMigration(t.Context(), conn, string(down))
	_ = conn.Close()
	if err != nil {
		t.Fatalf("down migration failed: %v", err)
	}
	if err := s.MigratePutProtectionOrders(t.Context()); err != nil {
		t.Fatalf("re-apply up migration failed: %v", err)
	}
}
