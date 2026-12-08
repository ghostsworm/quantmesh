package web

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"quantmesh/config"
	"quantmesh/execution"
	"quantmesh/option/shadow"
	"quantmesh/storage"
)

type sequencePutAudit struct {
	reads []PutGridAuditSnapshot
	index int
}

func (s *sequencePutAudit) ObservePutGridAudit(context.Context, string) (PutGridAuditSnapshot, error) {
	if s.index >= len(s.reads) {
		return PutGridAuditSnapshot{}, errors.New("unexpected repeat audit")
	}
	x := s.reads[s.index]
	s.index++
	return x, nil
}

func TestPutObservationIsAuditOnlyAndMustStayConsistent(t *testing.T) {
	manager, store, g := optionProtectionWebFixture(t)
	cfg, err := manager.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	g.GridOpeningGate = config.OptionProtectionHoldUnverified
	cfg.Bots[0].SpotInventoryPolicy = config.SpotInventoryPolicyRestoreOwned
	if err := store.MigratePutGridObservations(t.Context()); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	scope := execution.IntentScope{Account: config.AccountScopeID("binance", cfg.Exchanges["binance"]), Exchange: "Binance Spot", Market: "spot", Symbol: "BTCUSDT", Bot: "001"}
	for _, tc := range []struct {
		name   string
		change func(*PutGridAuditSnapshot, *PutGridAuditSnapshot, *shadow.PutVenueEvidence)
		want   string
		saved  bool
	}{
		{"stable venue and book", nil, "audit_candidate_not_authority", true},
		{"wallet snapshot differs", func(a, b *PutGridAuditSnapshot, _ *shadow.PutVenueEvidence) { b.WalletBTC = "0.10000002" }, "grid_changed_during_observation", false},
		{"foreign grid scope", func(a, b *PutGridAuditSnapshot, _ *shadow.PutVenueEvidence) { a.Scope.Account = "wrong" }, "grid_evidence_unverified", false},
		{"owned but working legacy order", func(a, b *PutGridAuditSnapshot, _ *shadow.PutVenueEvidence) { a.VenueOrders, a.OwnedOpening = 1, 1 }, "venue_orders_require_reconciliation", false},
		{"expired put", func(a, b *PutGridAuditSnapshot, p *shadow.PutVenueEvidence) { p.ValidUntil = now }, "observation_stale_or_inconsistent", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := PutGridAuditSnapshot{Scope: scope, Book: &execution.GridExposureEvidence{BookReady: true, ObservedAt: now.Add(-2 * time.Second), GrossQuantity: "0.100000001", PendingQuantity: "0"}, WalletBTC: "0.100000001", OrdersVerified: true}
			second := first
			book := *first.Book
			book.ObservedAt = now.Add(-time.Millisecond)
			second.Book = &book
			p := shadow.PutVenueEvidence{ObservedAt: now.Add(-time.Second), ValidUntil: now.Add(20 * time.Second), CoveredSat: 7_000_000}
			if tc.change != nil {
				tc.change(&first, &second, &p)
			}
			recorded := 0
			r := capturePutObservation(t.Context(), cfg, g, &sequencePutAudit{reads: []PutGridAuditSnapshot{first, second}},
				func(context.Context, config.OptionProtectionGroup) (shadow.PutVenueEvidence, error) { return p, nil },
				func(o storage.PutGridObservation) (string, error) {
					recorded++
					return store.SavePutGridObservation(t.Context(), o)
				}, func() time.Time { return now })
			if r.Status != tc.want || r.LiveOpeningAllowed || (recorded != 0) != tc.saved {
				t.Fatalf("unexpected result %+v, writes=%d", r, recorded)
			}
			if tc.saved && (r.Observation.GridUpperSat != 10_000_001 || r.Observation.ProjectedHeadroomSat != 3_999_999 || len(r.EvidenceHash) != 64) {
				t.Fatalf("not conservative: %+v", r)
			}
		})
	}
}

func TestPutObservationEndpointRejectsBodyAndBypass(t *testing.T) {
	for _, tc := range []struct {
		role   string
		bypass bool
		want   int
	}{
		{"admin", false, http.StatusBadRequest}, {"admin", true, http.StatusForbidden}, {"user", false, http.StatusForbidden},
	} {
		r := gin.New()
		r.POST("/observe", func(c *gin.Context) {
			c.Set("session", &Session{Role: tc.role, Username: "fixture"})
			c.Set("local_dev_mode", tc.bypass)
			postPutGridObservation(c)
		})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/observe", strings.NewReader(`{"available_sat":5}`)))
		if w.Code != tc.want || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("observation handled untrusted input: %d %s", w.Code, w.Body)
		}
	}
}
