package web

import (
	"errors"
	"net/http"
	"testing"

	"quantmesh/config"
)

type putGridLifecycleProvider struct {
	BotManagerProvider
	managed bool
	entered int
}

func (p *putGridLifecycleProvider) WithBotStrategyConfigurationLock(_ string, persist func(bool) error) error {
	p.entered++
	return persist(p.managed)
}

func TestVerifiedGridPolicyChangeRequiresStoppedBot(t *testing.T) {
	_, _, shadow := optionProtectionWebFixture(t)
	shadow.GridOpeningGate = config.OptionProtectionHoldUnverified
	verified := shadow
	verified.Mode = config.OptionProtectionVerifiedGrid
	changed := verified
	changed.Risk.MaxExposureSat--
	for _, tc := range []struct {
		name          string
		before, after config.OptionProtectionGroup
		want          int
	}{
		{"arm verified grid", shadow, verified, 1},
		{"change exposure cap", verified, changed, 1},
		{"return to shadow", verified, shadow, 1},
		{"same policy", verified, verified, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ids, err := putHoldChanges([]config.OptionProtectionGroup{tc.before}, []config.OptionProtectionGroup{tc.after})
			if err != nil || len(ids) != tc.want || tc.want == 1 && ids[0] != verified.BotIDs[0] {
				t.Fatalf("changed bots = %v, err = %v", ids, err)
			}
		})
	}
}

func TestOptionProtectionArmingAndDisarmingRequireStoppedBot(t *testing.T) {
	manager, _, g := optionProtectionWebFixture(t)
	cfg, err := manager.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Bots[0].SpotInventoryPolicy = config.SpotInventoryPolicyRestoreOwned
	cfg.SyncSymbolsFromBots()
	if err := manager.UpdateConfig(cfg); err != nil {
		t.Fatal(err)
	}
	providerBefore := botManagerProvider()
	defer RegisterBotManagerProvider(providerBefore)
	RegisterBotManagerProvider(nil)
	g.GridOpeningGate = config.OptionProtectionHoldUnverified
	initial := protectionGroupDigest(nil)
	if r := optionProtectionRequest(http.MethodPut, "admin", initial, false, protectionBody(t, g)); r.Code != http.StatusServiceUnavailable {
		t.Fatalf("uncoordinated arming: %d %s", r.Code, r.Body)
	}
	provider := &putGridLifecycleProvider{managed: true}
	RegisterBotManagerProvider(provider)
	if r := optionProtectionRequest(http.MethodPut, "admin", initial, false, protectionBody(t, g)); r.Code != http.StatusConflict {
		t.Fatalf("managed Bot arming: %d %s", r.Code, r.Body)
	}
	provider.managed = false
	r := optionProtectionRequest(http.MethodPut, "admin", initial, false, protectionBody(t, g))
	if r.Code != http.StatusOK {
		t.Fatalf("stopped Bot arming: %d %s", r.Code, r.Body)
	}
	armed := r.Header().Get("ETag")
	reloaded, err := loadConfigFromPrimaryDB()
	if err != nil || config.ActiveOptionProtectionGridHolds(reloaded.OptionProtectionGroups)["001"] != g.ID {
		t.Fatalf("hold did not survive DB reload: %v", err)
	}
	if err := manager.UpdateConfigUsing(func(current *config.Config) error {
		current.Bots[0].Symbol = "BTCUSDC"
		current.SyncSymbolsFromBots()
		return nil
	}); !errors.Is(err, errOptionProtectionExplicitDisarm) {
		t.Fatalf("ordinary config moved an armed scope: %v", err)
	}
	if r := optionProtectionRequest(http.MethodPut, "admin", armed, false, protectionBody(t)); r.Code != http.StatusConflict {
		t.Fatalf("bulk deletion silently released hold: %d %s", r.Code, r.Body)
	}
	g.GridOpeningGate = ""
	provider.managed = true
	if r := optionProtectionRequest(http.MethodPut, "admin", armed, false, protectionBody(t, g)); r.Code != http.StatusConflict {
		t.Fatalf("managed Bot disarming: %d %s", r.Code, r.Body)
	}
	provider.managed = false
	if r := optionProtectionRequest(http.MethodPut, "admin", armed, false, protectionBody(t, g)); r.Code != http.StatusOK {
		t.Fatalf("explicit disarm failed: %d %s", r.Code, r.Body)
	}
	if provider.entered != 4 {
		t.Fatalf("unexpected lifecycle attempts = %d", provider.entered)
	}
}
