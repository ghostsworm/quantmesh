package shadow

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/shopspring/decimal"
	"quantmesh/config"
)

// PutVenueEvidence is a read-only observation from an authenticated subaccount.
// It is intentionally not an opening authority or an authorization token.
type PutVenueEvidence struct {
	ObservedAt    time.Time `json:"observed_at"`
	ValidUntil    time.Time `json:"valid_until"`
	CoveredSat    int64     `json:"covered_sat"`
	PositionCount int       `json:"position_count"`
	proof         *authenticatedPutCoverage
}

type authenticatedPutCoverage struct {
	fingerprint string
	observedAt  time.Time
	validUntil  time.Time
	coveredSat  int64
}

// MatchesAuthenticatedPutCoverage verifies that the values survived unchanged
// from the mainnet connector for this exact policy. Serialized reports carry
// no such proof.
func (e PutVenueEvidence) MatchesAuthenticatedPutCoverage(group config.OptionProtectionGroup) bool {
	if e.proof == nil {
		return false
	}
	fingerprint, err := config.OptionProtectionFingerprint(group)
	return err == nil && fingerprint == e.proof.fingerprint && e.ObservedAt.Equal(e.proof.observedAt) &&
		e.ValidUntil.Equal(e.proof.validUntil) && e.CoveredSat == e.proof.coveredSat
}

// ObserveMainnetPutCoverage uses only the existing scoped read-only connector.
// The policy must be armed, and the fetched account must match its subaccount.
func ObserveMainnetPutCoverage(ctx context.Context, group config.OptionProtectionGroup, credentials DeribitReadCredentials) (PutVenueEvidence, error) {
	if err := config.ValidateOptionProtectionPolicies([]config.OptionProtectionGroup{group}); err != nil {
		return PutVenueEvidence{}, err
	}
	if (group.Mode != config.OptionProtectionShadow && group.Mode != config.OptionProtectionVerifiedGrid) || group.GridOpeningGate != config.OptionProtectionHoldUnverified || group.OptionAccount.Environment != "mainnet" ||
		len(group.BotIDs) != 1 || credentials.ExpectedAccountID != group.OptionAccount.SubaccountID {
		return PutVenueEvidence{}, errors.New("venue observation requires the matching armed mainnet protection group")
	}
	client := readClient(true)
	defer client.CloseIdleConnections()
	reader := accountReader{client: client, base: deribitAPIBase, now: time.Now}
	ctx, cancel := context.WithTimeout(ctx, deribitAccountTimeout)
	defer cancel()
	positions, status := reader.collect(ctx, Scope{OptionAccountID: "deribit:mainnet:" + strconv.FormatInt(credentials.ExpectedAccountID, 10)}, credentials)
	if status.Status != "observed" {
		return PutVenueEvidence{}, fmt.Errorf("Put venue evidence unavailable: %s", status.Status)
	}
	evidence, err := summarizePutVenueEvidence(positions, group.Risk, time.Now().UTC())
	if err != nil {
		return PutVenueEvidence{}, err
	}
	fingerprint, err := config.OptionProtectionFingerprint(group)
	if err != nil {
		return PutVenueEvidence{}, err
	}
	evidence.proof = &authenticatedPutCoverage{fingerprint: fingerprint, observedAt: evidence.ObservedAt,
		validUntil: evidence.ValidUntil, coveredSat: evidence.CoveredSat}
	return evidence, nil
}

func summarizePutVenueEvidence(s *putSnapshot, risk config.OptionProtectionRisk, now time.Time) (PutVenueEvidence, error) {
	if s == nil || !s.online || !s.Evidence.Complete || s.Evidence.Source != deribitAccountSource || s.Positions == nil ||
		!withinAge(s.Evidence.At, now, risk.MaxEvidenceAgeSec) {
		return PutVenueEvidence{}, errors.New("Put evidence is missing, stale or not authenticated")
	}
	deadline := s.Evidence.At.Add(time.Duration(risk.MaxEvidenceAgeSec) * time.Second)
	minStrike, maxStrike := decimal.New(risk.MinStrikeUSDCents, -2), decimal.New(risk.MaxStrikeUSDCents, -2)
	covered := decimal.Zero
	seen := make(map[string]bool, len(s.Positions))
	for _, row := range s.Positions {
		spec := row.Spec
		if !spec.matches() || !spec.hasIdentity() || !spec.hasTerms() || seen[spec.Instrument] || !row.Net.positive() || !row.ReservedSell.nonnegative() || row.ReservedSell.GreaterThan(row.Net.Decimal) {
			return PutVenueEvidence{}, errors.New("Put observation contains unverified holdings")
		}
		seen[spec.Instrument] = true
		cutoff := spec.Expiry.Add(-time.Duration(risk.ProtectionCutoffSec) * time.Second)
		if !now.Before(cutoff) || spec.Strike.LessThan(minStrike) || spec.Strike.GreaterThan(maxStrike) {
			continue
		}
		covered = covered.Add(row.Net.Sub(row.ReservedSell.Decimal).Mul(spec.Multiplier.Decimal))
		if cutoff.Before(deadline) {
			deadline = cutoff
		}
	}
	if !deadline.After(now) {
		return PutVenueEvidence{}, errors.New("Put observation has expired before evaluation")
	}
	// Round holdings down, never up, at the smallest admission unit.
	const maximumSatoshis = 1_000_000_000_000
	qty := covered.Shift(8).Floor()
	if qty.GreaterThan(decimal.NewFromInt(maximumSatoshis)) {
		return PutVenueEvidence{}, errors.New("Put observation quantity exceeds supported scale")
	}
	return PutVenueEvidence{ObservedAt: s.Evidence.At, ValidUntil: deadline, CoveredSat: qty.IntPart(), PositionCount: len(s.Positions)}, nil
}
