package shadow

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

const fixturePath = "../../tools/putshadow/testdata/btc-spot.json"

func fixture(t *testing.T) snapshot {
	t.Helper()
	file, err := os.Open(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input, err := decodeSnapshot(file)
	if err != nil {
		t.Fatal(err)
	}
	return input
}

func exact(text string) amount {
	return amount{Decimal: decimal.RequireFromString(text), present: true}
}

func value(got *string) string {
	if got == nil {
		return "unknown"
	}
	return *got
}

func TestShadowCoverage(t *testing.T) {
	tests := []struct {
		name                                                    string
		edit                                                    func(*snapshot)
		wantProjected, wantProtected, wantCapacity, wantOpening string
	}{
		{"fixture", nil, "0.12", "0.07", "0.02", "within_preview_limits"},
		{"lower position limit", func(s *snapshot) { s.Policy.MaxExposure, s.Policy.PlannedExposure = exact("0.135"), exact("0.135") }, "0.12", "0.07", "0.015", "within_preview_limits"},
		{"spot partial fill less BTC fee", func(s *snapshot) {
			s.Grid.Inventory = exact("0.1079")
			s.Grid.OpenBuys[1].Remaining = exact("0")
		}, "0.1199", "0.07", "0.0201", "within_preview_limits"},
		{"cancel remains pending", func(s *snapshot) { s.Grid.OpenBuys[0].State = "cancel_pending" }, "0.12", "0.07", "0.02", "within_preview_limits"},
		{"unbounded unknown buy", func(s *snapshot) { s.Grid.OpenBuys[1].Remaining = amount{} }, "unknown", "0.07", "unknown", "missing_exposure_evidence"},
		{"duplicate intent", func(s *snapshot) { s.Grid.OpenBuys[1].ID = s.Grid.OpenBuys[0].ID }, "unknown", "0.07", "unknown", "missing_exposure_evidence"},
		{"missing buy list", func(s *snapshot) { s.Grid.OpenBuys = nil }, "unknown", "0.07", "unknown", "missing_exposure_evidence"},
		{"negative inventory", func(s *snapshot) { s.Grid.Inventory = exact("-0.01") }, "unknown", "0.07", "unknown", "missing_exposure_evidence"},
		{"wrong grid owner", func(s *snapshot) { s.Grid.AccountID = "someone-else" }, "unknown", "0.07", "unknown", "missing_exposure_evidence"},
		{"unsupported short", func(s *snapshot) { s.Scope.Direction = "short" }, "unknown", "unknown", "unknown", "unsupported_grid_scope"},
		{"missing put evidence", func(s *snapshot) { s.Puts = nil }, "0.12", "unknown", "unknown", "missing_exposure_evidence"},
		{"known empty puts", func(s *snapshot) { s.Puts.Positions = []putPosition{} }, "0.12", "0", "0", "coverage_below_minimum"},
		{"wrong option owner", func(s *snapshot) { s.Puts.AccountID = "someone-else" }, "0.12", "unknown", "unknown", "missing_exposure_evidence"},
		{"expired put", func(s *snapshot) { s.Puts.Positions[0].Spec.Expiry = s.EvaluatedAt }, "0.12", "0", "0", "coverage_below_minimum"},
		{"at protection cutoff", func(s *snapshot) {
			s.Puts.Positions[0].Spec.Expiry = s.EvaluatedAt.Add(time.Duration(s.Policy.ProtectionCutoff) * time.Second)
		}, "0.12", "0", "0", "coverage_below_minimum"},
		{"unrelated underlying", func(s *snapshot) { s.Puts.Positions[0].Spec.Underlying = "ETH" }, "0.12", "0", "0", "coverage_below_minimum"},
		{"stale puts", func(s *snapshot) { s.Puts.Evidence.At = s.EvaluatedAt.Add(-time.Hour) }, "0.12", "unknown", "unknown", "missing_exposure_evidence"},
		{"future evidence", func(s *snapshot) { s.Grid.Evidence.At = s.EvaluatedAt.Add(time.Second) }, "unknown", "0.07", "unknown", "missing_exposure_evidence"},
		{"unknown reserved sell", func(s *snapshot) { s.Puts.Positions[0].ReservedSell = amount{} }, "0.12", "unknown", "unknown", "missing_exposure_evidence"},
		{"unverified short put", func(s *snapshot) { s.Puts.Positions[0].Net = exact("-1") }, "0.12", "unknown", "unknown", "missing_exposure_evidence"},
		{"minimum equals actual coverage", func(s *snapshot) { s.Puts.Positions[0].Net = exact("7") }, "0.12", "0.06", "0", "no_opening_capacity"},
		{"conflicting multiplier for held instrument", func(s *snapshot) {
			s.Market.Candidates[0].Spec = s.Puts.Positions[0].Spec
			s.Market.Candidates[0].Spec.Multiplier = exact("0.1")
		}, "0.12", "unknown", "unknown", "missing_exposure_evidence"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := fixture(t)
			if tt.edit != nil {
				tt.edit(&input)
			}
			report := evaluate(input)
			got := []string{value(report.Projected), value(report.Protected), value(report.Opening.AvailableBTC), report.Opening.ReasonCode}
			want := []string{tt.wantProjected, tt.wantProtected, tt.wantCapacity, tt.wantOpening}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("projected, covered, capacity, reason = %v, want %v", got, want)
			}
		})
	}
}

func TestShadowPurchase(t *testing.T) {
	tests := []struct {
		name                     string
		edit                     func(*snapshot)
		status, reason, excluded string
	}{
		{"best ask does not set maximum spend", nil, "candidate", "candidate_found", ""},
		{"exact budget boundary", func(s *snapshot) { s.Budget.Remaining = exact("24.2") }, "candidate", "candidate_found", ""},
		{"maximum exceeds budget", func(s *snapshot) { s.Budget.Remaining = exact("24.199999999999") }, "blocked", "no_eligible_candidate", "budget_exceeded"},
		{"cash is binding", func(s *snapshot) { s.Budget.Cash = exact("24") }, "blocked", "no_eligible_candidate", "budget_exceeded"},
		{"budget exhausted", func(s *snapshot) { s.Budget.Cash = exact("0") }, "blocked", "budget_exhausted", ""},
		{"wrong currency not converted", func(s *snapshot) { s.Budget.Currency = "USDT" }, "unknown", "missing_budget_evidence", ""},
		{"unknown fees", func(s *snapshot) { s.Market.Candidates[0].FeeCap = amount{} }, "unknown", "no_verified_candidate", "unverified_quote"},
		{"price cap", func(s *snapshot) { s.Policy.MaxPrice = exact("1199") }, "blocked", "no_eligible_candidate", "price_limit"},
		{"insufficient depth", func(s *snapshot) { s.Market.Candidates[0].Asks = s.Market.Candidates[0].Asks[:1] }, "blocked", "no_eligible_candidate", "insufficient_ask_depth"},
		{"ask price ladder must ascend", func(s *snapshot) { s.Market.Candidates[0].Asks[1].Price = exact("990") }, "unknown", "no_verified_candidate", "unverified_quote"},
		{"rounded overbuy", func(s *snapshot) { s.Policy.MaxOverbuy = exact("0.004999999999") }, "blocked", "no_eligible_candidate", "rounded_quantity_exceeds_overbuy_limit"},
		{"quote expires", func(s *snapshot) { s.Market.Candidates[0].At = s.EvaluatedAt.Add(-time.Minute - time.Second) }, "unknown", "no_verified_candidate", "stale_or_future_quote"},
		{"market missing", func(s *snapshot) { s.Market = nil }, "unknown", "missing_market_evidence", ""},
		{"market catalog empty", func(s *snapshot) { s.Market.Candidates = []quotedPut{} }, "blocked", "no_eligible_candidate", ""},
		{"target already met even without a quote", func(s *snapshot) { s.Policy.PlannedExposure, s.Market = exact("0.14"), nil }, "not_needed", "target_coverage_met", ""},
		{"settlement mismatch", func(s *snapshot) { s.Market.Candidates[0].Spec.Settlement = "BTC" }, "blocked", "no_eligible_candidate", "unsupported_contract"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := fixture(t)
			if tt.edit != nil {
				tt.edit(&input)
			}
			report := evaluate(input)
			decision := report.Purchase
			if decision.Status != tt.status || decision.ReasonCode != tt.reason {
				t.Fatalf("purchase = %+v, want %s/%s", decision, tt.status, tt.reason)
			}
			if value(report.Opening.AvailableBTC) != "0.02" {
				t.Fatalf("purchase affected current capacity: %+v", report.Opening)
			}
			if decision.Status == "candidate" {
				c := decision.Candidate
				if c == nil || c.Contracts != "2" || c.CoverageBTC != "0.02" || c.EstimatedPremium != "22" || c.FeeUpperBound != "0.2" || c.MaximumSpend != "24.2" {
					t.Fatalf("unexpected candidate: %+v", c)
				}
			} else if decision.Candidate != nil {
				t.Fatalf("unexpected actionable candidate: %+v", decision.Candidate)
			}
			if tt.excluded != "" && (len(decision.Excluded) != 1 || decision.Excluded[0].ReasonCode != tt.excluded) {
				t.Fatalf("exclusions = %+v, want %s", decision.Excluded, tt.excluded)
			}
		})
	}
}

func TestShadowZeroExposure(t *testing.T) {
	s := fixture(t)
	s.Grid.Inventory, s.Grid.OpenBuys = exact("0"), []openBuy{}
	s.Puts.Positions = []putPosition{}
	s.Policy.PlannedExposure = exact("0")
	report := evaluate(s)
	if value(report.Projected) != "0" || report.Coverage != nil || value(report.Opening.AvailableBTC) != "0" || report.Purchase.Status != decisionNotNeeded {
		t.Fatalf("unexpected zero-exposure report: %+v", report)
	}
}

func TestShadowDeterministicRanking(t *testing.T) {
	s := fixture(t)
	quote := s.Market.Candidates[0]
	quote.Spec.Instrument = "ALTERNATE-PUT"
	s.Market.Candidates = append(s.Market.Candidates, quote)
	first, err := json.Marshal(evaluate(s))
	if err != nil {
		t.Fatal(err)
	}
	s.Market.Candidates[0], s.Market.Candidates[1] = s.Market.Candidates[1], s.Market.Candidates[0]
	second, err := json.Marshal(evaluate(s))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) || !bytes.Contains(first, []byte(`"instrument":"ALTERNATE-PUT"`)) {
		t.Fatalf("candidate ordering is unstable\n%s\n%s", first, second)
	}
}

func TestShadowRejectsMalformedSnapshots(t *testing.T) {
	good, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]string{
		"unsupported version": strings.Replace(string(good), `"schema_version": 1`, `"schema_version": 2`, 1),
		"raw float":           strings.Replace(string(good), `"inventory_btc": "0.10"`, `"inventory_btc": 0.10`, 1),
		"scientific notation": strings.Replace(string(good), `"inventory_btc": "0.10"`, `"inventory_btc": "1e-1"`, 1),
		"trailing data":       string(good) + `{}`,
		"unknown field":       strings.Replace(string(good), `"schema_version": 1`, `"schema_version": 1, "extra": true`, 1),
		"oversized":           strings.Repeat(" ", maxInputBytes+1),
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Preview(strings.NewReader(input)); err == nil {
				t.Fatal("expected malformed snapshot to fail")
			}
		})
	}
}
