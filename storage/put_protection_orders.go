package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"time"

	"quantmesh/config"
)

const (
	putProtectionSatPerBTC   int64 = 100_000_000
	putProtectionMaxMicros   int64 = 1_000_000_000_000_000
	PutOrderStateSubmitting        = "SUBMITTING"
	PutOrderStateOpen              = "OPEN"
	PutOrderStatePartial           = "PARTIALLY_FILLED"
	PutOrderStateUnknown           = "UNKNOWN"
	PutOrderStateFilled            = "FILLED"
	PutOrderStateCanceled          = "CANCELED"
	PutOrderStateExpired           = "EXPIRED"
	PutOrderStateRejected          = "REJECTED"
)

var (
	ErrPutProtectionBudgetExceeded  = errors.New("Put protection premium budget exceeded")
	ErrPutProtectionOrderUnresolved = errors.New("unresolved UNKNOWN Put protection order blocks new submission")
	ErrPutProtectionOrderConflict   = errors.New("Put protection order state or revision conflict")
	ErrPutProtectionOrderNotFound   = errors.New("Put protection order not found")

	putProtectionIdent = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,64}$`)
	putRemoteOrderIDRe = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)
)

// PutProtectionOrderRequest describes a bounded limit BUY Put attempt whose
// worst-case premium and fee ceiling are reserved atomically before RPC submit.
type PutProtectionOrderRequest struct {
	AttemptID    string
	PlanID       string
	Label        string
	Instrument   string
	Expiry       time.Time
	StrikeCents  int64
	TimeInForce  string
	RequestedSat int64
	LimitMicros  int64
	FeeCapMicros int64
}

// PutProtectionOrder represents a durable Put order attempt in primary SQL.
type PutProtectionOrder struct {
	AttemptID        string    `json:"attempt_id"`
	PlanID           string    `json:"plan_id"`
	GroupID          string    `json:"group_id"`
	PolicyFingerprint string   `json:"policy_fingerprint"`
	AccountID        int64     `json:"account_id"`
	Environment      string    `json:"environment"`
	Instrument       string    `json:"instrument_name"`
	Expiry           time.Time `json:"expiry"`
	StrikeCents      int64     `json:"strike_usd_cents"`
	Side             string    `json:"side"`
	TimeInForce      string    `json:"time_in_force"`
	Label            string    `json:"label"`
	RemoteOrderID    string    `json:"remote_order_id,omitempty"`
	RequestedSat     int64     `json:"requested_sat"`
	FilledSat        int64     `json:"filled_sat"`
	LimitMicros      int64     `json:"limit_usdc_micros_per_btc"`
	FeeCapMicros     int64     `json:"fee_cap_usdc_micros_per_btc"`
	ReservedMicros   int64     `json:"reserved_budget_usdc_micros"`
	SpentMicros      int64     `json:"spent_usdc_micros"`
	State            string    `json:"state"`
	Settled          bool      `json:"settled"`
	Revision         int64     `json:"revision"`
	CreatedAt        time.Time `json:"created_at"`
}

// PutProtectionFill records one verified, unique venue execution against an order.
type PutProtectionFill struct {
	AttemptID     string
	RemoteOrderID string
	VenueTradeID  string
	FilledSat     int64
	PriceMicros   int64
	FeeMicros     int64
	ExecutedAt    time.Time
}

// PutProtectionBudgetStatus is a read-only aggregate of durable Put orders,
// reserved worst-case premium, gross rolling/total spend and separate expiry
// settlement payouts (which never offset gross spend budgets).
type PutProtectionBudgetStatus struct {
	ActiveOrderCount          int   `json:"active_order_count"`
	UnknownOrderCount         int   `json:"unknown_order_count"`
	ReservedBudgetUSDCMicros  int64 `json:"reserved_budget_usdc_micros"`
	RollingSpendUSDCMicros    int64 `json:"rolling_spend_usdc_micros"`
	TotalSpendUSDCMicros      int64 `json:"total_spend_usdc_micros"`
	TotalSettlementUSDCMicros int64 `json:"total_settlement_usdc_micros"`
}

// ReservePutProtectionOrder atomically verifies single-order, per-cycle and
// rolling-window gross budgets, rejects submission while any UNKNOWN order
// exists for the group, and persists the SUBMITTING order plus RESERVE ledger
// entry in one durable transaction.
func (s *SQLStorage) ReservePutProtectionOrder(ctx context.Context, group config.OptionProtectionGroup, req PutProtectionOrderRequest, now time.Time) (PutProtectionOrder, error) {
	if s == nil || s.db == nil {
		return PutProtectionOrder{}, errors.New("Put protection order storage unavailable")
	}
	if err := config.ValidateOptionProtectionPolicies([]config.OptionProtectionGroup{group}); err != nil {
		return PutProtectionOrder{}, fmt.Errorf("invalid Put protection group: %w", err)
	}
	fingerprint, err := config.OptionProtectionFingerprint(group)
	if err != nil {
		return PutProtectionOrder{}, err
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	if err := validatePutProtectionOrderRequest(group, req, now); err != nil {
		return PutProtectionOrder{}, err
	}
	reservedMicros, ok := putWorstCaseReserveMicros(req.RequestedSat, req.LimitMicros, req.FeeCapMicros)
	if !ok || reservedMicros <= 0 {
		return PutProtectionOrder{}, errors.New("Put protection reserve cost overflow or non-positive")
	}
	if reservedMicros > group.Budget.MaxOrderUSDCMicros {
		return PutProtectionOrder{}, ErrPutProtectionBudgetExceeded
	}
	expiryMs := req.Expiry.UTC().UnixMilli()
	nowMs := now.UnixMilli()
	windowStartMs := now.Add(-time.Duration(group.Budget.RollingWindowSec) * time.Second).UnixMilli()

	var created PutProtectionOrder
	err = s.withPutOrderWriteTx(ctx, group.ID, func(tx *sql.Tx) error {
		var unknownCount int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM put_protection_orders WHERE group_id=? AND settled=0 AND state=?`, group.ID, PutOrderStateUnknown).Scan(&unknownCount); err != nil {
			return fmt.Errorf("check unresolved UNKNOWN Put orders: %w", err)
		}
		if unknownCount > 0 {
			return ErrPutProtectionOrderUnresolved
		}

		// Per-cycle gross spend + cycle reservations + ALL unresolved UNKNOWN reservations
		// (UNKNOWN retains budget even across cycle boundaries per §5.2).
		var cycleSpent, cycleReserved int64
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(gross_cost_usdc_micros), 0) FROM put_protection_fills WHERE group_id=? AND expiry_ms=?`, group.ID, expiryMs).Scan(&cycleSpent); err != nil {
			return fmt.Errorf("read cycle Put gross spend: %w", err)
		}
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(reserved_budget_usdc_micros), 0) FROM put_protection_orders WHERE group_id=? AND settled=0 AND (expiry_ms=? OR state=?)`,
			group.ID, expiryMs, PutOrderStateUnknown).Scan(&cycleReserved); err != nil {
			return fmt.Errorf("read cycle Put reserved budget: %w", err)
		}
		if cycleSpent+cycleReserved+reservedMicros > group.Budget.MaxCycleUSDCMicros {
			return ErrPutProtectionBudgetExceeded
		}

		// Rolling-window gross spend + ALL unsettled reservations (regardless of age).
		var rollingSpent, allReserved int64
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(gross_cost_usdc_micros), 0) FROM put_protection_fills WHERE group_id=? AND executed_at_ms>=?`, group.ID, windowStartMs).Scan(&rollingSpent); err != nil {
			return fmt.Errorf("read rolling Put gross spend: %w", err)
		}
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(reserved_budget_usdc_micros), 0) FROM put_protection_orders WHERE group_id=? AND settled=0`, group.ID).Scan(&allReserved); err != nil {
			return fmt.Errorf("read total Put reserved budget: %w", err)
		}
		if rollingSpent+allReserved+reservedMicros > group.Budget.MaxRollingUSDCMicros {
			return ErrPutProtectionBudgetExceeded
		}

		if _, err := tx.ExecContext(ctx, `INSERT INTO put_protection_orders(
			attempt_id, plan_id, group_id, policy_fingerprint, account_id, environment,
			instrument_name, expiry_ms, strike_usd_cents, side, time_in_force, label,
			requested_sat, filled_sat, limit_usdc_micros_per_btc, fee_cap_usdc_micros_per_btc,
			reserved_budget_usdc_micros, spent_usdc_micros, state, settled, revision, created_at_ms
		) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			req.AttemptID, req.PlanID, group.ID, fingerprint, group.OptionAccount.SubaccountID, group.OptionAccount.Environment,
			req.Instrument, expiryMs, req.StrikeCents, "BUY", req.TimeInForce, req.Label,
			req.RequestedSat, 0, req.LimitMicros, req.FeeCapMicros,
			reservedMicros, 0, PutOrderStateSubmitting, 0, 1, nowMs,
		); err != nil {
			return fmt.Errorf("insert Put protection order: %w", errors.Join(ErrPutProtectionOrderConflict, err))
		}

		if _, err := tx.ExecContext(ctx, `INSERT INTO put_protection_budget_ledger(
			event_id, group_id, attempt_id, instrument_name, expiry_ms, entry_type,
			reserved_delta_usdc_micros, gross_spend_delta_usdc_micros, settlement_payout_usdc_micros, occurred_at_ms
		) VALUES(?,?,?,?,?,?,?,?,?,?)`,
			"reserve:"+req.AttemptID, group.ID, req.AttemptID, req.Instrument, expiryMs, "RESERVE",
			reservedMicros, 0, 0, nowMs,
		); err != nil {
			return fmt.Errorf("insert Put budget reserve entry: %w", err)
		}

		created = PutProtectionOrder{
			AttemptID:         req.AttemptID,
			PlanID:            req.PlanID,
			GroupID:           group.ID,
			PolicyFingerprint: fingerprint,
			AccountID:         group.OptionAccount.SubaccountID,
			Environment:       group.OptionAccount.Environment,
			Instrument:        req.Instrument,
			Expiry:            req.Expiry.UTC(),
			StrikeCents:       req.StrikeCents,
			Side:              "BUY",
			TimeInForce:       req.TimeInForce,
			Label:             req.Label,
			RequestedSat:      req.RequestedSat,
			LimitMicros:       req.LimitMicros,
			FeeCapMicros:      req.FeeCapMicros,
			ReservedMicros:    reservedMicros,
			State:             PutOrderStateSubmitting,
			Revision:          1,
			CreatedAt:         time.UnixMilli(nowMs).UTC(),
		}
		return nil
	})
	return created, err
}

// MarkPutProtectionOrderOpen binds a verified string remote order ID and
// transitions SUBMITTING or UNKNOWN to OPEN (or PARTIALLY_FILLED when already
// partially executed) using optimistic CAS on revision.
func (s *SQLStorage) MarkPutProtectionOrderOpen(ctx context.Context, groupID, attemptID string, expectedRevision int64, remoteOrderID string) (PutProtectionOrder, error) {
	if !putGroupID.MatchString(groupID) || !putProtectionIdent.MatchString(attemptID) || expectedRevision <= 0 || !putRemoteOrderIDRe.MatchString(remoteOrderID) {
		return PutProtectionOrder{}, ErrPutProtectionOrderConflict
	}
	var updated PutProtectionOrder
	err := s.withPutOrderWriteTx(ctx, groupID, func(tx *sql.Tx) error {
		cur, err := loadPutOrderForUpdate(ctx, tx, groupID, attemptID, s.dbType == "mysql")
		if err != nil {
			return err
		}
		if cur.Settled || cur.Revision != expectedRevision || (cur.State != PutOrderStateSubmitting && cur.State != PutOrderStateUnknown) {
			return ErrPutProtectionOrderConflict
		}
		if cur.RemoteOrderID != "" && cur.RemoteOrderID != remoteOrderID {
			return ErrPutProtectionOrderConflict
		}
		nextState := PutOrderStateOpen
		if cur.FilledSat > 0 {
			nextState = PutOrderStatePartial
		}
		res, err := tx.ExecContext(ctx, `UPDATE put_protection_orders SET remote_order_id=?, state=?, revision=revision+1, updated_at=CURRENT_TIMESTAMP
			WHERE group_id=? AND attempt_id=? AND revision=? AND settled=0`,
			remoteOrderID, nextState, groupID, attemptID, expectedRevision)
		if err != nil {
			return fmt.Errorf("update Put order open state: %w", errors.Join(ErrPutProtectionOrderConflict, err))
		}
		n, err := res.RowsAffected()
		if err != nil || n != 1 {
			return ErrPutProtectionOrderConflict
		}
		cur.RemoteOrderID = remoteOrderID
		cur.State = nextState
		cur.Revision++
		updated = cur
		return nil
	})
	return updated, err
}

// MarkPutProtectionOrderUnknown records an RPC timeout or ambiguous submit/
// cancel outcome. It NEVER releases reserved_budget_usdc_micros.
func (s *SQLStorage) MarkPutProtectionOrderUnknown(ctx context.Context, groupID, attemptID string, expectedRevision int64) (PutProtectionOrder, error) {
	if !putGroupID.MatchString(groupID) || !putProtectionIdent.MatchString(attemptID) || expectedRevision <= 0 {
		return PutProtectionOrder{}, ErrPutProtectionOrderConflict
	}
	var updated PutProtectionOrder
	err := s.withPutOrderWriteTx(ctx, groupID, func(tx *sql.Tx) error {
		cur, err := loadPutOrderForUpdate(ctx, tx, groupID, attemptID, s.dbType == "mysql")
		if err != nil {
			return err
		}
		if cur.Settled || cur.Revision != expectedRevision {
			return ErrPutProtectionOrderConflict
		}
		res, err := tx.ExecContext(ctx, `UPDATE put_protection_orders SET state=?, revision=revision+1, updated_at=CURRENT_TIMESTAMP
			WHERE group_id=? AND attempt_id=? AND revision=? AND settled=0`,
			PutOrderStateUnknown, groupID, attemptID, expectedRevision)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil || n != 1 {
			return ErrPutProtectionOrderConflict
		}
		cur.State = PutOrderStateUnknown
		cur.Revision++
		updated = cur
		return nil
	})
	return updated, err
}

// ApplyPutProtectionFill idempotently applies one verified venue fill inside a
// single transaction, deduplicated by (group_id, instrument_name, venue_trade_id).
func (s *SQLStorage) ApplyPutProtectionFill(ctx context.Context, groupID string, fill PutProtectionFill) (PutProtectionOrder, bool, error) {
	if !putGroupID.MatchString(groupID) || !putProtectionIdent.MatchString(fill.AttemptID) ||
		!putRemoteOrderIDRe.MatchString(fill.RemoteOrderID) || !putRemoteOrderIDRe.MatchString(fill.VenueTradeID) ||
		fill.FilledSat <= 0 || fill.FilledSat > putCapacityMaxSat || fill.PriceMicros < 0 || fill.PriceMicros > putProtectionMaxMicros ||
		fill.FeeMicros < 0 || fill.FeeMicros > putProtectionMaxMicros || fill.ExecutedAt.IsZero() {
		return PutProtectionOrder{}, false, ErrPutProtectionOrderConflict
	}
	var updated PutProtectionOrder
	var alreadyApplied bool
	err := s.withPutOrderWriteTx(ctx, groupID, func(tx *sql.Tx) error {
		cur, err := loadPutOrderForUpdate(ctx, tx, groupID, fill.AttemptID, s.dbType == "mysql")
		if err != nil {
			return err
		}
		premium, ok := putScaledProduct(fill.FilledSat, fill.PriceMicros, putProtectionSatPerBTC, false)
		feeCap, capOK := putScaledProduct(fill.FilledSat, cur.FeeCapMicros, putProtectionSatPerBTC, false)
		if !ok || !capOK || fill.FeeMicros > feeCap || premium > putProtectionMaxMicros-fill.FeeMicros {
			return ErrPutProtectionOrderConflict
		}
		grossCost := premium + fill.FeeMicros
		executedMs := fill.ExecutedAt.UTC().UnixMilli()

		// Check idempotent replay first.
		var exAttempt, exRemote string
		var exSat, exPrice, exFee, exGross, exAt int64
		err = tx.QueryRowContext(ctx, `SELECT attempt_id, remote_order_id, filled_sat, price_usdc_micros_per_btc, fee_usdc_micros, gross_cost_usdc_micros, executed_at_ms
			FROM put_protection_fills WHERE group_id=? AND instrument_name=? AND venue_trade_id=?`,
			groupID, cur.Instrument, fill.VenueTradeID).Scan(&exAttempt, &exRemote, &exSat, &exPrice, &exFee, &exGross, &exAt)
		if err == nil {
			if exAttempt != fill.AttemptID || exRemote != fill.RemoteOrderID || exSat != fill.FilledSat ||
				exPrice != fill.PriceMicros || exFee != fill.FeeMicros || exGross != grossCost || exAt != executedMs {
				return ErrPutProtectionOrderConflict
			}
			updated = cur
			alreadyApplied = true
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		if cur.Settled || fill.PriceMicros > cur.LimitMicros || fill.FilledSat > cur.RequestedSat-cur.FilledSat ||
			executedMs < cur.CreatedAt.UnixMilli() || executedMs >= cur.Expiry.UnixMilli() {
			return ErrPutProtectionOrderConflict
		}
		if cur.RemoteOrderID != "" && cur.RemoteOrderID != fill.RemoteOrderID {
			return ErrPutProtectionOrderConflict
		}

		newFilled := cur.FilledSat + fill.FilledSat
		remaining := cur.RequestedSat - newFilled
		nextReserved, resOK := putWorstCaseReserveMicros(remaining, cur.LimitMicros, cur.FeeCapMicros)
		if !resOK || grossCost+nextReserved > cur.ReservedMicros {
			return ErrPutProtectionOrderConflict
		}
		nextState := cur.State
		nextSettled := false
		if remaining == 0 {
			nextState = PutOrderStateFilled
			nextSettled = true
			nextReserved = 0
		} else if cur.State != PutOrderStateUnknown {
			nextState = PutOrderStatePartial
		}

		if _, err := tx.ExecContext(ctx, `INSERT INTO put_protection_fills(
			attempt_id, group_id, instrument_name, expiry_ms, remote_order_id, venue_trade_id,
			filled_sat, price_usdc_micros_per_btc, fee_usdc_micros, gross_cost_usdc_micros, executed_at_ms
		) VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
			cur.AttemptID, groupID, cur.Instrument, cur.Expiry.UnixMilli(), fill.RemoteOrderID, fill.VenueTradeID,
			fill.FilledSat, fill.PriceMicros, fill.FeeMicros, grossCost, executedMs,
		); err != nil {
			return fmt.Errorf("insert Put protection fill: %w", err)
		}

		settledInt := 0
		if nextSettled {
			settledInt = 1
		}
		res, err := tx.ExecContext(ctx, `UPDATE put_protection_orders
			SET remote_order_id=?, filled_sat=?, reserved_budget_usdc_micros=?, spent_usdc_micros=?, state=?, settled=?, revision=revision+1, updated_at=CURRENT_TIMESTAMP
			WHERE group_id=? AND attempt_id=? AND revision=? AND settled=0`,
			fill.RemoteOrderID, newFilled, nextReserved, cur.SpentMicros+grossCost, nextState, settledInt, groupID, cur.AttemptID, cur.Revision)
		if err != nil {
			return fmt.Errorf("update Put order after fill: %w", errors.Join(ErrPutProtectionOrderConflict, err))
		}
		n, err := res.RowsAffected()
		if err != nil || n != 1 {
			return ErrPutProtectionOrderConflict
		}

		if _, err := tx.ExecContext(ctx, `INSERT INTO put_protection_budget_ledger(
			event_id, group_id, attempt_id, instrument_name, expiry_ms, entry_type,
			reserved_delta_usdc_micros, gross_spend_delta_usdc_micros, settlement_payout_usdc_micros, occurred_at_ms
		) VALUES(?,?,?,?,?,?,?,?,?,?)`,
			"fill:"+cur.Instrument+":"+fill.VenueTradeID, groupID, cur.AttemptID, cur.Instrument, cur.Expiry.UnixMilli(), "FILL",
			nextReserved-cur.ReservedMicros, grossCost, 0, executedMs,
		); err != nil {
			return fmt.Errorf("insert Put fill budget ledger entry: %w", err)
		}

		cur.RemoteOrderID = fill.RemoteOrderID
		cur.FilledSat = newFilled
		cur.ReservedMicros = nextReserved
		cur.SpentMicros += grossCost
		cur.State = nextState
		cur.Settled = nextSettled
		cur.Revision++
		updated = cur
		return nil
	})
	return updated, alreadyApplied, err
}

// FinalizePutProtectionOrder settles an order on verified terminal exchange
// evidence (CANCELED, EXPIRED, REJECTED, or FILLED). Only the unexecuted
// reserved remainder is released; actual gross fills remain permanently counted.
func (s *SQLStorage) FinalizePutProtectionOrder(ctx context.Context, groupID, attemptID string, expectedRevision int64, terminalState string, verifiedFilledSat int64, now time.Time) (PutProtectionOrder, error) {
	if !putGroupID.MatchString(groupID) || !putProtectionIdent.MatchString(attemptID) || expectedRevision <= 0 || verifiedFilledSat < 0 {
		return PutProtectionOrder{}, ErrPutProtectionOrderConflict
	}
	switch terminalState {
	case PutOrderStateFilled, PutOrderStateCanceled, PutOrderStateExpired, PutOrderStateRejected:
	default:
		return PutProtectionOrder{}, ErrPutProtectionOrderConflict
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	var updated PutProtectionOrder
	err := s.withPutOrderWriteTx(ctx, groupID, func(tx *sql.Tx) error {
		cur, err := loadPutOrderForUpdate(ctx, tx, groupID, attemptID, s.dbType == "mysql")
		if err != nil {
			return err
		}
		if cur.Settled || cur.Revision != expectedRevision || verifiedFilledSat != cur.FilledSat {
			return ErrPutProtectionOrderConflict
		}
		if terminalState == PutOrderStateRejected && cur.FilledSat != 0 {
			return ErrPutProtectionOrderConflict
		}
		if terminalState == PutOrderStateFilled && cur.FilledSat != cur.RequestedSat {
			return ErrPutProtectionOrderConflict
		}
		if (terminalState == PutOrderStateCanceled || terminalState == PutOrderStateExpired) && cur.FilledSat >= cur.RequestedSat {
			return ErrPutProtectionOrderConflict
		}

		released := cur.ReservedMicros
		res, err := tx.ExecContext(ctx, `UPDATE put_protection_orders
			SET reserved_budget_usdc_micros=0, state=?, settled=1, revision=revision+1, updated_at=CURRENT_TIMESTAMP
			WHERE group_id=? AND attempt_id=? AND revision=? AND settled=0`,
			terminalState, groupID, attemptID, expectedRevision)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil || n != 1 {
			return ErrPutProtectionOrderConflict
		}
		if released > 0 {
			if _, err := tx.ExecContext(ctx, `INSERT INTO put_protection_budget_ledger(
				event_id, group_id, attempt_id, instrument_name, expiry_ms, entry_type,
				reserved_delta_usdc_micros, gross_spend_delta_usdc_micros, settlement_payout_usdc_micros, occurred_at_ms
			) VALUES(?,?,?,?,?,?,?,?,?,?)`,
				"release:"+cur.AttemptID, groupID, cur.AttemptID, cur.Instrument, cur.Expiry.UnixMilli(), "RELEASE",
				-released, 0, 0, now.UnixMilli(),
			); err != nil {
				return fmt.Errorf("insert Put budget release entry: %w", err)
			}
		}
		cur.ReservedMicros = 0
		cur.State = terminalState
		cur.Settled = true
		cur.Revision++
		updated = cur
		return nil
	})
	return updated, err
}

// RecordPutProtectionExpirySettlement idempotently records an expiry delivery
// payout for one instrument once all its orders are terminally settled. Payouts
// are stored separately and never offset gross premium spend budgets.
func (s *SQLStorage) RecordPutProtectionExpirySettlement(ctx context.Context, groupID, instrument string, expiry time.Time, payoutMicros int64, settledAt time.Time) (bool, error) {
	if !putGroupID.MatchString(groupID) || !putProtectionIdent.MatchString(instrument) || expiry.IsZero() || payoutMicros < 0 || payoutMicros > putProtectionMaxMicros {
		return false, ErrPutProtectionOrderConflict
	}
	if settledAt.IsZero() {
		settledAt = time.Now().UTC()
	} else {
		settledAt = settledAt.UTC()
	}
	if settledAt.Before(expiry) {
		return false, ErrPutProtectionOrderConflict
	}
	eventID := "expiry_settle:" + instrument
	var alreadyRecorded bool
	err := s.withPutOrderWriteTx(ctx, groupID, func(tx *sql.Tx) error {
		var unsettled int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM put_protection_orders WHERE group_id=? AND instrument_name=? AND settled=0`, groupID, instrument).Scan(&unsettled); err != nil {
			return err
		}
		if unsettled > 0 {
			return ErrPutProtectionOrderConflict
		}
		var existingPayout int64
		err := tx.QueryRowContext(ctx, `SELECT settlement_payout_usdc_micros FROM put_protection_budget_ledger WHERE group_id=? AND event_id=?`, groupID, eventID).Scan(&existingPayout)
		if err == nil {
			if existingPayout != payoutMicros {
				return ErrPutProtectionOrderConflict
			}
			alreadyRecorded = true
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO put_protection_budget_ledger(
			event_id, group_id, attempt_id, instrument_name, expiry_ms, entry_type,
			reserved_delta_usdc_micros, gross_spend_delta_usdc_micros, settlement_payout_usdc_micros, occurred_at_ms
		) VALUES(?,?,?,?,?,?,?,?,?,?)`,
			eventID, groupID, "", instrument, expiry.UTC().UnixMilli(), "EXPIRY_SETTLE",
			0, 0, payoutMicros, settledAt.UnixMilli(),
		)
		return err
	})
	return alreadyRecorded, err
}

// ReadPutProtectionBudgetStatus returns a read-only summary of durable Put
// orders, reserved budget, rolling/total gross spend and expiry payouts.
func (s *SQLStorage) ReadPutProtectionBudgetStatus(ctx context.Context, groupID string, rollingWindowSec int64, now time.Time) (PutProtectionBudgetStatus, error) {
	if s == nil || s.db == nil {
		return PutProtectionBudgetStatus{}, errors.New("Put protection order storage unavailable")
	}
	if !putGroupID.MatchString(groupID) || rollingWindowSec <= 0 {
		return PutProtectionBudgetStatus{}, errors.New("invalid Put protection budget status request")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	windowStartMs := now.Add(-time.Duration(rollingWindowSec) * time.Second).UnixMilli()

	var out PutProtectionBudgetStatus
	if err := s.db.QueryRowContext(ctx, `SELECT
		COUNT(*),
		COALESCE(SUM(CASE WHEN state=? THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(reserved_budget_usdc_micros), 0)
		FROM put_protection_orders WHERE group_id=? AND settled=0`,
		PutOrderStateUnknown, groupID,
	).Scan(&out.ActiveOrderCount, &out.UnknownOrderCount, &out.ReservedBudgetUSDCMicros); err != nil {
		return PutProtectionBudgetStatus{}, fmt.Errorf("read Put active orders summary: %w", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(gross_cost_usdc_micros), 0)
		FROM put_protection_fills WHERE group_id=? AND executed_at_ms>=?`, groupID, windowStartMs).Scan(&out.RollingSpendUSDCMicros); err != nil {
		return PutProtectionBudgetStatus{}, fmt.Errorf("read Put rolling gross spend: %w", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(gross_cost_usdc_micros), 0)
		FROM put_protection_fills WHERE group_id=?`, groupID).Scan(&out.TotalSpendUSDCMicros); err != nil {
		return PutProtectionBudgetStatus{}, fmt.Errorf("read Put total gross spend: %w", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(settlement_payout_usdc_micros), 0)
		FROM put_protection_budget_ledger WHERE group_id=? AND entry_type='EXPIRY_SETTLE'`, groupID).Scan(&out.TotalSettlementUSDCMicros); err != nil {
		return PutProtectionBudgetStatus{}, fmt.Errorf("read Put expiry settlements: %w", err)
	}
	return out, nil
}

func (s *SQLStorage) withPutOrderWriteTx(ctx context.Context, groupID string, fn func(*sql.Tx) error) error {
	if s == nil || s.db == nil {
		return errors.New("Put protection order storage unavailable")
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("open Put order storage connection: %w", err)
	}
	defer conn.Close()

	if s.dbType == "sqlite" {
		if _, err := conn.ExecContext(ctx, `PRAGMA synchronous = FULL`); err != nil {
			return fmt.Errorf("enable durable Put order writes: %w", err)
		}
	}
	for {
		err = s.runSinglePutOrderWriteTx(ctx, conn, groupID, fn)
		if s.dbType != "sqlite" || !isSQLiteReconciliationLockBusy(err) || ctx.Err() != nil {
			return err
		}
		timer := time.NewTimer(orderReconciliationSQLiteRetry)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (s *SQLStorage) runSinglePutOrderWriteTx(ctx context.Context, conn *sql.Conn, groupID string, fn func(*sql.Tx) error) error {
	opts := &sql.TxOptions{}
	if s.dbType == "mysql" {
		opts.Isolation = sql.LevelRepeatableRead
	}
	tx, err := conn.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if s.dbType == "sqlite" {
		// Acquire SQLite RESERVED write lock before reading budget aggregates.
		if _, err := tx.ExecContext(ctx, `UPDATE put_protection_orders SET revision=revision WHERE group_id=?`, groupID); err != nil {
			return err
		}
	} else {
		// Lock existing group rows in MySQL to serialize budget reservations.
		rows, err := tx.QueryContext(ctx, `SELECT id FROM put_protection_orders WHERE group_id=? FOR UPDATE`, groupID)
		if err != nil {
			return err
		}
		rows.Close()
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func loadPutOrderForUpdate(ctx context.Context, tx *sql.Tx, groupID, attemptID string, mysqlLock bool) (PutProtectionOrder, error) {
	query := `SELECT attempt_id, plan_id, group_id, policy_fingerprint, account_id, environment,
		instrument_name, expiry_ms, strike_usd_cents, side, time_in_force, label,
		remote_order_id, requested_sat, filled_sat, limit_usdc_micros_per_btc, fee_cap_usdc_micros_per_btc,
		reserved_budget_usdc_micros, spent_usdc_micros, state, settled, revision, created_at_ms
		FROM put_protection_orders WHERE group_id=? AND attempt_id=?`
	if mysqlLock {
		query += ` FOR UPDATE`
	}
	var o PutProtectionOrder
	var remote sql.NullString
	var expiryMs, createdAtMs int64
	var settledInt int
	err := tx.QueryRowContext(ctx, query, groupID, attemptID).Scan(
		&o.AttemptID, &o.PlanID, &o.GroupID, &o.PolicyFingerprint, &o.AccountID, &o.Environment,
		&o.Instrument, &expiryMs, &o.StrikeCents, &o.Side, &o.TimeInForce, &o.Label,
		&remote, &o.RequestedSat, &o.FilledSat, &o.LimitMicros, &o.FeeCapMicros,
		&o.ReservedMicros, &o.SpentMicros, &o.State, &settledInt, &o.Revision, &createdAtMs,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return PutProtectionOrder{}, ErrPutProtectionOrderNotFound
	}
	if err != nil {
		return PutProtectionOrder{}, err
	}
	if remote.Valid {
		o.RemoteOrderID = remote.String
	}
	o.Expiry = time.UnixMilli(expiryMs).UTC()
	o.Settled = settledInt != 0
	o.CreatedAt = time.UnixMilli(createdAtMs).UTC()
	return o, nil
}

func validatePutProtectionOrderRequest(group config.OptionProtectionGroup, req PutProtectionOrderRequest, now time.Time) error {
	if !putProtectionIdent.MatchString(req.AttemptID) || !putProtectionIdent.MatchString(req.PlanID) ||
		!putProtectionIdent.MatchString(req.Label) || !putProtectionIdent.MatchString(req.Instrument) {
		return errors.New("invalid Put protection order identifiers")
	}
	if req.TimeInForce != "good_til_cancelled" && req.TimeInForce != "immediate_or_cancel" {
		return errors.New("unsupported Put protection order time_in_force")
	}
	if req.RequestedSat <= 0 || req.RequestedSat > putCapacityMaxSat || req.LimitMicros <= 0 || req.LimitMicros > group.Risk.MaxLimitUSDCMicrosPerBTC ||
		req.FeeCapMicros < 0 || req.FeeCapMicros > putProtectionMaxMicros {
		return errors.New("Put protection order quantity, limit or fee cap out of bounds")
	}
	if req.StrikeCents < group.Risk.MinStrikeUSDCents || req.StrikeCents > group.Risk.MaxStrikeUSDCents {
		return errors.New("Put protection order strike out of policy range")
	}
	life := req.Expiry.UTC().Sub(now)
	if req.Expiry.IsZero() || life < time.Duration(group.Risk.MinRemainingSec)*time.Second || life > time.Duration(group.Risk.MaxRemainingSec)*time.Second {
		return errors.New("Put protection order expiry out of policy range")
	}
	return nil
}

func putWorstCaseReserveMicros(qtySat, limitMicros, feeCapMicros int64) (int64, bool) {
	if qtySat == 0 {
		return 0, true
	}
	premium, ok := putScaledProduct(qtySat, limitMicros, putProtectionSatPerBTC, true)
	fee, feeOK := putScaledProduct(qtySat, feeCapMicros, putProtectionSatPerBTC, true)
	if !ok || !feeOK || premium > putProtectionMaxMicros-fee {
		return 0, false
	}
	return premium + fee, true
}

func putScaledProduct(a, b, scale int64, ceil bool) (int64, bool) {
	if a < 0 || b < 0 || scale <= 0 {
		return 0, false
	}
	n := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	q, r := n.QuoRem(n, big.NewInt(scale), new(big.Int))
	if ceil && r.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	return q.Int64(), q.IsInt64() && q.Sign() >= 0 && q.Cmp(big.NewInt(putProtectionMaxMicros)) <= 0
}
