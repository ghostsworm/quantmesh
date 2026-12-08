package shadow

import (
	"os"
	"strings"
	"testing"

	"quantmesh/config"
)

const configuredFixture = "../../tools/putshadow/testdata/btc-spot-configured.json"
const groupFixture = "../../tools/putshadow/testdata/protection-groups.yaml"

func groupInput(t *testing.T) (string, config.OptionProtectionGroup) {
	t.Helper()
	f, err := os.Open(groupFixture)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	group, err := config.ReadOptionProtectionExport(f, "btc-shadow-demo")
	if err != nil {
		t.Fatal(err)
	}
	input, err := os.ReadFile(configuredFixture)
	if err != nil {
		t.Fatal(err)
	}
	return string(input), group
}

func TestShadowConfiguredPreviewUsesExactLimits(t *testing.T) {
	input, group := groupInput(t)
	for _, tc := range []struct {
		name                         string
		adjust                       func(*config.OptionProtectionGroup)
		opening, purchase, exclusion string
	}{
		{"baseline", nil, "0.02", "candidate_found", ""},
		{"exact satoshi limit", func(g *config.OptionProtectionGroup) { g.Risk.MaxExposureSat = 17_000_001 }, "0.02", "candidate_found", ""},
		{"one micro below candidate", func(g *config.OptionProtectionGroup) { g.Budget.MaxOrderUSDCMicros = 24_199_999 }, "0.02", "no_eligible_candidate", "budget_exceeded"},
		{"exact maximum spend", func(g *config.OptionProtectionGroup) { g.Budget.MaxOrderUSDCMicros = 24_200_000 }, "0.02", "candidate_found", ""},
		{"zero overbuy cap", func(g *config.OptionProtectionGroup) { g.Risk.MaxOverbuySat = 0 }, "0.02", "no_eligible_candidate", "rounded_quantity_exceeds_overbuy_limit"},
		{"higher coverage floor", func(g *config.OptionProtectionGroup) {
			g.Risk.MinCoveragePPM, g.Risk.TargetCoveragePPM = 600_000, 600_000
		}, "0", "no_eligible_candidate", "rounded_quantity_exceeds_overbuy_limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := group
			if tc.adjust != nil {
				tc.adjust(&g)
			}
			r, err := PreviewConfigured(strings.NewReader(input), g)
			if err != nil {
				t.Fatal(err)
			}
			fingerprint, err := config.OptionProtectionFingerprint(g)
			if err != nil {
				t.Fatal(err)
			}
			if r.GroupPolicy == nil || r.GroupPolicy.Fingerprint != fingerprint || value(r.Opening.AvailableBTC) != tc.opening || r.Purchase.ReasonCode != tc.purchase {
				t.Fatalf("opening=%+v purchase=%+v policy=%+v", r.Opening, r.Purchase, r.GroupPolicy)
			}
			if g.Risk.MaxExposureSat == 17_000_001 && r.GroupPolicy.MaxExposureBTC != "0.17000001" {
				t.Fatal("satoshi precision lost")
			}
			if tc.exclusion != "" && (len(r.Purchase.Excluded) != 1 || r.Purchase.Excluded[0].ReasonCode != tc.exclusion) {
				t.Fatalf("exclusions: %+v", r.Purchase.Excluded)
			}
		})
	}
}

func TestShadowConfiguredScopeAndRuleConflicts(t *testing.T) {
	input, group := groupInput(t)
	for _, tc := range []struct {
		name   string
		change func(*config.OptionProtectionGroup)
		source string
		want   string
	}{
		{"paper mode", func(g *config.OptionProtectionGroup) { g.Mode = "paper" }, input, "shadow-mode"},
		{"multi-Bot", func(g *config.OptionProtectionGroup) { g.BotIDs = []string{"demo-grid", "other"} }, input, "exactly one"},
		{"foreign member", func(g *config.OptionProtectionGroup) { g.BotIDs = []string{"other"} }, input, "does not match"},
		{"foreign option account", nil, strings.Replace(input, "deribit:mainnet:123456", "deribit:mainnet:123457", 1), "does not match"},
		{"conflicting ratio", nil, strings.Replace(input, `"planned_exposure_btc": "0.17"`, `"planned_exposure_btc": "0.17", "min_coverage_ratio": "0.1"`, 1), "min_coverage_ratio conflicts"},
		{"conflicting expiry", nil, strings.Replace(input, `"planned_exposure_btc": "0.17"`, `"planned_exposure_btc": "0.17", "protection_cutoff_seconds": 1`, 1), "protection_cutoff_seconds conflicts"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := group
			if tc.change != nil {
				tc.change(&g)
			}
			if _, err := PreviewConfigured(strings.NewReader(tc.source), g); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error=%v, want %s", err, tc.want)
			}
		})
	}
}

func TestShadowConfiguredStillNeedsBudgetAndPlannedExposureEvidence(t *testing.T) {
	input, group := groupInput(t)
	for _, tc := range []struct{ name, source, want string }{
		{"missing budget", strings.SplitN(input, ",\n  \"budget\":", 2)[0] + "\n}", "missing_budget_evidence"},
		{"unknown budget", strings.Replace(input, `"remaining_premium": "25"`, `"remaining_premium": null`, 1), "missing_budget_evidence"},
		{"unknown planned exposure", strings.Replace(input, `"planned_exposure_btc": "0.17"`, `"planned_exposure_btc": null`, 1), "missing_planned_exposure"},
		{"other account budget", strings.Replace(input, `"account_id": "deribit:mainnet:123456", "currency"`, `"account_id": "deribit:mainnet:999", "currency"`, 1), "missing_budget_evidence"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := PreviewConfigured(strings.NewReader(tc.source), group)
			if err != nil || r.Purchase.ReasonCode != tc.want || r.Purchase.Candidate != nil || value(r.Opening.AvailableBTC) != "0.02" {
				t.Fatalf("configuration used as financial evidence: %+v, %v", r, err)
			}
		})
	}
}

func TestShadowConfiguredRejectsOnlineEnvironmentAndCollectorMismatch(t *testing.T) {
	input, group := groupInput(t)
	_, err := PreviewConfiguredWithAccounts(t.Context(), strings.NewReader(input), nil, AccountCollection{Deribit: &DeribitReadCredentials{ExpectedAccountID: 999}}, group)
	if err == nil || !strings.Contains(err.Error(), "read-only Deribit account does not match") {
		t.Fatal(err)
	}
	group.OptionAccount.Environment = "testnet"
	input = strings.ReplaceAll(input, "deribit:mainnet:", "deribit:testnet:")
	if r, err := PreviewConfigured(strings.NewReader(input), group); err != nil || r.GroupPolicy == nil {
		t.Fatalf("offline testnet fixtures must work: %v", err)
	}
	if _, err := PreviewConfiguredWithAccounts(t.Context(), strings.NewReader(input), nil, AccountCollection{}, group); err == nil || !strings.Contains(err.Error(), "environment does not match") {
		t.Fatal(err)
	}
}
