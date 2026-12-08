package paper

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

func seedFixture() Seed {
	at := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	return Seed{GroupID: "sim-grid", At: at, MinimumCoveragePPM: 500_000, MaxExposureSat: 20_000_000,
		Inventory:  map[string]int64{"a": 10_000_000, "b": 0},
		Orders:     []Order{{ID: "prior", BotID: "a", QuantitySat: 2_000_000, Status: open}},
		Protection: &Protection{Revision: 1, Verified: true, CoveredSat: 7_000_000, Deadline: at.Add(10 * time.Minute)}}
}

func openFixture(t *testing.T) (*Ledger, string, Seed) {
	t.Helper()
	s := seedFixture()
	path := filepath.Join(t.TempDir(), "scenario"+fileSuffix)
	l, err := Open(t.Context(), path, s.GroupID, &s)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l, path, s
}

func event(at time.Time, id, kind string) Event { return Event{ID: id, Kind: kind, At: at} }
func number(n int64) *int64                     { return &n }
func purchase(at time.Time, id, bot, order string, qty int64) Event {
	return Event{At: at, ID: id, Kind: reserve, BotID: bot, OrderID: order, QuantitySat: qty}
}

func mustApply(t *testing.T, l *Ledger, e Event) Receipt {
	t.Helper()
	r, err := l.Apply(t.Context(), e)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func mustSnapshot(t *testing.T, l *Ledger) Snapshot {
	t.Helper()
	s, err := l.Snapshot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestPaperTwoConnectionsShareCapacity(t *testing.T) {
	a, path, s := openFixture(t)
	b, err := Open(t.Context(), path, s.GroupID, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	type outcome struct {
		receipt Receipt
		err     error
	}
	start, result := make(chan struct{}), make(chan outcome, 2)
	var wg sync.WaitGroup
	for i, l := range []*Ledger{a, b} {
		bot := []string{"a", "b"}[i]
		wg.Go(func() {
			<-start
			r, err := l.Apply(t.Context(), purchase(s.At, "e-"+bot, bot, "o-"+bot, 2_000_000))
			result <- outcome{r, err}
		})
	}
	close(start)
	wg.Wait()
	close(result)
	applied, denied := 0, 0
	for item := range result {
		if item.err != nil {
			t.Fatal(item.err)
		}
		switch item.receipt.Result {
		case "applied":
			applied++
		case "insufficient_opening_capacity":
			denied++
		}
	}
	v := mustSnapshot(t, a)
	if applied != 1 || denied != 1 || v.PendingSat != 4_000_000 || len(v.Orders) != 2 || v.AvailableSat != 0 {
		t.Fatalf("capacity was not shared: %+v (%d applied, %d denied)", v, applied, denied)
	}
}

func TestPaperPartialFillCancelAndRestart(t *testing.T) {
	l, path, s := openFixture(t)
	at := s.At.Add(time.Minute)
	intent := purchase(at, "reserve", "b", "new", 2_000_000)
	mustApply(t, l, intent)
	filledEvent := Event{ID: "fill-1", At: at, Kind: fill, BotID: "b", OrderID: "new", QuantitySat: 800_000, FeeSat: number(10_000)}
	partial := mustApply(t, l, filledEvent)
	if partial.InventorySat != 10_790_000 || partial.PendingSat != 3_200_000 || partial.AvailableSat != 10_000 {
		t.Fatalf("partial fill did not transfer reservation: %+v", partial)
	}
	mustApply(t, l, Event{ID: "request", At: at, Kind: cancelRequest, BotID: "b", OrderID: "new"})
	mustApply(t, l, Event{ID: "timeout", At: at, Kind: unknown, BotID: "b", OrderID: "new"})
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	l, err := Open(t.Context(), path, s.GroupID, &s)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	recovery := mustSnapshot(t, l)
	if recovery.InventorySat != 10_790_000 || recovery.PendingSat != 3_200_000 || recovery.AvailableSat != 0 || !reflect.DeepEqual(recovery.Holds, []string{"unresolved_order"}) {
		t.Fatalf("restart lost reservations or hold: %+v", recovery)
	}
	if r := mustApply(t, l, filledEvent); !r.Replayed || r.InventorySat != partial.InventorySat {
		t.Fatalf("fill replay mutated outcome: %+v", r)
	}
	conflict := filledEvent
	conflict.FeeSat = number(0)
	if _, err := l.Apply(t.Context(), conflict); !errors.Is(err, ErrConflict) {
		t.Fatalf("changed replay error %v", err)
	}
	confirmation := Event{ID: "confirmed", At: at.Add(time.Minute), Kind: cancelConfirm, BotID: "b", OrderID: "new", CumulativeSat: number(1_000_000)}
	if _, err := l.Apply(t.Context(), confirmation); !errors.Is(err, ErrConflict) {
		t.Fatalf("out-of-order terminal evidence error %v", err)
	}
	if p := mustSnapshot(t, l).PendingSat; p != 3_200_000 {
		t.Fatalf("pending was released early: %d", p)
	}
	mustApply(t, l, Event{ID: "late", At: at, Kind: fill, BotID: "b", OrderID: "new", QuantitySat: 200_000, FeeSat: number(0)})
	final := mustApply(t, l, confirmation)
	if final.InventorySat != 10_990_000 || final.PendingSat != 2_000_000 || final.AvailableSat != 1_010_000 {
		t.Fatalf("incorrect confirmed cancellation: %+v", final)
	}
}

func TestPaperProtectionAndHoldGenerations(t *testing.T) {
	l, _, s := openFixture(t)
	at := s.At
	put := func(id string, revision int64, verified bool, qty int64, deadline time.Time) Event {
		e := event(at, id, protection)
		e.Protection = &Protection{Revision: revision, Verified: verified, CoveredSat: qty, Deadline: deadline}
		return e
	}
	set := func(id, kind, source string, revision int64) Event {
		e := event(at, id, kind)
		e.Source, e.HoldRevision = source, revision
		return e
	}
	mustApply(t, l, set("m1", pause, manual, 1))
	mustApply(t, l, set("m2", pause, manual, 2))
	mustApply(t, l, set("c1", pause, circuit, 1))
	if _, err := l.Apply(t.Context(), set("old", resume, manual, 1)); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale resume accepted: %v", err)
	}
	if r := mustApply(t, l, set("m2off", resume, manual, 2)); !reflect.DeepEqual(r.Holds, []string{circuit}) {
		t.Fatalf("recovery removed another hold: %+v", r)
	}
	mustApply(t, l, set("c1off", resume, circuit, 1))
	if r := mustApply(t, l, put("lost", 2, false, 0, time.Time{})); !reflect.DeepEqual(r.Holds, []string{"protection_unverified"}) {
		t.Fatalf("unknown protection allowed opening: %+v", r)
	}
	if _, err := l.Apply(t.Context(), put("old-protection", 1, true, 8_000_000, s.Protection.Deadline)); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale protection restored: %v", err)
	}
	mustApply(t, l, put("verified", 3, true, 7_000_000, s.Protection.Deadline))
	if r := mustApply(t, l, event(s.Protection.Deadline, "deadline", tick)); !reflect.DeepEqual(r.Holds, []string{"protection_expired"}) {
		t.Fatalf("expiry boundary not enforced: %+v", r)
	}
	if r := mustApply(t, l, purchase(s.Protection.Deadline, "buy", "a", "expired", 1)); r.Result != "opening_blocked" {
		t.Fatalf("expired evidence accepted: %+v", r)
	}
	if r := mustApply(t, l, Event{ID: "reduce", At: s.Protection.Deadline, Kind: reduce, BotID: "a", QuantitySat: 1}); r.InventorySat != 9_999_999 {
		t.Fatalf("risk pause blocked reduction: %+v", r)
	}
}

func TestPaperCapacityRoundsDownAtSatoshiBoundary(t *testing.T) {
	seed := seedFixture()
	seed.Inventory = map[string]int64{"a": 0}
	seed.Orders = nil
	seed.MinimumCoveragePPM = 600_000
	seed.Protection.CoveredSat = 1
	l, err := Open(t.Context(), filepath.Join(t.TempDir(), "round"+fileSuffix), seed.GroupID, &seed)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if r := mustApply(t, l, purchase(seed.At, "too-large", "a", "a1", 2)); r.Result != "insufficient_opening_capacity" {
		t.Fatal(r)
	}
	if r := mustApply(t, l, purchase(seed.At, "fits", "a", "a2", 1)); r.Result != "applied" || r.AvailableSat != 0 {
		t.Fatal(r)
	}
}

func TestPaperAtomicReceiptFailure(t *testing.T) {
	l, _, s := openFixture(t)
	before := mustSnapshot(t, l)
	if _, err := l.db.ExecContext(t.Context(), `CREATE TRIGGER reject_paper_receipt BEFORE INSERT ON paper_events BEGIN SELECT RAISE(ABORT, 'injected failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Apply(t.Context(), purchase(s.At, "reserve", "b", "pending", 1)); err == nil {
		t.Fatal("expected injected receipt failure")
	}
	if after := mustSnapshot(t, l); !reflect.DeepEqual(before, after) {
		t.Fatalf("partial transaction escaped: %+v", after)
	}
}

func TestPaperRejectsForeignDatabaseAndSymlink(t *testing.T) {
	s := seedFixture()
	dir := t.TempDir()
	foreign := filepath.Join(dir, "foreign"+fileSuffix)
	db, err := sql.Open("sqlite3", foreign)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `CREATE TABLE unrelated (id INTEGER PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "alias"+fileSuffix)
	if err := os.Symlink(foreign, alias); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(foreign)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{foreign, alias, filepath.Join(dir, "wrong.sqlite")} {
		if l, err := Open(t.Context(), path, s.GroupID, &s); err == nil {
			l.Close()
			t.Fatalf("accepted non simulation path %s", path)
		}
	}
	after, err := os.ReadFile(foreign)
	if err != nil || !reflect.DeepEqual(original, after) {
		t.Fatal("foreign database was changed")
	}
}

func TestPaperSchemaDownOnlyOnIsolatedEmptyFixture(t *testing.T) {
	// Exercise rollback only on a private, blank in-memory schema.
	ctx := context.Background()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, path := range []string{"schema/001.up.sql", "schema/001.down.sql", "schema/001.up.sql"} {
		ddl, err := schemaFiles.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, string(ddl)); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
}
