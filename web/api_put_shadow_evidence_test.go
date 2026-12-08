package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"quantmesh/execution"
)

type shadowGridBot struct {
	BotExtended  // All ordinary risk and status paths remain unavailable in this fake.
	observations int
}

func (b *shadowGridBot) ObservePutShadowGrid() PutShadowGridEvidence {
	b.observations++
	return PutShadowGridEvidence{BotID: "grid-test", AccountID: "owner-hash", ReasonCode: "net_inventory_unverified",
		Book: &execution.GridExposureEvidence{GrossQuantity: "0.1", PendingQuantity: "0.02", BookReady: true}}
}

type shadowGridProvider struct {
	BotExtendedProvider
	bot *shadowGridBot
}

func (p shadowGridProvider) GetBot(string) (BotExtended, bool) { return p.bot, true }

func TestPutShadowGridEvidenceAdminOnly(t *testing.T) {
	prior := botExtendedProvider
	defer func() { botExtendedProvider = prior }()
	for _, tc := range []struct {
		name, role string
		bypass     bool
		status     int
	}{
		{"absent session", "", false, http.StatusForbidden},
		{"regular user", "user", false, http.StatusForbidden},
		{"local bypass", "admin", true, http.StatusForbidden},
		{"admin", "admin", false, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &shadowGridBot{}
			botExtendedProvider = shadowGridProvider{bot: b}
			r := gin.New()
			r.GET("/bots/:id/put-shadow-evidence", func(c *gin.Context) {
				if tc.role != "" {
					c.Set("session", &Session{Username: "test", Role: tc.role})
				}
				c.Set("local_dev_mode", tc.bypass)
				getPutShadowGridEvidence(c)
			})
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/bots/grid-test/put-shadow-evidence", nil))
			if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("response %d: %s", w.Code, w.Body)
			}
			if tc.status == http.StatusOK {
				if b.observations != 1 || !strings.Contains(w.Body.String(), `"complete":false`) || !strings.Contains(w.Body.String(), `"gross_inventory_btc":"0.1"`) {
					t.Fatalf("unexpected evidence: %s", w.Body)
				}
			} else if b.observations != 0 || strings.Contains(w.Body.String(), "owner-hash") {
				t.Fatal("unauthorized evidence access")
			}
		})
	}
}
