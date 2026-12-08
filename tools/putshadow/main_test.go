package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"

	"quantmesh/option/shadow"
)

const demoSnapshot = "testdata/btc-spot.json"

func TestPutshadowDemoFormats(t *testing.T) {
	var jsonOutput, mdOutput bytes.Buffer
	if err := run(t.Context(), []string{"-input", demoSnapshot}, nil, &jsonOutput, io.Discard); err != nil {
		t.Fatal(err)
	}
	var report shadow.Report
	if err := json.Unmarshal(jsonOutput.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Mode != "shadow" || report.Opening.AvailableBTC == nil || *report.Opening.AvailableBTC != "0.02" || report.Purchase.Candidate == nil {
		t.Fatalf("unexpected demo report: %+v", report)
	}
	snapshot, err := os.ReadFile(demoSnapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"-input", "-", "-format", "markdown"}, bytes.NewReader(snapshot), &mdOutput, io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, result := range []string{
		"拟允许新增（BTC） | " + *report.Opening.AvailableBTC,
		report.Purchase.Candidate.Instrument,
		"最高支出 " + report.Purchase.Candidate.MaximumSpend + " USDC",
	} {
		if !strings.Contains(mdOutput.String(), result) {
			t.Errorf("Markdown missing %q\n%s", result, mdOutput.String())
		}
	}
}

func TestPutshadowInputErrors(t *testing.T) {
	for _, tt := range []struct {
		name  string
		args  []string
		input string
	}{
		{"missing path", nil, ""},
		{"invalid format", []string{"-input", "-", "-format", "csv"}, ""},
		{"malformed JSON", []string{"-input", "-"}, "{"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			if err := run(t.Context(), tt.args, strings.NewReader(tt.input), &output, io.Discard); err == nil || output.Len() != 0 {
				t.Fatalf("invalid command returned output %q and err %v", output.String(), err)
			}
		})
	}
}
