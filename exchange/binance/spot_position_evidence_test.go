package binance

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	binancesdk "github.com/adshao/go-binance/v2"
)

func TestOwnedSpotWalletEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, response, wantFree, wantLocked string
		valid                                bool
	}{
		{"exact amounts", `{"balances":[{"asset":"BTC","free":"0.24990000","locked":"0.00000000"}]}`, "0.24990000", "0.00000000", true},
		{"missing snapshot", `{"balances":null}`, "", "", false},
		{"missing BTC row", `{"balances":[]}`, "", "", false},
		{"missing frozen field", `{"balances":[{"asset":"BTC","free":"0"}]}`, "", "", false},
		{"invalid free", `{"balances":[{"asset":"BTC","free":"NaN","locked":"1"}]}`, "", "", false},
		{"compensating negative", `{"balances":[{"asset":"BTC","free":"-1","locked":"1"}]}`, "", "", false},
		{"duplicate BTC", `{"balances":[{"asset":"BTC","free":"0","locked":"0"},{"asset":"BTC","free":"1","locked":"0"}]}`, "", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/v3/account" {
					t.Error("unexpected account request")
				}
				if _, err := w.Write([]byte(tc.response)); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			client := binancesdk.NewClient("fixture-key", "fixture-secret")
			client.BaseURL = server.URL
			adapter := &BinanceSpotAdapter{client: client, baseAsset: "BTC"}
			f, l, err := adapter.GetSpotInventoryBalance(t.Context())
			if (err == nil) != tc.valid || f != tc.wantFree || l != tc.wantLocked {
				t.Fatalf("wallet = %q, %q, %v", f, l, err)
			}
		})
	}
}

func TestPutProtectedSpotOrderRejectsSizeNormalizationBeforeRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("an order with quantity differing from its reservation reached Binance")
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()
	client := binancesdk.NewClient("fixture-key", "fixture-secret")
	client.BaseURL = server.URL
	adapter := &BinanceSpotAdapter{client: client, stepSize: .001, quantityDecimals: 3}
	for _, quantity := range []float64{.0001, .0015} {
		if _, err := adapter.PlaceOrder(t.Context(), &OrderRequest{Symbol: "BTCUSDT", Side: SideBuy, Price: 60000, Quantity: quantity, RequireExactQuantity: true}); err == nil {
			t.Fatalf("unreserved quantity normalization accepted: %g", quantity)
		}
	}
}

func TestOwnedSpotRecoveryCancellationKeepsVenueIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		form, err := url.ParseQuery(string(body))
		if err != nil {
			t.Error(err)
		}
		if r.Method != http.MethodDelete || r.URL.Path != "/api/v3/order" || form.Get("symbol") != "BTCUSDT" ||
			form.Get("orderId") != "42" || form.Get("origClientOrderId") != "owned-opening" || form.Get("newClientOrderId") != "owned-opening" {
			t.Error("unexpected identity-bound cancellation request")
		}
		_, _ = w.Write([]byte(`{"symbol":"BTCUSDT","orderId":42,"origClientOrderId":"owned-opening","clientOrderId":"owned-opening","status":"CANCELED"}`))
	}))
	defer server.Close()
	client := binancesdk.NewClient("fixture-key", "fixture-secret")
	client.BaseURL = server.URL
	adapter := &BinanceSpotAdapter{client: client}
	if err := adapter.CancelSpotOpeningForRecovery(t.Context(), "BTCUSDT", 42, "owned-opening"); err != nil {
		t.Fatal(err)
	}
}

func TestOwnedSpotOrdersRequireExplicitArray(t *testing.T) {
	for _, tc := range []struct {
		body  string
		valid bool
	}{{`[]`, true}, {`null`, false}, {`[null]`, false}} {
		t.Run(tc.body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/v3/openOrders" || r.URL.Query().Has("symbol") {
					t.Error("expected account-wide GET")
				}
				if _, err := w.Write([]byte(tc.body)); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			client := binancesdk.NewClient("fixture-key", "fixture-secret")
			client.BaseURL = server.URL
			adapter := &BinanceSpotAdapter{client: client, baseAsset: "BTC"}
			orders, err := adapter.GetAccountOpenOrders(t.Context())
			if (err == nil) != tc.valid || (tc.valid && orders == nil) {
				t.Fatalf("orders = %v, %v", orders, err)
			}
		})
	}
}

func TestSpotConfirmedFlatSnapshotIsExplicitlyEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/account" {
			t.Errorf("unexpected position request: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"balances":[{"asset":"BTC","free":"0","locked":"0"}]}`))
	}))
	defer server.Close()
	client := binancesdk.NewClient("fixture-key", "fixture-secret")
	client.BaseURL = server.URL
	adapter := &BinanceSpotAdapter{client: client, baseAsset: "BTC"}
	positions, err := adapter.GetPositions(context.Background(), "BTCUSDT")
	if err != nil || positions == nil || len(positions) != 0 {
		t.Fatalf("confirmed flat snapshot must be explicit empty data: positions=%v err=%v", positions, err)
	}
}
