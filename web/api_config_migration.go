package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"quantmesh/config"
	"quantmesh/storage"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

const configMigrationSchemaVersion = 1

type configMigrationBundle struct {
	SchemaVersion     int                              `json:"schema_version"`
	AppVersion        string                           `json:"app_version,omitempty"`
	ExportedAt        string                           `json:"exported_at"`
	RuntimeConfig     *config.Config                   `json:"runtime_config,omitempty"`
	RuntimeConfigYAML string                           `json:"runtime_config_yaml,omitempty"`
	Database          *configMigrationDatabaseSnapshot `json:"database,omitempty"`
}

type configMigrationDatabaseSnapshot struct {
	AppConfig  *configMigrationAppConfigDocument  `json:"app_config,omitempty"`
	BotConfigs []configMigrationBotConfigDocument `json:"bot_configs,omitempty"`
}

type configMigrationAppConfigDocument struct {
	SchemaVersion int             `json:"schema_version"`
	Content       json.RawMessage `json:"content"`
	Revision      int             `json:"revision,omitempty"`
	ContentHash   string          `json:"content_hash,omitempty"`
	UpdatedAt     string          `json:"updated_at,omitempty"`
}

type configMigrationBotConfigDocument struct {
	BotID         string          `json:"bot_id"`
	SchemaVersion int             `json:"schema_version"`
	Content       json.RawMessage `json:"content"`
	Revision      int             `json:"revision,omitempty"`
	ContentHash   string          `json:"content_hash,omitempty"`
	UpdatedAt     string          `json:"updated_at,omitempty"`
}

type configMigrationImportResult struct {
	Message               string   `json:"message"`
	AppConfigRevision     int      `json:"app_config_revision,omitempty"`
	ImportedBotConfigs    int      `json:"imported_bot_configs"`
	WrittenBotConfigFiles int      `json:"written_bot_config_files"`
	RequiresRestart       bool     `json:"requires_restart"`
	HotUpdated            []string `json:"hot_updated,omitempty"`
}

func exportConfigMigrationHandler(c *gin.Context) {
	bundle, err := buildConfigMigrationBundle(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !isProtectionGroupsAdmin(c) && migrationHasProtectionGroups(bundle) {
		c.JSON(http.StatusForbidden, gin.H{"error": "admin_session_required"})
		return
	}
	data, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "序列化迁移包失败: " + err.Error()})
		return
	}
	filename := "quantmesh_config_migration_" + time.Now().Format("20060102_150405") + ".json"
	serveExport(c, data, "application/json", filename)
}

func migrationHasProtectionGroups(bundle *configMigrationBundle) bool {
	if bundle.RuntimeConfig != nil && len(bundle.RuntimeConfig.OptionProtectionGroups) != 0 {
		return true
	}
	if bundle.Database == nil || bundle.Database.AppConfig == nil {
		return false
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(bundle.Database.AppConfig.Content, &raw); err != nil {
		return true
	}
	return len(raw["option_protection_groups"]) != 0
}

func importConfigMigrationHandler(c *gin.Context) {
	if fileConfigManager == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "配置管理器未初始化"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<20)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取迁移包失败: " + err.Error()})
		return
	}
	var bundle configMigrationBundle
	if err := json.Unmarshal(body, &bundle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析迁移包失败: " + err.Error()})
		return
	}
	result, err := applyConfigMigrationBundle(c.Request.Context(), &bundle)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func buildConfigMigrationBundle(ctx context.Context) (*configMigrationBundle, error) {
	bundle := &configMigrationBundle{
		SchemaVersion: configMigrationSchemaVersion,
		AppVersion:    normalizedAppVersion(),
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Database:      &configMigrationDatabaseSnapshot{},
	}
	if fileConfigManager != nil {
		if cfg, err := fileConfigManager.GetConfig(); err == nil && cfg != nil {
			bundle.RuntimeConfig = cfg
			if data, err := yaml.Marshal(cfg); err == nil {
				bundle.RuntimeConfigYAML = string(data)
			}
		}
	}
	ss := sqlStorageForBotConfig()
	if ss == nil {
		return bundle, nil
	}
	if err := ss.EnsureAppConfigDocumentTables(); err != nil {
		return nil, err
	}
	appDoc, err := ss.GetAppConfigDocument(ctx)
	if err != nil {
		return nil, err
	}
	if appDoc != nil && strings.TrimSpace(appDoc.Content) != "" {
		raw, err := rawJSONFromString(appDoc.Content)
		if err != nil {
			return nil, fmt.Errorf("app_config 不是有效 JSON: %w", err)
		}
		bundle.Database.AppConfig = &configMigrationAppConfigDocument{
			SchemaVersion: appDoc.SchemaVersion,
			Content:       raw,
			Revision:      appDoc.Revision,
			ContentHash:   appDoc.ContentHash,
			UpdatedAt:     formatMigrationTime(appDoc.UpdatedAt),
		}
	}
	botDocs, err := ss.ListBotConfigDocuments(ctx)
	if err != nil {
		return nil, err
	}
	for _, doc := range botDocs {
		if doc == nil || strings.TrimSpace(doc.BotID) == "" || strings.TrimSpace(doc.Content) == "" {
			continue
		}
		raw, err := rawJSONFromString(doc.Content)
		if err != nil {
			return nil, fmt.Errorf("bot_configs[%s] 不是有效 JSON: %w", doc.BotID, err)
		}
		bundle.Database.BotConfigs = append(bundle.Database.BotConfigs, configMigrationBotConfigDocument{
			BotID:         doc.BotID,
			SchemaVersion: doc.SchemaVersion,
			Content:       raw,
			Revision:      doc.Revision,
			ContentHash:   doc.ContentHash,
			UpdatedAt:     formatMigrationTime(doc.UpdatedAt),
		})
	}
	if bundle.Database.AppConfig == nil && len(bundle.Database.BotConfigs) == 0 {
		bundle.Database = nil
	}
	return bundle, nil
}

func applyConfigMigrationBundle(ctx context.Context, bundle *configMigrationBundle) (*configMigrationImportResult, error) {
	if bundle == nil {
		return nil, fmt.Errorf("迁移包为空")
	}
	if bundle.SchemaVersion != 0 && bundle.SchemaVersion != configMigrationSchemaVersion {
		return nil, fmt.Errorf("不支持的迁移包版本: %d", bundle.SchemaVersion)
	}
	appJSON, cfg, err := resolveMigrationAppConfig(bundle)
	if err != nil {
		return nil, err
	}
	if cfg == nil || len(appJSON) == 0 {
		return nil, fmt.Errorf("迁移包缺少主配置")
	}

	oldConfig, _ := fileConfigManager.GetConfig()
	if oldConfig != nil {
		if err := preserveOptionProtectionGroups(oldConfig, cfg); err != nil {
			return nil, err
		}
		if err := cfg.ValidateOptionProtectionGroups(); err != nil {
			return nil, err
		}
	} else if len(cfg.OptionProtectionGroups) != 0 {
		return nil, fmt.Errorf("import base configuration before adding option protection groups through the administrator endpoint")
	}
	// Preserve raw migration metadata (e.g. security) while updating this one section.
	if len(cfg.OptionProtectionGroups) != 0 {
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(appJSON, &raw); err != nil {
			return nil, err
		}
		encoded, err := json.Marshal(cfg.OptionProtectionGroups)
		if err != nil {
			return nil, err
		}
		raw["option_protection_groups"] = encoded
		appJSON, err = json.Marshal(raw)
		if err != nil {
			return nil, err
		}
	}
	diff := config.DiffConfig(oldConfig, cfg)

	if primaryStorageForAppConfig == nil {
		return nil, fmt.Errorf("主库未初始化，无法导入数据库配置")
	}
	botConfigs, err := decodeMigrationBotConfigs(bundle)
	if err != nil {
		return nil, err
	}
	snapshot, err := cloneConfigSnapshot(cfg)
	if err != nil {
		return nil, fmt.Errorf("复制导入配置快照失败: %w", err)
	}
	var previousGroups []config.OptionProtectionGroup
	if oldConfig != nil {
		previousGroups = oldConfig.OptionProtectionGroups
	}
	fileConfigManager.mu.Lock()
	current := fileConfigManager.currentConfig
	if current != nil && protectionGroupDigest(current.OptionProtectionGroups) != protectionGroupDigest(previousGroups) {
		fileConfigManager.mu.Unlock()
		return nil, errOptionProtectionRevision
	}
	appRev, err := storage.SaveConfigMigrationSnapshots(ctx, primaryStorageForAppConfig, appJSON, botConfigs, "web", "config_migration_import")
	if err == nil {
		fileConfigManager.currentConfig = snapshot
	}
	fileConfigManager.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("原子写入 app_config 与 bot_configs 失败: %w", err)
	}
	writtenFiles := 0
	for _, bot := range botConfigs {
		if botConfigManager == nil {
			continue
		}
		if err := botConfigManager.SaveBotConfig(bot); err != nil {
			return nil, fmt.Errorf("数据库配置已提交，但写入 Bot 文件配置[%s] 失败: %w", bot.BotID, err)
		}
		writtenFiles++
	}

	notifyNewsMonitorRuntimeSync(cfg)
	if configHotReloader != nil {
		_, _ = configHotReloader.UpdateConfig(cfg)
	}

	var updatedSymbols []string
	if symbolManagerProvider != nil {
		if updater, ok := symbolManagerProvider.(TradingParamsUpdater); ok {
			updatedSymbols = updater.UpdateTradingParams(cfg)
		}
	}

	return &configMigrationImportResult{
		Message:               "配置迁移导入成功",
		AppConfigRevision:     appRev,
		ImportedBotConfigs:    len(botConfigs),
		WrittenBotConfigFiles: writtenFiles,
		RequiresRestart:       diff.RequiresRestart,
		HotUpdated:            updatedSymbols,
	}, nil
}

func resolveMigrationAppConfig(bundle *configMigrationBundle) ([]byte, *config.Config, error) {
	if bundle.Database != nil && bundle.Database.AppConfig != nil && len(bundle.Database.AppConfig.Content) > 0 {
		raw := []byte(bundle.Database.AppConfig.Content)
		cfg, err := config.LoadConfigFromJSON(raw)
		if err != nil {
			return nil, nil, fmt.Errorf("解析 app_config 失败: %w", err)
		}
		return raw, cfg, nil
	}
	if bundle.RuntimeConfig != nil {
		if err := bundle.RuntimeConfig.Validate(); err != nil {
			return nil, nil, fmt.Errorf("运行时配置验证失败: %w", err)
		}
		raw, err := json.Marshal(bundle.RuntimeConfig)
		if err != nil {
			return nil, nil, fmt.Errorf("序列化运行时配置失败: %w", err)
		}
		return raw, bundle.RuntimeConfig, nil
	}
	if strings.TrimSpace(bundle.RuntimeConfigYAML) != "" {
		cfg, err := config.LoadConfigFromBytes([]byte(bundle.RuntimeConfigYAML))
		if err != nil {
			return nil, nil, fmt.Errorf("解析运行时 YAML 配置失败: %w", err)
		}
		raw, err := json.Marshal(cfg)
		if err != nil {
			return nil, nil, fmt.Errorf("序列化运行时 YAML 配置失败: %w", err)
		}
		return raw, cfg, nil
	}
	return nil, nil, nil
}

func decodeMigrationBotConfigs(bundle *configMigrationBundle) ([]*config.BotConfigFile, error) {
	if bundle.Database == nil || len(bundle.Database.BotConfigs) == 0 {
		return nil, nil
	}
	configs := make([]*config.BotConfigFile, 0, len(bundle.Database.BotConfigs))
	seen := make(map[string]struct{}, len(bundle.Database.BotConfigs))
	for _, doc := range bundle.Database.BotConfigs {
		if strings.TrimSpace(doc.BotID) == "" || len(doc.Content) == 0 {
			return nil, fmt.Errorf("迁移包包含缺少 bot_id 或 content 的 Bot 配置")
		}
		if err := config.ValidateBotConfigID(doc.BotID); err != nil {
			return nil, fmt.Errorf("迁移包包含非法 bot_id")
		}
		var bf config.BotConfigFile
		if err := json.Unmarshal(doc.Content, &bf); err != nil {
			return nil, fmt.Errorf("解析 bot_configs[%s] 失败: %w", doc.BotID, err)
		}
		if strings.TrimSpace(bf.BotID) == "" {
			bf.BotID = doc.BotID
		}
		if bf.BotID != doc.BotID {
			return nil, fmt.Errorf("bot_configs[%s] 内容 bot_id 不一致: %s", doc.BotID, bf.BotID)
		}
		if _, exists := seen[bf.BotID]; exists {
			return nil, fmt.Errorf("迁移包重复包含 bot_configs[%s]", bf.BotID)
		}
		seen[bf.BotID] = struct{}{}
		configs = append(configs, &bf)
	}
	return configs, nil
}

func rawJSONFromString(s string) (json.RawMessage, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil, nil
	}
	raw := json.RawMessage([]byte(trimmed))
	if !json.Valid(raw) {
		return nil, fmt.Errorf("invalid json")
	}
	return raw, nil
}

func formatMigrationTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
