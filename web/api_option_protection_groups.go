package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"quantmesh/config"
	"quantmesh/storage"
)

const optionProtectionConfigRequestLimit = 512 << 10

var errOptionProtectionRevision = errors.New("option protection group configuration changed")
var errBotProtectionGroupMembership = errors.New("Bot belongs to an option protection group")

func protectGroupsAdmin(c *gin.Context) bool {
	c.Header("Cache-Control", "no-store")
	return isProtectionGroupsAdmin(c)
}

func isProtectionGroupsAdmin(c *gin.Context) bool {
	s, exists := c.Get("session")
	session, ok := s.(*Session)
	return exists && ok && session != nil && session.Username != "" && session.Role == "admin" && !c.GetBool("local_dev_mode")
}

func protectionGroupDigest(groups []config.OptionProtectionGroup) string {
	if len(groups) == 0 {
		groups = []config.OptionProtectionGroup{}
	}
	// All constituent types have finite, JSON-native values.
	encoded, _ := json.Marshal(groups)
	digest := sha256.Sum256(encoded)
	return `"` + hex.EncodeToString(digest[:]) + `"`
}

func sendOptionProtectionGroups(c *gin.Context, groups []config.OptionProtectionGroup) {
	if groups == nil {
		groups = []config.OptionProtectionGroup{}
	}
	c.Header("ETag", protectionGroupDigest(groups))
	c.JSON(http.StatusOK, gin.H{"option_protection_groups": groups})
}

func getOptionProtectionGroups(c *gin.Context) {
	if !protectGroupsAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "admin_session_required"})
		return
	}
	cfg, err := GetLatestConfig()
	if err != nil || cfg == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "config_unavailable"})
		return
	}
	sendOptionProtectionGroups(c, cfg.OptionProtectionGroups)
}

func putOptionProtectionGroups(c *gin.Context) {
	if !protectGroupsAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "admin_session_required"})
		return
	}
	revision := strings.TrimSpace(c.GetHeader("If-Match"))
	if len(revision) != sha256.Size*2+2 || revision[0] != '"' || revision[len(revision)-1] != '"' {
		c.JSON(http.StatusPreconditionRequired, gin.H{"error": "option_protection_revision_required"})
		return
	}
	if _, err := hex.DecodeString(revision[1 : len(revision)-1]); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_option_protection_revision"})
		return
	}
	var body struct {
		Groups []config.OptionProtectionGroup `json:"option_protection_groups"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, optionProtectionConfigRequestLimit))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil || body.Groups == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_option_protection_request"})
		return
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_option_protection_request"})
		return
	}
	if fileConfigManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "config_unavailable"})
		return
	}
	baseline, err := fileConfigManager.GetConfig()
	if err != nil || baseline == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "config_unavailable"})
		return
	}
	if protectionGroupDigest(baseline.OptionProtectionGroups) != revision {
		c.JSON(http.StatusPreconditionFailed, gin.H{"error": "option_protection_configuration_changed"})
		return
	}
	if err := config.ValidateOptionProtectionPolicies(body.Groups); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_option_protection_configuration", "reason": err.Error()})
		return
	}
	var invalid error
	ids, err := putHoldChanges(baseline.OptionProtectionGroups, body.Groups)
	if err == nil {
		err = withStoppedPutHoldBots(c.Request.Context(), ids, func() error {
			var saveErr error
			invalid, saveErr = fileConfigManager.saveOptionProtectionGroups(c.Request.Context(), revision, body.Groups)
			return saveErr
		})
	}
	switch {
	case errors.Is(err, errOptionProtectionExplicitDisarm):
		c.JSON(http.StatusConflict, gin.H{"error": "option_protection_disarm_required"})
	case errors.Is(err, errOptionProtectionGridRunning):
		c.JSON(http.StatusConflict, gin.H{"error": "option_protection_member_must_be_stopped"})
	case errors.Is(err, errOptionProtectionGridLifecycle):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "option_protection_lifecycle_unavailable"})
	case errors.Is(err, errOptionProtectionRevision):
		c.JSON(http.StatusPreconditionFailed, gin.H{"error": "option_protection_configuration_changed"})
	case invalid != nil:
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_option_protection_configuration", "reason": invalid.Error()})
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		c.JSON(http.StatusRequestTimeout, gin.H{"error": "configuration_save_cancelled"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "configuration_save_failed"})
	default:
		sendOptionProtectionGroups(c, body.Groups)
	}
}

// saveOptionProtectionGroups patches only the existing app_config document.
// It never writes Bot mirrors, runs hot reload or notifies risk managers.
func (fcm *FileConfigManager) saveOptionProtectionGroups(ctx context.Context, expected string, groups []config.OptionProtectionGroup) (invalid, err error) {
	fcm.mu.Lock()
	defer fcm.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if fcm.currentConfig == nil {
		return nil, errors.New("configuration unavailable")
	}
	if protectionGroupDigest(fcm.currentConfig.OptionProtectionGroups) != expected {
		return nil, errOptionProtectionRevision
	}
	candidate := *fcm.currentConfig
	candidate.OptionProtectionGroups = groups
	if err := candidate.ValidateOptionProtectionGroups(); err != nil {
		return err, err
	}
	if protectionGroupDigest(groups) == expected {
		return nil, nil
	}
	ss, ok := primaryStorageForAppConfig.(*storage.SQLStorage)
	if !ok || ss == nil {
		return nil, errors.New("primary configuration storage unavailable")
	}
	doc, err := ss.GetAppConfigDocument(ctx)
	if err != nil {
		return nil, err
	}
	if doc == nil || doc.Revision < 1 {
		return nil, errors.New("primary configuration document unavailable")
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(doc.Content), &raw); err != nil || raw == nil {
		return nil, errors.New("stored configuration unreadable")
	}
	var persisted []config.OptionProtectionGroup
	if existing := raw["option_protection_groups"]; len(existing) > 0 {
		if err := json.Unmarshal(existing, &persisted); err != nil {
			return nil, errors.New("stored option protection groups unreadable")
		}
	}
	if protectionGroupDigest(persisted) != expected {
		return nil, errOptionProtectionRevision
	}
	if len(groups) == 0 {
		delete(raw, "option_protection_groups")
	} else {
		value, err := json.Marshal(groups)
		if err != nil {
			return nil, err
		}
		raw["option_protection_groups"] = value
	}
	payload, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	// Check references against the persisted Bots as well as the current view.
	if _, err := config.LoadConfigFromJSON(payload); err != nil {
		return nil, errors.New("patched primary configuration is not valid")
	}
	if _, err := ss.SaveAppConfigDocumentAtRevision(ctx, doc.Revision, string(payload), "web", "option_protection_groups"); err != nil {
		if errors.Is(err, storage.ErrAppConfigRevisionChanged) {
			return nil, errOptionProtectionRevision
		}
		return nil, err
	}
	fcm.currentConfig = &candidate
	return nil, nil
}

func rejectProtectionMemberMirrorChange(c *gin.Context, botID string) bool {
	if fileConfigManager == nil {
		return false
	}
	cfg, err := fileConfigManager.GetConfig()
	if err != nil || !cfg.BotHasOptionProtectionGroup(botID) {
		return false
	}
	c.JSON(http.StatusConflict, gin.H{"error": "bot_in_option_protection_group"})
	return true
}

// preserveOptionProtectionGroups avoids implicit deletion by older full-config
// editors, and directs changes through the versioned admin endpoint.
func preserveOptionProtectionGroups(current, next *config.Config) error {
	if next.OptionProtectionGroups == nil {
		next.OptionProtectionGroups = current.OptionProtectionGroups
	}
	if len(next.OptionProtectionGroups) == 0 && len(current.OptionProtectionGroups) == 0 {
		return nil
	}
	if err := preserveArmedPutScope(current, next); err != nil {
		return err
	}
	if !reflect.DeepEqual(next.OptionProtectionGroups, current.OptionProtectionGroups) {
		return fmt.Errorf("option protection groups must be edited through the dedicated administrator endpoint")
	}
	return nil
}
