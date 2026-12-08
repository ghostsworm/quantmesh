package testnetprobe

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"quantmesh/config"
)

const testInstrument = "BTC_USDC-25DEC26-90000-P"

type probeFixture struct {
	mu                                                  sync.Mutex
	now, expiry                                         time.Time
	label                                               string
	state                                               string
	filled                                              json.Number
	buyCount, cancelCount                               int
	receipt                                             *Plan
	badScope, badEnvironment, timeoutBuy, cancelAckOnly bool
	walletEvidence                                      bool
}

func fixture(t *testing.T) (*probeFixture, probeClient, config.OptionProtectionGroup) {
	t.Helper()
	f, err := os.Open("../../tools/putshadow/testdata/testnet-protection.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	group, err := config.ReadOptionProtectionExport(f, "btc-testnet-public-demo")
	if err != nil {
		t.Fatal(err)
	}
	p := &probeFixture{now: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC), expiry: time.Date(2026, 12, 25, 8, 0, 0, 0, time.UTC), filled: "0"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { p.reply(t, w, r, group.OptionAccount.SubaccountID) }))
	t.Cleanup(server.Close)
	return p, probeClient{base: server.URL + "/", client: server.Client(), now: func() time.Time { p.mu.Lock(); defer p.mu.Unlock(); return p.now }}, group
}

func (p *probeFixture) reply(t *testing.T, w http.ResponseWriter, r *http.Request, accountID int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var request struct {
		Method string
		Params map[string]any
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		t.Error(err)
		w.WriteHeader(400)
		return
	}
	if r.Method != http.MethodPost || r.URL.RawQuery != "" || r.URL.Path != "/"+request.Method {
		t.Error("method or transport violated")
	}
	if strings.HasPrefix(request.Method, "private/") != (r.Header.Get("Authorization") == "Bearer fixture-token") {
		t.Error("wrong token destination")
	}
	var result any
	switch request.Method {
	case "public/get_time":
		result = p.now.UnixMilli()
	case "public/auth":
		trade := "trade:read"
		if strings.Contains(fmt.Sprint(request.Params["scope"]), "trade:read_write") {
			trade = "trade:read_write"
		}
		scope := "account:read " + trade + " wallet:none"
		if p.badScope {
			scope += " mainaccount"
		}
		result = map[string]string{"access_token": "fixture-token", "token_type": "bearer", "scope": scope}
		if request.Params["grant_type"] != "client_signature" || request.Params["signature"] == nil {
			t.Error("missing read/write scope request signature")
		}
	case "private/get_account_summary":
		result = map[string]any{"id": accountID, "type": "subaccount", "currency": "USDC"}
	case "public/get_instrument":
		result = map[string]any{"instrument_name": testInstrument, "kind": "option", "option_type": "put", "instrument_type": "linear", "price_index": "btc_usdc", "base_currency": "BTC", "quote_currency": "USDC", "settlement_currency": "USDC", "is_active": true, "expiration_timestamp": p.expiry.UnixMilli(), "contract_size": 1, "min_trade_amount": 0.01, "strike": 90000, "tick_size": 5, "tick_size_steps": []any{}}
	case "public/get_order_book":
		result = map[string]any{"instrument_name": testInstrument, "state": "open", "timestamp": p.now.UnixMilli(), "bids": [][]float64{{1190, 1}}, "asks": [][]float64{{1200, 1}}}
	case "private/get_open_orders", "private/get_positions":
		result = []any{}
	case "private/buy":
		p.buyCount++
		if p.receipt == nil || p.receipt.Label != request.Params["label"] {
			t.Error("order sent before intent persistence")
		}
		if request.Params["instrument_name"] != testInstrument || request.Params["type"] != "limit" || request.Params["time_in_force"] != "good_til_cancelled" || request.Params["post_only"] != true {
			t.Error("submission escaped limit-only policy")
		}
		p.label = fmt.Sprint(request.Params["label"])
		p.state = "open"
		if p.timeoutBuy {
			w.WriteHeader(http.StatusGatewayTimeout)
			return
		}
		result = map[string]probeOrder{"order": p.order()}
	case "private/get_order_state_by_label":
		if request.Params["label"] != p.label {
			t.Error("incorrect order lookup label")
		}
		result = []probeOrder{p.order()}
	case "private/get_order_state":
		if request.Params["order_id"] != "TEST-1" {
			t.Error("incorrect order lookup ID")
		}
		result = p.order()
	case "private/cancel":
		p.cancelCount++
		if request.Params["order_id"] != "TEST-1" {
			t.Error("unowned order cancellation")
		}
		if !p.cancelAckOnly {
			p.state = "cancelled"
		}
		ack := p.order()
		ack.State = "cancelled"
		result = ack
	case "private/get_user_trades_by_order":
		result = []any{}
		if p.filled != "0" {
			result = []any{map[string]any{"trade_id": "TEST-FILL", "order_id": "TEST-1", "instrument_name": testInstrument, "direction": "buy", "amount": p.filled, "price": 1195, "fee": 0.1, "fee_currency": "USDC"}}
		}
	case "private/get_transaction_log":
		logs := []any{}
		if p.walletEvidence {
			logs = append(logs, map[string]any{"id": 12, "user_id": accountID, "instrument_name": testInstrument, "type": "delivery", "currency": "USDC", "timestamp": p.expiry.UnixMilli(), "position": 0, "balance": 110, "cashflow": 10, "commission": 0, "change": 10})
		}
		result = map[string]any{"logs": logs, "continuation": nil}
	case "private/get_settlement_history_by_instrument":
		result = map[string]any{"settlements": []any{map[string]any{"instrument_name": testInstrument, "type": "delivery", "timestamp": p.expiry.UnixMilli(), "index_price": 88000, "position": p.filled}}}
	default:
		t.Errorf("unexpected endpoint %s", request.Method)
		w.WriteHeader(404)
		return
	}
	if err := json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "testnet": !p.badEnvironment, "result": result}); err != nil {
		t.Error(err)
	}
}

func (p *probeFixture) order() probeOrder {
	return probeOrder{ID: "TEST-1", Label: p.label, Instrument: testInstrument, State: p.state, Side: "buy", Type: "limit", Amount: "0.01", Filled: p.filled, Price: "1195"}
}

func (p *probeFixture) input(g config.OptionProtectionGroup) Input {
	return Input{Action: Submit, Instrument: testInstrument, QuantitySat: 1_000_000, LimitMicros: 1_195_000_000, Group: g,
		StorePlan: func(plan Plan) error {
			p.mu.Lock()
			defer p.mu.Unlock()
			if p.receipt != nil {
				return errors.New("already stored")
			}
			p.receipt = &plan
			return nil
		}}
}

func TestProbePreflightUsesReadScopeAndNeverWrites(t *testing.T) {
	for _, tc := range []struct {
		name, status string
		withOrder    bool
	}{
		{"account", "testnet_account_verified", false},
		{"order", "testnet_order_preflight_verified", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, c, g := fixture(t)
			in := Input{Group: g, Action: Preflight}
			if tc.withOrder {
				in = p.input(g)
				in.Action, in.StorePlan = Preflight, nil
			}
			out, err := c.run(t.Context(), Credentials{"fixture", "fixture"}, in)
			if err != nil || out.Status != tc.status || c.allowWrite || out.Plan != nil || (out.Preflight != nil) != tc.withOrder || p.receipt != nil || p.buyCount != 0 || p.cancelCount != 0 {
				t.Fatalf("preflight wrote or failed: %+v %v", out, err)
			}
			if tc.withOrder && (out.Preflight.QuantitySat != in.QuantitySat || out.Preflight.MaxCostMicros != maxCost(in.QuantitySat, in.LimitMicros)) {
				t.Fatalf("preflight economics mismatch: %+v", out.Preflight)
			}
		})
	}
}

func TestProbePersistsIntentAndVerifiesCancelByOrderID(t *testing.T) {
	p, c, g := fixture(t)
	creds := Credentials{"fixture", "fixture"}
	out, err := c.run(t.Context(), creds, p.input(g))
	if err != nil || out.Status != "order_open_verified" || p.buyCount != 1 || out.Plan == nil {
		t.Fatalf("open: %+v %v", out, err)
	}
	p.mu.Lock()
	p.filled = "0.005"
	p.cancelAckOnly = true
	p.mu.Unlock()
	cancel := Input{Action: Cancel, Group: g, Plan: out.Plan, OrderID: out.OrderID}
	out, err = c.run(t.Context(), creds, cancel)
	if err == nil || out.TerminalVerified || out.Status != "unknown_reconcile_before_next_action" {
		t.Fatalf("ACK considered terminal: %+v %v", out, err)
	}
	p.mu.Lock()
	p.cancelAckOnly = false
	p.mu.Unlock()
	out, err = c.run(t.Context(), creds, cancel)
	if err != nil || !out.TerminalVerified || out.FilledSat != 500000 || out.CostUSDC != "6.075" || p.buyCount != 1 || p.cancelCount != 2 {
		t.Fatalf("terminal: %+v %v", out, err)
	}
	p.mu.Lock()
	p.now = p.expiry.Add(time.Second)
	p.mu.Unlock()
	out, err = c.run(t.Context(), creds, Input{Action: Settlement, Group: g, Plan: cancel.Plan, OrderID: cancel.OrderID})
	if err != nil || !out.DeliveryObserved || out.WalletSettlementVerified {
		t.Fatalf("delivery claimed wallet evidence: %+v %v", out, err)
	}
	p.mu.Lock()
	p.walletEvidence = true
	p.mu.Unlock()
	out, err = c.run(t.Context(), creds, Input{Action: Settlement, Group: g, Plan: cancel.Plan, OrderID: cancel.OrderID})
	if err != nil || !out.DeliveryObserved || !out.WalletSettlementVerified || out.DeliveryDeltaUSDC != "10" {
		t.Fatalf("unique matching testnet wallet delta not verified: %+v %v", out, err)
	}
}

func TestProbeTimeoutNeverResendsAndRejectsForeignEnvironment(t *testing.T) {
	p, c, g := fixture(t)
	creds := Credentials{"fixture", "fixture"}
	p.timeoutBuy = true
	input := p.input(g)
	out, err := c.run(t.Context(), creds, input)
	if err == nil || out.Plan == nil || out.Status != "unknown_reconcile_before_next_action" {
		t.Fatalf("lost testnet receipt: %+v %v", out, err)
	}
	if _, err := c.run(t.Context(), creds, input); err == nil || p.buyCount != 1 {
		t.Fatal("buy was resent after timeout")
	}
	recovered, err := c.run(t.Context(), creds, Input{Action: Inspect, Group: g, Plan: out.Plan})
	if err != nil || recovered.OrderID != "TEST-1" || p.buyCount != 1 {
		t.Fatalf("read-only inspection failed: %+v %v", recovered, err)
	}
	for _, mode := range []string{"scope", "environment"} {
		t.Run(mode, func(t *testing.T) {
			test, client, group := fixture(t)
			test.badScope = mode == "scope"
			test.badEnvironment = mode == "environment"
			if _, err := client.run(t.Context(), creds, test.input(group)); err == nil || test.buyCount != 0 || test.receipt != nil {
				t.Fatal("invalid endpoint or scope authorized submit")
			}
		})
	}
}
