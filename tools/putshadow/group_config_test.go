package main

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"quantmesh/option/shadow"
)

func TestPutshadowWithGroupExport(t *testing.T) {
	args := []string{"-input", "testdata/btc-spot-configured.json", "-group-config", "testdata/protection-groups.yaml", "-group-id", "btc-shadow-demo"}
	var body bytes.Buffer
	if err := run(t.Context(), args, nil, &body, io.Discard); err != nil {
		t.Fatal(err)
	}
	var report shadow.Report
	if err := json.Unmarshal(body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.GroupPolicy == nil || report.GroupPolicy.ID != "btc-shadow-demo" || len(report.GroupPolicy.Fingerprint) != 64 ||
		report.Purchase.Candidate == nil || report.Purchase.Candidate.MaximumSpend != "24.2" || report.Opening.AvailableBTC == nil || *report.Opening.AvailableBTC != "0.02" {
		t.Fatalf("configured report: %+v", report)
	}
	body.Reset()
	if err := run(t.Context(), append(args, "-format", "markdown"), nil, &body, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body.String(), report.GroupPolicy.Fingerprint) || !strings.Contains(body.String(), "单笔支出上限 25 USDC") {
		t.Fatal(body.String())
	}
	if err := run(t.Context(), args[:4], nil, io.Discard, io.Discard); err == nil {
		t.Fatal("missing group ID accepted")
	}
}
