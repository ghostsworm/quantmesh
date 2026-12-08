package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"quantmesh/config"
	"quantmesh/execution"
	"quantmesh/option/shadow"
)

const (
	maxPutPublicationAge = 45 * time.Second
	putCoveragePPM       = 1_000_000
)

// PutGridPublicationFence binds a fresh, quiescent journal to the SQL pool and
// owner scope. The publisher must hold the same position snapshot barrier
// from before this read through the exchange observations and publication.
type PutGridPublicationFence struct {
	pool       *SQLStorage
	scope      execution.IntentScope
	key        string
	capturedAt time.Time
	revision   int64
	journal    [sha256.Size]byte
}

// CapturePutGridPublicationFence rejects unresolved intents and records the
// exact journal revisions preceding the wallet and option evidence reads.
func (s *SQLStorage) CapturePutGridPublicationFence(ctx context.Context, scope execution.IntentScope) (PutGridPublicationFence, error) {
	if s == nil || s.db == nil || scope.Exchange != "Binance Spot" || scope.Market != "spot" || (scope.Symbol != "BTCUSDT" && scope.Symbol != "BTCUSDC") {
		return PutGridPublicationFence{}, execution.ErrPutOpeningUnverified
	}
	key, err := scope.Key()
	if err != nil {
		return PutGridPublicationFence{}, err
	}
	fence := PutGridPublicationFence{pool: s, scope: scope, key: key, capturedAt: time.Now().UTC()}
	fence.journal, err = readQuiescentPutJournal(ctx, s.db, scope, key, false)
	if err != nil {
		return PutGridPublicationFence{}, err
	}
	var expires int64
	err = s.db.QueryRowContext(ctx, `SELECT evidence_revision, valid_until_ms FROM put_grid_opening_authority WHERE scope_key=?`, key).Scan(&fence.revision, &expires)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return PutGridPublicationFence{}, fmt.Errorf("read current Put authority revision: %w", err)
	}
	if expires > fence.capturedAt.UnixMilli() || fence.revision < 0 || fence.revision == math.MaxInt64 {
		return PutGridPublicationFence{}, execution.ErrPutOpeningUnverified
	}
	return fence, nil
}

// PublishPutGridAuthority is the SQL boundary for a future separately armed
// runtime. The caller must confirm an unchanged dedicated Binance wallet and
// an empty account-wide order snapshot under the position snapshot barrier.
// The public observation API does not call this method.
type PutGridAuthorityLease struct {
	Revision           int64
	AdmitUntil         time.Time
	AvailableSat       int64
	CoveredSat         int64
	GridUpperSat       int64
	RequiredCoveredSat int64
	ShortfallSat       int64
}

func (s *SQLStorage) PublishPutGridAuthority(ctx context.Context, fence PutGridPublicationFence, group config.OptionProtectionGroup,
	puts shadow.PutVenueEvidence, gridObservedAt time.Time, gridUpperSat int64) (PutGridAuthorityLease, error) {
	if err := config.ValidateOptionProtectionPolicies([]config.OptionProtectionGroup{group}); err != nil {
		return PutGridAuthorityLease{}, fmt.Errorf("verify Put authority policy: %w", errors.Join(execution.ErrPutOpeningUnverified, err))
	}
	if group.Mode != config.OptionProtectionVerifiedGrid || len(group.BotIDs) != 1 || group.BotIDs[0] != fence.scope.Bot ||
		!puts.MatchesAuthenticatedPutCoverage(group) || gridObservedAt.Before(puts.ObservedAt) || puts.ObservedAt.Before(fence.capturedAt) ||
		puts.CoveredSat < 0 || puts.CoveredSat > putCapacityMaxSat || gridUpperSat < 0 || gridUpperSat > putCapacityMaxSat {
		return PutGridAuthorityLease{}, execution.ErrPutOpeningUnverified
	}
	available, requiredCovered, shortfall := computePutAuthorityCapacity(group.Risk.MinCoveragePPM, group.Risk.MaxExposureSat, puts.CoveredSat, gridUpperSat)
	until := puts.ValidUntil
	if gridDeadline := fence.capturedAt.Add(maxPutPublicationAge); gridDeadline.Before(until) {
		until = gridDeadline
	}
	// Leave room to drain an in-flight submission and request cancellation
	// before the underlying evidence deadline. Use the same deadline in SQL.
	const cancellationLead = 15 * time.Second
	until = until.Add(-cancellationLead).Truncate(time.Millisecond)
	rev, err := s.publishPutGridAuthority(ctx, fence, group.ID, gridObservedAt, until, available)
	if err != nil {
		return PutGridAuthorityLease{}, err
	}
	return PutGridAuthorityLease{
		Revision:           rev,
		AdmitUntil:         until,
		AvailableSat:       available,
		CoveredSat:         puts.CoveredSat,
		GridUpperSat:       gridUpperSat,
		RequiredCoveredSat: requiredCovered,
		ShortfallSat:       shortfall,
	}, nil
}

func computePutAuthorityCapacity(minCoveragePPM, maxExposureSat, coveredSat, gridUpperSat int64) (availableSat, requiredCoveredSat, shortfallSat int64) {
	capacity := min(maxExposureSat, coveredSat*putCoveragePPM/minCoveragePPM)
	requiredCoveredSat = (gridUpperSat*minCoveragePPM + putCoveragePPM - 1) / putCoveragePPM
	shortfallSat = max(0, requiredCoveredSat-coveredSat)
	availableSat = max(0, capacity-gridUpperSat)
	return availableSat, requiredCoveredSat, shortfallSat
}

func (s *SQLStorage) publishPutGridAuthority(ctx context.Context, fence PutGridPublicationFence, group string, observed, until time.Time, available int64) (int64, error) {
	now := time.Now().UTC()
	if s == nil || s.db == nil || fence.pool != s || !putGroupID.MatchString(group) || !validIntentScopeKey(fence.key) || fence.revision < 0 ||
		fence.revision == math.MaxInt64 || fence.capturedAt.IsZero() || now.Sub(fence.capturedAt) > maxPutPublicationAge ||
		observed.Before(fence.capturedAt) || observed.After(now) || until.UnixMilli() <= now.UnixMilli() ||
		until.After(fence.capturedAt.Add(maxPutPublicationAge)) || available < 0 || available > putCapacityMaxSat {
		return 0, execution.ErrPutOpeningUnverified
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return 0, fmt.Errorf("reserve Put authority database connection: %w", err)
	}
	defer conn.Close()
	options := &sql.TxOptions{}
	if s.dbType == "mysql" {
		options.Isolation = sql.LevelRepeatableRead
	} else if _, err := conn.ExecContext(ctx, `PRAGMA synchronous = FULL`); err != nil {
		return 0, fmt.Errorf("set durable Put authority writes: %w", err)
	}
	tx, err := conn.BeginTx(ctx, options)
	if err != nil {
		return 0, fmt.Errorf("begin Put authority publication: %w", err)
	}
	defer tx.Rollback()
	if s.dbType == "sqlite" {
		// Acquire the SQLite writer reservation before reading the intent set.
		if _, err := tx.ExecContext(ctx, `UPDATE put_grid_opening_authority SET evidence_revision=evidence_revision WHERE scope_key=?`, fence.key); err != nil {
			return 0, fmt.Errorf("serialize Put authority publication: %w", err)
		}
	}
	journal, err := readQuiescentPutJournal(ctx, tx, fence.scope, fence.key, s.dbType == "mysql")
	if err != nil {
		return 0, err
	}
	if journal != fence.journal || until.UnixMilli() <= time.Now().UnixMilli() {
		return 0, execution.ErrPutOpeningUnverified
	}
	rev, err := writePutAuthorityRevision(ctx, tx, fence, group, observed, until, available)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit Put authority publication: %w", err)
	}
	return rev, nil
}

func writePutAuthorityRevision(ctx context.Context, tx *sql.Tx, fence PutGridPublicationFence, group string, observed, until time.Time, available int64) (int64, error) {
	next := fence.revision + 1
	if fence.revision == 0 {
		_, err := tx.ExecContext(ctx, `INSERT INTO put_grid_opening_authority(scope_key,group_id,evidence_revision,proof_source,valid_from_ms,valid_until_ms,available_sat) VALUES(?,?,?,?,?,?,?)`,
			fence.key, group, next, putAuthoritySource, observed.UnixMilli(), until.UnixMilli(), available)
		if err != nil {
			return 0, fmt.Errorf("insert initial Put authority revision: %w", err)
		}
		return next, nil
	}
	result, err := tx.ExecContext(ctx, `UPDATE put_grid_opening_authority SET evidence_revision=?,valid_from_ms=?,valid_until_ms=?,available_sat=?,updated_at=CURRENT_TIMESTAMP
		WHERE scope_key=? AND group_id=? AND evidence_revision=? AND proof_source=? AND valid_until_ms<=?`,
		next, observed.UnixMilli(), until.UnixMilli(), available, fence.key, group, fence.revision, putAuthoritySource, fence.capturedAt.UnixMilli())
	if err != nil {
		return 0, fmt.Errorf("rotate expired Put authority revision: %w", err)
	}
	updated, err := result.RowsAffected()
	if err != nil || updated != 1 {
		return 0, execution.ErrPutOpeningUnverified
	}
	return next, nil
}

type putJournalQuerier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func readQuiescentPutJournal(ctx context.Context, db putJournalQuerier, scope execution.IntentScope, key string, mysqlLock bool) ([sha256.Size]byte, error) {
	var digest [sha256.Size]byte
	query := `SELECT id,client_order_id,revision,state_json FROM execution_intents WHERE scope_key=? ORDER BY id`
	if mysqlLock {
		// Next-key locks cover new scope rows until publication commits.
		query += ` FOR UPDATE`
	}
	rows, err := db.QueryContext(ctx, query, key)
	if err != nil {
		return digest, fmt.Errorf("read Put authority journal scope: %w", err)
	}
	defer rows.Close()
	hash := sha256.New()
	for rows.Next() {
		var id, revision int64
		var cid string
		var payload []byte
		if err := rows.Scan(&id, &cid, &revision, &payload); err != nil {
			return digest, fmt.Errorf("scan Put authority journal scope: %w", err)
		}
		var p putIntentProjection
		if err := json.Unmarshal(payload, &p); err != nil || id <= 0 || revision <= 0 || cid == "" || p.Version != 1 || p.Scope != scope || p.Request.ClientOrderID != cid ||
			p.Request.Symbol != scope.Symbol || p.Unknown || p.LedgerPending || !quiescentPutIntent(p, scope, cid) {
			return digest, execution.ErrPutOpeningUnverified
		}
		hash.Write(binary.BigEndian.AppendUint64(nil, uint64(id)))
		hash.Write(binary.BigEndian.AppendUint64(nil, uint64(revision)))
	}
	if err := rows.Err(); err != nil {
		return digest, fmt.Errorf("iterate Put authority journal scope: %w", err)
	}
	copy(digest[:], hash.Sum(nil))
	return digest, nil
}

func quiescentPutIntent(p putIntentProjection, scope execution.IntentScope, cid string) bool {
	if p.Request.Quantity <= 0 || (p.Request.Side != "BUY" && p.Request.Side != "SELL") {
		return false
	}
	if p.Rejected {
		return !p.Settled && p.Order == nil
	}
	return p.Settled && p.Order != nil && p.Order.OrderID > 0 && p.Order.Symbol == scope.Symbol && p.Order.ClientOrderID == cid &&
		p.Order.Side == p.Request.Side && p.Order.ExecutedQty >= 0 && p.Order.ExecutedQty <= p.Request.Quantity &&
		(verifiedTerminalFillStatus(p.Order.Status) || (p.Order.Status == "REJECTED" && p.Order.ExecutedQty == 0)) &&
		(p.Order.Status != "FILLED" || p.Order.ExecutedQty == p.Request.Quantity)
}
