package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"quantmesh/config"

	_ "github.com/jackc/pgx/v5/stdlib"
	"gopkg.in/yaml.v3"
)

const appConfigSingletonID = 1

// AppConfigDocument 主配置快照（app_config 表）
type AppConfigDocument struct {
	ID            int64
	SchemaVersion int
	Content       string
	Revision      int
	ContentHash   string
	UpdatedAt     time.Time
}

// migrateAppConfigDocumentTables 創建 app_config / app_config_history / bot_configs / bot_config_history（SQLite）
func migrateAppConfigDocumentTables(db *sql.DB) error {
	ddl := `
CREATE TABLE IF NOT EXISTS app_config (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	schema_version INTEGER NOT NULL DEFAULT 1,
	content TEXT NOT NULL DEFAULT '',
	revision INTEGER NOT NULL DEFAULT 0,
	content_hash TEXT,
	updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE TABLE IF NOT EXISTS app_config_history (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	revision INTEGER NOT NULL,
	content TEXT NOT NULL,
	content_hash TEXT,
	operator TEXT,
	source TEXT,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS idx_app_config_history_created ON app_config_history(created_at);
CREATE TABLE IF NOT EXISTS app_config_security_migrations (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	credential_encryption_version INTEGER NOT NULL DEFAULT 0,
	updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE TABLE IF NOT EXISTS bot_configs (
	bot_id TEXT PRIMARY KEY,
	schema_version INTEGER NOT NULL DEFAULT 1,
	content TEXT NOT NULL,
	revision INTEGER NOT NULL DEFAULT 0,
	content_hash TEXT,
	updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE TABLE IF NOT EXISTS bot_config_history (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	bot_id TEXT NOT NULL,
	revision INTEGER NOT NULL,
	content TEXT NOT NULL,
	content_hash TEXT,
	operator TEXT,
	source TEXT,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS idx_bot_config_history_bot ON bot_config_history(bot_id, created_at);
`
	if _, err := db.Exec(ddl); err != nil {
		return fmt.Errorf("创建 app_config 相关表失败: %w", err)
	}
	return nil
}

// migrateAppConfigDocumentTablesMySQL 創建主庫文檔表（MySQL）
func migrateAppConfigDocumentTablesMySQL(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS app_config (
			id TINYINT UNSIGNED NOT NULL PRIMARY KEY DEFAULT 1,
			schema_version INT NOT NULL DEFAULT 1,
			content LONGTEXT NOT NULL,
			revision INT NOT NULL DEFAULT 0,
			content_hash VARCHAR(128) NULL,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,
		`CREATE TABLE IF NOT EXISTS app_config_history (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			revision INT NOT NULL,
			content LONGTEXT NOT NULL,
			content_hash VARCHAR(128) NULL,
			operator VARCHAR(255) NULL,
			source VARCHAR(64) NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			KEY idx_app_config_history_created (created_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,
		`CREATE TABLE IF NOT EXISTS app_config_security_migrations (
			id TINYINT UNSIGNED NOT NULL PRIMARY KEY,
			credential_encryption_version INT NOT NULL DEFAULT 0,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,
		`CREATE TABLE IF NOT EXISTS bot_configs (
			bot_id VARCHAR(128) NOT NULL PRIMARY KEY,
			schema_version INT NOT NULL DEFAULT 1,
			content LONGTEXT NOT NULL,
			revision INT NOT NULL DEFAULT 0,
			content_hash VARCHAR(128) NULL,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,
		`CREATE TABLE IF NOT EXISTS bot_config_history (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			bot_id VARCHAR(128) NOT NULL,
			revision INT NOT NULL,
			content LONGTEXT NOT NULL,
			content_hash VARCHAR(128) NULL,
			operator VARCHAR(255) NULL,
			source VARCHAR(64) NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			KEY idx_bot_config_history_bot (bot_id, created_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("MySQL 建表失败: %w", err)
		}
	}
	return nil
}

func sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// isAppConfigTableMissing 判斷是否為「文檔表尚未創建」類錯誤（舊庫或中斷遷移）
func isAppConfigTableMissing(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "no such table") {
		return true
	}
	// MySQL: Error 1146: Table 'db.app_config' doesn't exist
	if strings.Contains(msg, "doesn't exist") && strings.Contains(msg, "app_config") {
		return true
	}
	if strings.Contains(msg, "1146") {
		return true
	}
	if strings.Contains(msg, "relation") && strings.Contains(msg, "does not exist") {
		return true
	}
	return false
}

// EnsureAppConfigDocumentTables 幂等創建 app_config、app_config_history、bot_configs、bot_config_history（SQLite 與 MySQL）。
// 用於舊部署補表、CLI 修復，以及啟動時與 NewStorage 內遷移雙重保險。
func (s *SQLStorage) EnsureAppConfigDocumentTables() error {
	if s == nil || s.db == nil {
		return fmt.Errorf("storage 未初始化")
	}
	switch s.dbType {
	case "mysql":
		return migrateAppConfigDocumentTablesMySQL(s.db)
	case "sqlite":
		return migrateAppConfigDocumentTables(s.db)
	default:
		return fmt.Errorf("不支援的數據庫類型: %q", s.dbType)
	}
}

// GetAppConfigDocument 讀取主配置文檔；無行或空內容時返回 nil, nil
func (s *SQLStorage) GetAppConfigDocument(ctx context.Context) (*AppConfigDocument, error) {
	if s == nil || s.db == nil {
		return nil, nil
	}
	var doc AppConfigDocument
	var contentHash sql.NullString
	var updatedAt sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT id, schema_version, content, revision, content_hash, updated_at
		FROM app_config WHERE id = ?`, appConfigSingletonID).Scan(
		&doc.ID, &doc.SchemaVersion, &doc.Content, &doc.Revision, &contentHash, &updatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil && isAppConfigTableMissing(err) {
		if e2 := s.EnsureAppConfigDocumentTables(); e2 != nil {
			return nil, fmt.Errorf("補建 app_config 表失敗: %w (原錯: %v)", e2, err)
		}
		err = s.db.QueryRowContext(ctx, `
		SELECT id, schema_version, content, revision, content_hash, updated_at
		FROM app_config WHERE id = ?`, appConfigSingletonID).Scan(
			&doc.ID, &doc.SchemaVersion, &doc.Content, &doc.Revision, &contentHash, &updatedAt,
		)
	}
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if contentHash.Valid {
		doc.ContentHash = contentHash.String
	}
	if updatedAt.Valid {
		doc.UpdatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", updatedAt.String, time.Local)
		if doc.UpdatedAt.IsZero() {
			doc.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt.String)
		}
	}
	return &doc, nil
}

// BotConfigDocument 單個 Bot 配置快照（bot_configs 表，JSON 內容與 config.BotConfigFile 一致）
type BotConfigDocument struct {
	BotID         string
	SchemaVersion int
	Content       string
	Revision      int
	ContentHash   string
	UpdatedAt     time.Time
}

func isBotConfigsTableMissing(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "no such table") {
		return strings.Contains(msg, "bot_config")
	}
	if strings.Contains(msg, "doesn't exist") && strings.Contains(msg, "bot_config") {
		return true
	}
	if strings.Contains(msg, "1146") {
		return true
	}
	return false
}

// GetBotConfigDocument 讀取單個 Bot 文檔；無行或空內容時返回 nil, nil
func (s *SQLStorage) GetBotConfigDocument(ctx context.Context, botID string) (*BotConfigDocument, error) {
	if s == nil || s.db == nil || strings.TrimSpace(botID) == "" {
		return nil, nil
	}
	var doc BotConfigDocument
	var contentHash sql.NullString
	var updatedAt sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT bot_id, schema_version, content, revision, content_hash, updated_at
		FROM bot_configs WHERE bot_id = ?`, botID).Scan(
		&doc.BotID, &doc.SchemaVersion, &doc.Content, &doc.Revision, &contentHash, &updatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil && isBotConfigsTableMissing(err) {
		if e2 := s.EnsureAppConfigDocumentTables(); e2 != nil {
			return nil, fmt.Errorf("補建 bot_configs 表失敗: %w (原錯: %v)", e2, err)
		}
		err = s.db.QueryRowContext(ctx, `
		SELECT bot_id, schema_version, content, revision, content_hash, updated_at
		FROM bot_configs WHERE bot_id = ?`, botID).Scan(
			&doc.BotID, &doc.SchemaVersion, &doc.Content, &doc.Revision, &contentHash, &updatedAt,
		)
	}
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if contentHash.Valid {
		doc.ContentHash = contentHash.String
	}
	if updatedAt.Valid {
		doc.UpdatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", updatedAt.String, time.Local)
		if doc.UpdatedAt.IsZero() {
			doc.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt.String)
		}
	}
	return &doc, nil
}

// ListBotConfigDocuments 讀取全部 Bot 配置文檔，供整站配置遷移導出使用。
func (s *SQLStorage) ListBotConfigDocuments(ctx context.Context) ([]*BotConfigDocument, error) {
	if s == nil || s.db == nil {
		return nil, nil
	}
	if err := s.EnsureAppConfigDocumentTables(); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT bot_id, schema_version, content, revision, content_hash, updated_at
		FROM bot_configs ORDER BY bot_id`)
	if err != nil && isBotConfigsTableMissing(err) {
		if e2 := s.EnsureAppConfigDocumentTables(); e2 != nil {
			return nil, fmt.Errorf("補建 bot_configs 表失敗: %w (原錯: %v)", e2, err)
		}
		rows, err = s.db.QueryContext(ctx, `
		SELECT bot_id, schema_version, content, revision, content_hash, updated_at
		FROM bot_configs ORDER BY bot_id`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	docs := make([]*BotConfigDocument, 0)
	for rows.Next() {
		var doc BotConfigDocument
		var contentHash sql.NullString
		var updatedAt sql.NullString
		if err := rows.Scan(&doc.BotID, &doc.SchemaVersion, &doc.Content, &doc.Revision, &contentHash, &updatedAt); err != nil {
			return nil, err
		}
		if contentHash.Valid {
			doc.ContentHash = contentHash.String
		}
		if updatedAt.Valid {
			doc.UpdatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", updatedAt.String, time.Local)
			if doc.UpdatedAt.IsZero() {
				doc.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt.String)
			}
		}
		docs = append(docs, &doc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return docs, nil
}

// SaveBotConfigSnapshot 將 Bot 配置 JSON 寫入 bot_configs 與 bot_config_history（與 MigrateYAMLToAppConfigDB 入庫一致）
func SaveBotConfigSnapshot(ctx context.Context, st Storage, bf *config.BotConfigFile, operator, source string) (revision int, err error) {
	if st == nil || bf == nil {
		return 0, fmt.Errorf("SaveBotConfigSnapshot: storage 或配置為空")
	}
	if strings.TrimSpace(bf.BotID) == "" {
		return 0, fmt.Errorf("SaveBotConfigSnapshot: bot_id 為空")
	}
	ss, ok := st.(*SQLStorage)
	if !ok || ss == nil {
		return 0, fmt.Errorf("SaveBotConfigSnapshot: 需要主庫 *SQLStorage")
	}
	if err := ss.EnsureAppConfigDocumentTables(); err != nil {
		return 0, err
	}
	jsonBytes, err := json.Marshal(bf)
	if err != nil {
		return 0, fmt.Errorf("序列化 Bot 配置: %w", err)
	}
	tx, err := ss.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rev, err := upsertBotConfigTx(ctx, tx, ss.dbType, bf.BotID, 1, string(jsonBytes), operator, source)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return rev, nil
}

// DeleteBotConfigSnapshot 從 bot_configs 刪除指定 Bot（歷史表保留審計）
func DeleteBotConfigSnapshot(ctx context.Context, st Storage, botID string) error {
	if st == nil || strings.TrimSpace(botID) == "" {
		return fmt.Errorf("DeleteBotConfigSnapshot: 參數無效")
	}
	ss, ok := st.(*SQLStorage)
	if !ok || ss == nil {
		return fmt.Errorf("DeleteBotConfigSnapshot: 需要主庫 *SQLStorage")
	}
	if err := ss.EnsureAppConfigDocumentTables(); err != nil {
		return err
	}
	_, err := ss.db.ExecContext(ctx, `DELETE FROM bot_configs WHERE bot_id = ?`, botID)
	return err
}

// SyncBotConfigSnapshotsFromMainConfig 將主配置中的 cfg.Bots 逐條寫入 bot_configs（與 app_config 快照對齊）。
// 用於 SaveAppConfigSnapshot、main 引導等僅寫入主快照的路徑，避免與 bot_configs 文檔表不一致。
func SyncBotConfigSnapshotsFromMainConfig(ctx context.Context, st Storage, cfg *config.Config, operator, source string) error {
	if cfg == nil || len(cfg.Bots) == 0 {
		return nil
	}
	ss, ok := st.(*SQLStorage)
	if !ok || ss == nil {
		return nil
	}
	if err := ss.EnsureAppConfigDocumentTables(); err != nil {
		return err
	}
	tx, err := ss.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := syncBotConfigSnapshotsTx(ctx, tx, ss, cfg, operator, source); err != nil {
		return err
	}
	return tx.Commit()
}

func syncBotConfigSnapshotsTx(ctx context.Context, tx *sql.Tx, ss *SQLStorage, cfg *config.Config, operator, source string) error {
	if cfg == nil || len(cfg.Bots) == 0 {
		return nil
	}
	for i := range cfg.Bots {
		bc := &cfg.Bots[i]
		id := strings.TrimSpace(bc.ID)
		if id == "" {
			id = config.GenerateBotID(bc.Exchange, bc.Symbol, bc.GetMarketType())
		}
		bf := config.ConvertFromBotConfig(*bc)
		bf.UpdatedAt = time.Now().Format(time.RFC3339)
		var previousContent string
		err := tx.QueryRowContext(ctx, `SELECT content FROM bot_configs WHERE bot_id = ?`, id).Scan(&previousContent)
		if err != nil && err != sql.ErrNoRows {
			return fmt.Errorf("read bot_configs %s before sync: %w", id, err)
		}
		if err == nil && strings.TrimSpace(previousContent) != "" {
			var prev config.BotConfigFile
			if json.Unmarshal([]byte(previousContent), &prev) == nil && prev.CreatedAt != "" {
				bf.CreatedAt = prev.CreatedAt
			}
		} else if bc.CreatedAt != "" {
			bf.CreatedAt = bc.CreatedAt
		}
		jsonBytes, err := json.Marshal(bf)
		if err != nil {
			return fmt.Errorf("serialize bot config %s: %w", id, err)
		}
		if _, err := upsertBotConfigTx(ctx, tx, ss.dbType, id, 1, string(jsonBytes), operator, source); err != nil {
			return fmt.Errorf("sync bot_configs %s: %w", id, err)
		}
	}
	return nil
}

// SaveAppConfigSnapshot 將完整主配置 JSON 寫入 app_config 並追加 app_config_history，並同步 cfg.Bots 至 bot_configs。
func SaveAppConfigSnapshot(ctx context.Context, st Storage, cfg *config.Config, operator, source string) (revision int, err error) {
	return SaveAppConfigSnapshotWithBotSource(ctx, st, cfg, operator, source, "")
}

// SaveAppConfigSnapshotWithBotSource 同上；若 botHistorySource 為空，bot_config_history.source 使用 appSource，否則使用 botHistorySource。
func SaveAppConfigSnapshotWithBotSource(ctx context.Context, st Storage, cfg *config.Config, operator, appSource, botHistorySource string) (revision int, err error) {
	if st == nil || cfg == nil {
		return 0, fmt.Errorf("SaveAppConfigSnapshot: storage 或配置為空")
	}
	ss, ok := st.(*SQLStorage)
	if !ok || ss == nil {
		return 0, fmt.Errorf("SaveAppConfigSnapshot: 需要主庫 *SQLStorage")
	}
	if err := ss.EnsureAppConfigDocumentTables(); err != nil {
		return 0, err
	}
	jsonBytes, err := json.Marshal(cfg)
	if err != nil {
		return 0, fmt.Errorf("序列化配置為 JSON: %w", err)
	}
	tx, err := ss.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rev, err := upsertAppConfigTx(ctx, tx, ss.dbType, 1, string(jsonBytes), operator, appSource)
	if err != nil {
		return 0, err
	}
	botSrc := botHistorySource
	if strings.TrimSpace(botSrc) == "" {
		botSrc = appSource
	}
	if err := syncBotConfigSnapshotsTx(ctx, tx, ss, cfg, operator, botSrc); err != nil {
		return rev, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return rev, nil
}

// SaveAppConfigSnapshotFromJSON 將主配置 JSON 寫入 app_config（可含 config.Config 結構體未涵蓋的鍵，例如 security）。
func SaveAppConfigSnapshotFromJSON(ctx context.Context, st Storage, jsonBytes []byte, operator, source string) (revision int, err error) {
	if st == nil {
		return 0, fmt.Errorf("SaveAppConfigSnapshotFromJSON: storage 為空")
	}
	if strings.TrimSpace(string(jsonBytes)) == "" {
		return 0, fmt.Errorf("SaveAppConfigSnapshotFromJSON: JSON 為空")
	}
	ss, ok := st.(*SQLStorage)
	if !ok || ss == nil {
		return 0, fmt.Errorf("SaveAppConfigSnapshotFromJSON: 需要主庫 *SQLStorage")
	}
	if err := ss.EnsureAppConfigDocumentTables(); err != nil {
		return 0, err
	}
	tx, err := ss.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rev, err := upsertAppConfigTx(ctx, tx, ss.dbType, 1, string(jsonBytes), operator, source)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return rev, nil
}

// SaveConfigMigrationSnapshots atomically imports the app config and all bot
// config snapshots. File-based mirrors are intentionally handled by the caller
// only after this database transaction commits.
func SaveConfigMigrationSnapshots(ctx context.Context, st Storage, appJSON []byte, botConfigs []*config.BotConfigFile, operator, source string) (revision int, err error) {
	if st == nil || len(appJSON) == 0 || !json.Valid(appJSON) {
		return 0, fmt.Errorf("SaveConfigMigrationSnapshots: app config must be valid JSON")
	}
	ss, ok := st.(*SQLStorage)
	if !ok || ss == nil {
		return 0, fmt.Errorf("SaveConfigMigrationSnapshots: requires primary *SQLStorage")
	}
	if err := ss.EnsureAppConfigDocumentTables(); err != nil {
		return 0, err
	}
	serializedBots := make([]struct {
		id      string
		content string
	}, 0, len(botConfigs))
	seen := make(map[string]struct{}, len(botConfigs))
	for _, bot := range botConfigs {
		if bot == nil || config.ValidateBotConfigID(bot.BotID) != nil {
			return 0, fmt.Errorf("SaveConfigMigrationSnapshots: bot_id is required")
		}
		id := bot.BotID
		if _, exists := seen[id]; exists {
			return 0, fmt.Errorf("SaveConfigMigrationSnapshots: duplicate bot_id %q", id)
		}
		seen[id] = struct{}{}
		content, err := json.Marshal(bot)
		if err != nil {
			return 0, fmt.Errorf("serialize bot config %s: %w", id, err)
		}
		serializedBots = append(serializedBots, struct {
			id      string
			content string
		}{id: id, content: string(content)})
	}
	tx, err := ss.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	revision, err = upsertAppConfigTx(ctx, tx, ss.dbType, 1, string(appJSON), operator, source)
	if err != nil {
		return 0, err
	}
	for _, bot := range serializedBots {
		if _, err := upsertBotConfigTx(ctx, tx, ss.dbType, bot.id, 1, bot.content, operator, source); err != nil {
			return 0, fmt.Errorf("save migrated bot config %s: %w", bot.id, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return revision, nil
}

// upsertAppConfigTx 寫入主配置與歷史（同一事務）
func upsertAppConfigTx(ctx context.Context, tx *sql.Tx, dbType string, schemaVersion int, contentJSON string, operator, source string) (int, error) {
	return upsertAppConfigTxAtRevision(ctx, tx, dbType, schemaVersion, contentJSON, operator, source, 0)
}

var ErrAppConfigRevisionChanged = errors.New("app_config revision changed")

// SaveAppConfigDocumentAtRevision updates only the main document and history.
// It does not touch per-Bot snapshots. A stale writer cannot replace a newer revision.
func (s *SQLStorage) SaveAppConfigDocumentAtRevision(ctx context.Context, expected int, content, operator, source string) (int, error) {
	if expected < 1 || strings.TrimSpace(content) == "" {
		return 0, fmt.Errorf("main configuration content and expected revision are required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rev, err := upsertAppConfigTxAtRevision(ctx, tx, s.dbType, 1, content, operator, source, expected)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return rev, nil
}

func upsertAppConfigTxAtRevision(ctx context.Context, tx *sql.Tx, dbType string, schemaVersion int, contentJSON string, operator, source string, expected int) (int, error) {
	protectedContent, err := protectAppConfigSecrets(contentJSON, dbType != "mysql")
	if err != nil {
		return 0, err
	}
	contentJSON = protectedContent
	version, err := ensureAppConfigEncryptionMigrationRow(ctx, tx, dbType)
	if err != nil {
		return 0, err
	}
	if version < appConfigCredentialEncryptionVersion {
		if err := protectAppConfigHistory(ctx, tx, dbType); err != nil {
			return 0, err
		}
		if err := markAppConfigEncryptionMigrationComplete(ctx, tx); err != nil {
			return 0, err
		}
	}
	hash := sha256Hex(contentJSON)
	var curRev sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT revision FROM app_config WHERE id = ?`, appConfigSingletonID).Scan(&curRev)
	nextRev := 1
	if err == nil && curRev.Valid {
		nextRev = int(curRev.Int64) + 1
	} else if err != nil && err != sql.ErrNoRows {
		return 0, err
	}

	histTimeExpr := `datetime('now')`
	if dbType == "mysql" {
		histTimeExpr = `CURRENT_TIMESTAMP`
	}
	if expected > 0 {
		if !curRev.Valid || curRev.Int64 != int64(expected) {
			return 0, ErrAppConfigRevisionChanged
		}
		query := fmt.Sprintf(`UPDATE app_config SET schema_version = ?, content = ?, revision = ?, content_hash = ?, updated_at = %s WHERE id = ? AND revision = ?`, histTimeExpr)
		result, err := tx.ExecContext(ctx, query, schemaVersion, contentJSON, nextRev, hash, appConfigSingletonID, expected)
		if err != nil {
			return 0, err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return 0, err
		}
		if rows != 1 {
			return 0, ErrAppConfigRevisionChanged
		}
	}
	qHist := fmt.Sprintf(`
		INSERT INTO app_config_history (revision, content, content_hash, operator, source, created_at)
		VALUES (?, ?, ?, ?, ?, %s)`, histTimeExpr)
	if _, err := tx.ExecContext(ctx, qHist, nextRev, contentJSON, hash, nullStr(operator), nullStr(source)); err != nil {
		return 0, err
	}
	if expected > 0 {
		return nextRev, nil
	}

	if dbType == "mysql" {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO app_config (id, schema_version, content, revision, content_hash, updated_at)
			VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
			ON DUPLICATE KEY UPDATE schema_version=VALUES(schema_version), content=VALUES(content), revision=VALUES(revision), content_hash=VALUES(content_hash), updated_at=CURRENT_TIMESTAMP`,
			appConfigSingletonID, schemaVersion, contentJSON, nextRev, hash); err != nil {
			return 0, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO app_config (id, schema_version, content, revision, content_hash, updated_at)
			VALUES (?, ?, ?, ?, ?, datetime('now'))
			ON CONFLICT(id) DO UPDATE SET
				schema_version=excluded.schema_version,
				content=excluded.content,
				revision=excluded.revision,
				content_hash=excluded.content_hash,
				updated_at=datetime('now')`,
			appConfigSingletonID, schemaVersion, contentJSON, nextRev, hash); err != nil {
			return 0, err
		}
	}
	return nextRev, nil
}

func nullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// upsertBotConfigTx 寫入單個 Bot 配置與歷史（同一事務）
func upsertBotConfigTx(ctx context.Context, tx *sql.Tx, dbType string, botID string, schemaVersion int, contentJSON string, operator, source string) (int, error) {
	hash := sha256Hex(contentJSON)
	var curRev sql.NullInt64
	err := tx.QueryRowContext(ctx, `SELECT revision FROM bot_configs WHERE bot_id = ?`, botID).Scan(&curRev)
	nextRev := 1
	if err == nil && curRev.Valid {
		nextRev = int(curRev.Int64) + 1
	} else if err != nil && err != sql.ErrNoRows {
		return 0, err
	}
	histTimeExpr := `datetime('now')`
	if dbType == "mysql" {
		histTimeExpr = `CURRENT_TIMESTAMP`
	}
	qHist := fmt.Sprintf(`
		INSERT INTO bot_config_history (bot_id, revision, content, content_hash, operator, source, created_at)
		VALUES (?, ?, ?, ?, ?, ?, %s)`, histTimeExpr)
	if _, err := tx.ExecContext(ctx, qHist, botID, nextRev, contentJSON, hash, nullStr(operator), nullStr(source)); err != nil {
		return 0, err
	}
	if dbType == "mysql" {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO bot_configs (bot_id, schema_version, content, revision, content_hash, updated_at)
			VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
			ON DUPLICATE KEY UPDATE schema_version=VALUES(schema_version), content=VALUES(content), revision=VALUES(revision), content_hash=VALUES(content_hash), updated_at=CURRENT_TIMESTAMP`,
			botID, schemaVersion, contentJSON, nextRev, hash); err != nil {
			return 0, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO bot_configs (bot_id, schema_version, content, revision, content_hash, updated_at)
			VALUES (?, ?, ?, ?, ?, datetime('now'))
			ON CONFLICT(bot_id) DO UPDATE SET
				schema_version=excluded.schema_version,
				content=excluded.content,
				revision=excluded.revision,
				content_hash=excluded.content_hash,
				updated_at=datetime('now')`,
			botID, schemaVersion, contentJSON, nextRev, hash); err != nil {
			return 0, err
		}
	}
	return nextRev, nil
}

// MigrateYAMLMode 主配置 YAML 入庫模式
type MigrateYAMLMode int

const (
	// MigrateYAMLModeCLI 手動遷移：已存在 app_config 時需 QUANTMESH_MIGRATE_APP_CONFIG_FORCE=1
	MigrateYAMLModeCLI MigrateYAMLMode = iota
	// MigrateYAMLModeAuto 啟動自動遷移：已存在有效快照則跳過（不報錯）
	MigrateYAMLModeAuto
)

// MigrateYAMLToAppConfigDB 將主 config.yaml 與 bots/*/config.yaml 寫入主庫文檔表。
// 返回 migrated=true 表示本次寫入了數據庫（可用於歸檔 YAML）。
func MigrateYAMLToAppConfigDB(ctx context.Context, st Storage, mainConfigPath, botsDir string, mode MigrateYAMLMode) (bool, error) {
	ss, ok := st.(*SQLStorage)
	if !ok || ss == nil {
		return false, fmt.Errorf("MigrateYAMLToAppConfigDB: 需要主庫 *SQLStorage")
	}
	if err := ss.EnsureAppConfigDocumentTables(); err != nil {
		return false, fmt.Errorf("確保 app_config 文檔表: %w", err)
	}
	doc, err := ss.GetAppConfigDocument(ctx)
	if err != nil {
		return false, err
	}
	hasExisting := doc != nil && doc.Revision > 0 && strings.TrimSpace(doc.Content) != ""
	if mode == MigrateYAMLModeAuto {
		if hasExisting {
			return false, nil
		}
	} else {
		if hasExisting && os.Getenv("QUANTMESH_MIGRATE_APP_CONFIG_FORCE") != "1" {
			return false, fmt.Errorf("app_config 已存在（revision=%d），設置環境變量 QUANTMESH_MIGRATE_APP_CONFIG_FORCE=1 後重試", doc.Revision)
		}
	}

	op := "cli"
	src := "migrate_yaml"
	if mode == MigrateYAMLModeAuto {
		op = "auto"
		src = "auto_startup"
	}

	cfg, err := config.LoadConfig(mainConfigPath)
	if err != nil {
		return false, err
	}
	jsonBytes, err := json.Marshal(cfg)
	if err != nil {
		return false, err
	}
	tx, err := ss.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	if _, err := upsertAppConfigTx(ctx, tx, ss.dbType, 1, string(jsonBytes), op, src); err != nil {
		return false, err
	}

	if botsDir == "" {
		botsDir = "./bots"
	}
	entries, err := os.ReadDir(botsDir)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		botID := e.Name()
		p := filepath.Join(botsDir, botID, "config.yaml")
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var bf config.BotConfigFile
		if err := yaml.Unmarshal(data, &bf); err != nil {
			return false, fmt.Errorf("解析 bot %s 配置: %w", botID, err)
		}
		botJSON, err := json.Marshal(bf)
		if err != nil {
			return false, err
		}
		if _, err := upsertBotConfigTx(ctx, tx, ss.dbType, botID, 1, string(botJSON), op, src); err != nil {
			return false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// loadConfigFromAppConfigDocument 從已打開的主庫讀取 app_config 並解析為 Config（無有效快照時返回 nil, nil）。
func loadConfigFromAppConfigDocument(st *SQLStorage) (*config.Config, error) {
	if st == nil {
		return nil, nil
	}
	if err := ProtectAppConfigCredentials(context.Background(), st); err != nil {
		return nil, fmt.Errorf("protect persisted app config credentials: %w", err)
	}
	doc, err := st.GetAppConfigDocument(context.Background())
	if err != nil {
		return nil, err
	}
	if doc == nil || doc.Revision < 1 || strings.TrimSpace(doc.Content) == "" {
		return nil, nil
	}
	return config.LoadConfigFromJSON([]byte(doc.Content))
}

// LoadConfigFromAppConfigDBIfExists 在磁盤無 config.yaml 時嘗試從主庫 app_config 加載快照。
// 優先嘗試 SQLite 文件路徑（歷史行為）；若無有效快照且設置了 QUANTMESH_DATABASE_DSN（MySQL 連接串），則再嘗試 MySQL（純 RDS 部署可不依賴本地 quantmesh.db）。
func LoadConfigFromAppConfigDBIfExists(sqlitePath string) (*config.Config, error) {
	trySQLite := strings.TrimSpace(sqlitePath) != ""
	if trySQLite {
		st, err := NewSQLStorage(sqlitePath)
		if err != nil {
			return nil, err
		}
		cfg, err := loadConfigFromAppConfigDocument(st)
		_ = st.Close()
		if err != nil {
			return nil, err
		}
		if cfg != nil {
			return cfg, nil
		}
	}

	dsn := strings.TrimSpace(os.Getenv("QUANTMESH_DATABASE_DSN"))
	if dsn != "" && IsMySQLStorageDSNString(dsn) {
		st, err := NewMySQLStorage(dsn)
		if err != nil {
			return nil, err
		}
		cfg, err := loadConfigFromAppConfigDocument(st)
		_ = st.Close()
		if err != nil {
			return nil, err
		}
		return cfg, nil
	}
	if dsn != "" && IsPostgresStorageDSNString(dsn) {
		cfg, err := loadConfigFromPostgresAppConfigDocument(dsn)
		if err != nil {
			return nil, err
		}
		return cfg, nil
	}

	return nil, nil
}

func loadConfigFromPostgresAppConfigDocument(dsn string) (*config.Config, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开 PostgreSQL app_config 失败: %w", err)
	}
	defer db.Close()

	var content string
	err = db.QueryRow(`SELECT content FROM app_config WHERE id = $1`, appConfigSingletonID).Scan(&content)
	if err == sql.ErrNoRows || isAppConfigTableMissing(err) || strings.TrimSpace(content) == "" {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("读取 PostgreSQL app_config 失败: %w", err)
	}
	return config.LoadConfigFromJSON([]byte(content))
}

// ApplyAppConfigFromDBIfPresent 若 app_config 有有效快照則覆蓋內存中的 *Config（環境變量 QUANTMESH_USE_APP_CONFIG=0 可禁用）
func ApplyAppConfigFromDBIfPresent(st Storage, cfg **config.Config) error {
	if cfg == nil || *cfg == nil {
		return nil
	}
	if os.Getenv("QUANTMESH_USE_APP_CONFIG") == "0" {
		return nil
	}
	ss, ok := st.(*SQLStorage)
	if !ok || ss == nil {
		return nil
	}
	doc, err := ss.GetAppConfigDocument(context.Background())
	if err != nil {
		return err
	}
	if doc == nil || doc.Revision < 1 || strings.TrimSpace(doc.Content) == "" {
		return nil
	}
	newCfg, err := config.LoadConfigFromJSON([]byte(doc.Content))
	if err != nil {
		return fmt.Errorf("從數據庫加載 app_config 失敗: %w", err)
	}
	*cfg = newCfg
	return nil
}

// RefreshTradingConfigFromPrimarySource 與 main 啟動順序一致：先加載命令行 YAML（若路徑非空），再由 app_config 覆蓋，最後應用環境變量對存儲路徑等的覆蓋。
// 用於 Bot 啟動前刷新內存配置，使持倉安全檢查等使用主庫中最新的 fee_rate 等欄位。
func RefreshTradingConfigFromPrimarySource(yamlPath string, st Storage, cfg **config.Config) error {
	if cfg == nil || *cfg == nil {
		return nil
	}
	if strings.TrimSpace(yamlPath) != "" {
		c, err := config.LoadConfig(yamlPath)
		if err != nil {
			return fmt.Errorf("重新加載主配置 YAML 失敗: %w", err)
		}
		*cfg = c
	}
	if st != nil {
		if err := ApplyAppConfigFromDBIfPresent(st, cfg); err != nil {
			return fmt.Errorf("從主庫重新加載 app_config 失敗: %w", err)
		}
	}
	config.ApplyStoragePathFromEnv(*cfg)
	config.ApplyDatabaseDSNFromEnv(*cfg)
	return nil
}
