package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"quantmesh/option/paper"
)

const historyFixture = "testdata/history.json"

func TestHistoryReplayCLI(t *testing.T) {
	input, err := os.ReadFile(historyFixture)
	if err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(input))
	args := []string{"-input", "testdata/history-plan.json", "-history", historyFixture, "-history-sha256"}
	if err := run(append(append([]string(nil), args...), strings.Repeat("0", 64)), io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("mismatched history digest accepted: %v", err)
	}
	var out bytes.Buffer
	if err := run(append(args, digest), &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var result output
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.History == nil || result.History.SHA256 != digest || result.History.Quotes != 3 || result.Preflight != nil ||
		result.Stress.Model != paper.HistoryStressModel || !result.Stress.Synthetic || len(result.Stress.Runs) != 3 {
		t.Fatalf("unexpected replay metadata: %+v", result)
	}
	baseline, paused, protected := result.Stress.Runs[0], result.Stress.Runs[1], result.Stress.Runs[2]
	if baseline.GridBuyCount != 3 || paused.GridBuyCount != 0 || protected.GridBuyCount != 0 || protected.CoverageRejected != 3 {
		t.Fatalf("unexpected grid comparison: %+v", result.Stress.Runs)
	}
	if result.Stress.Assumptions.PutPremiumMicros != 61_000_000 || protected.Points[0].PutMarkMicros != 57_000_000 ||
		protected.Points[0].EquityMicros != protected.StartEquityMicros-5_000_000 || protected.PutPayoutMicros != 239_000_000 ||
		protected.Points[3].PutMarkMicros != 0 || protected.Points[3].At == nil {
		t.Fatalf("unexpected premium, mark or net delivery: %+v", protected)
	}
}

func TestHistoryReplayRejectsMissingEvidence(t *testing.T) {
	plan, err := os.Open("testdata/history-plan.json")
	if err != nil {
		t.Fatal(err)
	}
	defer plan.Close()
	spec, err := decodeInput(plan)
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := os.ReadFile(historyFixture)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name   string
		mutate func(*paper.StressHistory)
	}{
		{"gap", func(h *paper.StressHistory) { h.Quotes[1].At = h.Quotes[1].At.Add(time.Second) }},
		{"future quote", func(h *paper.StressHistory) { h.Quotes[0].BookAt = h.Quotes[0].At.Add(time.Second) }},
		{"stale quote", func(h *paper.StressHistory) { h.Quotes[0].BookAt = h.Quotes[0].At.Add(-2 * time.Minute) }},
		{"crossed", func(h *paper.StressHistory) { h.Quotes[0].BidMicros = h.Quotes[0].Asks[0].PriceMicros + 1 }},
		{"thin initial ask", func(h *paper.StressHistory) { h.Quotes[0].Asks = h.Quotes[0].Asks[:1] }},
		{"settlement missing", func(h *paper.StressHistory) { h.Delivery = nil }},
		{"settlement out of sequence", func(h *paper.StressHistory) { h.Delivery.At = h.Delivery.At.Add(time.Second) }},
		{"settlement index missing", func(h *paper.StressHistory) { h.Delivery.IndexCents = 0 }},
		{"minimum above target", func(h *paper.StressHistory) { h.MinimumSat = 2 * spec.PutSat }},
		{"cutoff already reached", func(h *paper.StressHistory) { h.CutoffSec = 2 * int64(len(h.Quotes)) * h.StepSec }},
	} {
		t.Run(test.name, func(t *testing.T) {
			var history paper.StressHistory
			if err := json.Unmarshal(fixture, &history); err != nil {
				t.Fatal(err)
			}
			test.mutate(&history)
			if _, err := paper.HistoricalStress(spec, history); err == nil {
				t.Fatal("invalid history accepted")
			}
		})
	}
}
