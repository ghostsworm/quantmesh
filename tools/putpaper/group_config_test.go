package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"quantmesh/config"
	"quantmesh/option/paper"
)

const configuredFixture = "testdata/admission-configured.json"
const protectionFixture = "testdata/protection-groups.yaml"

func TestPutpaperConfiguredScenarioAndResume(t *testing.T) {
	db := filepath.Join(t.TempDir(), "configured.putpaper.sqlite")
	pathArgs := []string{"-db", db, "-input", configuredFixture}
	var output bytes.Buffer
	if err := run(t.Context(), append(pathArgs, "-group-config", protectionFixture), nil, &output, io.Discard); err != nil {
		t.Fatal(err)
	}
	var value report
	if err := json.Unmarshal(output.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	if value.Snapshot.PolicyFingerprint == "" || value.Snapshot.MinimumCoveragePPM != 500_000 || value.Snapshot.MaxExposureSat != 20_000_000 ||
		len(value.Receipts) != 2 || value.Receipts[0].Result != "applied" || value.Receipts[1].Result != "insufficient_opening_capacity" || value.Snapshot.AvailableSat != 0 {
		t.Fatalf("unexpected admission output: %+v", value)
	}
	originalFingerprint := value.Snapshot.PolicyFingerprint
	f, err := os.Open(protectionFixture)
	if err != nil {
		t.Fatal(err)
	}
	group, err := config.ReadOptionProtectionExport(f, "sim-btc-grid")
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	group.BotIDs[0], group.BotIDs[1] = group.BotIDs[1], group.BotIDs[0]
	converted, err := json.Marshal(map[string][]config.OptionProtectionGroup{"option_protection_groups": {group}})
	if err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(t.TempDir(), "groups.json")
	if err := os.WriteFile(configPath, converted, 0600); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	continuation := strings.NewReader(`{"schema_version":1,"group_id":"sim-btc-grid","events":[]}`)
	if err := run(t.Context(), []string{"-db", db, "-input", "-", "-group-config", configPath}, continuation, &output, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(output.Bytes(), &value); err != nil || value.Snapshot.PolicyFingerprint != originalFingerprint || value.Snapshot.PendingSat != 4_000_000 {
		t.Fatalf("changed format/order broke resume: %v %+v", err, value.Snapshot)
	}
	if err := run(t.Context(), pathArgs, nil, io.Discard, io.Discard); !errors.Is(err, paper.ErrConflict) {
		t.Fatalf("missing policy was not rejected: %v", err)
	}
	group.Budget.MaxOrderUSDCMicros--
	if l, err := paper.OpenConfigured(t.Context(), db, group.ID, nil, group); !errors.Is(err, paper.ErrConflict) {
		if l != nil {
			_ = l.Close()
		}
		t.Fatalf("changed policy was not rejected: %v", err)
	}
}

func TestPutpaperRejectsInvalidGroupDocuments(t *testing.T) {
	fixture, err := os.ReadFile(protectionFixture)
	if err != nil {
		t.Fatal(err)
	}
	raw := string(fixture)
	for _, tc := range []struct{ name, source, id string }{
		{"full config", "exchanges: {}\n" + raw, "sim-btc-grid"},
		{"missing group", raw, "other"},
		{"second document", raw + "\n---\noption_protection_groups: []\n", "sim-btc-grid"},
		{"duplicate field", strings.Replace(raw, "    mode: paper", "    mode: shadow\n    mode: paper", 1), "sim-btc-grid"},
		{"noninteger amount", strings.Replace(raw, "subaccount_id: 123456", "subaccount_id: 123456.0", 1), "sim-btc-grid"},
		{"unknown nested field", strings.Replace(raw, "      venue: deribit", "      venue: deribit\n      unknown_field: value", 1), "sim-btc-grid"},
		{"duplicate members", strings.Replace(raw, "[grid-a, grid-b]", "[grid-a, grid-a]", 1), "sim-btc-grid"},
		{"empty list", "option_protection_groups: []", "sim-btc-grid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := config.ReadOptionProtectionExport(strings.NewReader(tc.source), tc.id); err == nil {
				t.Fatal("invalid protection export accepted")
			}
		})
	}
}

func TestPutpaperPolicyBindingRejectsMismatchedSeedsAndMode(t *testing.T) {
	configFile, err := os.Open(protectionFixture)
	if err != nil {
		t.Fatal(err)
	}
	defer configFile.Close()
	group, err := config.ReadOptionProtectionExport(configFile, "sim-btc-grid")
	if err != nil {
		t.Fatal(err)
	}
	scenarioFile, err := os.Open(configuredFixture)
	if err != nil {
		t.Fatal(err)
	}
	defer scenarioFile.Close()
	plan, err := decode(scenarioFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		edit func(*paper.Seed, *config.OptionProtectionGroup)
	}{
		{"shadow cannot execute paper", func(_ *paper.Seed, g *config.OptionProtectionGroup) { g.Mode = "shadow" }},
		{"missing zero inventory member", func(s *paper.Seed, _ *config.OptionProtectionGroup) { delete(s.Inventory, "grid-b") }},
		{"wrong member", func(s *paper.Seed, _ *config.OptionProtectionGroup) {
			delete(s.Inventory, "grid-a")
			s.Inventory["other"] = 1
		}},
		{"override min coverage", func(s *paper.Seed, _ *config.OptionProtectionGroup) { s.MinimumCoveragePPM = 1 }},
		{"override max exposure", func(s *paper.Seed, _ *config.OptionProtectionGroup) { s.MaxExposureSat = 1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, g := *plan.Seed, group
			s.Inventory = map[string]int64{"grid-a": 10_000_000, "grid-b": 0}
			tc.edit(&s, &g)
			db := filepath.Join(t.TempDir(), "refused.putpaper.sqlite")
			if l, err := paper.OpenConfigured(t.Context(), db, plan.GroupID, &s, g); !errors.Is(err, paper.ErrConflict) {
				if l != nil {
					_ = l.Close()
				}
				t.Fatalf("incompatible seed accepted: %v", err)
			}
			if _, err := os.Stat(db); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("database created for invalid seed")
			}
		})
	}
	legacy := filepath.Join(t.TempDir(), "legacy.putpaper.sqlite")
	unbound := *plan.Seed
	unbound.MinimumCoveragePPM, unbound.MaxExposureSat = 500_000, 20_000_000
	l, err := paper.Open(t.Context(), legacy, plan.GroupID, &unbound)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if configured, err := paper.OpenConfigured(t.Context(), legacy, plan.GroupID, nil, group); !errors.Is(err, paper.ErrConflict) {
		if configured != nil {
			_ = configured.Close()
		}
		t.Fatalf("existing seed-only DB was silently bound: %v", err)
	}
}
