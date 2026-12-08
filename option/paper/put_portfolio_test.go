package paper

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"quantmesh/config"
)

func portfolioFixture(t *testing.T) (*Ledger, Seed, config.OptionProtectionGroup, string) {
	t.Helper()
	f, err := os.Open("../../tools/putpaper/testdata/protection-groups.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	g, err := config.ReadOptionProtectionExport(f, "sim-btc-grid")
	if err != nil {
		t.Fatal(err)
	}
	g.Risk.TargetCoveragePPM = 500000
	s := Seed{GroupID: g.ID, At: time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC), Inventory: map[string]int64{"grid-a": 10_000_000, "grid-b": 0}, PutWalletMicros: number(120_000_000)}
	// Use a bounded quote price so the fully covered demo stays within budget.
	g.Risk.MaxLimitUSDCMicrosPerBTC = 2_000_000_000
	db := filepath.Join(t.TempDir(), "portfolio"+fileSuffix)
	l, err := OpenPortfolio(t.Context(), db, g.ID, &s, g)
	if err != nil {
		t.Fatal(err)
	}
	return l, s, g, db
}

func putEvent(at time.Time, id string, p PutEvent) Event {
	return Event{ID: id, At: at, Kind: putTransition, Put: &p}
}

func optionQuote(at, expiry time.Time, id string, qty int64) PutQuote {
	return PutQuote{Instrument: id, At: at, Expiry: expiry, StrikeCents: 9_000_000, StepSat: 1, MinSat: 1, BidMicros: 392_000_000, FeeCapMicros: 10_000_000,
		Asks: []PutAsk{{PriceMicros: 400_000_000, QuantitySat: qty}}}
}

func TestPaperPutUnknownRetainsWalletAndNoDuplicateTrade(t *testing.T) {
	l, s, g, path := portfolioFixture(t)
	at := s.At
	exp := at.Add(10 * 24 * time.Hour)
	quote := optionQuote(at, exp, "DEMO-P", 5_000_000)
	if r := mustApply(t, l, putEvent(at, "plan", PutEvent{Action: putPlan, OrderID: "order", Quotes: []PutQuote{quote}})); r.Result != "put_limit_reserved" || r.AvailableSat != 0 {
		t.Fatal(r)
	}
	partial := optionQuote(at, exp, "DEMO-P", 2_000_000)
	if r := mustApply(t, l, putEvent(at, "match", PutEvent{Action: putMatch, OrderID: "order", Quotes: []PutQuote{partial}})); r.Result != "put_partially_matched" {
		t.Fatal(r)
	}
	if r := mustApply(t, l, putEvent(at, "reused-quote", PutEvent{Action: putMatch, OrderID: "order", Quotes: []PutQuote{partial}})); r.Result != "put_quote_already_used" {
		t.Fatal(r)
	}
	mustApply(t, l, putEvent(at, "unknown", PutEvent{Action: putUnknown, OrderID: "order"}))
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	l, err := OpenPortfolio(t.Context(), path, g.ID, nil, g)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	v := mustSnapshot(t, l)
	if v.Protection.CoveredSat != 2_000_000 || v.PutPortfolio.Orders["order"].ReservedMicros != 12_300_000 || v.PutPortfolio.CashMicros != 111_800_000 {
		t.Fatalf("partial/unknown state lost: %+v", v.PutPortfolio)
	}
	// The outstanding reservation survives clock advance across the rolling window.
	later := at.Add(time.Duration(g.Budget.RollingWindowSec+1) * time.Second)
	if r := mustApply(t, l, putEvent(later, "not-again", PutEvent{Action: putPlan, OrderID: "other", Quotes: []PutQuote{quote}})); r.Result != "put_evidence_unverified" {
		t.Fatal(r)
	}
	if v := mustSnapshot(t, l); v.PutPortfolio.Orders["order"].ReservedMicros != 12_300_000 {
		t.Fatal("reservation released before terminal reconciliation")
	}
	if _, err := l.Apply(t.Context(), putEvent(later, "cancel", PutEvent{Action: putCancel, OrderID: "order", CumulativeSat: number(0)})); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if r := mustApply(t, l, putEvent(later, "cancel", PutEvent{Action: putCancel, OrderID: "order", CumulativeSat: number(2_000_000)})); r.Result != "put_applied" {
		t.Fatal(r)
	}
}

func TestPaperPutLateFillAfterExpiryStillReconciles(t *testing.T) {
	l, s, _, _ := portfolioFixture(t)
	defer l.Close()
	exp := s.At.Add(10 * 24 * time.Hour)
	quote := optionQuote(s.At, exp, "P-LATE", 5_000_000)
	mustApply(t, l, putEvent(s.At, "reserve", PutEvent{Action: putPlan, OrderID: "late", Quotes: []PutQuote{quote}}))
	mustApply(t, l, putEvent(s.At, "unknown-ack", PutEvent{Action: putUnknown, OrderID: "late"}))
	executed := s.At.Add(time.Second)
	fill := putEvent(exp, "late-report", PutEvent{Action: putFill, OrderID: "late", TradeID: "actual-trade", QuantitySat: 5_000_000,
		PriceMicros: 400_000_000, FeeMicros: number(0), ExecutedAt: &executed})
	mustApply(t, l, fill)
	v := mustSnapshot(t, l)
	if v.AvailableSat != 0 || !v.PutPortfolio.Spends["actual-trade"].At.Equal(executed) || v.PutPortfolio.Orders["late"].ReservedMicros != 0 {
		t.Fatal("late fill gave stale coverage or was posted to the wrong window")
	}
	if r := mustApply(t, l, putEvent(exp, "settle-late", PutEvent{Action: putSettle, Instrument: "P-LATE", SettlementCents: number(9_000_000)})); r.Result != "put_settled" {
		t.Fatal(r)
	}
}

func TestPaperPutReduceOnlyPreservesSharedCoverageAndGrossSpend(t *testing.T) {
	l, s, _, _ := portfolioFixture(t)
	defer l.Close()
	at := s.At
	quote := optionQuote(at, at.Add(10*24*time.Hour), "P", 6_000_000)
	mustApply(t, l, putEvent(at, "plan", PutEvent{Action: putPlan, OrderID: "o", Quotes: []PutQuote{quote}, PlannedSat: 12_000_000}))
	mustApply(t, l, putEvent(at, "match", PutEvent{Action: putMatch, OrderID: "o", Quotes: []PutQuote{quote}}))
	mustApply(t, l, purchase(at, "b-buy", "grid-b", "b-order", 1_000_000))
	sell := PutEvent{Action: putReduce, Instrument: "P", TradeID: "sale", QuantitySat: 500_001, PriceMicros: 420_000_000, FeeMicros: number(0)}
	if r := mustApply(t, l, putEvent(at, "too-much", sell)); r.Result != "put_reduce_would_uncover_grid" {
		t.Fatal(r)
	}
	sell.QuantitySat = 500_000
	if r := mustApply(t, l, putEvent(at, "surplus", sell)); r.Result != "put_surplus_reduced" {
		t.Fatal(r)
	}
	v := mustSnapshot(t, l)
	if v.Protection.CoveredSat != 5_500_000 || v.PendingSat != 1_000_000 || v.AvailableSat != 0 || v.PutPortfolio.CashMicros != 97_500_000 || len(v.PutPortfolio.Spends) != 1 {
		t.Fatalf("unexpected reduced portfolio: %+v", v.PutPortfolio)
	}
	if _, err := l.Apply(t.Context(), putEvent(at, "duplicate-sale", sell)); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
}

func TestPaperPutSuccessfulRenewalKeepsCoverage(t *testing.T) {
	l, s, _, _ := portfolioFixture(t)
	defer l.Close()
	at := s.At
	exp := at.Add(10 * 24 * time.Hour)
	old := optionQuote(at, exp, "OLD", 5_000_000)
	mustApply(t, l, putEvent(at, "first", PutEvent{Action: putPlan, OrderID: "o1", Quotes: []PutQuote{old}}))
	mustApply(t, l, putEvent(at, "fill-first", PutEvent{Action: putMatch, OrderID: "o1", Quotes: []PutQuote{old}}))
	renew := exp.Add(-48 * time.Hour)
	mustApply(t, l, putEvent(renew, "reconcile-before-renewal", PutEvent{Action: putReconcile, ObservedLots: map[string]int64{"OLD": 5_000_000}}))
	fresh := optionQuote(renew, exp.Add(20*24*time.Hour), "NEW", 5_050_000)
	if r := mustApply(t, l, putEvent(renew, "renew", PutEvent{Action: putPlan, OrderID: "o2", Quotes: []PutQuote{fresh}, PlannedSat: 10_100_000})); r.Result != "put_limit_reserved" {
		t.Fatal(r)
	}
	mustApply(t, l, putEvent(renew, "fill-new", PutEvent{Action: putMatch, OrderID: "o2", Quotes: []PutQuote{fresh}}))
	cutoff := exp.Add(-24 * time.Hour)
	mustApply(t, l, putEvent(cutoff, "proof", PutEvent{Action: putReconcile, ObservedLots: map[string]int64{"OLD": 5_000_000, "NEW": 5_050_000}}))
	if r := mustApply(t, l, purchase(cutoff, "shared", "grid-b", "b", 100_000)); r.Result != "applied" {
		t.Fatal(r)
	}
	v := mustSnapshot(t, l)
	if v.Protection.CoveredSat != 5_050_000 || v.PutPortfolio.Holdings["OLD"].Settlement != nil {
		t.Fatal("old contract was double counted or sold early")
	}
	if r := mustApply(t, l, purchase(cutoff, "overshoot", "grid-a", "a", 1)); r.Result != "insufficient_opening_capacity" {
		t.Fatal(r)
	}
}

func TestPaperPutRenewalAndSettlementKeepSpotEvidence(t *testing.T) {
	l, s, _, _ := portfolioFixture(t)
	defer l.Close()
	at := s.At
	exp := at.Add(10 * 24 * time.Hour)
	quote := optionQuote(at, exp, "OLD-P", 5_100_000)
	mustApply(t, l, putEvent(at, "plan", PutEvent{Action: putPlan, OrderID: "old", Quotes: []PutQuote{quote}, PlannedSat: 10_200_000}))
	mustApply(t, l, putEvent(at, "match", PutEvent{Action: putMatch, OrderID: "old", Quotes: []PutQuote{quote}}))
	mustApply(t, l, purchase(at, "grid-buy", "grid-b", "grid", 200_000))
	renew := exp.Add(-48 * time.Hour)
	mustApply(t, l, putEvent(renew, "reconcile", PutEvent{Action: putReconcile, ObservedLots: map[string]int64{"OLD-P": 5_100_000}}))
	newQuote := optionQuote(renew, exp.Add(20*24*time.Hour), "NEW-P", 5_100_000)
	if r := mustApply(t, l, putEvent(renew, "renew", PutEvent{Action: putPlan, OrderID: "new", Quotes: []PutQuote{newQuote}})); r.Result != "put_limit_reserved" {
		t.Fatal(r)
	}
	// Protection closes exactly at the cutoff and does not pretend pending Put or spot orders filled/cancelled.
	cutoff := exp.Add(-24 * time.Hour)
	mustApply(t, l, event(cutoff, "cutoff", tick))
	v := mustSnapshot(t, l)
	if v.Orders["grid"].Status != cancelPending || v.PendingSat != 200_000 || v.AvailableSat != 0 {
		t.Fatalf("insecure cutoff: %+v", v)
	}
	settle := putEvent(exp, "settle", PutEvent{Action: putSettle, Instrument: "OLD-P", SettlementCents: number(8_000_000)})
	mustApply(t, l, settle)
	if r := mustApply(t, l, settle); !r.Replayed {
		t.Fatal("settlement was not idempotent")
	}
	v = mustSnapshot(t, l)
	if v.PutPortfolio.Holdings["OLD-P"].Settlement.PayoutMicros != 510_000_000 || v.PutPortfolio.CashMicros != 609_090_000 {
		t.Fatalf("wrong settlement wallet: %+v", v.PutPortfolio)
	}
	mustApply(t, l, putEvent(exp, "drift", PutEvent{Action: putReconcile, ObservedLots: map[string]int64{"foreign-P": 1}}))
	if !mustSnapshot(t, l).PutPortfolio.Drift {
		t.Fatal("unproved lot did not latch drift")
	}
}
