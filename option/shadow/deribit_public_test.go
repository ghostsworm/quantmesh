package shadow

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const mockInstrument = "BTC_USDC-31JAN26-90000-P"

func deribitRows(now time.Time) []map[string]any {
	return []map[string]any{{
		"instrument_name": mockInstrument, "base_currency": "BTC", "quote_currency": "USDC", "settlement_currency": "USDC",
		"kind": "option", "instrument_type": "linear", "price_index": "btc_usdc", "option_type": "put", "is_active": true,
		"expiration_timestamp": now.Add(20 * 24 * time.Hour).UnixMilli(), "strike": json.Number("9.0E+4"),
		"contract_size": 1, "min_trade_amount": json.Number("0.01"), "lot_size": 1, "tick_size": 5,
	}}
}

func mockBook(now time.Time) map[string]any {
	return map[string]any{"instrument_name": mockInstrument, "state": "open", "timestamp": now.Add(-time.Second).UnixMilli(),
		"bids": [][]json.Number{{"960", "0.1"}}, "asks": [][]json.Number{{"1000", "0.01"}, {"1200", "0.02"}}}
}

func TestDeribitPublicEvidence(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		imported                  bool
		modify                    func([]map[string]any, map[string]any)
		status, opening, purchase string
		fetchBook                 bool
	}{
		{"public quote without account", false, nil, "ready", "unknown", "unknown", true},
		{"imported evidence and BTC amount step", true, nil, "ready", "available", "candidate", true},
		{"unverified multiplier", true, func(r []map[string]any, _ map[string]any) { r[0]["contract_size"] = 2 }, "unavailable", "available", "unknown", false},
		{"wrong returned instrument", true, func(_ []map[string]any, b map[string]any) { b["instrument_name"] = "DIFFERENT" }, "partial", "available", "unknown", true},
		{"stale book", true, func(_ []map[string]any, b map[string]any) {
			b["timestamp"] = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
		}, "partial", "available", "unknown", true},
		{"settlement cannot be inferred", true, func(r []map[string]any, _ map[string]any) { r[0]["settlement_currency"] = "BTC" }, "ready", "available", "blocked", false},
		{"market closed", true, func(_ []map[string]any, b map[string]any) { b["state"] = "closed" }, "ready", "available", "blocked", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := fixture(t)
			now := s.EvaluatedAt
			rows, book := deribitRows(now), mockBook(now)
			if tc.modify != nil {
				tc.modify(rows, book)
			}
			if tc.imported {
				s.Grid.Evidence.Source, s.Puts.Evidence.Source, s.Budget.Evidence.Source = "imported", "imported", "imported"
				s.Budget.Remaining, s.Policy.MaxOrderCost = exact("28"), exact("28")
			}
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != http.MethodGet || r.Header.Get("Authorization") != "" || r.URL.User != nil || r.Header.Get("Cookie") != "" {
					t.Error("market request must be a public GET")
				}
				query := r.URL.Query()
				var result any
				switch r.URL.Path {
				case "/api/v2/public/get_instruments":
					if len(query) != 3 || query.Get("currency") != "USDC" || query.Get("kind") != "option" || query.Get("expired") != "false" {
						t.Error("invalid catalog query")
					}
					result = rows
				case "/api/v2/public/get_order_book":
					if len(query) != 2 || query.Get("instrument_name") != mockInstrument || query.Get("depth") != deribitBookDepth {
						t.Error("invalid order book query")
					}
					result = book
				default:
					t.Errorf("unexpected request path %q", r.URL.Path)
					http.NotFound(w, r)
					return
				}
				if err := json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "result": result}); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			r := previewDeribit(t.Context(), s, deribitPublic{client: server.Client(), base: server.URL + "/api/v2/public/", now: func() time.Time { return now }})
			if r.PublicMarket.Status != tc.status || r.Opening.Status != tc.opening || r.Purchase.Status != tc.purchase || r.Evidence["market"].Source != publicMarketSource {
				t.Fatalf("unexpected observations: %+v, opening %+v, purchase %+v", r.PublicMarket, r.Opening, r.Purchase)
			}
			wantCalls := int32(1)
			if tc.fetchBook {
				wantCalls++
			}
			if calls.Load() != wantCalls {
				t.Fatalf("calls = %d, want %d", calls.Load(), wantCalls)
			}
			if tc.purchase == "candidate" {
				c := r.Purchase.Candidate
				if c == nil || c.Contracts != "0.02" || c.CoverageBTC != "0.02" || c.EstimatedPremium != "22" || c.FeeUpperBound != "3" || c.MaximumSpend != "27" {
					t.Fatalf("unexpected candidate: %+v", c)
				}
			} else if r.Purchase.Candidate != nil {
				t.Fatalf("unexpected candidate: %+v", r.Purchase.Candidate)
			}
		})
	}
}

func TestDeribitCatalogFailureNeverFallsBack(t *testing.T) {
	s := fixture(t)
	s.Grid.Evidence.Source, s.Puts.Evidence.Source, s.Budget.Evidence.Source = "imported", "imported", "imported"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTooManyRequests) }))
	defer srv.Close()
	r := previewDeribit(t.Context(), s, deribitPublic{client: srv.Client(), base: srv.URL + "/", now: func() time.Time { return s.EvaluatedAt }})
	if r.Purchase.Candidate != nil || r.Purchase.ReasonCode != "missing_market_evidence" || r.PublicMarket.Status != "unavailable" {
		t.Fatalf("unavailable network should suppress supplied quote: %+v", r.Purchase)
	}
}

func TestDeribitTruncatedSearchDoesNotAssertNoCandidate(t *testing.T) {
	s := fixture(t)
	s.Grid.Evidence.Source, s.Puts.Evidence.Source, s.Budget.Evidence.Source = "imported", "imported", "imported"
	rows := make([]map[string]any, 0, maxDeribitQuotes+1)
	for i := 0; i <= maxDeribitQuotes; i++ {
		row := deribitRows(s.EvaluatedAt)[0]
		row["instrument_name"] = mockInstrument + string(rune('A'+i))
		rows = append(rows, row)
	}
	var books atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var result any = rows
		if strings.HasSuffix(r.URL.Path, deribitBook) {
			books.Add(1)
			book := mockBook(s.EvaluatedAt)
			book["instrument_name"] = r.URL.Query().Get("instrument_name")
			book["asks"] = [][]json.Number{}
			result = book
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "result": result}); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	r := previewDeribit(t.Context(), s, deribitPublic{client: srv.Client(), base: srv.URL + "/", now: func() time.Time { return s.EvaluatedAt }})
	if !r.PublicMarket.Truncated || books.Load() != maxDeribitQuotes || r.Purchase.Status != decisionUnknown || r.Purchase.ReasonCode != "market_search_incomplete" {
		t.Fatalf("truncated result: %+v; purchase: %+v; books %d", r.PublicMarket, r.Purchase, books.Load())
	}
}

func TestDeribitRejectsUnsupportedOperation(t *testing.T) {
	if err := (deribitPublic{}).get(t.Context(), "private/get_positions", nil, nil); err == nil {
		t.Fatal("accepted non-public method")
	}
}

func TestWireAmountBounds(t *testing.T) {
	for _, v := range []json.Number{"1e2147483647", "1e-2147483647", "1e20", "1e-13"} {
		if wireAmount(v).present {
			t.Fatalf("accepted out-of-bounds amount %s", v)
		}
	}
}

func TestDeribitAccountFileReplacesEvidence(t *testing.T) {
	input, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	accounts := `{"schema_version":1,"grid":{"evidence":{"source":"imported","at":"2026-01-10T11:58:00Z","complete":false},"bot_id":"demo-grid"}}`
	s, err := decodeDeribitInput(strings.NewReader(string(input)), strings.NewReader(accounts))
	if err != nil {
		t.Fatal(err)
	}
	if s.Grid == nil || s.Grid.Evidence.Source != "imported" || s.Grid.Evidence.Complete || s.Puts != nil || s.Budget != nil {
		t.Fatalf("import failed to replace account evidence: %+v", s)
	}
}

func TestDeribitAccountFileValidationBeforeNetwork(t *testing.T) {
	for _, invalid := range []string{`{"schema_version":2}`, `{"schema_version":1,"positions":[]}`, `null`} {
		f, err := os.Open(fixturePath)
		if err != nil {
			t.Fatal(err)
		}
		_, err = PreviewDeribit(t.Context(), f, strings.NewReader(invalid))
		f.Close()
		if err == nil {
			t.Fatal("expected invalid import to fail")
		}
	}
}
