package storage

import (
	"testing"
	"time"
)

func TestReadPutGridOpeningStatusReportsAuthorityReservationsAndLatestObservation(t *testing.T) {
	s, scope, key, _ := putCapacityStore(t)
	ctx := t.Context()
	if err := s.MigratePutGridObservations(ctx); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC().Truncate(time.Millisecond)
	empty, err := s.ReadPutGridOpeningStatus(ctx, key, authorityTestGroup, now)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Authority != nil || empty.LatestObservation != nil || empty.Reservations.ActiveCount != 0 {
		t.Fatalf("expected empty status, got %+v", empty)
	}

	// Publish rev 1, reserve two intents, settle one with partial fill, then expire and rotate to rev 2.
	fence1, err := s.CapturePutGridPublicationFence(ctx, scope)
	if err != nil {
		t.Fatal(err)
	}
	if rev, err := s.publishPutGridAuthority(ctx, fence1, authorityTestGroup, time.Now().UTC(), fence1.capturedAt.Add(30*time.Second), 2_000_000); err != nil || rev != 1 {
		t.Fatalf("publish rev 1: rev=%d err=%v", rev, err)
	}
	const cid1 = "order-rev1-filled"
	if err := s.SaveExecutionIntent(ctx, key, cid1, 0, putPayload(t, scope, cid1, nil)); err != nil {
		t.Fatal(err)
	}
	settled := func(p *putIntentProjection) {
		p.Settled = true
		p.Order = &struct {
			OrderID                             int64
			ClientOrderID, Symbol, Side, Status string
			ExecutedQty                         float64
		}{101, cid1, scope.Symbol, "BUY", "CANCELED", 0.004}
	}
	if err := s.SaveExecutionIntent(ctx, key, cid1, 1, putPayload(t, scope, cid1, settled)); err != nil {
		t.Fatal(err)
	}
	expireFixtureAuthority(t, s, key)

	fence2, err := s.CapturePutGridPublicationFence(ctx, scope)
	if err != nil {
		t.Fatal(err)
	}
	rev2ValidUntil := fence2.capturedAt.Add(30 * time.Second).Truncate(time.Millisecond)
	if rev, err := s.publishPutGridAuthority(ctx, fence2, authorityTestGroup, time.Now().UTC(), rev2ValidUntil, 2_500_000); err != nil || rev != 2 {
		t.Fatalf("publish rev 2: rev=%d err=%v", rev, err)
	}
	const cid2 = "order-rev2-active"
	if err := s.SaveExecutionIntent(ctx, key, cid2, 0, putPayload(t, scope, cid2, nil)); err != nil {
		t.Fatal(err)
	}
	const cid3 = "order-rev2-rejected"
	if err := s.SaveExecutionIntent(ctx, key, cid3, 0, putPayload(t, scope, cid3, nil)); err != nil {
		t.Fatal(err)
	}
	rejected := func(p *putIntentProjection) { p.Rejected = true }
	if err := s.SaveExecutionIntent(ctx, key, cid3, 1, putPayload(t, scope, cid3, rejected)); err != nil {
		t.Fatal(err)
	}

	// Save two audit observations; status must return the newest one marked audit_only=true.
	obs1 := PutGridObservation{
		ScopeKey:             key,
		GroupID:              authorityTestGroup,
		PolicyFingerprint:    key,
		ObservedAt:           now.Add(-10 * time.Second),
		ValidUntil:           now.Add(20 * time.Second),
		CoveredSat:           6_000_000,
		GridUpperSat:         5_000_000,
		ProjectedHeadroomSat: 7_000_000,
	}
	if _, err := s.SavePutGridObservation(ctx, obs1); err != nil {
		t.Fatal(err)
	}
	obs2 := PutGridObservation{
		ScopeKey:             key,
		GroupID:              authorityTestGroup,
		PolicyFingerprint:    key,
		ObservedAt:           now.Add(-2 * time.Second),
		ValidUntil:           now.Add(25 * time.Second),
		CoveredSat:           7_000_000,
		GridUpperSat:         5_000_000,
		ProjectedHeadroomSat: 9_000_000,
	}
	hash2, err := s.SavePutGridObservation(ctx, obs2)
	if err != nil {
		t.Fatal(err)
	}

	checkAt := time.Now().UTC()
	got, err := s.ReadPutGridOpeningStatus(ctx, key, authorityTestGroup, checkAt)
	if err != nil {
		t.Fatal(err)
	}
	if got.Authority == nil || !got.Authority.Active || got.Authority.EvidenceRevision != 2 || got.Authority.AvailableSat != 1_500_000 {
		t.Fatalf("unexpected active authority: %+v", got.Authority)
	}
	// cid1 (rev 1, requested 1_000_000, occupied 400_000) + cid2 (rev 2, requested 1_000_000, occupied 1_000_000); cid3 released (0 occupied).
	if got.Reservations.ActiveCount != 2 || got.Reservations.RequestedSat != 2_000_000 || got.Reservations.OccupiedSat != 1_400_000 ||
		got.Reservations.StaleRevisionCount != 1 || got.Reservations.StaleOccupiedSat != 400_000 {
		t.Fatalf("unexpected reservations summary: %+v", got.Reservations)
	}
	if got.LatestObservation == nil || !got.LatestObservation.AuditOnly || got.LatestObservation.EvidenceHash != hash2 ||
		got.LatestObservation.Observation.CoveredSat != 7_000_000 || got.LatestObservation.Observation.ProjectedHeadroomSat != 9_000_000 {
		t.Fatalf("unexpected latest observation: %+v", got.LatestObservation)
	}

	// Past valid_until -> authority must report Active=false.
	afterExpiry, err := s.ReadPutGridOpeningStatus(ctx, key, authorityTestGroup, rev2ValidUntil.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if afterExpiry.Authority == nil || afterExpiry.Authority.Active {
		t.Fatalf("expired authority reported active: %+v", afterExpiry.Authority)
	}

	// Different group ID on same scope must not see this group's authority, reservations or observations.
	other, err := s.ReadPutGridOpeningStatus(ctx, key, "other-group", checkAt)
	if err != nil {
		t.Fatal(err)
	}
	if other.Authority != nil || other.LatestObservation != nil || other.Reservations.ActiveCount != 0 {
		t.Fatalf("cross-group leak detected: %+v", other)
	}
}

func TestReadPutGridOpeningStatusRejectsInvalidInputs(t *testing.T) {
	s, _, key, _ := putCapacityStore(t)
	if _, err := s.ReadPutGridOpeningStatus(t.Context(), "short", authorityTestGroup, time.Now()); err == nil {
		t.Fatal("accepted invalid scope key")
	}
	if _, err := s.ReadPutGridOpeningStatus(t.Context(), key, "INVALID GROUP!", time.Now()); err == nil {
		t.Fatal("accepted invalid group ID")
	}
	var nilStore *SQLStorage
	if _, err := nilStore.ReadPutGridOpeningStatus(t.Context(), key, authorityTestGroup, time.Now()); err == nil {
		t.Fatal("accepted nil storage")
	}
}

func TestComputePutAuthorityCapacityExactCeiling(t *testing.T) {
	for _, tc := range []struct {
		name                             string
		minPPM, maxExp, covered, gridSat int64
		wantAvail, wantReq, wantShort    int64
	}{
		{"headroom available", 500_000, 20_000_000, 7_000_000, 10_000_000, 4_000_000, 5_000_000, 0},
		{"capped by max exposure", 500_000, 12_000_000, 9_000_000, 10_000_000, 2_000_000, 5_000_000, 0},
		{"exact shortfall", 500_000, 20_000_000, 4_000_000, 10_000_000, 0, 5_000_000, 1_000_000},
		{"single satoshi ceil rounding", 500_000, 20_000_000, 0, 1, 0, 1, 1},
		{"flat grid zero required", 500_000, 20_000_000, 0, 0, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			avail, req, short := computePutAuthorityCapacity(tc.minPPM, tc.maxExp, tc.covered, tc.gridSat)
			if avail != tc.wantAvail || req != tc.wantReq || short != tc.wantShort {
				t.Fatalf("got avail=%d req=%d short=%d, want %d %d %d", avail, req, short, tc.wantAvail, tc.wantReq, tc.wantShort)
			}
		})
	}
}
