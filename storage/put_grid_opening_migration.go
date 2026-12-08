package storage

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"embed"
	"errors"
	"fmt"
	"strings"
	"time"
)

//go:embed migrations/2026120501_put_grid_opening_*.sql migrations/2026120502_put_grid_observations_*.sql migrations/2026120801_put_protection_orders_*.sql
var putOpeningMigrations embed.FS

const (
	putOpeningMigrationVersion = "2026120501"
	putOpeningMigrationLock    = "quantmesh_put_grid_opening_schema"
)

// MigratePutGridOpening installs additive schema only. No authority rows are
// created by migration, and rollback is not part of application startup.
func (s *SQLStorage) MigratePutGridOpening(ctx context.Context) error {
	if s == nil || s.db == nil || (s.dbType != "sqlite" && s.dbType != "mysql") {
		return errors.New("unsupported Put opening storage")
	}
	return s.migratePutEvidenceSchema(ctx, putOpeningMigrationVersion+"_put_grid_opening", putOpeningMigrationLock)
}

func (s *SQLStorage) MigratePutGridObservations(ctx context.Context) error {
	if s == nil || s.db == nil || (s.dbType != "sqlite" && s.dbType != "mysql") {
		return errors.New("unsupported Put observation storage")
	}
	return s.migratePutEvidenceSchema(ctx, "2026120502_put_grid_observations", "quantmesh_put_grid_observations_schema")
}

// MigratePutProtectionOrders installs additive Put order, fill and premium
// budget ledger tables. It never enables live option order submission.
func (s *SQLStorage) MigratePutProtectionOrders(ctx context.Context) error {
	if s == nil || s.db == nil || (s.dbType != "sqlite" && s.dbType != "mysql") {
		return errors.New("unsupported Put protection order storage")
	}
	return s.migratePutEvidenceSchema(ctx, "2026120801_put_protection_orders", "quantmesh_put_protection_orders_schema")
}

func (s *SQLStorage) migratePutEvidenceSchema(ctx context.Context, name, lock string) error {
	file := "migrations/" + name + "_" + s.dbType + ".up.sql"
	data, err := putOpeningMigrations.ReadFile(file)
	if err != nil {
		return fmt.Errorf("load Put opening migration %s: %w", file, err)
	}
	ctx, cancel := context.WithTimeout(ctx, orderReconciliationSQLiteLockWait)
	defer cancel()
	conn, err := acquireOrderReconciliationConn(ctx, s.db, s.dbType)
	if err != nil {
		return fmt.Errorf("open Put opening migration %s: %w", file, err)
	}
	defer conn.Close()
	if s.dbType == "sqlite" {
		// DDL is the first SQL write in this transaction and acquires SQLite's
		// database write lock. Retry SQLITE_BUSY during concurrent startup.
		for {
			err = runSQLitePutOpeningMigration(ctx, conn, string(data))
			if !isSQLiteReconciliationLockBusy(err) || ctx.Err() != nil {
				break
			}
			timer := time.NewTimer(orderReconciliationSQLiteRetry)
			select {
			case <-ctx.Done():
				timer.Stop()
				return fmt.Errorf("Put opening migration %s: %w", file, ctx.Err())
			case <-timer.C:
			}
		}
	} else {
		var locked sql.NullInt64
		if err := conn.QueryRowContext(ctx, `SELECT GET_LOCK(?,?)`, lock, orderReconciliationLockTimeout).Scan(&locked); err != nil || !locked.Valid || locked.Int64 != 1 {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
			return fmt.Errorf("cannot acquire MySQL Put opening lock for %s: %v", file, err)
		}
		err = executePutOpeningSQL(ctx, conn, string(data))
		release, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var unlocked sql.NullInt64
		releaseErr := conn.QueryRowContext(release, `SELECT RELEASE_LOCK(?)`, lock).Scan(&unlocked)
		if releaseErr != nil || !unlocked.Valid || unlocked.Int64 != 1 {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
			err = errors.Join(err, fmt.Errorf("cannot release MySQL Put opening migration lock: %v", releaseErr))
		}
	}
	if err != nil {
		return fmt.Errorf("apply Put opening migration %s: %w", file, err)
	}
	return nil
}

func runSQLitePutOpeningMigration(ctx context.Context, conn *sql.Conn, script string) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := executePutOpeningSQL(ctx, tx, script); err != nil {
		return err
	}
	return tx.Commit()
}

func executePutOpeningSQL(ctx context.Context, writer executionIntentWriter, script string) error {
	for statement := range strings.SplitSeq(script, ";") {
		if trimmed := strings.TrimSpace(statement); trimmed != "" {
			if _, err := writer.ExecContext(ctx, trimmed); err != nil {
				return err
			}
		}
	}
	return nil
}
