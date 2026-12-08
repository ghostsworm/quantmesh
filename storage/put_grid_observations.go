package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// PutGridObservation is an audit-only diagnostic. It cannot be consumed by
// opening admission, and is stored separately from put_grid_opening_authority.
type PutGridObservation struct {
	ScopeKey             string    `json:"-"`
	GroupID              string    `json:"group_id"`
	PolicyFingerprint    string    `json:"policy_fingerprint"`
	ObservedAt           time.Time `json:"observed_at"`
	ValidUntil           time.Time `json:"valid_until"`
	CoveredSat           int64     `json:"covered_sat"`
	GridUpperSat         int64     `json:"grid_upper_sat"`
	ProjectedHeadroomSat int64     `json:"projected_headroom_sat"`
}

// SavePutGridObservation appends a deduplicated observation. available_sat is
// deliberately absent from both the type and the write statement.
func (s *SQLStorage) SavePutGridObservation(ctx context.Context, o PutGridObservation) (string, error) {
	if !validIntentScopeKey(o.ScopeKey) || !validIntentScopeKey(o.PolicyFingerprint) || !putGroupID.MatchString(o.GroupID) ||
		o.ObservedAt.IsZero() || !o.ValidUntil.After(o.ObservedAt) || !o.ValidUntil.After(time.Now()) ||
		o.CoveredSat < 0 || o.CoveredSat > putCapacityMaxSat || o.GridUpperSat < 0 || o.GridUpperSat > putCapacityMaxSat ||
		o.ProjectedHeadroomSat < 0 || o.ProjectedHeadroomSat > putCapacityMaxSat {
		return "", fmt.Errorf("invalid or expired audit-only Put observation")
	}
	data, err := json.Marshal(o)
	if err != nil {
		return "", err
	}
	hash := sha256Hex(string(data))
	query := `INSERT INTO put_grid_observations(scope_key,group_id,policy_fingerprint,observed_at_ms,valid_until_ms,covered_sat,grid_upper_sat,projected_headroom_sat,evidence_hash) VALUES(?,?,?,?,?,?,?,?,?)`
	if s.dbType == "mysql" {
		query += ` ON DUPLICATE KEY UPDATE evidence_hash=VALUES(evidence_hash)`
	} else {
		query += ` ON CONFLICT(scope_key,evidence_hash) DO NOTHING`
	}
	if _, err := s.db.ExecContext(ctx, query, o.ScopeKey, o.GroupID, o.PolicyFingerprint, o.ObservedAt.UnixMilli(), o.ValidUntil.UnixMilli(), o.CoveredSat, o.GridUpperSat, o.ProjectedHeadroomSat, hash); err != nil {
		return "", fmt.Errorf("append audit-only Put observation: %w", err)
	}
	return hash, nil
}
