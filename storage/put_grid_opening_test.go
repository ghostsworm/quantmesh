package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"quantmesh/execution"
)

func putCapacityStore(t *testing.T) (*SQLStorage, execution.IntentScope, string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p1.sqlite")
	s, err := NewSQLStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := s.MigrateExecutionIntents(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := s.MigratePutGridOpening(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := s.MigratePutGridOpening(t.Context()); err != nil {
		t.Fatal(err)
	}
	scope := execution.IntentScope{Account: "owner-verified-test", Exchange: "Binance Spot", Market: "spot", Symbol: "BTCUSDT", Bot: "grid-test"}
	key, err := scope.Key()
	if err != nil {
		t.Fatal(err)
	}
	return s, scope, key, path
}

func putPayload(t *testing.T, scope execution.IntentScope, cid string, edit func(*putIntentProjection)) []byte {
	t.Helper()
	p := putIntentProjection{Version: 1, Scope: scope, Opening: true, PutOpeningGroup: "btc-protection"}
	p.Request.ClientOrderID, p.Request.Symbol, p.Request.Side, p.Request.StrategyType, p.Request.Quantity = cid, scope.Symbol, "BUY", "grid", 0.01
	if edit != nil {
		edit(&p)
	}
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func insertTestPutProof(t *testing.T, s *SQLStorage, key string, qty int64) {
	t.Helper()
	now := time.Now()
	if _, err := s.db.ExecContext(t.Context(), `INSERT INTO put_grid_opening_authority(scope_key,group_id,evidence_revision,proof_source,valid_from_ms,valid_until_ms,available_sat) VALUES(?,?,?,?,?,?,?)`,
		key, "btc-protection", 9, putAuthoritySource, now.Add(-time.Minute).UnixMilli(), now.Add(time.Minute).UnixMilli(), qty); err != nil {
		t.Fatal(err)
	}
}

func TestPutOpeningCapacityAndIntentCommitTogether(t *testing.T) {
	s, scope, key, path := putCapacityStore(t)
	other, err := NewSQLStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	testPutOpeningCapacityAndIntentCommitTogether(t, s, other, scope, key)
}

func testPutOpeningCapacityAndIntentCommitTogether(t *testing.T, s, other *SQLStorage, scope execution.IntentScope, key string) {
	t.Helper()
	if err := s.SaveExecutionIntent(t.Context(), key, "no-proof", 0, putPayload(t, scope, "no-proof", nil)); !errors.Is(err, execution.ErrPutOpeningUnverified) {
		t.Fatalf("proofless write = %v", err)
	}
	if _, found, err := s.LoadExecutionIntent(t.Context(), key, "no-proof"); err != nil || found {
		t.Fatalf("proofless intent persisted: %v %v", found, err)
	}
	insertTestPutProof(t, s, key, 1_000_000)
	syncStart, result := make(chan struct{}), make(chan error, 2)
	var wg sync.WaitGroup
	for i, store := range []*SQLStorage{s, other} {
		id := []string{"a", "b"}[i]
		payload := putPayload(t, scope, id, nil)
		wg.Go(func() { <-syncStart; result <- store.SaveExecutionIntent(t.Context(), key, id, 0, payload) })
	}
	close(syncStart)
	wg.Wait()
	close(result)
	ok, denied := 0, 0
	for err := range result {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, execution.ErrPutOpeningUnverified):
			denied++
		default:
			t.Fatal(err)
		}
	}
	if ok != 1 || denied != 1 {
		t.Fatalf("capacity admitted %d, denied %d", ok, denied)
	}
	var n int
	if err := s.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM put_grid_opening_reservations WHERE scope_key=?`, key).Scan(&n); err != nil || n != 1 {
		t.Fatalf("reservation count=%d err=%v", n, err)
	}
	intents, err := s.LoadExecutionIntents(t.Context(), key, 0, 10)
	if err != nil || len(intents) != 1 {
		t.Fatalf("failed reservations left intents: %+v %v", intents, err)
	}
	if err := s.VerifyPutOpeningReservation(t.Context(), key, intents[0].ClientOrderID, "btc-protection"); err != nil {
		t.Fatal(err)
	}
}

func TestPutOpeningChecksExpiryAgainBeforeSubmission(t *testing.T) {
	s, scope, key, _ := putCapacityStore(t)
	insertTestPutProof(t, s, key, 1_000_000)
	cid := "expiry-test"
	if err := s.SaveExecutionIntent(t.Context(), key, cid, 0, putPayload(t, scope, cid, nil)); err != nil {
		t.Fatal(err)
	}
	if err := s.VerifyPutOpeningReservation(t.Context(), key, cid, "btc-protection"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(t.Context(), `UPDATE put_grid_opening_authority SET valid_until_ms=? WHERE scope_key=?`, time.Now().Add(-time.Millisecond).UnixMilli(), key); err != nil {
		t.Fatal(err)
	}
	if err := s.VerifyPutOpeningReservation(t.Context(), key, cid, "btc-protection"); !errors.Is(err, execution.ErrPutOpeningUnverified) {
		t.Fatalf("expired capacity authorized: %v", err)
	}
	var occupied int64
	if err := s.db.QueryRowContext(t.Context(), `SELECT occupied_sat FROM put_grid_opening_reservations WHERE scope_key=? AND client_order_id=?`, key, cid).Scan(&occupied); err != nil || occupied != 1_000_000 {
		t.Fatalf("expiry released unverified exposure: %d, %v", occupied, err)
	}
}

func TestPutOpeningUnknownAndSettledFillReleaseOnlyUnusedCapacity(t *testing.T) {
	s, scope, key, _ := putCapacityStore(t)
	insertTestPutProof(t, s, key, 1_000_000)
	cid := "protected-open"
	save := func(expected int64, edit func(*putIntentProjection)) error {
		return s.SaveExecutionIntent(t.Context(), key, cid, expected, putPayload(t, scope, cid, edit))
	}
	if err := save(0, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveExecutionIntent(t.Context(), key, cid, 1, []byte(`{}`)); !errors.Is(err, execution.ErrIntentJournalConflict) {
		t.Fatalf("legacy writer stripped Put tag: %v", err)
	}
	if err := save(1, func(p *putIntentProjection) { p.Unknown = true }); err != nil {
		t.Fatal(err)
	}
	check := func(want int64) {
		t.Helper()
		var available int64
		if err := s.db.QueryRowContext(t.Context(), `SELECT available_sat FROM put_grid_opening_authority WHERE scope_key=?`, key).Scan(&available); err != nil || available != want {
			t.Fatalf("available=%d want=%d err=%v", available, want, err)
		}
	}
	check(0)
	settled := func(p *putIntentProjection) {
		p.Settled = true
		p.Order = &struct {
			OrderID                             int64
			ClientOrderID, Symbol, Side, Status string
			ExecutedQty                         float64
		}{7, cid, scope.Symbol, "BUY", "CANCELED", .004}
	}
	if err := save(2, settled); err != nil {
		t.Fatal(err)
	}
	check(600_000)
	if err := save(3, settled); err != nil {
		t.Fatal(err)
	}
	check(600_000)
	if err := s.VerifyPutOpeningReservation(t.Context(), key, cid, "btc-protection"); !errors.Is(err, execution.ErrPutOpeningUnverified) {
		t.Fatalf("terminal journal retained opening authority: %v", err)
	}
}

func TestPutOpeningReservationFailureRollsBackIntentAndDebit(t *testing.T) {
	s, scope, key, _ := putCapacityStore(t)
	insertTestPutProof(t, s, key, 1_000_000)
	if _, err := s.db.ExecContext(t.Context(), `CREATE TRIGGER reject_put_reserve BEFORE INSERT ON put_grid_opening_reservations BEGIN SELECT RAISE(ABORT,'injected'); END`); err != nil {
		t.Fatal(err)
	}
	id := "injected"
	if err := s.SaveExecutionIntent(t.Context(), key, id, 0, putPayload(t, scope, id, nil)); err == nil {
		t.Fatal("failed reservation was committed")
	}
	if _, found, err := s.LoadExecutionIntent(t.Context(), key, id); err != nil || found {
		t.Fatalf("intent leaked: %v %v", found, err)
	}
	var available int64
	if err := s.db.QueryRowContext(t.Context(), `SELECT available_sat FROM put_grid_opening_authority WHERE scope_key=?`, key).Scan(&available); err != nil || available != 1_000_000 {
		t.Fatalf("quota leaked: %d %v", available, err)
	}
}

func TestPutOpeningMigrationUpDownInEmptyMemoryDatabase(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, direction := range []string{"up", "down", "up"} {
		path := "migrations/2026120501_put_grid_opening_sqlite." + direction + ".sql"
		ddl, err := putOpeningMigrations.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := executePutOpeningSQL(t.Context(), db, string(ddl)); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
}
