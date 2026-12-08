package storage

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"quantmesh/execution"
)

func TestPutObservationDoesNotPublishAdmissionAuthority(t *testing.T) {
	s, scope, key, _ := putCapacityStore(t)
	if err := s.MigratePutGridObservations(t.Context()); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	o := PutGridObservation{ScopeKey: key, GroupID: "btc-protection", PolicyFingerprint: key, ObservedAt: now, ValidUntil: now.Add(time.Minute), CoveredSat: 9_000_000, GridUpperSat: 10_000_000, ProjectedHeadroomSat: 8_000_000}
	first, err := s.SavePutGridObservation(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.SavePutGridObservation(t.Context(), o)
	if err != nil || first != second {
		t.Fatal("observation replay did not deduplicate")
	}
	var count int
	if err := s.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM put_grid_observations`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	if err := s.SaveExecutionIntent(t.Context(), key, "should-not-open", 0, putPayload(t, scope, "should-not-open", nil)); !errors.Is(err, execution.ErrPutOpeningUnverified) {
		t.Fatalf("audit row acted as authority: %v", err)
	}
}

func TestPutObservationMigrationDownOnBlankMemoryDB(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, d := range []string{"up", "down", "up"} {
		file := "migrations/2026120502_put_grid_observations_sqlite." + d + ".sql"
		data, err := putOpeningMigrations.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := executePutOpeningSQL(t.Context(), db, string(data)); err != nil {
			t.Fatal(err)
		}
	}
}
