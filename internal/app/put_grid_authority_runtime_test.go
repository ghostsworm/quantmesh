package app

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"quantmesh/config"
	"quantmesh/exchange"
	"quantmesh/execution"
	"quantmesh/option/shadow"
	"quantmesh/order"
	"quantmesh/position"
	"quantmesh/storage"
)

func TestPutGridAuthorityRequiresExplicitRuntimeAuthorization(t *testing.T) {
	t.Setenv("QUANTMESH_ENABLE_VERIFIED_PUT_GRID", "")
	cfg, symbol := putHoldFixture()
	cfg.OptionProtectionGroups[0].Mode = config.OptionProtectionVerifiedGrid
	cfg.Bots[0].SpotInventoryPolicy = config.SpotInventoryPolicyRestoreOwnedCancelOpenings
	symbol.SpotInventoryPolicy = config.SpotInventoryPolicyRestoreOwnedCancelOpenings
	source, err := gridPutStartupHold(cfg, symbol)
	if err != nil {
		t.Fatal(err)
	}
	gate := &execution.OpeningGate{}
	installGridPutOpeningHold(gate, source)
	worker, err := configureGridPutAuthorityRuntime(cfg, source, gate, nil, nil, nil, execution.IntentScope{})
	if worker != nil || err == nil || !gate.Blocked() {
		t.Fatalf("configured mode started without process authorization: worker=%v err=%v", worker, err)
	}
}

func TestPutGridAuthorityExpiryRequiresCancellationBeforeRefresh(t *testing.T) {
	const source = "option_protection:fixture"
	gate := &execution.OpeningGate{}
	var ownerHealthy atomic.Bool
	ownerHealthy.Store(true)
	gate.SetAdmissionCheck(ownerHealthy.Load)
	trace := make(chan string, 4)
	allowExpiry := make(chan struct{})
	var refreshes, cancels atomic.Int32
	runtime := &gridPutAuthorityRuntime{gate: gate, source: source}
	gate.ConstrainAdmission(runtime.allowsOpenings)
	runtime.cancel = func(ctx context.Context) error {
		if !gate.HasBlock(source) || runtime.allowsOpenings() {
			t.Error("cancellation raced an unblocked Put window")
		}
		if cancels.Add(1) == 1 {
			trace <- "initial cancellation"
			return nil
		}
		trace <- "expiry cancellation"
		<-ctx.Done()
		return ctx.Err()
	}
	runtime.refresh = func(ctx context.Context) (storage.PutGridAuthorityLease, error) {
		if !gate.HasBlock(source) {
			t.Error("refresh lacks the Put hold")
		}
		refreshes.Add(1)
		trace <- "refresh"
		select {
		case <-ctx.Done():
			return storage.PutGridAuthorityLease{}, ctx.Err()
		case <-allowExpiry:
		}
		return storage.PutGridAuthorityLease{Revision: 1, AvailableSat: 1_000_000, AdmitUntil: time.Now().Add(200 * time.Millisecond)}, nil
	}
	stop := runtime.start(t.Context())
	t.Cleanup(func() { _ = stop(context.Background()) })
	waitStep := func(want string) {
		t.Helper()
		select {
		case got := <-trace:
			if got != want {
				t.Fatalf("got %q want %q", got, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for %q", want)
		}
	}
	waitStep("initial cancellation")
	waitStep("refresh")
	if !gate.Blocked() {
		t.Fatal("gate admitted an order while reading evidence")
	}
	close(allowExpiry)
	deadline := time.NewTimer(time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for gate.Blocked() {
		select {
		case <-ticker.C:
		case <-deadline.C:
			t.Fatal("verified lease never opened")
		}
	}
	ownerHealthy.Store(false)
	if !gate.Blocked() {
		t.Fatal("Put lease bypassed another admission check")
	}
	waitStep("expiry cancellation")
	if !gate.Blocked() || refreshes.Load() != 1 {
		t.Fatal("new lease attempted before cancellation was verified")
	}
	gate.Block(order.RuntimeShutdownBlock)
	if err := stop(t.Context()); err != nil || !gate.HasBlock(source) || !gate.HasBlock(order.RuntimeShutdownBlock) {
		t.Fatalf("worker stop failed closed: %v", err)
	}
}

func TestPutGridAuthorityCaptureDrainsSubmissionsAndRejectsChangedWallet(t *testing.T) {
	cfg, _ := putHoldFixture()
	group := cfg.OptionProtectionGroups[0]
	group.Mode = config.OptionProtectionVerifiedGrid
	venue := &ownedSpotVenue{runtimeJournalVenue: &runtimeJournalVenue{}, free: "0", locked: "0", changedFree: "0.00000001", accountOrders: []*exchange.Order{}}
	scope := execution.IntentScope{Account: "spot-owner", Exchange: "Binance Spot", Market: "spot", Symbol: "BTCUSDT", Bot: group.BotIDs[0]}
	executor, gate := newJournalRuntime(venue, scope)
	store, err := storage.NewSQLStorage(filepath.Join(t.TempDir(), "put-runtime.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.MigrateExecutionIntents(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := store.MigratePutGridOpening(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := executor.ConfigureOwnedSpotIntentJournal(t.Context(), store, scope); err != nil {
		t.Fatal(err)
	}
	book, err := configureRuntimeExposure(executor, func() (float64, time.Time) { return 100, time.Now() })
	if err != nil {
		t.Fatal(err)
	}
	if err := book.Seed(nil); err != nil {
		t.Fatal(err)
	}
	if err := book.SetMark(100, time.Now()); err != nil {
		t.Fatal(err)
	}
	gate.Block(execution.OptionProtectionOpeningSourcePrefix + group.ID)
	called := false
	_, err = captureRuntimePutAuthority(t.Context(), executor, store, scope, group, venue, venue, func(ctx context.Context) (shadow.PutVenueEvidence, error) {
		called = true
		_, err := executor.PlaceOrderContext(ctx, &order.OrderRequest{Symbol: scope.Symbol, Side: string(exchange.SideBuy), Price: 99, Quantity: .01, ClientOrderID: "blocked"})
		if err == nil {
			t.Error("an opening was accepted while capturing authority")
		}
		return shadow.PutVenueEvidence{}, nil
	})
	if !called || !errors.Is(err, execution.ErrPutOpeningUnverified) || venue.sends != 0 || venue.balanceCalls != 2 {
		t.Fatalf("wallet drift not contained: observed=%v balance reads=%d venue writes=%d err=%v", called, venue.balanceCalls, venue.sends, err)
	}
}

func TestPutGridAuthorityReservationAllowsOnlyFundedOpening(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "protected-submit.sqlite")
	store, err := storage.NewSQLStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.MigrateExecutionIntents(ctx); err != nil {
		t.Fatal(err)
	}
	if err := store.MigratePutGridOpening(ctx); err != nil {
		t.Fatal(err)
	}
	scope := execution.IntentScope{Account: "spot-owner", Exchange: "Binance Spot", Market: "spot", Symbol: "BTCUSDT", Bot: "grid-fixture"}
	key, err := scope.Key()
	if err != nil {
		t.Fatal(err)
	}
	const group = "capacity-fixture"
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now()
	if _, err := db.ExecContext(ctx, `INSERT INTO put_grid_opening_authority(scope_key,group_id,evidence_revision,proof_source,valid_from_ms,valid_until_ms,available_sat) VALUES(?,?,?,?,?,?,?)`,
		key, group, 1, "venue_reconciled_v1", now.UnixMilli(), now.Add(time.Minute).UnixMilli(), 1_000_000); err != nil {
		t.Fatal(err)
	}
	venue := &ownedSpotVenue{runtimeJournalVenue: &runtimeJournalVenue{}}
	executor, gate := newJournalRuntime(venue, scope)
	executor.SetPutOpeningGroup(group)
	if err := executor.ConfigureOwnedSpotIntentJournal(ctx, store, scope); err != nil {
		t.Fatal(err)
	}
	source := execution.OptionProtectionOpeningSourcePrefix + group
	runtime := &gridPutAuthorityRuntime{source: source, gate: gate}
	gate.ConstrainAdmission(runtime.allowsOpenings)
	runtime.hold()
	request := func(cid string) *order.OrderRequest {
		return &order.OrderRequest{Symbol: scope.Symbol, Side: "BUY", Price: 99, Quantity: .01, ClientOrderID: cid, StrategyType: "grid", ExposureKey: "grid:LONG:99"}
	}
	if _, err := executor.PlaceOrderContext(ctx, request("before-lease")); !errors.Is(err, execution.ErrOpeningPaused) {
		t.Fatalf("opening before lease: %v", err)
	}
	if !runtime.openForLease(ctx, storage.PutGridAuthorityLease{Revision: 1, AvailableSat: 1_000_000, AdmitUntil: now.Add(time.Minute)}) {
		t.Fatal("fixture lease did not open")
	}
	if _, err := executor.PlaceOrderContext(ctx, request("with-capacity")); err != nil {
		t.Fatalf("reserved order did not reach fake venue: %v", err)
	}
	if _, err := executor.PlaceOrderContext(ctx, request("over-capacity")); !errors.Is(err, execution.ErrPutOpeningUnverified) {
		t.Fatalf("expected capacity denial, got %v", err)
	}
	if _, found, err := store.LoadExecutionIntent(ctx, key, "over-capacity"); err != nil || found || gate.HasBlock(order.IntentRecoveryBlock) || venue.sends != 1 {
		t.Fatalf("denial became uncertain or submitted: row=%v sends=%d gate=%v err=%v", found, venue.sends, gate.Sources(), err)
	}
}

func TestPutGridAuthoritySatoshisRequireAnExactBook(t *testing.T) {
	for _, test := range []struct {
		name, gross, pending, balance string
		ready                         bool
		want                          int64
	}{
		{"bounded exact balance", "0.01999", "0", "0.01999000", true, 1_999_000},
		{"nonzero remainder", "0.01999", "0.00000001", "0.01999", true, -1},
		{"sub-satoshi rounding", "0.019990001", "0", "0.019990001", true, -1},
		{"one satoshi difference", "0.01999", "0", "0.01999001", true, -1},
		{"unready book", "0.01999", "0", "0.01999", false, -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			wallet, _ := new(big.Rat).SetString(test.balance)
			got, _, err := confirmedPutGridSatoshis(&execution.GridExposureEvidence{BookReady: test.ready, GrossQuantity: test.gross,
				PendingQuantity: test.pending, ObservedAt: time.Now()}, wallet)
			if test.want >= 0 && (got != test.want || err != nil) || test.want < 0 && !errors.Is(err, execution.ErrPutOpeningUnverified) {
				t.Fatalf("got %d, err=%v, want %d", got, err, test.want)
			}
		})
	}
}

func TestPutGridAuthorityDiagnosticsTrackShortfallAndWaitForZeroLease(t *testing.T) {
	const source = "option_protection:diag-fixture"
	gate := &execution.OpeningGate{}
	runtime := &gridPutAuthorityRuntime{gate: gate, source: source}
	gate.ConstrainAdmission(runtime.allowsOpenings)

	var refreshes atomic.Int32
	refreshed := make(chan struct{}, 2)
	runtime.cancel = func(context.Context) error { return nil }
	runtime.refresh = func(context.Context) (storage.PutGridAuthorityLease, error) {
		n := refreshes.Add(1)
		select {
		case refreshed <- struct{}{}:
		default:
		}
		if n == 1 {
			return storage.PutGridAuthorityLease{
				Revision:           1,
				AdmitUntil:         time.Now().Add(200 * time.Millisecond),
				AvailableSat:       0,
				CoveredSat:         4_000_000,
				GridUpperSat:       10_000_000,
				RequiredCoveredSat: 5_000_000,
				ShortfallSat:       1_000_000,
			}, nil
		}
		return storage.PutGridAuthorityLease{}, errors.New("venue read failed")
	}

	stop := runtime.start(t.Context())
	t.Cleanup(func() { _ = stop(context.Background()) })

	select {
	case <-refreshed:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for first zero-capacity refresh")
	}

	deadline := time.Now().Add(time.Second)
	for {
		snap := runtime.snapshot(time.Now().UTC())
		if snap.State == "insufficient_coverage" {
			if snap.ReasonCode != "insufficient_put_coverage" || snap.ShortfallSat != 1_000_000 ||
				snap.CoveredSat != 4_000_000 || snap.GridUpperSat != 10_000_000 || snap.RequiredCoveredSat != 5_000_000 ||
				snap.AvailableSat != 0 || snap.AdmitUntil != nil || !gate.HasBlock(source) {
				t.Fatalf("unexpected shortfall diagnostic snapshot: %+v", snap)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("did not reach insufficient_coverage state, got %+v", snap)
		}
		time.Sleep(time.Millisecond)
	}

	// Wait until the 200ms zero-capacity lease expires and second refresh fails.
	select {
	case <-refreshed:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for refresh after zero-capacity lease expiry")
	}

	deadline = time.Now().Add(time.Second)
	for {
		snap := runtime.snapshot(time.Now().UTC())
		if snap.State == "blocked" && snap.ReasonCode == "authority_refresh_failed" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("did not reach authority_refresh_failed state, got %+v", snap)
		}
		time.Sleep(time.Millisecond)
	}

	if err := stop(t.Context()); err != nil {
		t.Fatalf("stop failed: %v", err)
	}
	stopped := runtime.snapshot(time.Now().UTC())
	if stopped.State != "stopping" || stopped.ReasonCode != "runtime_shutdown" || stopped.AdmitUntil != nil {
		t.Fatalf("unexpected stopped snapshot: %+v", stopped)
	}
}

func TestObservePutGridRuntimeStatusReadsLocalStateWithoutVenueCalls(t *testing.T) {
	venue := &ownedSpotVenue{runtimeJournalVenue: &runtimeJournalVenue{}}
	scope := execution.IntentScope{Account: "spot-owner", Exchange: "Binance Spot", Market: "spot", Symbol: "BTCUSDT", Bot: "grid-fixture"}
	executor, gate := newJournalRuntime(venue, scope)
	book, err := configureRuntimeExposure(executor, func() (float64, time.Time) { return 100, time.Now() })
	if err != nil {
		t.Fatal(err)
	}
	if err := book.Seed(nil); err != nil {
		t.Fatal(err)
	}
	if err := book.SetMark(100, time.Now()); err != nil {
		t.Fatal(err)
	}
	const groupID = "btc-verified"
	source := execution.OptionProtectionOpeningSourcePrefix + groupID
	worker := &gridPutAuthorityRuntime{gate: gate, source: source}
	gate.ConstrainAdmission(worker.allowsOpenings)
	worker.hold()

	cfg := &config.Config{}
	cfg.Trading.Symbol = "BTCUSDT"
	cfg.Trading.MarketType = "spot"
	cfg.Trading.Direction = "LONG"
	cfg.Trading.PriceInterval = 100
	cfg.Trading.OrderQuantity = 0.01
	spm := position.NewSuperPositionManager(cfg, &pauseTestExecutor{}, pauseTestExchange{}, 2, 5)
	spm.OpeningGate().Block(source)
	worker.gate = spm.OpeningGate()
	worker.openForLease(t.Context(), storage.PutGridAuthorityLease{
		Revision:           3,
		AdmitUntil:         time.Now().Add(time.Minute),
		AvailableSat:       2_000_000,
		CoveredSat:         6_000_000,
		GridUpperSat:       10_000_000,
		RequiredCoveredSat: 5_000_000,
		ShortfallSat:       0,
	})

	br := &BotRuntime{
		BotID: scope.Bot,
		Inner: &SymbolRuntime{
			AccountScope:         scope.Account,
			capitalReleaseScope:  scope,
			Exchange:             venue,
			ExchangeExecutor:     executor,
			SuperPositionManager: spm,
			putAuthorityRuntime:  worker,
		},
	}

	got := br.ObservePutGridRuntimeStatus(groupID)
	if !got.ScopeVerified || got.OpeningBlocked || got.PutHoldActive || got.Book == nil || !got.Book.BookReady ||
		got.AuthorityWorker == nil || !got.AuthorityWorker.Active || got.AuthorityWorker.State != "admitting" ||
		got.AuthorityWorker.EvidenceRevision != 3 || got.AuthorityWorker.AvailableSat != 2_000_000 ||
		venue.balanceCalls != 0 || venue.sends != 0 {
		t.Fatalf("unexpected runtime status or venue side effects: %+v balanceCalls=%d sends=%d", got, venue.balanceCalls, venue.sends)
	}

	// Stopping runtime must fail closed.
	br.Inner.controllerStopCompleted.Store(true)
	stopped := br.ObservePutGridRuntimeStatus(groupID)
	if stopped.ScopeVerified || !stopped.OpeningBlocked {
		t.Fatalf("stopped runtime did not fail closed: %+v", stopped)
	}
}
