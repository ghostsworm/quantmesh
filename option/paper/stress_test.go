package paper

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestPaperStressThreeVariantsAndSinglePremium(t *testing.T) {
	data, err := os.ReadFile("../../tools/putstress/testdata/btc.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec StressSpec
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	report, err := StandardStress(spec)
	if err != nil || !report.Synthetic || len(report.Runs) != 15 {
		t.Fatalf("stress=%+v err=%v", report, err)
	}
	byPath := map[string]map[string]StressRun{}
	for _, r := range report.Runs {
		if byPath[r.Path] == nil {
			byPath[r.Path] = map[string]StressRun{}
		}
		byPath[r.Path][r.Strategy] = r
		if r.StartEquityMicros != 17_000_000_000 {
			t.Fatal("starting equity differs across variants")
		}
		if r.Strategy == stressPaused && r.GridBuyCount != 0 {
			t.Fatal("paused variant opened")
		}
		if r.Strategy == stressProtected && r.Points[0].EquityMicros != r.StartEquityMicros-spec.PutFeeMicros {
			t.Fatal("initial premium double-debited")
		}
	}
	down := byPath["down_30"][stressProtected]
	if down.PutPayoutMicros != 1_200_000_000 || down.CoverageRejected == 0 || down.Points[len(down.Points)-1].PutMarkMicros != 0 {
		t.Fatalf("unexpected down30: %+v", down)
	}
	if byPath["drop_rebound"][stressPaused].GridSellCount == 0 || byPath["drop_rebound"][stressProtected].PutPayoutMicros != 0 {
		t.Fatal("rebound could not reduce or OTM Put paid out")
	}
	l, _, cfg, _ := portfolioFixture(t)
	defer l.Close()
	preflight := CheckPutReadiness(cfg, report)
	if preflight.LiveOrdersAllowed || preflight.Status != "blocked" || !slices.Contains(preflight.Blockers, "independent_live_authorization_required") {
		t.Fatal("synthetic report became live permission")
	}
}
