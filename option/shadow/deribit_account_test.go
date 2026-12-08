package shadow

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDeribitAccountCapture(t *testing.T) {
	const expectedID = 101
	const readToken = "mock-read-token"
	const localSigningFixture = "mock-signing-material"
	for _, tc := range []struct {
		name        string
		scope       string
		id          int64
		orders      any
		change      bool
		wrongOwner  bool
		want        string
		wantPrivate bool
	}{
		{"verified read snapshot", "session:rest-abc account:read trade:read", expectedID, []any{}, false, false, "observed", true},
		{"write scope", "account:read trade:read_write", expectedID, []any{}, false, false, "read_scope_unverified", false},
		{"main key", "account:read trade:read mainaccount", expectedID, []any{}, false, false, "read_scope_unverified", false},
		{"wallet write", "account:read trade:read wallet:read_write", expectedID, []any{}, false, false, "read_scope_unverified", false},
		{"new unreviewed scope", "account:read trade:read other:read", expectedID, []any{}, false, false, "read_scope_unverified", false},
		{"wrong account", "account:read trade:read", expectedID + 1, []any{}, false, false, "account_scope_mismatch", true},
		{"open quote or trigger", "account:read trade:read", expectedID, []any{map[string]bool{"quote": true}}, false, false, "open_orders_require_reconciliation", true},
		{"null orders not empty", "account:read trade:read", expectedID, nil, false, false, "open_orders_unavailable", true},
		{"changed holding", "account:read trade:read", expectedID, []any{}, true, false, "position_changed_during_collection", true},
		{"unverified position owner", "account:read trade:read", expectedID, []any{}, false, true, "position_owner_or_size_unverified", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := fixture(t)
			now := s.EvaluatedAt
			var calls, positionCalls int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var result any
				if r.URL.Path == "/"+deribitAuth {
					if r.Method != http.MethodPost || r.URL.RawQuery != "" || r.Header.Get("Authorization") != "" {
						t.Error("auth must use an anonymous POST body")
					}
					var request struct {
						Params struct {
							Scope            string
							Timestamp        int64
							Signature, Nonce string
						}
					}
					if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
						t.Error(err)
					}
					p := request.Params
					h := hmac.New(sha256.New, []byte(localSigningFixture))
					fmt.Fprintf(h, "%d\n%s\n", p.Timestamp, p.Nonce)
					if p.Scope != deribitReadScope || p.Timestamp != now.UnixMilli() || p.Nonce == "" || p.Signature != hex.EncodeToString(h.Sum(nil)) {
						t.Error("invalid signed scope request")
					}
					result = authReply{Scope: tc.scope, Token: readToken, Type: "bearer"}
				} else {
					if r.Method != http.MethodGet {
						t.Error("all operations after auth must be GET")
					}
					if strings.HasPrefix(r.URL.Path, "/private/") {
						calls++
						if r.Header.Get("Authorization") != "Bearer "+readToken {
							t.Error("missing read token")
						}
					} else if r.Header.Get("Authorization") != "" {
						t.Error("unexpected auth on public request")
					}
					switch r.URL.Path {
					case "/" + deribitSummary:
						if r.URL.Query().Get("extended") != "true" {
							t.Error("account summary must prove identity")
						}
						result = accountSummary{ID: tc.id, Type: "subaccount", Currency: currencyUSDC}
					case "/" + deribitOrders:
						if len(r.URL.Query()) != 1 || r.URL.Query().Get("type") != "all" {
							t.Error("must check all orders")
						}
						result = tc.orders
					case "/" + deribitPositions:
						if len(r.URL.Query()) != 1 || r.URL.Query().Get("currency") != "any" {
							t.Error("must check all positions")
						}
						positionCalls++
						id, qty := int64(expectedID), json.Number("0.075")
						if tc.change && positionCalls > 1 {
							qty = "0.025"
						}
						if tc.wrongOwner {
							id++
						}
						result = []venuePosition{{ID: id, Instrument: mockInstrument, Kind: "option", Direction: "buy", Size: qty}}
					case "/" + deribitAccountCatalog:
						if r.URL.Query().Get("instrument_name") != "" {
							t.Error("held instrument leaked to public query")
						}
						result = deribitRows(now)
					default:
						t.Errorf("unexpected request %s", r.URL.Path)
					}
				}
				if err := json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "result": result}); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			reader := accountReader{client: server.Client(), base: server.URL + "/", now: func() time.Time { return now }}
			observed, status := reader.collect(t.Context(), s.Scope, DeribitReadCredentials{ExpectedAccountID: expectedID, ClientID: "mock-client", ClientSecret: localSigningFixture})
			if status.Status != tc.want || (calls > 0) != tc.wantPrivate {
				t.Fatalf("status %v and private calls %v", status, calls)
			}
			if (tc.want == "observed") != observed.Evidence.Complete {
				t.Fatalf("unexpected completeness: %+v", observed)
			}
			s.Puts = observed
			result := evaluate(s)
			if tc.want == "observed" {
				if value(result.Protected) != "0.075" || result.Evidence["puts"].Source != deribitAccountSource {
					t.Fatalf("unexpected merged protection: %+v", result)
				}
			} else if result.Protected != nil || result.Opening.AvailableBTC != nil || result.Purchase.Candidate != nil {
				t.Fatalf("failed collection produced a decision: %+v", result)
			}
		})
	}
}

func TestDeribitAccountNoRedirectOrMutation(t *testing.T) {
	var downstream int
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { downstream++ }))
	defer destination.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destination.URL, http.StatusTemporaryRedirect)
	}))
	defer origin.Close()
	client := readClient(true)
	defer client.CloseIdleConnections()
	r := accountReader{client: client, base: origin.URL + "/", now: time.Now}
	if err := r.request(t.Context(), deribitOrders, nil, nil, "mock", new([]json.RawMessage)); err == nil {
		t.Fatal("redirect accepted")
	}
	if err := r.request(t.Context(), "private/buy", nil, nil, "mock", nil); err == nil {
		t.Fatal("mutation accepted")
	}
	if downstream != 0 {
		t.Fatal("forwarded credential through redirect")
	}
}
