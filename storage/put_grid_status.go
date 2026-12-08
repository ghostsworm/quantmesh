package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// PutGridAuthorityRecord summarizes the persisted opening authority row for a
// protection group scope without granting or mutating capacity.
type PutGridAuthorityRecord struct {
	EvidenceRevision int64     `json:"evidence_revision"`
	ProofSource      string    `json:"proof_source"`
	ValidFrom        time.Time `json:"valid_from"`
	ValidUntil       time.Time `json:"valid_until"`
	AvailableSat     int64     `json:"available_sat"`
	Active           bool      `json:"active"`
}

// PutGridReservationSummary aggregates currently occupied opening reservations.
// Individual client order identifiers are intentionally omitted.
type PutGridReservationSummary struct {
	ActiveCount        int   `json:"active_count"`
	RequestedSat       int64 `json:"requested_sat"`
	OccupiedSat        int64 `json:"occupied_sat"`
	StaleRevisionCount int   `json:"stale_revision_count"`
	StaleOccupiedSat   int64 `json:"stale_occupied_sat"`
}

// PutGridObservationRecord wraps the latest persisted audit-only observation.
// AuditOnly is always true so callers never confuse it with opening authority.
type PutGridObservationRecord struct {
	AuditOnly    bool               `json:"audit_only"`
	EvidenceHash string             `json:"evidence_hash"`
	Observation  PutGridObservation `json:"observation"`
}

// PutGridOpeningStatus is a read-only SQL diagnostic view of a Put protection
// group's authority, active opening reservations and latest audit observation.
type PutGridOpeningStatus struct {
	Authority         *PutGridAuthorityRecord   `json:"authority,omitempty"`
	Reservations      PutGridReservationSummary `json:"reservations"`
	LatestObservation *PutGridObservationRecord `json:"latest_observation,omitempty"`
}

// ReadPutGridOpeningStatus reads the current persisted Put opening authority,
// occupied opening reservations and latest audit observation for one scope and
// protection group. It performs read-only queries and never modifies state.
func (s *SQLStorage) ReadPutGridOpeningStatus(ctx context.Context, scopeKey, groupID string, now time.Time) (PutGridOpeningStatus, error) {
	if s == nil || s.db == nil {
		return PutGridOpeningStatus{}, errors.New("put grid status storage unavailable")
	}
	if !validIntentScopeKey(scopeKey) || !putGroupID.MatchString(groupID) {
		return PutGridOpeningStatus{}, errors.New("invalid put grid status scope")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	nowMs := now.UnixMilli()

	var status PutGridOpeningStatus
	var rev, validFromMs, validUntilMs, availableSat int64
	var proofSource string
	err := s.db.QueryRowContext(ctx, `SELECT evidence_revision, proof_source, valid_from_ms, valid_until_ms, available_sat
		FROM put_grid_opening_authority WHERE scope_key=? AND group_id=?`, scopeKey, groupID).
		Scan(&rev, &proofSource, &validFromMs, &validUntilMs, &availableSat)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return PutGridOpeningStatus{}, fmt.Errorf("read Put grid authority status: %w", err)
	}
	if err == nil {
		status.Authority = &PutGridAuthorityRecord{
			EvidenceRevision: rev,
			ProofSource:      proofSource,
			ValidFrom:        time.UnixMilli(validFromMs).UTC(),
			ValidUntil:       time.UnixMilli(validUntilMs).UTC(),
			AvailableSat:     availableSat,
			Active:           proofSource == putAuthoritySource && rev > 0 && validFromMs <= nowMs && validUntilMs > nowMs,
		}
	}

	rows, err := s.db.QueryContext(ctx, `SELECT evidence_revision, requested_sat, occupied_sat
		FROM put_grid_opening_reservations WHERE scope_key=? AND group_id=? AND occupied_sat > 0`, scopeKey, groupID)
	if err != nil {
		return PutGridOpeningStatus{}, fmt.Errorf("read Put grid reservation status: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var rowRev, requested, occupied int64
		if err := rows.Scan(&rowRev, &requested, &occupied); err != nil {
			return PutGridOpeningStatus{}, fmt.Errorf("scan Put grid reservation status: %w", err)
		}
		status.Reservations.ActiveCount++
		status.Reservations.RequestedSat += requested
		status.Reservations.OccupiedSat += occupied
		if status.Authority == nil || rowRev != status.Authority.EvidenceRevision {
			status.Reservations.StaleRevisionCount++
			status.Reservations.StaleOccupiedSat += occupied
		}
	}
	if err := rows.Err(); err != nil {
		return PutGridOpeningStatus{}, fmt.Errorf("iterate Put grid reservation status: %w", err)
	}

	var obs PutGridObservation
	var observedAtMs, obsValidUntilMs int64
	var hash string
	err = s.db.QueryRowContext(ctx, `SELECT policy_fingerprint, observed_at_ms, valid_until_ms, covered_sat, grid_upper_sat, projected_headroom_sat, evidence_hash
		FROM put_grid_observations WHERE scope_key=? AND group_id=? ORDER BY observed_at_ms DESC, id DESC LIMIT 1`, scopeKey, groupID).
		Scan(&obs.PolicyFingerprint, &observedAtMs, &obsValidUntilMs, &obs.CoveredSat, &obs.GridUpperSat, &obs.ProjectedHeadroomSat, &hash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return PutGridOpeningStatus{}, fmt.Errorf("read latest Put grid observation: %w", err)
	}
	if err == nil {
		obs.GroupID = groupID
		obs.ObservedAt = time.UnixMilli(observedAtMs).UTC()
		obs.ValidUntil = time.UnixMilli(obsValidUntilMs).UTC()
		status.LatestObservation = &PutGridObservationRecord{
			AuditOnly:    true,
			EvidenceHash: hash,
			Observation:  obs,
		}
	}

	return status, nil
}
