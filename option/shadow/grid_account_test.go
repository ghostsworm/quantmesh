package shadow

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestQuantMeshGridAccountCapture(t *testing.T) {
	for _, tc := range []struct {
		name, account string
		ago           time.Duration
		want          string
	}{
		{"matched owner", "demo-spot", time.Second, "net_inventory_unverified"},
		{"other owner", "other", time.Second, "grid_scope_mismatch"},
		{"expired observation", "demo-spot", time.Hour, "grid_response_unverified"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := fixture(t)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				cookie, err := r.Cookie("session_id")
				if r.Method != http.MethodGet || r.URL.Path != "/api/bots/demo-grid/put-shadow-evidence" || r.URL.RawQuery != "" || err != nil || cookie.Value != "mock-cookie" || r.Header.Get("Authorization") != "" {
					t.Error("unsafe or unexpected evidence request")
				}
				if err := json.NewEncoder(w).Encode(map[string]any{"bot_id": "demo-grid", "account_id": tc.account, "complete": false,
					"book": GridBookObservation{ObservedAt: s.EvaluatedAt.Add(-tc.ago), Ready: true, GrossBTC: "0.1", PendingBTC: "0.02", PendingCount: 2, UnknownCount: 1}}); err != nil {
					t.Error(err)
				}
			}))
			defer srv.Close()
			got := collectGridAccount(t.Context(), srv.Client(), s.Scope, GridReadAccess{Origin: srv.URL, SessionID: "mock-cookie"}, s.EvaluatedAt)
			if got.Status != tc.want || (got.Book != nil) != (tc.want == "net_inventory_unverified") {
				t.Fatalf("unexpected observation: %+v", got)
			}
			if got.Book != nil && !matchesPendingBuys(s.Grid, got.Book) {
				t.Fatal("matching pending buys rejected")
			}
			if got.Book != nil {
				got.Book.PendingBTC = "0.03"
				if matchesPendingBuys(s.Grid, got.Book) {
					t.Fatal("mismatched pending buys accepted")
				}
			}
		})
	}
}

func TestQuantMeshOriginRejectsCredentialDestinations(t *testing.T) {
	for _, origin := range []string{"http://example.com", "https://user@example.com", "https://example.com/private", "https://example.com?session=x", "http://127.0.0.1.evil.example"} {
		if _, err := quantMeshURL(origin, "demo-grid"); err == nil {
			t.Errorf("unsafe origin accepted: %s", origin)
		}
	}
}
