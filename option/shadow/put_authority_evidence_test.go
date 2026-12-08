package shadow

import (
	"encoding/json"
	"testing"
	"time"

	"quantmesh/config"
)

func TestPutVenueEvidenceProofCannotSurviveExportOrMutation(t *testing.T) {
	group := config.OptionProtectionGroup{ID: "btc-observe", BotIDs: []string{"btc-grid"}}
	fingerprint, err := config.OptionProtectionFingerprint(group)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	evidence := PutVenueEvidence{ObservedAt: now, ValidUntil: now.Add(time.Minute), CoveredSat: 900_000}
	evidence.proof = &authenticatedPutCoverage{fingerprint: fingerprint, observedAt: now, validUntil: evidence.ValidUntil, coveredSat: evidence.CoveredSat}
	if !evidence.MatchesAuthenticatedPutCoverage(group) {
		t.Fatal("authentic evidence did not match original policy")
	}
	blob, err := json.Marshal(evidence)
	if err != nil {
		t.Fatal(err)
	}
	var imported PutVenueEvidence
	if err := json.Unmarshal(blob, &imported); err != nil || imported.MatchesAuthenticatedPutCoverage(group) {
		t.Fatalf("serialized evidence has opening provenance: %v", err)
	}
	for _, edit := range []func(*PutVenueEvidence){
		func(e *PutVenueEvidence) { e.CoveredSat++ },
		func(e *PutVenueEvidence) { e.ValidUntil = e.ValidUntil.Add(time.Second) },
		func(e *PutVenueEvidence) { e.ObservedAt = e.ObservedAt.Add(time.Second) },
	} {
		changed := evidence
		edit(&changed)
		if changed.MatchesAuthenticatedPutCoverage(group) {
			t.Fatal("modified evidence passed provenance check")
		}
	}
	group.BotIDs = []string{"other-grid"}
	if evidence.MatchesAuthenticatedPutCoverage(group) {
		t.Fatal("another policy consumed the same holding proof")
	}
}

func TestPutVenueEvidenceOnlyCountsAuthenticatedUnexpiredLots(t *testing.T) {
	const positionCount = 2
	for _, tc := range []struct {
		name   string
		change func(*putSnapshot)
		want   int64
		reject bool
	}{
		{"confirmed amount rounded down", nil, 7_000_000, false},
		{"offline snapshot", func(s *putSnapshot) { s.online = false }, 0, true},
		{"pending sell reservation", func(s *putSnapshot) { s.Positions[0].ReservedSell = exact("2") }, 6_000_000, false},
		{"stale observation", func(s *putSnapshot) { s.Evidence.At = s.Evidence.At.Add(-time.Hour) }, 0, true},
		{"same exact cutoff ignored", func(s *putSnapshot) { s.Positions[0].Spec.Expiry = s.Evidence.At.Add(24 * time.Hour) }, 0, false},
		{"duplicate instrument", func(s *putSnapshot) { s.Positions = append(s.Positions, s.Positions[0]) }, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := fixture(t)
			input.Puts.Evidence.Source = deribitAccountSource
			input.Puts.online = true
			input.Puts.Evidence.At = input.EvaluatedAt
			input.Puts.Positions[0].Net = exact("8.0000001")
			outside := input.Puts.Positions[0]
			outside.Spec.Instrument = "DEMO-OTHER-P"
			outside.Spec.Strike = exact("70000")
			input.Puts.Positions = append(input.Puts.Positions, outside)
			if tc.change != nil {
				tc.change(input.Puts)
			}
			risk := config.OptionProtectionRisk{MinStrikeUSDCents: 8_500_000, MaxStrikeUSDCents: 9_500_000, MaxEvidenceAgeSec: 60, ProtectionCutoffSec: 86400}
			r, err := summarizePutVenueEvidence(input.Puts, risk, input.EvaluatedAt)
			if (err != nil) != tc.reject || r.CoveredSat != tc.want || (!tc.reject && (r.PositionCount != positionCount || !r.ValidUntil.Equal(input.EvaluatedAt.Add(time.Minute)))) {
				t.Fatalf("evidence %+v err %v", r, err)
			}
		})
	}
}
