package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"quantmesh/config"
	"quantmesh/storage"
)

func optionProtectionWebFixture(t *testing.T) (*FileConfigManager, *storage.SQLStorage, config.OptionProtectionGroup) {
	t.Helper()
	st, cfg := newMigrationTestStorage(t)
	t.Cleanup(func() { _ = st.Close() })
	cfg.Bots[0].MarketType = "spot"
	cfg.Bots[0].ID = "001"
	cfg.Trading.Symbols = nil
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	previous, dbPrevious := fileConfigManager, primaryStorageForAppConfig
	t.Cleanup(func() { fileConfigManager = previous; primaryStorageForAppConfig = dbPrevious })
	fileConfigManager = NewFileConfigManager("")
	primaryStorageForAppConfig = st
	if _, err := storage.SaveAppConfigSnapshot(t.Context(), st, cfg, "fixture", "fixture"); err != nil {
		t.Fatal(err)
	}
	if err := fileConfigManager.SetRuntimeConfig(cfg); err != nil {
		t.Fatal(err)
	}
	return fileConfigManager, st, config.OptionProtectionGroup{SchemaVersion: 1, ID: "btc-test", Mode: "shadow", BotIDs: []string{"001"},
		OptionAccount: config.OptionProtectionAccount{Venue: "deribit", Environment: "mainnet", SubaccountID: 101, ContractFamily: "btc_linear_usdc"},
		Risk: config.OptionProtectionRisk{MinCoveragePPM: 500000, TargetCoveragePPM: 600000, MaxExposureSat: 20000000, MaxOverbuySat: 100000, MinStrikeUSDCents: 8500000,
			MaxStrikeUSDCents: 9500000, MaxLimitUSDCMicrosPerBTC: 1300000000, MaxSpreadPPM: 50000, MaxEvidenceAgeSec: 300, MaxQuoteAgeSec: 60,
			ProtectionCutoffSec: 86400, RenewAheadSec: 259200, MinRemainingSec: 604800, MaxRemainingSec: 2592000},
		Budget: config.OptionProtectionBudget{MaxOrderUSDCMicros: 25000000, MaxCycleUSDCMicros: 75000000, MaxRollingUSDCMicros: 150000000, RollingWindowSec: 2592000}}
}

func optionProtectionRequest(method, role, revision string, bypass bool, body []byte) *httptest.ResponseRecorder {
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if role != "" {
			c.Set("session", &Session{Username: "fixture", Role: role})
		}
		if bypass {
			c.Set("local_dev_mode", true)
		}
	})
	r.GET("/option-protection-groups", getOptionProtectionGroups)
	r.PUT("/option-protection-groups", putOptionProtectionGroups)
	req := httptest.NewRequest(method, "/option-protection-groups", bytes.NewReader(body))
	req.Header.Set("If-Match", revision)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func protectionBody(t *testing.T, groups ...config.OptionProtectionGroup) []byte {
	t.Helper()
	if groups == nil {
		groups = []config.OptionProtectionGroup{}
	}
	body, err := json.Marshal(map[string]any{"option_protection_groups": groups})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestOptionProtectionAdminPersistenceAndNoBotWrites(t *testing.T) {
	manager, st, g := optionProtectionWebFixture(t)
	for _, entry := range []struct {
		role   string
		bypass bool
	}{{"", false}, {"user", false}, {"admin", true}} {
		if got := optionProtectionRequest(http.MethodGet, entry.role, "", entry.bypass, nil); got.Code != http.StatusForbidden {
			t.Fatal(got.Code)
		}
		if got := optionProtectionRequest(http.MethodPut, entry.role, "", entry.bypass, protectionBody(t, g)); got.Code != http.StatusForbidden {
			t.Fatal(got.Code)
		}
	}
	get := optionProtectionRequest(http.MethodGet, "admin", "", false, nil)
	baseline := get.Header().Get("ETag")
	if get.Code != http.StatusOK || baseline == "" || get.Header().Get("Cache-Control") != "no-store" || !strings.Contains(get.Body.String(), "[]") {
		t.Fatalf("bad read: %s", get.Body)
	}
	if got := optionProtectionRequest(http.MethodPut, "admin", "", false, protectionBody(t, g)); got.Code != http.StatusPreconditionRequired {
		t.Fatal(got.Code)
	}
	firstBot, err := st.GetBotConfigDocument(t.Context(), "001")
	if err != nil || firstBot == nil {
		t.Fatalf("bot fixture: %v", err)
	}
	live := g
	live.Mode = "live"
	if got := optionProtectionRequest(http.MethodPut, "admin", baseline, false, protectionBody(t, live)); got.Code != http.StatusBadRequest {
		t.Fatalf("live accepted: %s", got.Body)
	}
	write := optionProtectionRequest(http.MethodPut, "admin", baseline, false, protectionBody(t, g))
	if write.Code != http.StatusOK || write.Header().Get("ETag") == baseline {
		t.Fatalf("group update failed: %d %s", write.Code, write.Body)
	}
	if got := optionProtectionRequest(http.MethodPut, "admin", baseline, false, protectionBody(t)); got.Code != http.StatusPreconditionFailed {
		t.Fatalf("stale replacement accepted: %d %s", got.Code, got.Body)
	}
	loaded, err := loadConfigFromPrimaryDB()
	if err != nil || !reflect.DeepEqual(loaded.OptionProtectionGroups, []config.OptionProtectionGroup{g}) {
		t.Fatalf("durable options: %v", err)
	}
	bot, err := st.GetBotConfigDocument(t.Context(), "001")
	if err != nil || bot.Revision != firstBot.Revision || bot.Content != firstBot.Content {
		t.Fatal("configuration-only update changed Bot document")
	}
	legacy, err := manager.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	legacy.OptionProtectionGroups = nil
	legacy.Bots[0].Name = "legacy-renamed"
	if err := manager.UpdateConfig(legacy); err != nil {
		t.Fatal(err)
	}
	cfg, err := manager.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Bots[0].Name != "legacy-renamed" || !cfg.BotHasOptionProtectionGroup("001") {
		t.Fatal("legacy update erased group policy")
	}
	if got := optionProtectionRequest(http.MethodPut, "admin", write.Header().Get("ETag"), false, protectionBody(t)); got.Code != http.StatusOK {
		t.Fatalf("explicit clear failed: %s", got.Body)
	}
}

func TestOptionProtectionPUTSerializesConcurrentWriters(t *testing.T) {
	_, _, g := optionProtectionWebFixture(t)
	revision := protectionGroupDigest(nil)
	other := g
	other.ID = "another"
	bodies := [][]byte{protectionBody(t, g), protectionBody(t, other)}
	start, result := make(chan struct{}), make(chan int, 2)
	var wg sync.WaitGroup
	for _, b := range bodies {
		wg.Go(func() { <-start; result <- optionProtectionRequest(http.MethodPut, "admin", revision, false, b).Code })
	}
	close(start)
	wg.Wait()
	close(result)
	counts := map[int]int{}
	for status := range result {
		counts[status]++
	}
	if counts[http.StatusOK] != 1 || counts[http.StatusPreconditionFailed] != 1 {
		t.Fatal(counts)
	}
}

func TestOptionProtectionDatabaseRevisionCheck(t *testing.T) {
	_, st, _ := optionProtectionWebFixture(t)
	doc, err := st.GetAppConfigDocument(t.Context())
	if err != nil || doc == nil {
		t.Fatalf("missing main document: %v", err)
	}
	if _, err := st.SaveAppConfigDocumentAtRevision(t.Context(), doc.Revision, doc.Content, "fixture", "first"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SaveAppConfigDocumentAtRevision(t.Context(), doc.Revision, doc.Content, "fixture", "stale"); !errors.Is(err, storage.ErrAppConfigRevisionChanged) {
		t.Fatalf("stale database write = %v", err)
	}
	after, err := st.GetAppConfigDocument(t.Context())
	if err != nil || after.Revision != doc.Revision+1 {
		t.Fatalf("unexpected revision: %+v, %v", after, err)
	}
}

func TestOptionProtectionWholeConfigPreservesOmittedFields(t *testing.T) {
	manager, _, group := optionProtectionWebFixture(t)
	if _, err := manager.saveOptionProtectionGroups(t.Context(), protectionGroupDigest(nil), []config.OptionProtectionGroup{group}); err != nil {
		t.Fatal(err)
	}
	old, err := manager.GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	next, err := cloneConfigSnapshot(old)
	if err != nil {
		t.Fatal(err)
	}
	next.OptionProtectionGroups = []config.OptionProtectionGroup{}
	if err := manager.updateConfigFromSnapshot(t.Context(), old, next, "test"); err == nil {
		t.Fatal("generic snapshot silently removed protection")
	}
	next.OptionProtectionGroups = nil
	if err := manager.updateConfigFromSnapshot(t.Context(), old, next, "test"); err != nil {
		t.Fatal(err)
	}
	after, err := manager.GetConfig()
	if err != nil || !after.BotHasOptionProtectionGroup("001") {
		t.Fatalf("group not preserved: %v", err)
	}
}
