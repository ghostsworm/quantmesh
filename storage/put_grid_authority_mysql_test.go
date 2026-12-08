package storage

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"quantmesh/execution"
)

// TestMySQLPutGridAuthority runs the production SQL paths on two pools to one
// isolated MySQL database. Every run uses new scopes and leaves existing rows intact.
func TestMySQLPutGridAuthority(t *testing.T) {
	dsn := os.Getenv("QUANTMESH_MYSQL_TEST_DSN")
	if dsn == "" {
		t.Skip("requires QUANTMESH_MYSQL_TEST_DSN for a loopback disposable MySQL database")
	}
	cfg, err := orderReconciliationMySQLFixtureConfig(dsn, os.Getenv("QUANTMESH_MYSQL_TEST_ALLOW_DESTRUCTIVE_SCHEMA") == "1")
	if err != nil {
		t.Fatalf("unsafe MySQL fixture configuration: %v", err)
	}
	cfg.ParseTime = true
	stores := [2]*SQLStorage{}
	for i := range stores {
		db, err := sql.Open("mysql", cfg.FormatDSN())
		if err != nil {
			t.Fatal("open isolated MySQL database:", err)
		}
		db.SetMaxOpenConns(2)
		t.Cleanup(func() { _ = db.Close() })
		stores[i] = &SQLStorage{db: db, commitProbe: db, dbType: "mysql"}
	}
	var version string
	if err := stores[0].db.QueryRowContext(t.Context(), `SELECT VERSION()`).Scan(&version); err != nil {
		t.Fatal("connect to isolated MySQL database:", err)
	}
	if !strings.HasPrefix(version, "8.") && !strings.HasPrefix(version, "9.") {
		t.Fatalf("expected MySQL 8 or 9, got %q", version)
	}
	t.Logf("Put authority verification on MySQL %s with two independent pools", version)
	if err := stores[0].MigrateExecutionIntents(t.Context()); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	migrations := make(chan error, len(stores))
	for _, store := range stores {
		wg.Go(func() { migrations <- store.MigratePutGridOpening(t.Context()) })
	}
	wg.Wait()
	close(migrations)
	for err := range migrations {
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name string
		run  func(*testing.T, *SQLStorage, *SQLStorage, execution.IntentScope, string)
	}{
		{"competing publications", testPutAuthorityPublicationConcurrentClaim},
		{"competing reservations", testPutOpeningCapacityAndIntentCommitTogether},
		{"unprotected write invalidates capture", testPutAuthorityPublicationDetectsUnprotectedInsertion},
		{"expired revision rollover", func(t *testing.T, publisher, _ *SQLStorage, scope execution.IntentScope, key string) {
			testPutAuthorityPublicationRollover(t, publisher, scope, key)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scope := execution.IntentScope{Account: fmt.Sprintf("mysql-put-fixture-%d", time.Now().UnixNano()), Exchange: "Binance Spot",
				Market: "spot", Symbol: "BTCUSDT", Bot: "grid-mysql-fixture"}
			key, err := scope.Key()
			if err != nil {
				t.Fatal(err)
			}
			tc.run(t, stores[0], stores[1], scope, key)
		})
	}
}
