package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"quantmesh/config"
	"quantmesh/execution"
)

// PutShadowGridEvidence exposes an owner-scoped runtime observation. The
// admission book is not an authoritative spot inventory net of BTC fees.
type PutShadowGridEvidence struct {
	BotID      string                          `json:"bot_id"`
	AccountID  string                          `json:"account_id,omitempty"`
	ReasonCode string                          `json:"reason_code"`
	Complete   bool                            `json:"complete"`
	Book       *execution.GridExposureEvidence `json:"book,omitempty"`
}

type putShadowGridObserver interface {
	ObservePutShadowGrid() PutShadowGridEvidence
}

func getPutShadowGridEvidence(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	s, exists := c.Get("session")
	session, ok := s.(*Session)
	if !exists || !ok || session == nil || session.Username == "" || session.Role != "admin" || c.GetBool("local_dev_mode") {
		c.JSON(http.StatusForbidden, gin.H{"error": "admin_session_required"})
		return
	}
	botID := c.Param("id")
	if err := config.ValidateBotConfigID(botID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_bot_id"})
		return
	}
	if botExtendedProvider == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "grid_observer_unavailable"})
		return
	}
	bot, found := botExtendedProvider.GetBot(botID)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "bot_not_running"})
		return
	}
	observer, ok := bot.(putShadowGridObserver)
	if !ok {
		c.JSON(http.StatusOK, PutShadowGridEvidence{BotID: botID, ReasonCode: "grid_observer_unavailable"})
		return
	}
	evidence := observer.ObservePutShadowGrid()
	if evidence.BotID != botID {
		c.JSON(http.StatusOK, PutShadowGridEvidence{BotID: botID, ReasonCode: "grid_owner_unverified"})
		return
	}
	c.JSON(http.StatusOK, evidence)
}
