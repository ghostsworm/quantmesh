package web

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"quantmesh/config"
	"quantmesh/exchange"
	qmi18n "quantmesh/i18n"
	"quantmesh/logger"
	"quantmesh/storage"
)

// BotResponse Bot 列表項
type BotResponse struct {
	BotID         string  `json:"bot_id"`
	Name          string  `json:"name"`
	Exchange      string  `json:"exchange"`
	Symbol        string  `json:"symbol"`
	MarketType    string  `json:"market_type"`
	Running       bool    `json:"running"`
	StopPending   bool    `json:"stop_pending,omitempty"`
	CurrentPrice  float64 `json:"current_price,omitempty"`
	TotalPnL      float64 `json:"total_pnl,omitempty"`
	TotalTrades   int     `json:"total_trades,omitempty"`
	RiskTriggered bool    `json:"risk_triggered,omitempty"`
	// RiskTriggerMessage K 線風控與深度風控的最近說明（與運行時 lastMsg 一致，多條以分號拼接）
	RiskTriggerMessage    string                     `json:"risk_trigger_message,omitempty"`
	Uptime                int64                      `json:"uptime,omitempty"`
	PriceInterval         float64                    `json:"price_interval,omitempty"`          // 價格間隔
	ProfitSpread          float64                    `json:"profit_spread,omitempty"`           // 利潤間距
	OrderQuantity         float64                    `json:"order_quantity,omitempty"`          // 每單金額
	TotalAllocatedCapital float64                    `json:"total_allocated_capital,omitempty"` // 總投入資金
	Strategies            []BotStrategyInfo          `json:"strategies,omitempty"`              // 該 Bot 配置的策略列表
	Leverage              float64                    `json:"leverage,omitempty"`                // 杠杆倍數
	MaxCapitalRatio       float64                    `json:"max_capital_ratio,omitempty"`       // 最大資金占用比例 (0.1-1.0)
	BuyWindowSize         int                        `json:"buy_window_size,omitempty"`         // 買窗大小（用於計算平倉價）
	CreatedAt             string                     `json:"created_at,omitempty"`              // 創建時間 ISO 8601
	StoppedAt             string                     `json:"stopped_at,omitempty"`              // 停止時間 ISO 8601（僅當已停止時有值）
	HedgeGroupName        string                     `json:"hedge_group_name,omitempty"`        // 所屬對沖組名稱，空則非對沖
	Direction             string                     `json:"direction,omitempty"`               // 網格/策略方向：LONG/SHORT/BOTH
	LastStartError        string                     `json:"last_start_error,omitempty"`        // 安全錯誤碼；不得包含底層交易所錯誤文本
	LastStartErrorAt      string                     `json:"last_start_error_at,omitempty"`     // 失敗時間 RFC3339
	Testnet               bool                       `json:"testnet"`                           // 是否測試網（與當前 exchanges[exchange].testnet 一致，無交易所條目時回退 Bot 記錄）
	FundingCarryRuntime   *FundingCarryRuntimeStatus `json:"funding_carry_runtime,omitempty"`
}

// BotStrategyInfo Bot 策略信息（用于列表显示）
type BotStrategyInfo struct {
	Type   string  `json:"type"`   // 策略类型，如 grid, dca, martingale
	Weight float64 `json:"weight"` // 策略权重（资金分配比例）
	Name   string  `json:"name"`   // 策略显示名称
}

// BotDetailResponse Bot 詳情（含持倉、訂單等）
type BotDetailResponse struct {
	BotResponse
	Config *config.BotConfig `json:"config,omitempty"`
}

// BotManagerProvider Bot 管理提供者（由 main 注入）
type BotManagerProvider interface {
	ListBots() []BotResponse
	GetBot(botID string) (*BotDetailResponse, bool)
	StartBot(ctx context.Context, botCfg config.BotConfig) error
	StopBot(botID string) error
	EnableBot(botID string) error // 啟用 Bot（從數據庫移除禁用標記）
}

// BotRemovalCoordinator serializes safe stops and config removal against Bot starts.
type BotRemovalCoordinator interface {
	StopBotsAndPersistRemoval(botIDs []string, persistRemoval func() error) error
}

// Bot 管理提供者由 main 在啟動時註冊，但 postBotStart 等處會在
// 新起的 goroutine 裡讀取它，構成跨 goroutine 的共享狀態，必須加鎖。
var (
	bmProviderMu  sync.RWMutex
	bmProviderRef BotManagerProvider
)

// FindGroupNameByBotID 若 botID 屬於某個 BotGroup，返回該組名稱；否則返回空字串（供 main 等調用）
func FindGroupNameByBotID(cfg *config.Config, botID string) string {
	if cfg == nil || cfg.BotGroups == nil {
		return ""
	}
	for _, g := range cfg.BotGroups {
		for _, id := range g.BotIDs {
			if id == botID {
				return g.Name
			}
		}
	}
	return ""
}

// RegisterBotManagerProvider 註冊 Bot 管理提供者
func RegisterBotManagerProvider(provider BotManagerProvider) {
	bmProviderMu.Lock()
	bmProviderRef = provider
	bmProviderMu.Unlock()
}

// botManagerProvider 讀取已註冊的 Bot 管理提供者（可能為 nil，調用方需判空）
func botManagerProvider() BotManagerProvider {
	bmProviderMu.RLock()
	defer bmProviderMu.RUnlock()
	return bmProviderRef
}

func botHasAccountWalletCapitalReservation(parent context.Context, botID string) (bool, error) {
	if parent == nil {
		return false, fmt.Errorf("account wallet reservation check requires request context")
	}
	var store storage.Storage
	if primaryStorageForAppConfig != nil {
		store = primaryStorageForAppConfig
	} else if storageServiceProvider != nil {
		store = storageServiceProvider.GetStorage()
	}
	if store == nil {
		return false, fmt.Errorf("account wallet reservation storage is unavailable")
	}
	checker, ok := store.(storage.AccountWalletCapitalReservationBotChecker)
	if !ok {
		return false, fmt.Errorf("storage cannot verify account wallet reservations")
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	reserved, err := checker.HasAccountWalletCapitalReservation(ctx, botID)
	if err != nil {
		return false, fmt.Errorf("verify Bot account wallet reservations: %w", err)
	}
	return reserved, nil
}

func runCoordinatedBotRemoval(provider BotManagerProvider, botIDs []string, persistRemoval func() error) error {
	coordinator, ok := provider.(BotRemovalCoordinator)
	if !ok {
		return fmt.Errorf("Bot manager cannot serialize removal against concurrent starts")
	}
	return coordinator.StopBotsAndPersistRemoval(botIDs, persistRemoval)
}

func sameBotIDs(first, second []string) bool {
	if len(first) != len(second) {
		return false
	}
	counts := make(map[string]int, len(first))
	for _, botID := range first {
		counts[botID]++
	}
	for _, botID := range second {
		if counts[botID] == 0 {
			return false
		}
		counts[botID]--
	}
	return true
}

// CreateBotRequest Bot 創建請求（含策略配置）
type CreateBotRequest struct {
	Name                  string                    `json:"name"`
	Exchange              string                    `json:"exchange"`
	Symbol                string                    `json:"symbol"`
	MarketType            string                    `json:"market_type"`
	Testnet               bool                      `json:"testnet"`
	Strategies            []config.StrategyInstance `json:"strategies"`
	TotalAllocatedCapital float64                   `json:"total_allocated_capital"`
	PriceInterval         float64                   `json:"price_interval"`
	ProfitSpread          float64                   `json:"profit_spread"`
	OrderQuantity         float64                   `json:"order_quantity"`
	MinOrderValue         float64                   `json:"min_order_value"`
	BuyWindowSize         int                       `json:"buy_window_size"`
	SellWindowSize        int                       `json:"sell_window_size"`
	ReconcileInterval     int                       `json:"reconcile_interval"`
	OrderCleanupThreshold int                       `json:"order_cleanup_threshold"`
	CleanupBatchSize      int                       `json:"cleanup_batch_size"`
	MarginLockDurationSec int                       `json:"margin_lock_duration_seconds"`
	PositionSafetyCheck   int                       `json:"position_safety_check"`
	Direction             string                    `json:"direction"`
	PriceLow              float64                   `json:"price_low"`
	PriceHigh             float64                   `json:"price_high"`
	TriggerPrice          float64                   `json:"trigger_price"`
	GridMode              string                    `json:"grid_mode"`
	GridShiftEnabled      bool                      `json:"grid_shift_enabled"`
	GridShiftStep         float64                   `json:"grid_shift_step"`
	CloseOnStop           bool                      `json:"close_on_stop"`
	// 網格風控配置（創建時填寫，建好後在 Bot 詳情可見）
	GridRiskControlEnabled          bool    `json:"grid_risk_control_enabled"`
	GridRiskControlStopLossRatio    float64 `json:"grid_risk_control_stop_loss_ratio"`
	GridRiskControlTakeProfitRatio  float64 `json:"grid_risk_control_take_profit_trigger_ratio"`
	GridRiskControlTrailingRatio    float64 `json:"grid_risk_control_trailing_take_profit_ratio"`
	GridRiskControlTrendFilter      bool    `json:"grid_risk_control_trend_filter_enabled"`
	GridRiskControlMaxGridLayers    int     `json:"grid_risk_control_max_grid_layers"`
	GridRiskControlMaxOpenOrdersCap int     `json:"grid_risk_control_max_open_orders_at_cap"`

	// 網格自動重建配置
	AutoRebuildEnabled             bool    `json:"auto_rebuild_enabled"`
	AutoRebuildCheckInterval       int     `json:"auto_rebuild_check_interval_minutes"`
	AutoRebuildPriceDeviation      int     `json:"auto_rebuild_price_deviation_layers"`
	AutoRebuildOrderExpire         int     `json:"auto_rebuild_order_expire_minutes"`
	AutoRebuildExpiredRatio        float64 `json:"auto_rebuild_expired_order_ratio"`
	AutoRebuildMode                string  `json:"auto_rebuild_mode"`
	AutoRebuildMaxPerHour          int     `json:"auto_rebuild_max_per_hour"`
	AutoRebuildMinInterval         int     `json:"auto_rebuild_min_interval"`
	AutoRebuildRequireTrendConfirm bool    `json:"auto_rebuild_require_trend_confirm"`

	// 智能掛單配置
	SmartOrderEnabled              bool    `json:"smart_order_enabled"`
	SmartOrderMaxOpenOrders        int     `json:"smart_order_max_open_orders"`
	SmartOrderOpenOrderDistance    float64 `json:"smart_order_open_order_distance"`
	SmartOrderOnlyCloseFilledSlots bool    `json:"smart_order_only_close_filled_slots"`
	SmartOrderProgressivePlacement bool    `json:"smart_order_progressive_placement"`
	SmartOrderLeadSlots            int     `json:"smart_order_lead_slots"`

	// 三級火箭網格
	RocketTieredGrid *config.RocketTieredGridConfig `json:"rocket_tiered_grid,omitempty"`

	// FundingPerpSpread 雙永续跨所資金費差（market_type=funding_perp_spread 時必填）
	FundingPerpSpread *config.FundingPerpSpreadConfig `json:"funding_perp_spread,omitempty"`

	// SpotInventoryPolicy 現貨網格庫存策略：conservative（預設）/ adopt_all
	SpotInventoryPolicy string `json:"spot_inventory_policy,omitempty"`

	// TradingOverrides 按 Bot 覆蓋 R5 全局配置（未設置項沿用全局）
	TradingOverrides *config.BotTradingOverrides `json:"trading_overrides,omitempty"`
}

// buildGridRiskControlFromRequest 從創建請求構建 GridRiskControl
func buildGridRiskControlFromRequest(req CreateBotRequest) config.GridRiskControl {
	grc := config.GridRiskControl{
		Enabled:                 req.GridRiskControlEnabled,
		StopLossRatio:           req.GridRiskControlStopLossRatio,
		TakeProfitTriggerRatio:  req.GridRiskControlTakeProfitRatio,
		TrailingTakeProfitRatio: req.GridRiskControlTrailingRatio,
		TrendFilterEnabled:      req.GridRiskControlTrendFilter,
		MaxGridLayers:           req.GridRiskControlMaxGridLayers,
		MaxOpenOrdersAtCap:      req.GridRiskControlMaxOpenOrdersCap,
	}
	return grc
}

// buildGridAutoRebuildFromRequest 從創建請求構建 GridAutoRebuildConfig
func buildGridAutoRebuildFromRequest(req CreateBotRequest) config.GridAutoRebuildConfig {
	arc := config.GridAutoRebuildConfig{
		Enabled:              req.AutoRebuildEnabled,
		CheckIntervalMinutes: req.AutoRebuildCheckInterval,
		PriceDeviationLayers: req.AutoRebuildPriceDeviation,
		OrderExpireMinutes:   req.AutoRebuildOrderExpire,
		ExpiredOrderRatio:    req.AutoRebuildExpiredRatio,
		RebuildMode:          req.AutoRebuildMode,
		MaxRebuildsPerHour:   req.AutoRebuildMaxPerHour,
		MinRebuildInterval:   req.AutoRebuildMinInterval,
		RequireTrendConfirm:  req.AutoRebuildRequireTrendConfirm,
	}
	return arc
}

// buildSmartOrderFromRequest 從創建請求構建 SmartOrderConfig
func buildSmartOrderFromRequest(req CreateBotRequest) config.SmartOrderConfig {
	soc := config.SmartOrderConfig{
		Enabled:              req.SmartOrderEnabled,
		MaxOpenOrders:        req.SmartOrderMaxOpenOrders,
		OpenOrderDistance:    req.SmartOrderOpenOrderDistance,
		OnlyCloseFilledSlots: req.SmartOrderOnlyCloseFilledSlots,
		ProgressivePlacement: req.SmartOrderProgressivePlacement,
		LeadSlots:            req.SmartOrderLeadSlots,
	}
	return soc
}

// botConfigForRunningConflictCheck 優先從主配置或 GetBot 取完整 BotConfig，否則用列表項構造最小配置供 BotsConflict 使用。
func botConfigForRunningConflictCheck(resp *BotResponse, cfg *config.Config) *config.BotConfig {
	if resp == nil {
		return nil
	}
	if cfg != nil && botManagerProvider() != nil {
		if detail, ok := botManagerProvider().GetBot(resp.BotID); ok && detail != nil && detail.Config != nil {
			return detail.Config
		}
		for i := range cfg.Bots {
			id := cfg.Bots[i].ID
			if id == "" {
				id = config.BotIDOrGenerate(cfg.Bots[i])
			}
			if id == resp.BotID {
				return &cfg.Bots[i]
			}
		}
	}
	mt := resp.MarketType
	if mt == "" {
		mt = "futures"
	}
	return &config.BotConfig{
		Exchange:   resp.Exchange,
		Symbol:     resp.Symbol,
		MarketType: mt,
	}
}

// postBotCreate 創建 Bot
// POST /api/bots/create
func postBotCreate(c *gin.Context) {
	if configManager == nil {
		respondError(c, http.StatusServiceUnavailable, "error.config_manager_unavailable")
		return
	}
	var req CreateBotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "error.invalid_request", err)
		return
	}
	mt := req.MarketType
	if mt == "" {
		mt = "futures"
	}
	if !config.ValidMarketType(mt) {
		respondError(c, http.StatusBadRequest, "error.invalid_market_type")
		return
	}
	if mt == config.MarketTypeFundingPerpSpread && req.FundingPerpSpread != nil {
		if req.Exchange == "" {
			req.Exchange = strings.TrimSpace(req.FundingPerpSpread.LegA.Exchange)
		}
		if req.Symbol == "" {
			req.Symbol = strings.TrimSpace(req.FundingPerpSpread.LegA.Symbol)
		}
	}
	if req.Exchange == "" || req.Symbol == "" {
		respondError(c, http.StatusBadRequest, "error.invalid_bot_config")
		return
	}

	cfg, err := GetLatestConfig()
	if err != nil || cfg == nil {
		respondError(c, http.StatusInternalServerError, "error.config_load_failed")
		return
	}

	if mt == config.MarketTypeFundingCarry {
		if len(req.Strategies) != 1 || req.Strategies[0].Type != "funding_carry" {
			lang := GetLanguage(c)
			msg := qmi18n.TWithLang(lang, "error.funding_carry_single_strategy", nil)
			c.JSON(http.StatusBadRequest, gin.H{
				"error":     msg,
				"error_key": "error.funding_carry_single_strategy",
			})
			return
		}
	}
	if mt == config.MarketTypeFundingPerpSpread {
		if err := config.ValidateFundingPerpSpread(req.FundingPerpSpread); err != nil {
			respondError(c, http.StatusBadRequest, "error.invalid_bot_config", err)
			return
		}
		if len(req.Strategies) != 1 || req.Strategies[0].Type != "funding_perp_spread" {
			lang := GetLanguage(c)
			msg := qmi18n.TWithLang(lang, "error.funding_perp_spread_single_strategy", nil)
			c.JSON(http.StatusBadRequest, gin.H{
				"error":     msg,
				"error_key": "error.funding_perp_spread_single_strategy",
			})
			return
		}
	}
	if err := config.ValidateBotTradingOverrides(cfg, req.TradingOverrides); err != nil {
		respondError(c, http.StatusBadRequest, "error.invalid_bot_config", err)
		return
	}

	candidate := config.BotConfig{
		Exchange:          req.Exchange,
		Symbol:            req.Symbol,
		MarketType:        mt,
		FundingPerpSpread: req.FundingPerpSpread,
		Strategies:        req.Strategies,
	}

	// 1. 檢查對沖組占用：若該交易對已被對沖組占用，拒絕
	symbolKey := config.GenerateBotID(req.Exchange, req.Symbol, mt)
	for _, b := range cfg.Bots {
		id := b.ID
		if id == "" {
			id = config.GenerateBotID(b.Exchange, b.Symbol, b.GetMarketType())
		}
		existingKey := config.GenerateBotID(b.Exchange, b.Symbol, b.GetMarketType())
		if existingKey == symbolKey {
			if groupName := FindGroupNameByBotID(cfg, id); groupName != "" {
				logger.Warn("⚠️ [Bot創建] 衝突：%s 已被對沖組「%s」占用", symbolKey, groupName)
				c.JSON(http.StatusConflict, gin.H{
					"error":      "symbol_used_by_hedge_group",
					"error_key":  "error.bot_symbol_used_by_hedge_group",
					"group_name": groupName,
				})
				return
			}
		}
	}

	// 1b. 期貨腿 / 資金費套利互斥（含雙永续兩腿）
	// 同一交易對可保留多份配置；若既有 Bot 已停止運行（或已停用且未在列表中），不阻擋新建。
	for i := range cfg.Bots {
		b := &cfg.Bots[i]
		id := b.ID
		if id == "" {
			id = config.BotIDOrGenerate(*b)
		}
		if !config.BotsConflict(b, &candidate) {
			continue
		}
		if botManagerProvider() != nil {
			var running bool
			found := false
			for _, r := range botManagerProvider().ListBots() {
				if r.BotID != id {
					continue
				}
				found = true
				running = r.Running
				break
			}
			if found && !running {
				continue
			}
			if !found && !b.IsEnabled() {
				continue
			}
		} else if !b.IsEnabled() {
			continue
		}
		logger.Warn("⚠️ [Bot創建] 與既有 Bot [%s] 配置衝突", id)
		c.JSON(http.StatusConflict, gin.H{
			"error":     "symbol_market_conflict",
			"error_key": "error.bot_symbol_market_conflict",
			"bot_id":    id,
		})
		return
	}

	// 2. 檢查運行中衝突（運行中 Bot 可能尚未寫回主配置快照）
	if botManagerProvider() != nil {
		for _, resp := range botManagerProvider().ListBots() {
			if !resp.Running {
				continue
			}
			running := botConfigForRunningConflictCheck(&resp, cfg)
			if running == nil {
				continue
			}
			if config.BotsConflict(running, &candidate) {
				logger.Warn("⚠️ [Bot創建] 與運行中 Bot [%s] 衝突", resp.BotID)
				c.JSON(http.StatusConflict, gin.H{
					"error":     "symbol_running",
					"error_key": "error.bot_symbol_running",
					"bot_id":    resp.BotID,
				})
				return
			}
		}
	}

	// 3. 使用 UUID 作為新 Bot 的唯一 ID，支持同一交易對多個 Bot 配置（僅一個可運行）
	botID := config.GenerateUniqueBotID()

	// 構建 BotConfig
	name := req.Name
	if name == "" {
		switch mt {
		case "spot":
			name = req.Symbol + " (spot)"
		case config.MarketTypeFundingCarry:
			name = req.Symbol + " (funding_carry)"
		case config.MarketTypeFundingPerpSpread:
			name = req.Symbol + " (funding_perp_spread)"
		default:
			name = req.Symbol + " (futures)"
		}
	}
	bc := config.BotConfig{
		ID:                    botID,
		Name:                  name,
		CreatedAt:             time.Now().Format(time.RFC3339),
		Exchange:              req.Exchange,
		Symbol:                req.Symbol,
		MarketType:            mt,
		Testnet:               req.Testnet,
		Enabled:               config.BoolPtr(true),
		Strategies:            req.Strategies,
		TotalAllocatedCapital: req.TotalAllocatedCapital,
		PriceInterval:         req.PriceInterval,
		ProfitSpread:          req.ProfitSpread,
		OrderQuantity:         req.OrderQuantity,
		MinOrderValue:         req.MinOrderValue,
		BuyWindowSize:         req.BuyWindowSize,
		SellWindowSize:        req.SellWindowSize,
		ReconcileInterval:     req.ReconcileInterval,
		OrderCleanupThreshold: req.OrderCleanupThreshold,
		CleanupBatchSize:      req.CleanupBatchSize,
		MarginLockDurationSec: req.MarginLockDurationSec,
		PositionSafetyCheck:   req.PositionSafetyCheck,
		Direction:             req.Direction,
		PriceLow:              req.PriceLow,
		PriceHigh:             req.PriceHigh,
		TriggerPrice:          req.TriggerPrice,
		GridMode:              req.GridMode,
		GridShiftEnabled:      req.GridShiftEnabled,
		GridShiftStep:         req.GridShiftStep,
		CloseOnStop:           req.CloseOnStop,
		GridRiskControl:       buildGridRiskControlFromRequest(req),
		AutoRebuild:           buildGridAutoRebuildFromRequest(req),
		SmartOrder:            buildSmartOrderFromRequest(req),
		RocketTieredGrid:      req.RocketTieredGrid,
		FundingPerpSpread:     req.FundingPerpSpread,
		SpotInventoryPolicy:   config.NormalizeSpotInventoryPolicy(req.SpotInventoryPolicy),
		TradingOverrides:      req.TradingOverrides,
	}
	if bc.ReconcileInterval <= 0 {
		bc.ReconcileInterval = 60
	}
	if bc.OrderCleanupThreshold <= 0 {
		bc.OrderCleanupThreshold = 50
	}
	if bc.CleanupBatchSize <= 0 {
		bc.CleanupBatchSize = 10
	}
	if bc.MarginLockDurationSec <= 0 {
		bc.MarginLockDurationSec = 10
	}
	if bc.PositionSafetyCheck <= 0 {
		bc.PositionSafetyCheck = config.DefaultPositionSafetyCheck
	}
	if bc.Direction == "" {
		bc.Direction = "LONG"
	}
	if bc.MinOrderValue <= 0 {
		bc.MinOrderValue = 20
	}
	// 若無策略，預設 grid（funding_carry 則預設資金費套利）
	if len(bc.Strategies) == 0 {
		if mt == config.MarketTypeFundingCarry {
			bc.Strategies = []config.StrategyInstance{{Type: "funding_carry", Weight: 1.0, Config: map[string]interface{}{}}}
		} else if mt == config.MarketTypeFundingPerpSpread {
			bc.Strategies = []config.StrategyInstance{{Type: "funding_perp_spread", Weight: 1.0, Config: map[string]interface{}{}}}
		} else {
			bc.Strategies = []config.StrategyInstance{{Type: "grid", Weight: 1.0, Config: map[string]interface{}{}}}
		}
	}

	cfg.Bots = append(cfg.Bots, bc)
	if err := fileConfigManager.UpdateConfigWithBotHistorySource(cfg, "post_bot_create"); err != nil {
		respondError(c, http.StatusInternalServerError, "error.config_save_failed", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "bot_id": botID})
}

// getBots 獲取 Bot 列表
// GET /api/bots
func getBots(c *gin.Context) {
	if botManagerProvider() == nil {
		c.JSON(http.StatusOK, gin.H{"bots": []BotResponse{}})
		return
	}
	bots := botManagerProvider().ListBots()
	c.JSON(http.StatusOK, gin.H{"bots": bots})
}

// getBotByID 獲取 Bot 詳情
// GET /api/bots/:id
func getBotByID(c *gin.Context) {
	botID := c.Param("id")
	if botID == "" {
		respondError(c, http.StatusBadRequest, "error.invalid_bot_id")
		return
	}
	if botManagerProvider() == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Bot manager not available"})
		return
	}
	bot, ok := botManagerProvider().GetBot(botID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Bot not found"})
		return
	}
	c.JSON(http.StatusOK, bot)
}

// postBotStart 啟動 Bot（異步執行，避免長時間阻塞導致請求超時）
// POST /api/bots/:id/start
func postBotStart(c *gin.Context) {
	botID := c.Param("id")
	if botID == "" {
		respondError(c, http.StatusBadRequest, "error.invalid_bot_id")
		return
	}
	if c.Request.Context().Err() != nil {
		c.JSON(http.StatusRequestTimeout, gin.H{"error": "bot_start_cancelled", "start_accepted": false})
		return
	}
	// Pin the provider for the entire accepted job; a later registration must
	// not redirect this request to a different manager after enable succeeds.
	provider := botManagerProvider()
	if provider == nil {
		respondError(c, http.StatusServiceUnavailable, "error.bot_manager_unavailable")
		return
	}
	cfg, err := GetLatestConfig()
	if err != nil || cfg == nil {
		respondError(c, http.StatusInternalServerError, "error.config_load_failed")
		return
	}
	var botCfg *config.BotConfig
	for i := range cfg.Bots {
		id := cfg.Bots[i].ID
		if id == "" {
			id = config.GenerateBotID(cfg.Bots[i].Exchange, cfg.Bots[i].Symbol, cfg.Bots[i].GetMarketType())
		}
		if id == botID {
			botCfg = &cfg.Bots[i]
			break
		}
	}
	if botCfg == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Bot config not found"})
		return
	}
	// 已在運行則直接返回成功
	if bot, ok := provider.GetBot(botID); ok && bot.Running {
		c.JSON(http.StatusOK, gin.H{"ok": true, "bot_id": botID})
		return
	}
	// 用戶點擊啟動時，先清除數據庫中的禁用標記（若之前通過 Web UI 停止過）
	// 否則 StartBot 會因 bot_disabled_in_database 失敗，而 API 已返回 202，前端輪詢 60s 無果
	if c.Request.Context().Err() != nil {
		c.JSON(http.StatusRequestTimeout, gin.H{"error": "bot_start_cancelled", "start_accepted": false})
		return
	}
	if err := provider.EnableBot(botID); err != nil {
		logger.Warn("⚠️ [%s] 無法確認啟用狀態，拒絕派發啟動", botID)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "bot_start_enable_failed", "start_accepted": false})
		return
	}
	if c.Request.Context().Err() != nil {
		// Enable may already have persisted. Reject dispatch without asserting
		// that the enabled flag was rolled back or disabling the Bot implicitly.
		c.JSON(http.StatusRequestTimeout, gin.H{"error": "bot_start_cancelled", "start_accepted": false})
		return
	}
	// 異步啟動，避免 WebSocket 連接、價格獲取等耗時操作阻塞請求導致超時
	bc := *botCfg
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("❌ [%s] Bot 啟動時發生 panic；底層診斷未輸出至通用日誌", botID)
			}
		}()
		ctx := context.Background()
		if err := provider.StartBot(ctx, bc); err != nil {
			logger.Error("❌ [%s] [%s] Bot 異步啟動失敗；底層診斷未輸出至通用日誌", botID, bc.Symbol)
		}
	}()
	c.JSON(http.StatusAccepted, gin.H{
		"ok":      true,
		"bot_id":  botID,
		"status":  "starting",
		"message": "Bot 正在啟動，請稍後刷新狀態",
	})
}

// deleteBot 刪除 Bot（若屬於對沖組則禁止）
// DELETE /api/bots/:id
func deleteBot(c *gin.Context) {
	botID := c.Param("id")
	if botID == "" {
		respondError(c, http.StatusBadRequest, "error.invalid_bot_id")
		return
	}
	if configManager == nil {
		respondError(c, http.StatusServiceUnavailable, "error.config_manager_unavailable")
		return
	}
	cfg, err := GetLatestConfig()
	if err != nil || cfg == nil {
		respondError(c, http.StatusInternalServerError, "error.config_load_failed")
		return
	}
	if cfg.BotHasOptionProtectionGroup(botID) {
		c.JSON(http.StatusConflict, gin.H{"error": "bot_in_option_protection_group"})
		return
	}
	if groupName := FindGroupNameByBotID(cfg, botID); groupName != "" {
		logger.Warn("⚠️ [Bot刪除] 拒絕：%s 屬於對沖組「%s」，禁止單獨刪除", botID, groupName)
		c.JSON(http.StatusForbidden, gin.H{
			"error":      "bot_in_hedge_group",
			"error_key":  "error.bot_in_hedge_group_cannot_delete",
			"group_name": groupName,
		})
		return
	}
	var found bool
	for _, b := range cfg.Bots {
		id := b.ID
		if id == "" {
			id = config.GenerateBotID(b.Exchange, b.Symbol, b.GetMarketType())
		}
		if id == botID {
			found = true
		}
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "Bot not found"})
		return
	}
	provider := botManagerProvider()
	if provider == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "bot_manager_unavailable"})
		return
	}
	failureKind := ""
	persistRemoval := func() error {
		reserved, err := botHasAccountWalletCapitalReservation(c.Request.Context(), botID)
		if err != nil {
			failureKind = "reservation_verification"
			return err
		}
		if reserved {
			failureKind = "reservation_retained"
			return fmt.Errorf("Bot %s still owns an account wallet capital reservation", botID)
		}
		if err := verifyBotRecoveryConfiguration(c.Request.Context(), botID); err != nil {
			failureKind = "recovery_configuration"
			return err
		}
		if err := fileConfigManager.UpdateConfigUsing(func(current *config.Config) error {
			if current.BotHasOptionProtectionGroup(botID) {
				failureKind = "option_protection_group"
				return errBotProtectionGroupMembership
			}
			if groupName := FindGroupNameByBotID(current, botID); groupName != "" {
				failureKind = "group_changed"
				return fmt.Errorf("Bot %s was added to group %s while deletion was pending", botID, groupName)
			}
			var currentBots []config.BotConfig
			foundCurrent := false
			for _, bot := range current.Bots {
				id := bot.ID
				if id == "" {
					id = config.GenerateBotID(bot.Exchange, bot.Symbol, bot.GetMarketType())
				}
				if id == botID {
					foundCurrent = true
					continue
				}
				currentBots = append(currentBots, bot)
			}
			if !foundCurrent {
				failureKind = "bot_disappeared"
				return fmt.Errorf("Bot %s was already removed from the current configuration", botID)
			}
			current.Bots = currentBots
			return nil
		}); err != nil {
			if failureKind == "" {
				failureKind = "config_persist"
			}
			return err
		}
		removeBotConfigSnapshotBestEffort(botID)
		return nil
	}
	if err := runCoordinatedBotRemoval(provider, []string{botID}, persistRemoval); err != nil {
		switch failureKind {
		case "recovery_configuration":
			respondRecoveryConfigurationError(c, err)
		case "reservation_verification":
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "bot_capital_reservation_verification_unavailable"})
		case "reservation_retained":
			c.JSON(http.StatusConflict, gin.H{"error": "bot_capital_reservation_not_released"})
		case "option_protection_group":
			c.JSON(http.StatusConflict, gin.H{"error": "bot_in_option_protection_group"})
		case "group_changed":
			c.JSON(http.StatusConflict, gin.H{"error": "bot_in_hedge_group"})
		case "bot_disappeared":
			c.JSON(http.StatusNotFound, gin.H{"error": "Bot not found"})
		case "config_persist":
			respondError(c, http.StatusInternalServerError, "error.config_save_failed", err)
		default:
			respondError(c, http.StatusInternalServerError, "error.stop_bot_failed", err)
		}
		logger.Warn("⚠️ [Bot刪除] %s 未完成：%v", botID, err)
		return
	}
	logger.Info("✅ [Bot刪除] 已移除 %s", botID)
	c.JSON(http.StatusOK, gin.H{"ok": true, "bot_id": botID})
}

// botCfgByID 在主配置快照中按 ID 查找 Bot（與 GenerateBotID 回退規則一致）。
func botCfgByID(cfg *config.Config, botID string) *config.BotConfig {
	if cfg == nil || botID == "" {
		return nil
	}
	for i := range cfg.Bots {
		id := cfg.Bots[i].ID
		if id == "" {
			id = config.GenerateBotID(cfg.Bots[i].Exchange, cfg.Bots[i].Symbol, cfg.Bots[i].GetMarketType())
		}
		if id == botID {
			return &cfg.Bots[i]
		}
	}
	return nil
}

// postBotStop 停止 Bot
// POST /api/bots/:id/stop
func postBotStop(c *gin.Context) {
	botID := c.Param("id")
	if botID == "" {
		respondError(c, http.StatusBadRequest, "error.invalid_bot_id")
		return
	}
	if botManagerProvider() == nil {
		respondError(c, http.StatusServiceUnavailable, "error.bot_manager_unavailable")
		return
	}
	if err := botManagerProvider().StopBot(botID); err != nil {
		respondError(c, http.StatusInternalServerError, "error.bot_stop_failed", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "bot_id": botID})
}

// postBotEnable 啟用 Bot（從數據庫移除禁用標記）
// POST /api/bots/:id/enable
func postBotEnable(c *gin.Context) {
	botID := c.Param("id")
	if botID == "" {
		respondError(c, http.StatusBadRequest, "error.invalid_bot_id")
		return
	}
	if botManagerProvider() == nil {
		respondError(c, http.StatusServiceUnavailable, "error.bot_manager_unavailable")
		return
	}
	if err := botManagerProvider().EnableBot(botID); err != nil {
		respondError(c, http.StatusInternalServerError, "error.bot_enable_failed", err)
		return
	}
	logger.Info("✅ [Bot啟用] 已從數據庫移除禁用標記 %s", botID)
	c.JSON(http.StatusOK, gin.H{"ok": true, "bot_id": botID})
}

// CreateBotGroupRequest Bot 組創建請求（對沖模式）
type CreateBotGroupRequest struct {
	Name        string             `json:"name"`
	Type        string             `json:"type"` // futures_spot_hedge, long_short_hedge
	HedgeConfig config.HedgeConfig `json:"hedge_config"`
	FuturesBot  CreateBotRequest   `json:"futures_bot"`
	SpotBot     CreateBotRequest   `json:"spot_bot"`
}

func buildBotGroupConsistency(group config.BotGroup) gin.H {
	total := len(group.BotIDs)
	runningIDs := make([]string, 0, total)
	stoppedIDs := make([]string, 0, total)

	for _, botID := range group.BotIDs {
		isRunning := false
		if botManagerProvider() != nil {
			if bot, ok := botManagerProvider().GetBot(botID); ok && bot != nil && bot.Running {
				isRunning = true
			}
		}
		if isRunning {
			runningIDs = append(runningIDs, botID)
		} else {
			stoppedIDs = append(stoppedIDs, botID)
		}
	}

	runningCount := len(runningIDs)
	status := "all_stopped"
	alert := false
	message := "all legs are stopped"
	switch {
	case runningCount == total && total > 0:
		status = "fully_running"
		message = "all legs are running"
	case runningCount > 0 && runningCount < total:
		alert = true
		if runningCount == 1 && total == 2 {
			status = "single_leg_running"
			message = "hedge group is running with only one leg"
		} else {
			status = "partial_running"
			message = "hedge group has partial legs running"
		}
	}

	return gin.H{
		"status":          status,
		"alert":           alert,
		"running_bot_ids": runningIDs,
		"stopped_bot_ids": stoppedIDs,
		"running_count":   runningCount,
		"total_count":     total,
		"message":         message,
	}
}

func buildBotGroupResponse(group config.BotGroup) gin.H {
	return gin.H{
		"id":           group.ID,
		"name":         group.Name,
		"type":         group.Type,
		"bot_ids":      group.BotIDs,
		"hedge_config": group.HedgeConfig,
		"consistency":  buildBotGroupConsistency(group),
	}
}

// getBotGroups 獲取 Bot 組列表
// GET /api/bot-groups
func getBotGroups(c *gin.Context) {
	if configManager == nil {
		c.JSON(http.StatusOK, gin.H{"bot_groups": []config.BotGroup{}})
		return
	}
	cfg, err := GetLatestConfig()
	if err != nil || cfg == nil {
		c.JSON(http.StatusOK, gin.H{"bot_groups": []config.BotGroup{}})
		return
	}
	groups := cfg.BotGroups
	if groups == nil {
		groups = []config.BotGroup{}
	}
	resp := make([]gin.H, 0, len(groups))
	for _, g := range groups {
		resp = append(resp, buildBotGroupResponse(g))
	}
	c.JSON(http.StatusOK, gin.H{"bot_groups": resp})
}

// getBotGroupByID 獲取 Bot 組詳情
// GET /api/bot-groups/:id
func getBotGroupByID(c *gin.Context) {
	groupID := c.Param("id")
	if groupID == "" {
		respondError(c, http.StatusBadRequest, "error.invalid_group_id")
		return
	}
	if configManager == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Config manager not available"})
		return
	}
	cfg, err := GetLatestConfig()
	if err != nil || cfg == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Config load failed"})
		return
	}
	for _, g := range cfg.BotGroups {
		if g.ID == groupID {
			c.JSON(http.StatusOK, gin.H{"bot_group": buildBotGroupResponse(g)})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Bot group not found"})
}

// postBotGroupCreate 創建 Bot 組（原子化創建 futures+spot 兩個 Bot）
// POST /api/bot-groups
func postBotGroupCreate(c *gin.Context) {
	if fileConfigManager == nil {
		respondError(c, http.StatusServiceUnavailable, "error.config_manager_unavailable")
		return
	}
	var req CreateBotGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "error.invalid_request", err)
		return
	}
	if req.Type == "" {
		req.Type = "futures_spot_hedge"
	}
	if req.Type != "futures_spot_hedge" && req.Type != "long_short_hedge" && req.Type != "spot_grid_futures_hedge" && req.Type != "spot_grid_short_futures_long_hedge" {
		respondError(c, http.StatusBadRequest, "error.invalid_group_type")
		return
	}
	if req.FuturesBot.Exchange == "" || req.FuturesBot.Symbol == "" ||
		req.SpotBot.Exchange == "" || req.SpotBot.Symbol == "" {
		respondError(c, http.StatusBadRequest, "error.invalid_bot_config")
		return
	}
	req.FuturesBot.MarketType = "futures"
	req.SpotBot.MarketType = "spot"

	isSpotPrimary := req.Type == "spot_grid_futures_hedge" || req.Type == "spot_grid_short_futures_long_hedge"
	isSpotGridShortFuturesLong := req.Type == "spot_grid_short_futures_long_hedge"

	cfg, err := GetLatestConfig()
	if err != nil || cfg == nil {
		respondError(c, http.StatusInternalServerError, "error.config_load_failed")
		return
	}

	futuresID := config.GenerateBotID(req.FuturesBot.Exchange, req.FuturesBot.Symbol, "futures")
	spotID := config.GenerateBotID(req.SpotBot.Exchange, req.SpotBot.Symbol, "spot")

	// 1. 檢查對沖組占用：若該 ID 已被對沖組占用，拒絕
	for _, b := range cfg.Bots {
		id := b.ID
		if id == "" {
			id = config.GenerateBotID(b.Exchange, b.Symbol, b.GetMarketType())
		}
		if (id == futuresID || id == spotID) && FindGroupNameByBotID(cfg, id) != "" {
			groupName := FindGroupNameByBotID(cfg, id)
			logger.Warn("⚠️ [對沖組創建] 衝突：%s 已被對沖組「%s」占用", id, groupName)
			c.JSON(http.StatusConflict, gin.H{
				"error":      "symbol_used_by_hedge_group",
				"error_key":  "error.bot_symbol_used_by_hedge_group",
				"group_name": groupName,
			})
			return
		}
	}

	// 2. 檢查運行中衝突：若同一交易對已有 Bot 在運行，拒絕（與單 Bot 創建邏輯一致）
	if botManagerProvider() != nil {
		for _, resp := range botManagerProvider().ListBots() {
			if !resp.Running {
				continue
			}
			if (strings.EqualFold(resp.Exchange, req.FuturesBot.Exchange) &&
				strings.EqualFold(resp.Symbol, req.FuturesBot.Symbol) &&
				strings.EqualFold(resp.MarketType, "futures")) ||
				(strings.EqualFold(resp.Exchange, req.SpotBot.Exchange) &&
					strings.EqualFold(resp.Symbol, req.SpotBot.Symbol) &&
					strings.EqualFold(resp.MarketType, "spot")) {
				logger.Warn("⚠️ [對沖組創建] 衝突：%s/%s 已有 Bot [%s] 在運行", req.FuturesBot.Symbol, resp.MarketType, resp.BotID)
				c.JSON(http.StatusConflict, gin.H{
					"error":     "symbol_running",
					"error_key": "error.bot_symbol_running",
					"bot_id":    resp.BotID,
				})
				return
			}
		}
	}

	// 3. 移除已停止的同 ID 舊 Bot，避免重複（對沖組將創建新的 futuresID/spotID）
	var filteredBots []config.BotConfig
	for _, b := range cfg.Bots {
		id := b.ID
		if id == "" {
			id = config.GenerateBotID(b.Exchange, b.Symbol, b.GetMarketType())
		}
		if id != futuresID && id != spotID {
			filteredBots = append(filteredBots, b)
		}
	}
	cfg.Bots = filteredBots

	groupID := "bg-" + uuid.New().String()[:8]
	groupName := req.Name
	if groupName == "" {
		groupName = req.FuturesBot.Symbol + " Hedge"
	}

	// 構建兩個 BotConfig
	futuresName := req.FuturesBot.Name
	if futuresName == "" {
		futuresName = req.FuturesBot.Symbol + " (futures)"
	}
	spotName := req.SpotBot.Name
	if spotName == "" {
		spotName = req.SpotBot.Symbol + " (spot)"
	}

	createdAt := time.Now().Format(time.RFC3339)
	bcFutures := config.BotConfig{
		ID:                    futuresID,
		Name:                  futuresName,
		CreatedAt:             createdAt,
		Exchange:              req.FuturesBot.Exchange,
		Symbol:                req.FuturesBot.Symbol,
		MarketType:            "futures",
		Testnet:               req.FuturesBot.Testnet,
		Enabled:               config.BoolPtr(true),
		Strategies:            req.FuturesBot.Strategies,
		TotalAllocatedCapital: req.FuturesBot.TotalAllocatedCapital,
		PriceInterval:         req.FuturesBot.PriceInterval,
		ProfitSpread:          req.FuturesBot.ProfitSpread,
		OrderQuantity:         req.FuturesBot.OrderQuantity,
		MinOrderValue:         req.FuturesBot.MinOrderValue,
		BuyWindowSize:         req.FuturesBot.BuyWindowSize,
		SellWindowSize:        req.FuturesBot.SellWindowSize,
		ReconcileInterval:     req.FuturesBot.ReconcileInterval,
		OrderCleanupThreshold: req.FuturesBot.OrderCleanupThreshold,
		CleanupBatchSize:      req.FuturesBot.CleanupBatchSize,
		MarginLockDurationSec: req.FuturesBot.MarginLockDurationSec,
		PositionSafetyCheck:   req.FuturesBot.PositionSafetyCheck,
		Direction:             req.FuturesBot.Direction,
		PriceLow:              req.FuturesBot.PriceLow,
		PriceHigh:             req.FuturesBot.PriceHigh,
		TriggerPrice:          req.FuturesBot.TriggerPrice,
		GridMode:              req.FuturesBot.GridMode,
		GridShiftEnabled:      req.FuturesBot.GridShiftEnabled,
		GridShiftStep:         req.FuturesBot.GridShiftStep,
		CloseOnStop:           req.FuturesBot.CloseOnStop,
		GridRiskControl:       buildGridRiskControlFromRequest(req.FuturesBot),
	}
	if len(bcFutures.Strategies) == 0 {
		bcFutures.Strategies = []config.StrategyInstance{{Type: "grid", Weight: 1.0, Config: map[string]interface{}{}}}
	}
	if isSpotGridShortFuturesLong {
		bcFutures.Strategies = []config.StrategyInstance{{Type: "futures_long", Weight: 1.0, Config: map[string]interface{}{}}}
	}
	applyBotDefaults(&bcFutures)

	bcSpot := config.BotConfig{
		ID:                    spotID,
		Name:                  spotName,
		CreatedAt:             createdAt,
		Exchange:              req.SpotBot.Exchange,
		Symbol:                req.SpotBot.Symbol,
		MarketType:            "spot",
		Testnet:               req.SpotBot.Testnet,
		Enabled:               config.BoolPtr(true),
		Strategies:            req.SpotBot.Strategies,
		TotalAllocatedCapital: req.SpotBot.TotalAllocatedCapital,
		PriceInterval:         req.SpotBot.PriceInterval,
		ProfitSpread:          req.SpotBot.ProfitSpread,
		OrderQuantity:         req.SpotBot.OrderQuantity,
		MinOrderValue:         req.SpotBot.MinOrderValue,
		BuyWindowSize:         req.SpotBot.BuyWindowSize,
		SellWindowSize:        req.SpotBot.SellWindowSize,
		ReconcileInterval:     req.SpotBot.ReconcileInterval,
		OrderCleanupThreshold: req.SpotBot.OrderCleanupThreshold,
		CleanupBatchSize:      req.SpotBot.CleanupBatchSize,
		MarginLockDurationSec: req.SpotBot.MarginLockDurationSec,
		PositionSafetyCheck:   req.SpotBot.PositionSafetyCheck,
		Direction:             req.SpotBot.Direction,
		PriceLow:              req.SpotBot.PriceLow,
		PriceHigh:             req.SpotBot.PriceHigh,
		TriggerPrice:          req.SpotBot.TriggerPrice,
		GridMode:              req.SpotBot.GridMode,
		GridShiftEnabled:      req.SpotBot.GridShiftEnabled,
		GridShiftStep:         req.SpotBot.GridShiftStep,
		CloseOnStop:           req.SpotBot.CloseOnStop,
		GridRiskControl:       buildGridRiskControlFromRequest(req.SpotBot),
	}
	if len(bcSpot.Strategies) == 0 {
		bcSpot.Strategies = []config.StrategyInstance{{Type: "grid", Weight: 1.0, Config: map[string]interface{}{}}}
	}
	if isSpotGridShortFuturesLong {
		bcSpot.Direction = "SHORT"
		bcSpot.UseSpotMargin = true
	}
	// 若現貨腿為 spot_short（借幣做空），啟用 UseSpotMargin 並注入 group_id
	for i := range bcSpot.Strategies {
		if bcSpot.Strategies[i].Type == "spot_short" {
			bcSpot.UseSpotMargin = true
			if bcSpot.Strategies[i].Config == nil {
				bcSpot.Strategies[i].Config = make(map[string]interface{})
			}
			bcSpot.Strategies[i].Config["group_id"] = groupID
			break
		}
	}
	// 若現貨腿為 spot_long（買入持倉對沖做空），注入 group_id（無需借幣）
	for i := range bcSpot.Strategies {
		if bcSpot.Strategies[i].Type == "spot_long" {
			if bcSpot.Strategies[i].Config == nil {
				bcSpot.Strategies[i].Config = make(map[string]interface{})
			}
			bcSpot.Strategies[i].Config["group_id"] = groupID
			break
		}
	}
	// 若合約腿為 futures_short（現貨網格+合約對沖）或 futures_long（現貨做空+合約做多對沖），注入 group_id
	for i := range bcFutures.Strategies {
		if bcFutures.Strategies[i].Type == "futures_short" || bcFutures.Strategies[i].Type == "futures_long" {
			if bcFutures.Strategies[i].Config == nil {
				bcFutures.Strategies[i].Config = make(map[string]interface{})
			}
			bcFutures.Strategies[i].Config["group_id"] = groupID
			break
		}
	}
	applyBotDefaults(&bcSpot)

	hedgeCfg := req.HedgeConfig
	if hedgeCfg.HedgeRatio <= 0 {
		hedgeCfg.HedgeRatio = 0.5
	}
	if hedgeCfg.RebalanceInterval <= 0 {
		hedgeCfg.RebalanceInterval = 3600
	}
	if hedgeCfg.ShortNotionalRatio <= 0 {
		hedgeCfg.ShortNotionalRatio = 0.25
	}
	if hedgeCfg.HedgeTriggerLayers <= 0 {
		hedgeCfg.HedgeTriggerLayers = 3
	}
	// 從合約腿繼承方向，供 HedgeCoordinator 決定發 target_spot_short / target_spot_long / target_futures_short / target_futures_long
	if hedgeCfg.Direction == "" {
		if isSpotGridShortFuturesLong {
			hedgeCfg.Direction = "SHORT" // 現貨網格做空，發 target_futures_long
		} else if isSpotPrimary {
			hedgeCfg.Direction = "LONG" // 現貨網格做多，發 target_futures_short
		} else {
			d := req.FuturesBot.Direction
			if d == "" {
				d = "LONG"
			}
			hedgeCfg.Direction = d
		}
	}
	if isSpotPrimary {
		hedgeCfg.PrimaryLeg = "spot"
	}

	var group config.BotGroup
	var botsToAppend []config.BotConfig
	if isSpotPrimary {
		// 現貨主腿：BotIDs = [spotID, futuresID]，spot 跑 grid，futures 跑 futures_short
		group = config.BotGroup{
			ID:          groupID,
			Name:        groupName,
			Type:        req.Type,
			BotIDs:      []string{spotID, futuresID},
			HedgeConfig: hedgeCfg,
		}
		botsToAppend = []config.BotConfig{bcSpot, bcFutures}
	} else {
		group = config.BotGroup{
			ID:          groupID,
			Name:        groupName,
			Type:        req.Type,
			BotIDs:      []string{futuresID, spotID},
			HedgeConfig: hedgeCfg,
		}
		botsToAppend = []config.BotConfig{bcFutures, bcSpot}
	}

	if cfg.BotGroups == nil {
		cfg.BotGroups = []config.BotGroup{}
	}
	cfg.BotGroups = append(cfg.BotGroups, group)
	cfg.Bots = append(cfg.Bots, botsToAppend...)

	if err := fileConfigManager.UpdateConfigWithBotHistorySource(cfg, "post_bot_group_create"); err != nil {
		respondError(c, http.StatusInternalServerError, "error.config_save_failed", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "group_id": groupID, "bot_ids": []string{futuresID, spotID}})
}

func applyBotDefaults(bc *config.BotConfig) {
	if bc.ReconcileInterval <= 0 {
		bc.ReconcileInterval = 60
	}
	if bc.OrderCleanupThreshold <= 0 {
		bc.OrderCleanupThreshold = 50
	}
	if bc.CleanupBatchSize <= 0 {
		bc.CleanupBatchSize = 10
	}
	if bc.MarginLockDurationSec <= 0 {
		bc.MarginLockDurationSec = 10
	}
	if bc.PositionSafetyCheck <= 0 {
		bc.PositionSafetyCheck = config.DefaultPositionSafetyCheck
	}
	if bc.Direction == "" {
		bc.Direction = "LONG"
	}
	if bc.MinOrderValue <= 0 {
		bc.MinOrderValue = 20
	}
}

// deleteBotGroup 刪除 Bot 組
// DELETE /api/bot-groups/:id
func deleteBotGroup(c *gin.Context) {
	groupID := c.Param("id")
	if groupID == "" {
		respondError(c, http.StatusBadRequest, "error.invalid_group_id")
		return
	}
	if fileConfigManager == nil {
		respondError(c, http.StatusServiceUnavailable, "error.config_manager_unavailable")
		return
	}
	cfg, err := GetLatestConfig()
	if err != nil || cfg == nil {
		respondError(c, http.StatusInternalServerError, "error.config_load_failed")
		return
	}
	var botIDsToRemove []string
	for _, g := range cfg.BotGroups {
		if g.ID == groupID {
			botIDsToRemove = g.BotIDs
		}
	}
	if len(botIDsToRemove) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Bot group not found"})
		return
	}
	for _, botID := range botIDsToRemove {
		if cfg.BotHasOptionProtectionGroup(botID) {
			c.JSON(http.StatusConflict, gin.H{"error": "bot_in_option_protection_group"})
			return
		}
	}
	provider := botManagerProvider()
	if provider == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "bot_manager_unavailable"})
		return
	}
	failureKind := ""
	persistRemoval := func() error {
		for _, botID := range botIDsToRemove {
			reserved, err := botHasAccountWalletCapitalReservation(c.Request.Context(), botID)
			if err != nil {
				failureKind = "reservation_verification"
				return err
			}
			if reserved {
				failureKind = "reservation_retained"
				return fmt.Errorf("Bot %s still owns an account wallet capital reservation", botID)
			}
			if err := verifyBotRecoveryConfiguration(c.Request.Context(), botID); err != nil {
				failureKind = "recovery_configuration"
				return err
			}
		}
		if err := fileConfigManager.UpdateConfigUsing(func(current *config.Config) error {
			var currentGroup *config.BotGroup
			var currentGroups []config.BotGroup
			for index := range current.BotGroups {
				group := current.BotGroups[index]
				if group.ID == groupID {
					currentGroup = &group
					continue
				}
				currentGroups = append(currentGroups, group)
			}
			if currentGroup == nil {
				failureKind = "group_disappeared"
				return fmt.Errorf("Bot group %s was already removed", groupID)
			}
			if !sameBotIDs(currentGroup.BotIDs, botIDsToRemove) {
				failureKind = "group_changed"
				return fmt.Errorf("Bot group %s changed while deletion was pending", groupID)
			}
			removeSet := make(map[string]bool, len(botIDsToRemove))
			for _, id := range botIDsToRemove {
				if current.BotHasOptionProtectionGroup(id) {
					failureKind = "option_protection_group"
					return errBotProtectionGroupMembership
				}
				removeSet[id] = true
			}
			var currentBots []config.BotConfig
			for _, bot := range current.Bots {
				id := bot.ID
				if id == "" {
					id = config.GenerateBotID(bot.Exchange, bot.Symbol, bot.GetMarketType())
				}
				if !removeSet[id] {
					currentBots = append(currentBots, bot)
				}
			}
			current.BotGroups = currentGroups
			current.Bots = currentBots
			return nil
		}); err != nil {
			if failureKind == "" {
				failureKind = "config_persist"
			}
			return err
		}
		for _, id := range botIDsToRemove {
			removeBotConfigSnapshotBestEffort(id)
		}
		return nil
	}
	if err := runCoordinatedBotRemoval(provider, botIDsToRemove, persistRemoval); err != nil {
		switch failureKind {
		case "recovery_configuration":
			respondRecoveryConfigurationError(c, err)
		case "reservation_verification":
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "bot_capital_reservation_verification_unavailable"})
		case "reservation_retained":
			c.JSON(http.StatusConflict, gin.H{"error": "bot_capital_reservation_not_released"})
		case "option_protection_group":
			c.JSON(http.StatusConflict, gin.H{"error": "bot_in_option_protection_group"})
		case "group_changed":
			c.JSON(http.StatusConflict, gin.H{"error": "bot_group_changed"})
		case "group_disappeared":
			c.JSON(http.StatusNotFound, gin.H{"error": "Bot group not found"})
		case "config_persist":
			respondError(c, http.StatusInternalServerError, "error.config_save_failed", err)
		default:
			respondError(c, http.StatusInternalServerError, "error.stop_bot_failed", err)
		}
		logger.Warn("⚠️ [Bot組刪除] %s 未完成：%v", groupID, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "group_id": groupID})
}

// UpdateBotStrategyRequest 更新 Bot 策略請求
type UpdateBotStrategyRequest struct {
	Strategies    []config.StrategyInstance `json:"strategies"`               // 策略列表
	PriceInterval *float64                  `json:"price_interval,omitempty"` // 價格間隔
	ProfitSpread  *float64                  `json:"profit_spread,omitempty"`  // 利潤間距
	OrderQuantity *float64                  `json:"order_quantity,omitempty"` // 每單金額
	PriceLow      *float64                  `json:"price_low,omitempty"`      // 網格價格下限
	PriceHigh     *float64                  `json:"price_high,omitempty"`     // 網格價格上限
	Direction     *string                   `json:"direction,omitempty"`      // 交易方向：LONG/SHORT/BOTH
	// 智能掛單配置
	SmartOrderEnabled           *bool    `json:"smart_order_enabled,omitempty"`
	SmartOrderMaxOpenOrders     *int     `json:"smart_order_max_open_orders,omitempty"`
	SmartOrderOpenOrderDistance *float64 `json:"smart_order_open_order_distance,omitempty"`

	// 三級火箭網格
	RocketTieredGrid *config.RocketTieredGridConfig `json:"rocket_tiered_grid,omitempty"`

	// SpotInventoryPolicy 現貨網格庫存策略
	SpotInventoryPolicy *string `json:"spot_inventory_policy,omitempty"`

	// TradingOverrides 按 Bot 覆蓋 R5 全局配置（整體替換 Bot 上原有的覆蓋；重啟 Bot 後生效）
	TradingOverrides *config.BotTradingOverrides `json:"trading_overrides,omitempty"`
}

// putBotStrategy 更新 Bot 策略配置
// PUT /api/bots/:id/strategy
func putBotStrategy(c *gin.Context) {
	botID := c.Param("id")
	if botID == "" {
		respondError(c, http.StatusBadRequest, "error.invalid_bot_id")
		return
	}
	if configManager == nil {
		respondError(c, http.StatusServiceUnavailable, "error.config_manager_unavailable")
		return
	}
	var req UpdateBotStrategyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "error.invalid_request", err)
		return
	}
	coordinator, ok := botManagerProvider().(BotStrategyConfigurationCoordinator)
	if !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "bot_config_lifecycle_coordination_unavailable"})
		return
	}
	var savedConfig *config.Config
	if err := withBotStrategyPersistenceContext(c.Request.Context(), coordinator, botID, func(managed bool) error {
		putBotStrategyLocked(c, botID, req, managed, &savedConfig)
		return nil
	}); err != nil && savedConfig == nil {
		if !c.Writer.Written() {
			if c.Request.Context().Err() != nil {
				c.JSON(http.StatusRequestTimeout, gin.H{"error": "bot_configuration_cancelled", "config_saved": false})
			} else {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "bot_config_lifecycle_coordination_unavailable"})
			}
		}
		return
	}
	if savedConfig != nil && !c.Writer.Written() {
		respondBotStrategyApplication(c, botID, savedConfig)
	}
}

func putBotStrategyLocked(c *gin.Context, botID string, req UpdateBotStrategyRequest, managed bool, savedConfig **config.Config) {

	cfg, err := GetLatestConfig()
	if err != nil || cfg == nil {
		respondError(c, http.StatusInternalServerError, "error.config_load_failed")
		return
	}
	baseline, err := cloneConfigSnapshot(cfg)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "error.config_load_failed")
		return
	}
	owner := botCfgByID(cfg, botID)
	if owner == nil {
		respondError(c, http.StatusNotFound, "error.bot_not_found")
		return
	}
	contractChanged := (len(req.Strategies) > 0 && !reflect.DeepEqual(req.Strategies, owner.Strategies)) ||
		(req.Direction != nil && *req.Direction != owner.Direction) ||
		(req.SpotInventoryPolicy != nil && config.NormalizeSpotInventoryPolicy(*req.SpotInventoryPolicy) != owner.SpotInventoryPolicy)
	if contractChanged {
		if managed {
			c.JSON(http.StatusConflict, gin.H{"error": "bot_running", "error_key": "error.bot_running_cannot_modify"})
			return
		}
		reserved, err := botHasAccountWalletCapitalReservation(c.Request.Context(), botID)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "bot_capital_reservation_verification_unavailable"})
			return
		}
		if reserved {
			c.JSON(http.StatusConflict, gin.H{"error": "bot_capital_reservation_not_released"})
			return
		}
		if err := verifyBotRecoveryConfiguration(c.Request.Context(), botID); err != nil {
			respondRecoveryConfigurationError(c, err)
			return
		}
	}
	if err := config.ValidateBotTradingOverrides(cfg, req.TradingOverrides); err != nil {
		respondError(c, http.StatusBadRequest, "error.invalid_bot_config", err)
		return
	}

	// 查找並更新 Bot
	found := false
	var originalStrategyType string
	for i := range cfg.Bots {
		bc := &cfg.Bots[i]
		id := bc.ID
		if id == "" {
			id = config.GenerateBotID(bc.Exchange, bc.Symbol, bc.GetMarketType())
		}
		if id == botID {
			// 檢查 Bot 是否正在運行（只對策略類型切換有限制，參數修改允許）
			isRunning := false
			if botManagerProvider() != nil {
				if bot, ok := botManagerProvider().GetBot(botID); ok {
					isRunning = bot.Running
				}
			}

			// 記錄原始策略類型
			if len(bc.Strategies) > 0 {
				originalStrategyType = bc.Strategies[0].Type
			}

			// 驗證策略變更：只能在相關策略類型之間切換
			// 網格策略 (grid) 可以切換到: grid+trend, trend, momentum
			// DCA 策略 (dca) 只能在 dca 相關策略內切換
			gridRelatedStrategies := map[string]bool{
				"grid":            true,
				"trend_following": true,
				"momentum":        true,
				"mean_reversion":  true,
			}
			dcaRelatedStrategies := map[string]bool{
				"dca":        true,
				"martingale": true,
			}

			// 只有在修改策略類型時才進行驗證
			if len(req.Strategies) > 0 {
				newStrategyType := req.Strategies[0].Type
				isOriginalGrid := gridRelatedStrategies[originalStrategyType]
				isOriginalDCA := dcaRelatedStrategies[originalStrategyType]
				isNewGrid := gridRelatedStrategies[newStrategyType]
				isNewDCA := dcaRelatedStrategies[newStrategyType]

				// 運行中不允許切換策略類型
				if isRunning && newStrategyType != originalStrategyType {
					c.JSON(http.StatusConflict, gin.H{
						"error":     "bot_running",
						"error_key": "error.bot_running_cannot_change_strategy_type",
						"message":   "Cannot change strategy type while bot is running. Parameters can be modified, but strategy type changes require stopping the bot first.",
					})
					return
				}

				// 不允許從 DCA 切換到網格類策略，或反之
				if (isOriginalDCA && isNewGrid) || (isOriginalGrid && isNewDCA) {
					respondError(c, http.StatusBadRequest, "error.invalid_strategy_change")
					return
				}
			}

			// 更新策略
			if len(req.Strategies) > 0 {
				bc.Strategies = req.Strategies
			}

			// 更新價格間隔
			if req.PriceInterval != nil {
				bc.PriceInterval = *req.PriceInterval
			}
			// 更新利潤間距
			if req.ProfitSpread != nil {
				bc.ProfitSpread = *req.ProfitSpread
			}
			// 更新每單金額
			if req.OrderQuantity != nil {
				bc.OrderQuantity = *req.OrderQuantity
			}
			// 更新網格價格下限
			if req.PriceLow != nil {
				bc.PriceLow = *req.PriceLow
			}
			// 更新網格價格上限
			if req.PriceHigh != nil {
				bc.PriceHigh = *req.PriceHigh
			}
			// 更新交易方向
			if req.Direction != nil {
				bc.Direction = *req.Direction
			}

			// 更新智能掛單配置
			if req.SmartOrderEnabled != nil {
				if bc.SmartOrder.Enabled != *req.SmartOrderEnabled {
					bc.SmartOrder.Enabled = *req.SmartOrderEnabled
					// 如果启用了智能挂单，设置默认值
					if *req.SmartOrderEnabled && bc.SmartOrder.MaxOpenOrders == 0 {
						bc.SmartOrder.MaxOpenOrders = 3
						bc.SmartOrder.OpenOrderDistance = 5
					}
				}
			}
			if req.SmartOrderMaxOpenOrders != nil {
				bc.SmartOrder.MaxOpenOrders = *req.SmartOrderMaxOpenOrders
			}
			if req.SmartOrderOpenOrderDistance != nil {
				bc.SmartOrder.OpenOrderDistance = *req.SmartOrderOpenOrderDistance
			}

			// 更新三級火箭網格
			if req.RocketTieredGrid != nil {
				bc.RocketTieredGrid = req.RocketTieredGrid
			}

			if req.SpotInventoryPolicy != nil {
				bc.SpotInventoryPolicy = config.NormalizeSpotInventoryPolicy(*req.SpotInventoryPolicy)
			}

			if req.TradingOverrides != nil {
				bc.TradingOverrides = req.TradingOverrides
			}

			found = true
			break
		}
	}

	if !found {
		respondError(c, http.StatusNotFound, "error.bot_not_found")
		return
	}

	changed := false
	if err := fileConfigManager.UpdateConfigUsingWithBotHistorySource(func(current *config.Config) error {
		if !reflect.DeepEqual(current, baseline) {
			changed = true
			return fmt.Errorf("configuration changed during strategy mutation")
		}
		if err := c.Request.Context().Err(); err != nil {
			return err
		}
		*current = *cfg
		return nil
	}, "put_bot_strategy"); err != nil {
		if changed {
			c.JSON(http.StatusConflict, gin.H{"error": "bot_configuration_changed"})
			return
		}
		respondError(c, http.StatusInternalServerError, "error.config_save_failed", err)
		return
	}

	*savedConfig = cfg
}

// Persistence releases its lifecycle lock before application acquires individual
// Bot locks. Holding the saved Bot lock here would self-deadlock and could create
// an ABBA cycle when a report applies other Bots in the same configuration.
func respondBotStrategyApplication(c *gin.Context, botID string, cfg *config.Config) {
	report := applyTradingParamsWithContext(c.Request.Context(), cfg)
	if len(report.Failed) > 0 {
		c.JSON(http.StatusConflict, gin.H{"ok": false, "config_saved": true, "error": "runtime_configuration_apply_failed", "bot_id": botID, "runtime_update": report})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":             report.Verified,
		"config_saved":   true,
		"runtime_update": report,
		"bot_id":         botID,
		"message":        "Configuration saved",
	})
}

// PreflightFundingCarryRequest 資金費套利創建前預檢
type PreflightFundingCarryRequest struct {
	Exchange string `json:"exchange"`
	Symbol   string `json:"symbol"`
}

// postBotPreflightFunding POST /api/bots/preflight-funding
func postBotPreflightFunding(c *gin.Context) {
	var req PreflightFundingCarryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "error.invalid_request", err)
		return
	}
	if req.Exchange == "" || req.Symbol == "" {
		respondError(c, http.StatusBadRequest, "error.invalid_bot_config")
		return
	}
	cfg, err := GetLatestConfig()
	if err != nil || cfg == nil {
		respondError(c, http.StatusInternalServerError, "error.config_load_failed")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()
	res, err := exchange.CheckFundingCarrySetup(ctx, cfg, req.Exchange, req.Symbol)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, res)
}
