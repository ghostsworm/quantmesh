package storage

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"quantmesh/execution"
)

const (
	putAuthoritySource       = "venue_reconciled_v1"
	putCapacityMaxSat  int64 = 1_000_000_000_000
)

var putGroupID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// VerifyPutOpeningReservation confirms a still-live, exact reservation before
// a physical opening attempt. This is not venue-side fencing.
func (s *SQLStorage) VerifyPutOpeningReservation(ctx context.Context, key, cid, group string) error {
	if !validIntentScopeKey(key) || cid == "" || len(cid) > 191 || !putGroupID.MatchString(group) {
		return execution.ErrPutOpeningUnverified
	}
	now := time.Now().UnixMilli()
	var payload []byte
	var validUntil int64
	err := s.db.QueryRowContext(ctx, `SELECT i.state_json,a.valid_until_ms FROM put_grid_opening_reservations r JOIN put_grid_opening_authority a
		ON r.scope_key=a.scope_key AND r.group_id=a.group_id AND r.evidence_revision=a.evidence_revision
		JOIN execution_intents i ON i.scope_key=r.scope_key AND i.client_order_id=r.client_order_id
		WHERE r.scope_key=? AND r.client_order_id=? AND r.group_id=? AND r.occupied_sat=r.requested_sat AND r.occupied_sat>0
		AND a.proof_source=? AND a.valid_from_ms<=? AND a.valid_until_ms>?`, key, cid, group, putAuthoritySource, now, now).Scan(&payload, &validUntil)
	if errors.Is(err, sql.ErrNoRows) {
		return execution.ErrPutOpeningUnverified
	}
	if err != nil {
		return fmt.Errorf("verify reserved Put opening authority: %w", err)
	}
	p, err := decodePutIntent(key, cid, payload)
	if err != nil {
		return err
	}
	if p == nil || p.PutOpeningGroup != group || p.Settled || p.Rejected || p.Unknown || p.LedgerPending || p.Order != nil || validUntil <= time.Now().UnixMilli() {
		return execution.ErrPutOpeningUnverified
	}
	return nil
}

// The live executor still holds its dedicated Put block. The publication
// transaction and the reservation transaction share the same authority table.
type putIntentProjection struct {
	PutOpeningGroup string
	Version         int
	Scope           execution.IntentScope
	Request         struct {
		ClientOrderID, Symbol, Side, StrategyType string
		Quantity                                  float64
	}
	Opening       bool
	Unknown       bool
	LedgerPending bool
	Rejected      bool
	Settled       bool
	Order         *struct {
		OrderID                             int64
		ClientOrderID, Symbol, Side, Status string
		ExecutedQty                         float64
	}
}

func decodePutIntent(key, cid string, payload []byte) (*putIntentProjection, error) {
	data := bytes.TrimSpace(payload)
	if len(data) == 0 || data[0] != '{' {
		return nil, nil
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(data, &keys); err != nil {
		return nil, fmt.Errorf("decode protected intent marker: %w", err)
	}
	for field := range keys {
		if field != "PutOpeningGroup" && strings.EqualFold(field, "PutOpeningGroup") {
			return nil, errors.New("non-canonical Put opening marker")
		}
	}
	if _, ok := keys["PutOpeningGroup"]; !ok {
		return nil, nil
	}
	var p putIntentProjection
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("decode protected intent: %w", err)
	}
	if p.PutOpeningGroup == "" {
		return nil, errors.New("protected Put opening group is empty")
	}
	expected, err := p.Scope.Key()
	if err != nil || expected != key || p.Version != 1 || p.Request.ClientOrderID != cid || p.Scope.Symbol != p.Request.Symbol ||
		p.Scope.Market != "spot" || !strings.EqualFold(p.Scope.Exchange, "Binance Spot") || (p.Scope.Symbol != "BTCUSDT" && p.Scope.Symbol != "BTCUSDC") ||
		!p.Opening || p.Request.Side != "BUY" || p.Request.StrategyType != "grid" || !putGroupID.MatchString(p.PutOpeningGroup) {
		return nil, errors.New("invalid Put-protected grid intent scope")
	}
	return &p, nil
}

func quantitySat(qty float64) (int64, error) {
	if math.IsNaN(qty) || math.IsInf(qty, 0) || qty < 0 {
		return 0, errors.New("invalid protected intent quantity")
	}
	s := decimal.NewFromFloat(qty).Shift(8)
	if s.GreaterThan(decimal.NewFromInt(putCapacityMaxSat)) || !s.Equal(s.Truncate(0)) {
		return 0, errors.New("protected quantity is not an exact bounded satoshi amount")
	}
	return s.IntPart(), nil
}

func saveProtectedPutIntent(ctx context.Context, conn *sql.Conn, key, cid string, expected int64, payload []byte, p putIntentProjection) error {
	qty, err := quantitySat(p.Request.Quantity)
	if err != nil {
		return err
	}
	if qty <= 0 {
		return errors.New("protected Put intent requires positive quantity")
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// SQLite serializes at this first write. MySQL uses row-level guards. Both
	// roll back the intent as well as any debit on a subsequent failure.
	if err := writeExecutionIntent(ctx, tx, key, cid, expected, payload, true); err != nil {
		return err
	}
	if expected == 0 {
		if p.Unknown || p.LedgerPending || p.Rejected || p.Settled || p.Order != nil {
			return errors.New("fresh protected intent must be unsubmitted")
		}
		if err := reservePutOpening(ctx, tx, key, cid, qty, p.PutOpeningGroup); err != nil {
			if errors.Is(err, execution.ErrPutOpeningUnverified) {
				// The executor treats this sentinel as a determinate rejection.
				// A rollback that cannot be confirmed must stay a journal fault.
				if rollbackErr := tx.Rollback(); rollbackErr != nil {
					return fmt.Errorf("rollback denied Put reservation: %w", rollbackErr)
				}
			}
			return err
		}
	} else if err := reconcilePutOpening(ctx, tx, key, cid, qty, p); err != nil {
		return err
	}
	return tx.Commit()
}

func reservePutOpening(ctx context.Context, tx *sql.Tx, key, cid string, qty int64, group string) error {
	now := time.Now().UnixMilli()
	r, err := tx.ExecContext(ctx, `UPDATE put_grid_opening_authority SET available_sat = available_sat - ?, updated_at = CURRENT_TIMESTAMP
		WHERE scope_key = ? AND group_id = ? AND proof_source = ? AND evidence_revision > 0 AND valid_from_ms <= ? AND valid_until_ms > ? AND available_sat >= ?`,
		qty, key, group, putAuthoritySource, now, now, qty)
	if err != nil {
		return fmt.Errorf("debit verified Put capacity: %w", err)
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return execution.ErrPutOpeningUnverified
	}
	var rev int64
	if err := tx.QueryRowContext(ctx, `SELECT evidence_revision FROM put_grid_opening_authority WHERE scope_key = ?`, key).Scan(&rev); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO put_grid_opening_reservations(scope_key,client_order_id,group_id,evidence_revision,requested_sat,occupied_sat) VALUES(?,?,?,?,?,?)`, key, cid, group, rev, qty, qty); err != nil {
		return fmt.Errorf("persist opening-capacity reservation: %w", err)
	}
	return nil
}

func reconcilePutOpening(ctx context.Context, tx *sql.Tx, key, cid string, qty int64, p putIntentProjection) error {
	var group string
	var rev, requested, occupied int64
	if err := tx.QueryRowContext(ctx, `SELECT group_id,evidence_revision,requested_sat,occupied_sat FROM put_grid_opening_reservations WHERE scope_key=? AND client_order_id=?`, key, cid).Scan(&group, &rev, &requested, &occupied); err != nil {
		return fmt.Errorf("read owned opening-capacity reservation: %w", err)
	}
	if group != p.PutOpeningGroup || requested != qty || rev <= 0 || occupied < 0 || occupied > requested {
		return errors.New("protected intent conflicts with its durable capacity reservation")
	}
	held := occupied
	if !p.Unknown && !p.LedgerPending {
		switch {
		case p.Rejected && !p.Settled && p.Order == nil:
			held = 0
		case p.Settled && !p.Rejected && p.Order != nil:
			o := p.Order
			filled, err := quantitySat(o.ExecutedQty)
			if err != nil || filled > occupied || o.OrderID <= 0 || o.ClientOrderID != cid || o.Side != "BUY" || o.Symbol != p.Scope.Symbol ||
				(!verifiedTerminalFillStatus(o.Status) && !(strings.EqualFold(o.Status, "REJECTED") && filled == 0)) || (strings.EqualFold(o.Status, "FILLED") && filled != requested) {
				return errors.New("protected intent cannot release capacity without settled terminal evidence")
			}
			held = filled
		}
	}
	if held == occupied {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE put_grid_opening_reservations SET occupied_sat=?,updated_at=CURRENT_TIMESTAMP WHERE scope_key=? AND client_order_id=?`, held, key, cid); err != nil {
		return err
	}
	// Only the same evidence revision can receive a credit. Filled units are
	// still occupied; a future authority refresh must reconcile them as inventory.
	_, err := tx.ExecContext(ctx, `UPDATE put_grid_opening_authority SET available_sat=available_sat+?,updated_at=CURRENT_TIMESTAMP
		WHERE scope_key=? AND group_id=? AND evidence_revision=?`, occupied-held, key, group, rev)
	return err
}
