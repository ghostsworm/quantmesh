package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"quantmesh/config"
	"quantmesh/execution"
	"quantmesh/storage"
)

type stubPutRuntimeStatusObserver struct {
	status PutGridRuntimeStatus
}

func (s stubPutRuntimeStatusObserver) ObservePutGridRuntimeStatus(string) PutGridRuntimeStatus {
	return s.status
}

func TestOptionProtectionGroupStatusAuthAndNotFound(t *testing.T) {
	manager, _, g := optionProtectionWebFixture(t)
	cfg, err := manager.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.OptionProtectionGroups = []config.OptionProtectionGroup{g}
	if err := manager.SetRuntimeConfig(cfg); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name   string
		role   string
		bypass bool
		id     string
		want   int
	}{
		{"unauthenticated", "", false, g.ID, http.StatusForbidden},
		{"non-admin", "user", false, g.ID, http.StatusForbidden},
		{"local dev bypass rejected", "admin", true, g.ID, http.StatusForbidden},
		{"unknown group", "admin", false, "missing-group", http.StatusNotFound},
		{"valid admin read", "admin", false, g.ID, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.Use(func(c *gin.Context) {
				if tc.role != "" {
					c.Set("session", &Session{Username: "admin", Role: tc.role})
				}
				if tc.bypass {
					c.Set("local_dev_mode", true)
				}
			})
			r.GET("/option-protection-groups/:id/status", getOptionProtectionGroupStatus)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/option-protection-groups/"+tc.id+"/status", nil))
			if w.Code != tc.want || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("got status %d cache=%q body=%s, want %d", w.Code, w.Header().Get("Cache-Control"), w.Body.String(), tc.want)
			}
			if tc.want == http.StatusOK {
				var resp putGridGroupStatusResponse
				if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
					t.Fatal(err)
				}
				if resp.Group.ID != g.ID || resp.LiveOpeningAllowed || resp.ReasonCode != "shadow_mode_unarmed" || len(resp.Members) != 1 {
					t.Fatalf("unexpected response: %+v", resp)
				}
			}
		})
	}
}

func TestBuildOptionProtectionGroupStatusEvaluatesModesAndInvariants(t *testing.T) {
	manager, store, g := optionProtectionWebFixture(t)
	ctx := t.Context()
	if err := store.MigrateExecutionIntents(ctx); err != nil {
		t.Fatal(err)
	}
	if err := store.MigratePutGridOpening(ctx); err != nil {
		t.Fatal(err)
	}
	if err := store.MigratePutGridObservations(ctx); err != nil {
		t.Fatal(err)
	}
	if err := store.MigratePutProtectionOrders(ctx); err != nil {
		t.Fatal(err)
	}
	cfg, err := manager.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Bots[0].SpotInventoryPolicy = config.SpotInventoryPolicyRestoreOwnedCancelOpenings
	scope := execution.IntentScope{
		Account:  config.AccountScopeID("binance", cfg.Exchanges["binance"]),
		Exchange: "Binance Spot",
		Market:   "spot",
		Symbol:   "BTCUSDT",
		Bot:      "001",
	}
	scopeKey, err := scope.Key()
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC().Truncate(time.Millisecond)
	admitUntil := now.Add(30 * time.Second)
	// Persist an audit observation for shadow inspection.
	if _, err := store.SavePutGridObservation(ctx, storage.PutGridObservation{
		ScopeKey:             scopeKey,
		GroupID:              g.ID,
		PolicyFingerprint:    scopeKey,
		ObservedAt:           now.Add(-2 * time.Second),
		ValidUntil:           now.Add(20 * time.Second),
		CoveredSat:           7_000_000,
		GridUpperSat:         5_000_000,
		ProjectedHeadroomSat: 9_000_000,
	}); err != nil {
		t.Fatal(err)
	}

	// 1. Shadow with hold_unverified never allows live openings even with an audit observation.
	shadowGroup := g
	shadowGroup.Mode = config.OptionProtectionShadow
	shadowGroup.GridOpeningGate = config.OptionProtectionHoldUnverified
	shadowResp := buildOptionProtectionGroupStatus(ctx, cfg, shadowGroup, store, nil, func() time.Time { return now })
	if shadowResp.LiveOpeningAllowed || shadowResp.ReasonCode != "shadow_mode_hold_only" ||
		shadowResp.Members[0].LatestObservation == nil || !shadowResp.Members[0].LatestObservation.AuditOnly {
		t.Fatalf("unexpected shadow hold status: %+v", shadowResp)
	}

	// 2. Paper mode is always offline.
	paperGroup := g
	paperGroup.Mode = config.OptionProtectionPaper
	paperGroup.GridOpeningGate = ""
	paperResp := buildOptionProtectionGroupStatus(ctx, cfg, paperGroup, store, nil, func() time.Time { return now })
	if paperResp.LiveOpeningAllowed || paperResp.ReasonCode != "paper_mode_offline" {
		t.Fatalf("unexpected paper status: %+v", paperResp)
	}

	// 3. Verified grid with stopped bot reports bot_not_running while exposing SQL observation.
	verifiedGroup := g
	verifiedGroup.Mode = config.OptionProtectionVerifiedGrid
	verifiedGroup.GridOpeningGate = config.OptionProtectionHoldUnverified
	stoppedResp := buildOptionProtectionGroupStatus(ctx, cfg, verifiedGroup, store, nil, func() time.Time { return now })
	if stoppedResp.LiveOpeningAllowed || stoppedResp.ReasonCode != "bot_not_running" || stoppedResp.Members[0].BotRunning {
		t.Fatalf("unexpected stopped verified_grid status: %+v", stoppedResp)
	}

	// Insert an active authority row in SQL via stub store to test exact invariants.
	activeAuth := &storage.PutGridAuthorityRecord{
		EvidenceRevision: 4,
		ProofSource:      "venue_reconciled_v1",
		ValidFrom:        now.Add(-5 * time.Second),
		ValidUntil:       admitUntil,
		AvailableSat:     1_500_000,
		Active:           true,
	}
	stubStore := stubPutGridStatusStore{
		status: storage.PutGridOpeningStatus{
			Authority: activeAuth,
			Reservations: storage.PutGridReservationSummary{
				ActiveCount:  1,
				RequestedSat: 500_000,
				OccupiedSat:  500_000,
			},
		},
		budget: storage.PutProtectionBudgetStatus{
			ActiveOrderCount:         1,
			ReservedBudgetUSDCMicros: 12_000_000,
			RollingSpendUSDCMicros:   8_500_000,
			TotalSpendUSDCMicros:     8_500_000,
		},
	}
	baseRuntime := PutGridRuntimeStatus{
		BotID:          "001",
		Scope:          scope,
		ScopeVerified:  true,
		OpeningBlocked: false,
		PutHoldActive:  false,
		BlockSources:   []string{},
		Book:           &execution.GridExposureEvidence{BookReady: true, GrossQuantity: "0.05", PendingQuantity: "0", ObservedAt: now},
		AuthorityWorker: &PutGridAuthorityWorkerStatus{
			Active:             true,
			State:              "admitting",
			AdmitUntil:         &admitUntil,
			EvidenceRevision:   4,
			AvailableSat:       2_000_000,
			CoveredSat:         6_000_000,
			GridUpperSat:       5_000_000,
			RequiredCoveredSat: 2_500_000,
			ShortfallSat:       0,
		},
	}

	// 4. Verified grid admitting when all 8 invariants match.
	admitting := buildOptionProtectionGroupStatus(ctx, cfg, verifiedGroup, stubStore, func(string) (putGridRuntimeStatusObserver, bool) {
		return stubPutRuntimeStatusObserver{status: baseRuntime}, true
	}, func() time.Time { return now })
	if !admitting.LiveOpeningAllowed || admitting.ReasonCode != "verified_grid_admitting" ||
		admitting.Members[0].Reservations.OccupiedSat != 500_000 || admitting.Members[0].Authority.AvailableSat != 1_500_000 ||
		admitting.Budget == nil || admitting.Budget.ReservedBudgetUSDCMicros != 12_000_000 || admitting.Budget.RollingSpendUSDCMicros != 8_500_000 {
		t.Fatalf("expected verified_grid_admitting, got %+v", admitting)
	}

	// 5. Fail-closed matrix when any invariant breaks.
	for _, tc := range []struct {
		name   string
		mutate func(*PutGridRuntimeStatus, *storage.PutGridOpeningStatus)
		want   string
	}{
		{
			name:   "runtime scope mismatch",
			mutate: func(rt *PutGridRuntimeStatus, _ *storage.PutGridOpeningStatus) { rt.Scope.Account = "other-account" },
			want:   "runtime_scope_unverified",
		},
		{
			name: "shortfall blocks gate",
			mutate: func(rt *PutGridRuntimeStatus, _ *storage.PutGridOpeningStatus) {
				rt.OpeningBlocked, rt.PutHoldActive = true, true
				rt.AuthorityWorker.State = "insufficient_coverage"
				rt.AuthorityWorker.ReasonCode = "insufficient_put_coverage"
				rt.AuthorityWorker.ShortfallSat = 1_000_000
			},
			want: "insufficient_put_coverage",
		},
		{
			name:   "sql revision mismatch",
			mutate: func(rt *PutGridRuntimeStatus, _ *storage.PutGridOpeningStatus) { rt.AuthorityWorker.EvidenceRevision = 3 },
			want:   "authority_revision_mismatch",
		},
		{
			name:   "sql authority expired",
			mutate: func(_ *PutGridRuntimeStatus, st *storage.PutGridOpeningStatus) { st.Authority.Active = false },
			want:   "authority_missing_or_expired",
		},
		{
			name:   "sql capacity exhausted",
			mutate: func(_ *PutGridRuntimeStatus, st *storage.PutGridOpeningStatus) { st.Authority.AvailableSat = 0 },
			want:   "authority_capacity_exhausted",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rt := baseRuntime
			workerCopy := *baseRuntime.AuthorityWorker
			rt.AuthorityWorker = &workerCopy
			st := stubStore.status
			authCopy := *stubStore.status.Authority
			st.Authority = &authCopy
			tc.mutate(&rt, &st)

			got := buildOptionProtectionGroupStatus(ctx, cfg, verifiedGroup, stubPutGridStatusStore{status: st}, func(string) (putGridRuntimeStatusObserver, bool) {
				return stubPutRuntimeStatusObserver{status: rt}, true
			}, func() time.Time { return now })
			if got.LiveOpeningAllowed || got.ReasonCode != tc.want {
				t.Fatalf("got allowed=%v reason=%q, want false %q", got.LiveOpeningAllowed, got.ReasonCode, tc.want)
			}
		})
	}
}

type stubPutGridStatusStore struct {
	status storage.PutGridOpeningStatus
	budget storage.PutProtectionBudgetStatus
	err    error
}

func (s stubPutGridStatusStore) ReadPutGridOpeningStatus(context.Context, string, string, time.Time) (storage.PutGridOpeningStatus, error) {
	return s.status, s.err
}

func (s stubPutGridStatusStore) ReadPutProtectionBudgetStatus(context.Context, string, int64, time.Time) (storage.PutProtectionBudgetStatus, error) {
	return s.budget, s.err
}
