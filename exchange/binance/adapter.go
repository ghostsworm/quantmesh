package binance

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"quantmesh/exchange/income"
	"quantmesh/logger"
	"quantmesh/utils"

	binancesdk "github.com/adshao/go-binance/v2"
	"github.com/adshao/go-binance/v2/common"
	"github.com/adshao/go-binance/v2/futures"
)

// 為了避免循環匯入，在这里定义需要的類型
type Side string
type OrderType string
type OrderStatus string
type TimeInForce string

const (
	SideBuy  Side = "BUY"
	SideSell Side = "SELL"
)

const (
	OrderTypeLimit  OrderType = "LIMIT"
	OrderTypeMarket OrderType = "MARKET"
)

const (
	OrderStatusNew             OrderStatus = "NEW"
	OrderStatusPartiallyFilled OrderStatus = "PARTIALLY_FILLED"
	OrderStatusFilled          OrderStatus = "FILLED"
	OrderStatusCanceled        OrderStatus = "CANCELED"
	OrderStatusRejected        OrderStatus = "REJECTED"
	OrderStatusExpired         OrderStatus = "EXPIRED"
)

const (
	TimeInForceGTC TimeInForce = "GTC"
	TimeInForceGTX TimeInForce = "GTX" // Post Only - 無法成為挂單方就撤销
)

type OrderRequest struct {
	Symbol               string
	Side                 Side
	Type                 OrderType
	TimeInForce          TimeInForce
	Quantity             float64
	Price                float64
	ReduceOnly           bool
	PostOnly             bool // 是否只做 Maker（使用 GTX）
	PriceDecimals        int
	ClientOrderID        string // 自定义订單ID
	StrategyName         string // 策略名称（可選，用於日志追踪）
	StrategyType         string // 策略類型（可選，如 "grid", "dca", "martingale"）
	RequireExactQuantity bool
}

type Order struct {
	OrderID        int64
	ClientOrderID  string
	Symbol         string
	Side           Side
	Type           OrderType
	Price          float64
	Quantity       float64
	ExecutedQty    float64
	ExecutedQtyRaw string
	AvgPrice       float64
	Status         OrderStatus
	CreatedAt      time.Time
	UpdateTime     int64
}

type Position struct {
	Symbol          string
	Size            float64
	MarginBorrowed  float64
	MarginInterest  float64
	MarginDebtKnown bool
	PositionSide    string
	EntryPrice      float64
	MarkPrice       float64
	UnrealizedPNL   float64
	Leverage        int
	MarginType      string
	IsolatedMargin  float64
}

type Account struct {
	TotalWalletBalance float64
	TotalMarginBalance float64
	AvailableBalance   float64
	MaxWithdrawAmount  float64
	BalanceAsset       string
	Positions          []*Position
	AccountLeverage    int // 账戶级别的杠杆倍數（從持倉中提取）
}

type OrderUpdate struct {
	OrderID              int64
	ClientOrderID        string
	Symbol               string
	Side                 Side
	Type                 OrderType
	Status               OrderStatus
	Price                float64
	Quantity             float64
	ExecutedQty          float64
	AvgPrice             float64
	UpdateTime           int64
	Commission           float64 // 本次成交手續費
	CommissionAsset      string  // 手續費幣種
	CommissionKnown      bool    // 訂單流是否提供有效的本次成交手續費字段
	CommissionIncomplete bool    // 本次手續費字段未覆蓋觀察到的全部新增累計成交量
	RealizedPnL          float64 // 已實現盈虧（交易所計算）
}

type OrderUpdateCallback func(update OrderUpdate)

// OrderBookLevel 订單簿檔位（本地類型，避免循環匯入）
type OrderBookLevel struct {
	Price    float64
	Quantity float64
}

// OrderBook 订單簿（本地類型，避免循環匯入）
type OrderBook struct {
	Symbol    string
	Bids      []OrderBookLevel
	Asks      []OrderBookLevel
	Timestamp int64
}

// BinanceAdapter 币安交易所适配器
type BinanceAdapter struct {
	client           *futures.Client
	symbol           string
	apiKey           string // 用於 SAPI 內部轉帳等
	secretKey        string
	wsManager        *WebSocketManager
	klineWSManager   *KlineWebSocketManager
	priceDecimals    int     // 價格精度（小數位數）
	quantityDecimals int     // 數量精度（小數位數）
	tickSize         float64 // 價格最小变动單位（如 0.10）
	stepSize         float64 // 數量最小变动單位（如 0.001）
	baseAsset        string  // 基础资產（交易币种），如 BTC
	quoteAsset       string  // 计價资產（結算币种），如 USDT、USD
	useTestnet       bool    // 是否使用測試網
	stopEvidenceOnly bool    // stop recovery adapter: reject every operation that can mutate account state

	// minNotionals 各交易對 MIN_NOTIONAL 過濾器下限（exchangeInfo 拉取時緩存，X3）
	minNotionals   map[string]float64
	minNotionalsMu sync.RWMutex

	// 持倉模式自檢（X5）：確認單向持倉後不再查詢；查詢失敗時按間隔重試
	positionModeMu          sync.Mutex
	positionModeVerified    bool
	positionModeHedge       bool
	positionModeLastAttempt time.Time

	// 速率限制相关
	lastAPICallTime time.Time     // 上次API調用時间
	apiCallMu       sync.Mutex    // API調用互斥鎖
	minAPIInterval  time.Duration // 最小API調用间隔

	// GetAccount 短期緩存，降低 REST 調用頻率
	accountCache            *Account
	accountCacheTime        time.Time
	accountCacheTTL         time.Duration
	accountCacheInvalidated bool
	accountCacheMu          sync.RWMutex
}

const (
	fundingIncomeMinimumSafetyLag = 2 * time.Minute
	fundingIncomeCompletionMarker = "complete_stable_double_scan_v1"
)

// FundingIncomeWindow is a read-only, stable double-scan of one frozen,
// half-open Binance USD-M FUNDING_FEE interval. TotalRows is the exact row
// count returned by both complete page scans; it is not a Binance-reported
// total (the endpoint does not provide one).
type FundingIncomeWindow struct {
	Symbol           string
	From             time.Time
	Through          time.Time
	ReadAt           time.Time
	Rows             []*income.Income
	TotalRows        uint64
	CompletionMarker string
	EvidenceHash     string
}

// FundingIncomeContinuation contains the unchanged historical prefix and the
// next contiguous window from one stable full scan. Prefix evidence makes a
// later cursor advance detect late or changed rows anywhere since InitialFrom.
type FundingIncomeContinuation struct {
	InitialFrom            time.Time
	HistoricalRows         []*income.Income
	PriorEvidenceHash      string
	CumulativeEvidenceHash string
	Window                 FundingIncomeWindow
}

// APIPermissions API 权限信息（临時定义，避免循環匯入）
type APIPermissions struct {
	CanTrade      bool
	CanWithdraw   bool
	CanTransfer   bool
	CanRead       bool
	IPRestricted  bool
	AllowedIPs    []string
	APIKeyName    string
	CreateTime    int64
	SecurityScore int
	RiskLevel     string
}

// invalidateAccountCache 失效賬戶緩存（由 WebSocket ACCOUNT_UPDATE 觸發）
func (b *BinanceAdapter) invalidateAccountCache() {
	b.accountCacheMu.Lock()
	defer b.accountCacheMu.Unlock()
	b.accountCacheInvalidated = true
}

// GetName 獲取交易所名称
func (b *BinanceAdapter) GetName() string {
	return "Binance"
}

// IsStopEvidenceOnly reports that this adapter rejects account mutations and
// stream startup; it must be used only by stopped-runtime verifiers.
func (b *BinanceAdapter) IsStopEvidenceOnly() bool {
	return b != nil && b.stopEvidenceOnly
}

// GetMarketType 獲取市場類型：futures 合約
func (b *BinanceAdapter) GetMarketType() string {
	return "futures"
}

// parseFuturesSymbolBaseQuote 從 U 本位符号推斷 base/quote（exchangeInfo 拉取失敗時兜底）
func parseFuturesSymbolBaseQuote(sym string) (base, quote string) {
	s := strings.TrimSpace(strings.ToUpper(sym))
	if s == "" {
		return "", ""
	}
	for _, suf := range []string{"USDT", "USDC", "BUSD"} {
		if strings.HasSuffix(s, suf) {
			return strings.TrimSuffix(s, suf), suf
		}
	}
	if strings.HasSuffix(s, "USD") {
		return strings.TrimSuffix(s, "USD"), "USD"
	}
	return "", ""
}

// normalizeBinanceSymbolTypo 修正常見拼寫錯誤（如少寫一個 T：BTCUSTD → BTCUSDT）。
// 現貨與 U 本位永续均以 USDT/USDC 等結尾；合法符號不會以「USTD」結尾卻不是「USDT」。
func normalizeBinanceSymbolTypo(symbol string) string {
	s := strings.TrimSpace(symbol)
	if s == "" {
		return s
	}
	u := strings.ToUpper(s)
	if strings.HasSuffix(u, "USTD") && !strings.HasSuffix(u, "USDT") {
		fixed := strings.TrimSuffix(u, "USTD") + "USDT"
		logger.Warn("⚠️ [Binance] 交易對拼寫已自動修正: %s → %s（USDT 計價）", s, fixed)
		return fixed
	}
	return u
}

// fetchExchangeInfo 獲取合約信息（價格精度、數量精度等）
func (b *BinanceAdapter) fetchExchangeInfo(ctx context.Context) error {
	exchangeInfo, err := b.client.NewExchangeInfoService().Do(ctx)
	if err != nil {
		return fmt.Errorf("獲取交易所信息失败: %w", err)
	}

	// 緩存所有交易對的最小名義金額（下單前本地校驗用）
	minNotionals := make(map[string]float64, len(exchangeInfo.Symbols))
	for i := range exchangeInfo.Symbols {
		if v, ok := parseMinNotional(&exchangeInfo.Symbols[i]); ok {
			minNotionals[exchangeInfo.Symbols[i].Symbol] = v
		}
	}
	b.minNotionalsMu.Lock()
	b.minNotionals = minNotionals
	b.minNotionalsMu.Unlock()

	// 查找指定交易對的信息
	for _, symbol := range exchangeInfo.Symbols {
		if symbol.Symbol == b.symbol {
			b.priceDecimals = symbol.PricePrecision
			b.quantityDecimals = symbol.QuantityPrecision
			b.baseAsset = symbol.BaseAsset
			b.quoteAsset = symbol.QuoteAsset

			// 從 Filters 中獲取 tickSize 和 stepSize
			if priceFilter := symbol.PriceFilter(); priceFilter != nil {
				if ts, err := strconv.ParseFloat(priceFilter.TickSize, 64); err == nil && ts > 0 {
					b.tickSize = ts
				}
			}
			if lotSizeFilter := symbol.LotSizeFilter(); lotSizeFilter != nil {
				if ss, err := strconv.ParseFloat(lotSizeFilter.StepSize, 64); err == nil && ss > 0 {
					b.stepSize = ss
				}
			}

			// 如果没有獲取到 tickSize/stepSize，根據精度计算默认值
			if b.tickSize == 0 {
				b.tickSize = math.Pow10(-b.priceDecimals)
			}
			if b.stepSize == 0 {
				b.stepSize = math.Pow10(-b.quantityDecimals)
			}

			logger.Info("ℹ️ [Binance 合約信息] %s - 數量精度:%d, 價格精度:%d, tickSize:%.8f, stepSize:%.8f, 基础币种:%s, 计價币种:%s",
				b.symbol, b.quantityDecimals, b.priceDecimals, b.tickSize, b.stepSize, b.baseAsset, b.quoteAsset)
			return nil
		}
	}

	return fmt.Errorf("未找到合約信息: %s", b.symbol)
}

// roundToTickSize 將價格調整到符合 tickSize 的值
// side: BUY 時向下取整，SELL 時向上取整，确保挂單價格對交易者有利
func (b *BinanceAdapter) roundToTickSize(price float64, side Side) float64 {
	if b.tickSize <= 0 {
		return price
	}
	if side == SideBuy {
		// 買單向下取整（更低的價格對買家有利）
		return utils.FloorToStep(price, b.tickSize)
	}
	// 賣單向上取整（更高的價格對賣家有利）
	return utils.CeilToStep(price, b.tickSize)
}

// roundToStepSize 將數量調整到符合 stepSize 的值（向下取整）
func (b *BinanceAdapter) roundToStepSize(quantity float64) float64 {
	return utils.FloorToStep(quantity, b.stepSize)
}

// PlaceOrder 下單
func (b *BinanceAdapter) PlaceOrder(ctx context.Context, req *OrderRequest) (*Order, error) {
	if b.stopEvidenceOnly {
		return nil, errStopEvidenceReadOnly
	}
	// 對沖（雙向）持倉模式下本適配器的訂單必被拒，先自檢（X5）
	if err := b.ensureOneWayPositionMode(ctx); err != nil {
		return nil, err
	}

	// 市价单不需要价格验证
	isMarketOrder := req.Type == OrderTypeMarket
	if !isMarketOrder && req.Price <= 0 {
		return nil, fmt.Errorf("無效的下單價格: %.8f（價格必須大於0）", req.Price)
	}

	// 使用 tickSize 調整價格，确保符合交易所要求（仅限限价单）
	var adjustedPrice float64
	if !isMarketOrder {
		originalPrice := req.Price
		adjustedPrice = b.roundToTickSize(req.Price, req.Side)
		if adjustedPrice != originalPrice {
			logger.Debug("ℹ️ [Binance] [%s] 價格已按 tickSize(%.8f) 調整: %.8f -> %.8f",
				req.Symbol, b.tickSize, originalPrice, adjustedPrice)
			req.Price = adjustedPrice
		}
	}

	// 使用 stepSize 調整數量
	originalQty := req.Quantity
	adjustedQty := b.roundToStepSize(req.Quantity)
	if adjustedQty != originalQty && adjustedQty > 0 {
		logger.Debug("ℹ️ [Binance] [%s] 數量已按 stepSize(%.8f) 調整: %.8f -> %.8f",
			req.Symbol, b.stepSize, originalQty, adjustedQty)
		req.Quantity = adjustedQty
	}

	// 优先使用请求中指定的精度，如果没有则使用從交易所獲取的精度
	pDec := req.PriceDecimals
	if pDec <= 0 {
		pDec = b.priceDecimals
	}
	qDec := b.quantityDecimals

	// 特殊处理：如果下單數量原始值為 0，尝試用最小單位兜底
	if req.Quantity <= 0 {
		minQty := b.stepSize
		if minQty <= 0 {
			minQty = math.Pow10(-qDec)
		}
		req.Quantity = minQty
		logger.Warn("⚠️ [Binance] [%s] 下單數量原始值為 0，已自动調整為最小成交單位: %.8f", req.Symbol, minQty)
	}

	// 价格字符串（仅限价单需要）
	var priceStr string
	if !isMarketOrder {
		priceStr = fmt.Sprintf("%.*f", pDec, req.Price)
	}
	quantityStr := fmt.Sprintf("%.*f", qDec, req.Quantity)

	// 特殊处理：如果數量截断后為 0，则用交易所允許的最小數量兜底，避免报錯
	q, _ := strconv.ParseFloat(quantityStr, 64)
	if q <= 0 {
		originalQty := req.Quantity // 保存原始數量
		minQty := math.Pow10(-qDec) // 例如精度3，则最小下單量為 0.001
		quantityStr = fmt.Sprintf("%.*f", qDec, minQty)
		req.Quantity = minQty

		// 構建策略信息字符串
		strategyInfo := ""
		if req.StrategyName != "" || req.StrategyType != "" {
			if req.StrategyName != "" && req.StrategyType != "" {
				strategyInfo = fmt.Sprintf("[策略:%s/%s] ", req.StrategyName, req.StrategyType)
			} else if req.StrategyName != "" {
				strategyInfo = fmt.Sprintf("[策略:%s] ", req.StrategyName)
			} else if req.StrategyType != "" {
				strategyInfo = fmt.Sprintf("[策略類型:%s] ", req.StrategyType)
			}
		}

		// 獲取基础资產名称（用於显示單位）
		baseAsset := b.baseAsset
		if baseAsset == "" {
			// 如果無法獲取，尝試從 Symbol 中提取（BTCUSDT -> BTC）
			if len(req.Symbol) > 4 {
				baseAsset = req.Symbol[:len(req.Symbol)-4] // 假設最后4個字符是计價币种（如USDT）
			} else {
				baseAsset = "币"
			}
		}

		// 计算订單金額（USDT）
		orderAmount := originalQty * req.Price
		minOrderAmount := minQty * req.Price

		logger.Warn("⚠️ [Binance] [%s] %s下單數量精度截断警告："+
			"原始數量=%.8f %s (订單金額=%.2f USDT)，"+
			"在精度 %d 下格式化后為 0，已自动調整為最小下單量 %s %s (订單金額=%.2f USDT)",
			req.Symbol, strategyInfo,
			originalQty, baseAsset, orderAmount,
			qDec, quantityStr, baseAsset, minOrderAmount)
	}

	// 最终驗证數量
	finalQty, _ := strconv.ParseFloat(quantityStr, 64)
	if finalQty <= 0 {
		return nil, fmt.Errorf("無效的下單數量: %s（數量必須大於0）", quantityStr)
	}

	// 最小名義金額檢查（X3/X4）：按 exchangeInfo 的 MIN_NOTIONAL 校驗，不足時直接拒絕，
	// 不再靜默放大數量（放大會讓每層實際暴露遠超配置）。reduceOnly 單交易所豁免。
	finalPrice, _ := strconv.ParseFloat(priceStr, 64)
	if isMarketOrder {
		finalPrice = b.estimateMarketOrderPrice(ctx, req.Symbol)
	}
	if err := b.checkMinNotional(req.Symbol, finalPrice, finalQty, req.ReduceOnly); err != nil {
		logger.Error("❌ [Binance] [%s] %s", req.Symbol, err)
		return nil, err
	}

	// 根據订单类型和 PostOnly 参數选擇 TimeInForce（仅限价单需要）
	timeInForce := futures.TimeInForceTypeGTC
	if req.PostOnly && !isMarketOrder {
		timeInForce = futures.TimeInForceTypeGTX // Post Only - 只做 Maker
	}

	// 确定订单类型
	var orderType futures.OrderType
	if isMarketOrder {
		orderType = futures.OrderTypeMarket
	} else {
		orderType = futures.OrderTypeLimit
	}

	// 构建订单服务
	orderService := b.client.NewCreateOrderService().
		Symbol(req.Symbol).
		Side(futures.SideType(req.Side)).
		Type(orderType).
		Quantity(quantityStr)

	// 限价单需要设置价格和 TimeInForce
	if !isMarketOrder {
		orderService = orderService.
			TimeInForce(timeInForce).
			Price(priceStr)
	}

	// 設置自定义订單ID（添加返佣標识）
	clientOrderID := req.ClientOrderID
	if clientOrderID != "" {
		// 添加币安返佣前缀 x-zdfVM8vY（合約經纪商ID）
		clientOrderID = utils.AddBrokerPrefix("binance", clientOrderID)
		orderService = orderService.NewClientOrderID(clientOrderID)
	}

	// 币安單向持倉模式：如果是平倉單，需要設置 ReduceOnly
	// 注意：币安的 ReduceOnly 僅在單向持倉模式下有效
	if req.ReduceOnly {
		orderService = orderService.ReduceOnly(true)
	}

	resp, err := orderService.Do(ctx)

	if err != nil {
		return nil, err
	}

	return &Order{
		OrderID:       resp.OrderID,
		ClientOrderID: resp.ClientOrderID,
		Symbol:        req.Symbol,
		Side:          req.Side,
		Type:          req.Type,
		Price:         req.Price,
		Quantity:      req.Quantity,
		Status:        OrderStatus(resp.Status),
		CreatedAt:     time.Now(),
		UpdateTime:    resp.UpdateTime,
	}, nil
}

// BatchPlaceOrders 批量下單
func (b *BinanceAdapter) BatchPlaceOrders(ctx context.Context, orders []*OrderRequest) ([]*Order, bool) {
	if b.stopEvidenceOnly {
		return nil, false
	}
	placedOrders := make([]*Order, 0, len(orders))
	hasMarginError := false

	for _, orderReq := range orders {
		order, err := b.PlaceOrder(ctx, orderReq)
		if err != nil {
			logger.Warn("⚠️ [Binance] 下單失败 %.2f %s: %v",
				orderReq.Price, orderReq.Side, err)

			if strings.Contains(err.Error(), "-2019") || strings.Contains(err.Error(), "insufficient") {
				hasMarginError = true
			}
			continue
		}
		placedOrders = append(placedOrders, order)
	}

	return placedOrders, hasMarginError
}

// CancelOrder 取消訂單
func (b *BinanceAdapter) CancelOrder(ctx context.Context, symbol string, orderID int64) error {
	if b.stopEvidenceOnly {
		return errStopEvidenceReadOnly
	}
	_, err := b.client.NewCancelOrderService().
		Symbol(symbol).
		OrderID(orderID).
		Do(ctx)

	if err != nil {
		if isBinanceUnknownOrderError(err) {
			logger.Info("ℹ️ [Binance] 订單 %d 已不存在，跳過取消", orderID)
			return nil
		}
		return fmt.Errorf("cancel order %d on %s: %w", orderID, symbol, err)
	}

	logger.Info("✅ [Binance] 取消訂單成功: %d", orderID)
	return nil
}

const (
	// binanceBatchCancelMaxOrders Binance 批量撤單單次最多 10 個
	binanceBatchCancelMaxOrders = 10
	// binanceCancelThrottleInterval 連續撤單請求之間的間隔，避免限頻
	binanceCancelThrottleInterval = 100 * time.Millisecond
	// binanceErrCodeUnknownOrder 訂單不存在（已成交/已撤銷），撤單時視為成功
	binanceErrCodeUnknownOrder = -2011
)

// isBinanceUnknownOrderError 判斷是否為「訂單不存在」錯誤（code -2011）
func isBinanceUnknownOrderError(err error) bool {
	if err == nil {
		return false
	}
	var apiErr *common.APIError
	if errors.As(err, &apiErr) && apiErr.Code == binanceErrCodeUnknownOrder {
		return true
	}
	errStr := err.Error()
	return strings.Contains(errStr, strconv.Itoa(binanceErrCodeUnknownOrder)) || strings.Contains(errStr, "Unknown order")
}

// BatchCancelOrders 批量撤單。
// 所有未能確認撤銷的訂單錯誤會被匯總返回；訂單不存在（-2011）視為成功。
func (b *BinanceAdapter) BatchCancelOrders(ctx context.Context, symbol string, orderIDs []int64) error {
	if b.stopEvidenceOnly {
		return errStopEvidenceReadOnly
	}
	if len(orderIDs) == 0 {
		return nil
	}

	var errs []error
	for i := 0; i < len(orderIDs); i += binanceBatchCancelMaxOrders {
		end := i + binanceBatchCancelMaxOrders
		if end > len(orderIDs) {
			end = len(orderIDs)
		}

		batch := orderIDs[i:end]

		// 🔥 如果只有1個订單，直接用單個撤單接口
		if len(batch) == 1 {
			if err := b.CancelOrder(ctx, symbol, batch[0]); err != nil {
				logger.Warn("⚠️ [Binance] 取消訂單失败 %d: %v", batch[0], err)
				errs = append(errs, err)
			}
			continue
		}

		resp, err := b.client.NewCancelMultipleOrdersService().
			Symbol(symbol).
			OrderIDList(batch).
			Do(ctx)

		var retry []int64
		if err != nil {
			logger.Warn("⚠️ [Binance] 批量撤單失败 (共%d個): %v", len(batch), err)
			retry = batch
		} else {
			// 批量接口按條返回結果，失敗條目為 {code,msg}，解析後 OrderID 為 0，
			// 因此以響應中出現的 OrderID 判斷哪些訂單已確認撤銷。
			retry = unconfirmedCancelOrderIDs(batch, resp)
			if len(retry) == 0 {
				logger.Info("✅ [Binance] 批量撤單成功: %d 個订單", len(batch))
			} else {
				logger.Warn("⚠️ [Binance] 批量撤單部分未確認 (%d/%d)", len(retry), len(batch))
			}
		}

		if len(retry) > 0 {
			// 逐個撤單：CancelOrder 會把「訂單不存在」視為成功
			logger.Info("🔄 [Binance] 改為逐個撤單 %d 個...", len(retry))
			for _, orderID := range retry {
				if cancelErr := b.CancelOrder(ctx, symbol, orderID); cancelErr != nil {
					logger.Warn("⚠️ [Binance] 取消訂單失败 %d: %v", orderID, cancelErr)
					errs = append(errs, cancelErr)
				}
				time.Sleep(binanceCancelThrottleInterval) // 避免限频
			}
		}

		// 避免限频
		if end < len(orderIDs) {
			time.Sleep(binanceCancelThrottleInterval)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("binance batch cancel on %s: %d of %d orders failed: %w",
			symbol, len(errs), len(orderIDs), errors.Join(errs...))
	}
	return nil
}

// unconfirmedCancelOrderIDs 返回 batch 中未在批量撤單響應裡確認撤銷的訂單 ID
func unconfirmedCancelOrderIDs(batch []int64, resp []*futures.CancelOrderResponse) []int64 {
	confirmed := make(map[int64]struct{}, len(resp))
	for _, r := range resp {
		if r != nil && r.OrderID != 0 {
			confirmed[r.OrderID] = struct{}{}
		}
	}
	var missing []int64
	for _, orderID := range batch {
		if _, ok := confirmed[orderID]; !ok {
			missing = append(missing, orderID)
		}
	}
	return missing
}

// GetOrder 查詢訂單
func (b *BinanceAdapter) GetOrder(ctx context.Context, symbol string, orderID int64) (*Order, error) {
	order, err := b.client.NewGetOrderService().
		Symbol(symbol).
		OrderID(orderID).
		Do(ctx)

	if err != nil {
		return nil, err
	}

	price, _ := strconv.ParseFloat(order.Price, 64)
	quantity, _ := strconv.ParseFloat(order.OrigQuantity, 64)
	executedQty, _ := strconv.ParseFloat(order.ExecutedQuantity, 64)
	avgPrice, _ := strconv.ParseFloat(order.AvgPrice, 64)

	return &Order{
		OrderID:        order.OrderID,
		ClientOrderID:  order.ClientOrderID,
		Symbol:         order.Symbol,
		Side:           Side(order.Side),
		Type:           OrderType(order.Type),
		Price:          price,
		Quantity:       quantity,
		ExecutedQty:    executedQty,
		ExecutedQtyRaw: order.ExecutedQuantity,
		AvgPrice:       avgPrice,
		Status:         OrderStatus(order.Status),
		UpdateTime:     order.UpdateTime,
	}, nil
}

// GetOpenOrders 查詢未完成订單（添加速率限制和重試逻辑）
func (b *BinanceAdapter) GetOpenOrders(ctx context.Context, symbol string) ([]*Order, error) {
	const maxRetries = 5
	var lastErr error

	for retry := 0; retry < maxRetries; retry++ {
		// 速率限制：确保最小調用间隔
		b.apiCallMu.Lock()
		elapsed := time.Since(b.lastAPICallTime)
		if elapsed < b.minAPIInterval {
			waitTime := b.minAPIInterval - elapsed
			b.apiCallMu.Unlock()
			time.Sleep(waitTime)
			b.apiCallMu.Lock()
		}
		b.lastAPICallTime = time.Now()
		b.apiCallMu.Unlock()

		orders, err := b.client.NewListOpenOrdersService().
			Symbol(symbol).
			Do(ctx)

		if err == nil {
			result := make([]*Order, 0, len(orders))
			for _, order := range orders {
				price, _ := strconv.ParseFloat(order.Price, 64)
				quantity, _ := strconv.ParseFloat(order.OrigQuantity, 64)
				executedQty, _ := strconv.ParseFloat(order.ExecutedQuantity, 64)
				avgPrice, _ := strconv.ParseFloat(order.AvgPrice, 64)

				result = append(result, &Order{
					OrderID:       order.OrderID,
					ClientOrderID: order.ClientOrderID,
					Symbol:        order.Symbol,
					Side:          Side(order.Side),
					Type:          OrderType(order.Type),
					Price:         price,
					Quantity:      quantity,
					ExecutedQty:   executedQty,
					AvgPrice:      avgPrice,
					Status:        OrderStatus(order.Status),
					UpdateTime:    order.UpdateTime,
				})
			}
			return result, nil
		}

		lastErr = err
		errStr := err.Error()

		// 检查是否是速率限制錯误
		if strings.Contains(errStr, "-1003") || strings.Contains(errStr, "Way too many requests") ||
			strings.Contains(errStr, "rate limit") || strings.Contains(errStr, "banned until") {
			// 计算等待時间
			waitDuration := waitForRateLimit(err, retry)

			// 检查上下文是否已取消
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("上下文已取消: %w", ctx.Err())
			default:
			}

			// 等待后重試
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("上下文已取消: %w", ctx.Err())
			case <-time.After(waitDuration):
				// 继续重試
			}
			continue
		}

		// 其他錯误直接返回
		return nil, fmt.Errorf("查詢挂單失败: %w", err)
	}

	// 所有重試都失败
	return nil, fmt.Errorf("查詢挂單失败（重試%d次）: %w", maxRetries, lastErr)
}

// GetAccountOpenOrders returns current open futures orders across all symbols.
func (b *BinanceAdapter) GetAccountOpenOrders(ctx context.Context) ([]*Order, error) {
	b.apiCallMu.Lock()
	elapsed := time.Since(b.lastAPICallTime)
	if elapsed < b.minAPIInterval {
		waitTime := b.minAPIInterval - elapsed
		b.apiCallMu.Unlock()
		time.Sleep(waitTime)
		b.apiCallMu.Lock()
	}
	b.lastAPICallTime = time.Now()
	b.apiCallMu.Unlock()

	orders, err := b.client.NewListOpenOrdersService().Do(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*Order, 0, len(orders))
	for _, order := range orders {
		price, err := strconv.ParseFloat(order.Price, 64)
		if err != nil {
			return nil, fmt.Errorf("parse account open order %d price: %w", order.OrderID, err)
		}
		quantity, err := strconv.ParseFloat(order.OrigQuantity, 64)
		if err != nil {
			return nil, fmt.Errorf("parse account open order %d quantity: %w", order.OrderID, err)
		}
		executedQty, err := strconv.ParseFloat(order.ExecutedQuantity, 64)
		if err != nil {
			return nil, fmt.Errorf("parse account open order %d executed quantity: %w", order.OrderID, err)
		}
		avgPrice, err := strconv.ParseFloat(order.AvgPrice, 64)
		if err != nil {
			return nil, fmt.Errorf("parse account open order %d average price: %w", order.OrderID, err)
		}
		result = append(result, &Order{OrderID: order.OrderID, ClientOrderID: order.ClientOrderID, Symbol: order.Symbol,
			Side: Side(order.Side), Type: OrderType(order.Type), Price: price, Quantity: quantity,
			ExecutedQty: executedQty, AvgPrice: avgPrice, Status: OrderStatus(order.Status), UpdateTime: order.UpdateTime})
	}
	return result, nil
}

// GetAccount 獲取帳戶信息（合約账戶）
// 含限流、短期緩存、ACCOUNT_UPDATE 時失效，降低 REST 調用頻率
func (b *BinanceAdapter) GetAccount(ctx context.Context) (*Account, error) {
	// 檢查緩存：未失效且未過期則直接返回
	b.accountCacheMu.RLock()
	if !b.accountCacheInvalidated && b.accountCache != nil && time.Since(b.accountCacheTime) < b.accountCacheTTL {
		cached := b.accountCache
		b.accountCacheMu.RUnlock()
		return cached, nil
	}
	b.accountCacheMu.RUnlock()

	// 速率限制
	b.apiCallMu.Lock()
	elapsed := time.Since(b.lastAPICallTime)
	if elapsed < b.minAPIInterval {
		waitTime := b.minAPIInterval - elapsed
		b.apiCallMu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(waitTime):
		}
		b.apiCallMu.Lock()
	}
	b.lastAPICallTime = time.Now()
	b.apiCallMu.Unlock()

	// 記錄當前使用的网络模式
	if b.useTestnet {
		logger.Debug("🌐 [Binance] 正在從測試網獲取帳戶信息")
	} else {
		logger.Debug("🌐 [Binance] 正在從主网獲取帳戶信息")
	}

	// 優先使用 WebSocket API（v2/account.status），失敗時回退 REST
	account, wsErr := b.fetchAccountViaWebSocket(ctx)
	if wsErr != nil {
		logger.Debug("⚠️ [Binance] WebSocket 賬戶查詢失敗，回退 REST: %v", wsErr)
		var err error
		account, err = b.fetchAccountViaREST(ctx)
		if err != nil {
			errStr := err.Error()
			if strings.Contains(errStr, "Service unavailable from a restricted location") {
				return nil, fmt.Errorf("你的网络连接在限制服務区域，请检查网络或使用代理")
			}
			return nil, err
		}
	} else {
		a, w, m := computeBalancesFromAccountData(account)
		// WS 成功但合併後仍全 0 時再拉 REST（測試網/多資產下 WS 可能返回空欄位或與 REST 不一致）
		if a <= 0 && m <= 0 && w <= 0 {
			if rest, err := b.fetchAccountViaREST(ctx); err == nil {
				a2, w2, m2 := computeBalancesFromAccountData(rest)
				if a2 > a {
					a = a2
				}
				if w2 > w {
					w = w2
				}
				if m2 > m {
					m = m2
				}
				if a > 0 || m > 0 || w > 0 {
					logger.Debug("ℹ️ [Binance] REST 帳戶補全餘額（WS 合併為 0）")
					account = rest
				}
			}
		}
	}

	availableBalance, totalWalletBalance, totalMarginBalance := computeBalancesFromAccountData(account)

	positions := make([]*Position, 0, len(account.Positions))
	accountLeverage := 1 // 默認 1 倍杠杆
	for _, pos := range account.Positions {
		posAmt, _ := strconv.ParseFloat(pos.PositionAmt, 64)
		entryPrice, _ := strconv.ParseFloat(pos.EntryPrice, 64)
		unrealizedPNL, _ := strconv.ParseFloat(pos.UnrealizedProfit, 64)
		leverage, _ := strconv.Atoi(pos.Leverage)

		// 提取杠杆倍數（取第一個非 1 的杠杆值，因為帳戶級別杠杆通常一致）
		if leverage > accountLeverage {
			accountLeverage = leverage
		}

		// 只添加有持倉的記錄
		if posAmt == 0 {
			continue
		}

		positions = append(positions, &Position{
			Symbol:         pos.Symbol,
			Size:           posAmt,
			EntryPrice:     entryPrice,
			MarkPrice:      0, // 幣安 AccountPosition 没有 MarkPrice
			UnrealizedPNL:  unrealizedPNL,
			Leverage:       leverage,
			MarginType:     "", // 幣安 AccountPosition 没有 MarginType
			IsolatedMargin: 0,  // 幣安 AccountPosition 没有 IsolatedMargin
		})
	}

	result := &Account{
		TotalWalletBalance: totalWalletBalance,
		TotalMarginBalance: totalMarginBalance,
		AvailableBalance:   availableBalance,
		Positions:          positions,
		AccountLeverage:    accountLeverage,
	}

	// 更新緩存
	b.accountCacheMu.Lock()
	b.accountCache = result
	b.accountCacheTime = time.Now()
	b.accountCacheInvalidated = false
	b.accountCacheMu.Unlock()

	return result, nil
}

// applyTopLevelFuturesBalances 在僅累加 USDT/USDC 資產行得到 0 時，回退到帳戶級字段（多資產保證金模式）
func applyTopLevelFuturesBalances(sumAvail, sumWallet, sumMargin float64, topAvailStr, topWalletStr, topMarginStr string) (float64, float64, float64) {
	topAvail, _ := strconv.ParseFloat(topAvailStr, 64)
	topWallet, _ := strconv.ParseFloat(topWalletStr, 64)
	topMargin, _ := strconv.ParseFloat(topMarginStr, 64)

	if topWallet > 0 && sumWallet <= 0 {
		sumWallet = topWallet
	}
	if topMargin > 0 && sumMargin <= 0 {
		sumMargin = topMargin
	}

	if sumAvail <= 0 {
		if topAvail > 0 {
			sumAvail = topAvail
			logger.Debug("ℹ️ [Binance] 使用帳戶級可用餘額（多資產/資產級可用為 0 時）: %.4f", topAvail)
		} else if topMargin > 0 {
			sumAvail = topMargin
			logger.Debug("ℹ️ [Binance] 使用帳戶級保證金餘額（可用為 0）: %.4f", topMargin)
		} else if topWallet > 0 {
			sumAvail = topWallet
			logger.Debug("ℹ️ [Binance] 使用帳戶級錢包餘額（可用為 0）: %.4f", topWallet)
		} else if sumMargin > 0 {
			sumAvail = sumMargin
			logger.Debug("ℹ️ [Binance] 使用累加保證金餘額（可用為 0）: %.4f", sumMargin)
		}
	}
	return sumAvail, sumWallet, sumMargin
}

// computeBalancesFromAccountData 累加穩定幣資產行後套用帳戶級回退
func computeBalancesFromAccountData(account *accountData) (availableBalance, totalWalletBalance, totalMarginBalance float64) {
	for _, asset := range account.Assets {
		if asset.Asset == "USDT" || asset.Asset == "USDC" || asset.Asset == "BUSD" || asset.Asset == "U" {
			balance, _ := strconv.ParseFloat(asset.WalletBalance, 64)
			available, _ := strconv.ParseFloat(asset.AvailableBalance, 64)
			marginBalance, _ := strconv.ParseFloat(asset.MarginBalance, 64)

			totalWalletBalance += balance
			availableBalance += available
			totalMarginBalance += marginBalance
		}
	}
	return applyTopLevelFuturesBalances(
		availableBalance, totalWalletBalance, totalMarginBalance,
		account.TopAccountAvailableBalance, account.TopTotalWalletBalance, account.TopTotalMarginBalance,
	)
}

// accountData 統一賬戶數據結構，供 WebSocket/REST 共用
type accountData struct {
	Assets    []*futures.AccountAsset
	Positions []*futures.AccountPosition
	// 帳戶級字段（REST Account / WS AccountV3），多資產保證金下必須使用，僅累加 USDT/USDC 資產行會得到 0
	TopAccountAvailableBalance string
	TopTotalWalletBalance      string
	TopTotalMarginBalance      string
}

// fetchAccountViaWebSocket 使用 WebSocket API (v2/account.status) 獲取賬戶
func (b *BinanceAdapter) fetchAccountViaWebSocket(ctx context.Context) (*accountData, error) {
	// WS API 端點由 futures.UseTestnet 決定；網絡不一致時拒絕，由調用方回退 REST
	if futures.UseTestnet != b.useTestnet {
		return nil, fmt.Errorf("WebSocket API 網絡不一致: 進程 testnet=%v, 適配器 testnet=%v", futures.UseTestnet, b.useTestnet)
	}
	resp, err := b.client.GetAccountInfoWs()
	if err != nil {
		return nil, err
	}
	if resp.Status != 200 || resp.Error != nil {
		if resp.Error != nil {
			return nil, fmt.Errorf("WebSocket API error: %s", resp.Error.Message)
		}
		return nil, fmt.Errorf("WebSocket API status %d", resp.Status)
	}
	// 將 AccountV3 轉為 accountData（與 REST Account 結構兼容）
	r := resp.Result
	data := &accountData{
		Assets:                     make([]*futures.AccountAsset, 0, len(r.Assets)),
		Positions:                  make([]*futures.AccountPosition, 0, len(r.Positions)),
		TopAccountAvailableBalance: r.AvailableBalance,
		TopTotalWalletBalance:      r.TotalWalletBalance,
		TopTotalMarginBalance:      r.TotalMarginBalance,
	}
	for _, a := range r.Assets {
		data.Assets = append(data.Assets, &futures.AccountAsset{
			Asset:            a.Asset,
			WalletBalance:    a.WalletBalance,
			AvailableBalance: a.AvailableBalance,
			MarginBalance:    a.MarginBalance,
		})
	}
	for _, p := range r.Positions {
		// go-binance AccountPositionV3 無 EntryPrice/Leverage，API 會返回但被忽略
		// 使用 0/1 作為默認，杠杆可從 GetPositions 補全
		data.Positions = append(data.Positions, &futures.AccountPosition{
			Symbol:           p.Symbol,
			PositionAmt:      p.PositionAmt,
			EntryPrice:       "0",
			UnrealizedProfit: p.UnrealizedProfit,
			Leverage:         "1", // WebSocket 返回的 AccountPositionV3 無此字段，由 GetPositions 補全
		})
	}
	return data, nil
}

// fetchAccountViaREST 使用 REST API 獲取賬戶
func (b *BinanceAdapter) fetchAccountViaREST(ctx context.Context) (*accountData, error) {
	acc, err := b.client.NewGetAccountService().Do(ctx)
	if err != nil {
		return nil, err
	}
	return &accountData{
		Assets:                     acc.Assets,
		Positions:                  acc.Positions,
		TopAccountAvailableBalance: acc.AvailableBalance,
		TopTotalWalletBalance:      acc.TotalWalletBalance,
		TopTotalMarginBalance:      acc.TotalMarginBalance,
	}, nil
}

// parseBanTime 從錯误消息中解析封禁時间（毫秒時间戳）
// 錯误格式: "IP(130.176.187.84) banned until 1767288777555"
func parseBanTime(errMsg string) (time.Time, bool) {
	re := regexp.MustCompile(`banned until (\d+)`)
	matches := re.FindStringSubmatch(errMsg)
	if len(matches) < 2 {
		return time.Time{}, false
	}

	banTimestamp, err := strconv.ParseInt(matches[1], 10, 64)
	if err != nil {
		return time.Time{}, false
	}

	// 轉换為time.Time（毫秒時间戳）
	banTime := time.Unix(banTimestamp/1000, (banTimestamp%1000)*1000000)
	return banTime, true
}

// waitForRateLimit 等待速率限制，包括解析封禁時间
func waitForRateLimit(err error, retryCount int) time.Duration {
	errStr := err.Error()

	// 检查是否是 -1003 錯误（速率限制）
	if strings.Contains(errStr, "-1003") || strings.Contains(errStr, "Way too many requests") {
		// 尝試解析封禁時间
		if banTime, ok := parseBanTime(errStr); ok {
			now := time.Now()
			if banTime.After(now) {
				waitDuration := banTime.Sub(now) + time.Second // 多等1秒确保解封
				logger.Warn("⚠️ [Binance] IP被封禁直到 %v，等待 %v 后重試", banTime, waitDuration)
				return waitDuration
			}
		}

		// 如果没有解析到封禁時间，使用指數退避
		backoff := time.Duration(1<<uint(retryCount)) * time.Second
		if backoff > 60*time.Second {
			backoff = 60 * time.Second // 最大等待60秒
		}
		logger.Warn("⚠️ [Binance] 触发速率限制，等待 %v 后重試 (第%d次)", backoff, retryCount+1)
		return backoff
	}

	// 其他錯误使用指數退避
	backoff := time.Duration(1<<uint(retryCount)) * time.Second
	if backoff > 10*time.Second {
		backoff = 10 * time.Second
	}
	return backoff
}

// GetPositions 獲取持倉信息（使用PositionRisk API獲取准确的杠杆倍數）
// 添加速率限制和重試逻辑，避免触发 Binance API 限流
func (b *BinanceAdapter) GetPositions(ctx context.Context, symbol string) ([]*Position, error) {
	const maxRetries = 5
	var lastErr error

	for retry := 0; retry < maxRetries; retry++ {
		// 速率限制：确保最小調用间隔
		b.apiCallMu.Lock()
		elapsed := time.Since(b.lastAPICallTime)
		if elapsed < b.minAPIInterval {
			waitTime := b.minAPIInterval - elapsed
			b.apiCallMu.Unlock()
			time.Sleep(waitTime)
			b.apiCallMu.Lock()
		}
		b.lastAPICallTime = time.Now()
		b.apiCallMu.Unlock()

		// 🔥 使用 PositionRisk API，可以獲取准确的杠杆信息
		positionRisks, err := b.client.NewGetPositionRiskService().Symbol(symbol).Do(ctx)
		if err == nil {
			result := make([]*Position, 0)
			for _, pos := range positionRisks {
				posAmt, parseErr := strconv.ParseFloat(pos.PositionAmt, 64)
				if parseErr != nil || math.IsNaN(posAmt) || math.IsInf(posAmt, 0) {
					return nil, fmt.Errorf("Binance returned invalid position amount %q for %s", pos.PositionAmt, pos.Symbol)
				}
				positionSide := strings.ToUpper(strings.TrimSpace(pos.PositionSide))
				if positionSide != "BOTH" && positionSide != "LONG" && positionSide != "SHORT" {
					return nil, fmt.Errorf("Binance returned invalid position side %q for %s", pos.PositionSide, pos.Symbol)
				}
				entryPrice, _ := strconv.ParseFloat(pos.EntryPrice, 64)
				unrealizedPNL, _ := strconv.ParseFloat(pos.UnRealizedProfit, 64)
				markPrice, _ := strconv.ParseFloat(pos.MarkPrice, 64)
				isolatedMargin, _ := strconv.ParseFloat(pos.IsolatedMargin, 64)
				leverage, _ := strconv.Atoi(pos.Leverage)

				result = append(result, &Position{
					Symbol:         pos.Symbol,
					Size:           posAmt,
					PositionSide:   positionSide,
					EntryPrice:     entryPrice,
					MarkPrice:      markPrice,
					UnrealizedPNL:  unrealizedPNL,
					Leverage:       leverage,
					MarginType:     pos.MarginType,
					IsolatedMargin: isolatedMargin,
				})
			}
			return result, nil
		}

		lastErr = err
		errStr := err.Error()

		// 检查是否是速率限制錯误
		if strings.Contains(errStr, "-1003") || strings.Contains(errStr, "Way too many requests") ||
			strings.Contains(errStr, "rate limit") || strings.Contains(errStr, "banned until") {
			// 计算等待時间
			waitDuration := waitForRateLimit(err, retry)

			// 检查上下文是否已取消
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("上下文已取消: %w", ctx.Err())
			default:
			}

			// 等待后重試
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("上下文已取消: %w", ctx.Err())
			case <-time.After(waitDuration):
				// 继续重試
			}
			continue
		}

		// 其他錯误直接返回
		return nil, fmt.Errorf("查詢持倉失败: %w", err)
	}

	// 所有重試都失败
	return nil, fmt.Errorf("查詢持倉失败（重試%d次）: %w", maxRetries, lastErr)
}

// GetBalance 獲取餘額
func (b *BinanceAdapter) GetBalance(ctx context.Context, asset string) (float64, error) {
	account, err := b.GetAccount(ctx)
	if err != nil {
		return 0, err
	}
	return account.AvailableBalance, nil
}

// StartOrderStream 啟動訂單流（WebSocket）
func (b *BinanceAdapter) StartOrderStream(ctx context.Context, callback func(interface{})) error {
	if b.stopEvidenceOnly {
		return errStopEvidenceReadOnly
	}
	// 對沖持倉模式下拒絕啟動訂單流（Bot 啟動入口），避免帶著必被拒的下單邏輯運行（X5）
	if err := b.ensureOneWayPositionMode(ctx); err != nil {
		return err
	}

	// 轉换回呼函數：將 binance.OrderUpdate 轉换為通用格式
	localCallback := func(update OrderUpdate) {
		// 構造通用的 OrderUpdate 結構（避免導入 exchange 包）
		genericUpdate := struct {
			OrderID         int64
			ClientOrderID   string
			Symbol          string
			Side            string
			Type            string
			Status          string
			Price           float64
			Quantity        float64
			ExecutedQty     float64
			AvgPrice        float64
			UpdateTime      int64
			Commission      float64
			CommissionAsset string
			RealizedPnL     float64
		}{
			OrderID:         update.OrderID,
			ClientOrderID:   update.ClientOrderID,
			Symbol:          update.Symbol,
			Side:            string(update.Side),
			Type:            string(update.Type),
			Status:          string(update.Status),
			Price:           update.Price,
			Quantity:        update.Quantity,
			ExecutedQty:     update.ExecutedQty,
			AvgPrice:        update.AvgPrice,
			UpdateTime:      update.UpdateTime,
			Commission:      update.Commission,
			CommissionAsset: update.CommissionAsset,
			RealizedPnL:     update.RealizedPnL,
		}
		callback(genericUpdate)
	}
	return b.wsManager.Start(ctx, localCallback)
}

// StopOrderStream 停止訂單流
func (b *BinanceAdapter) StopOrderStream() error {
	if b.wsManager == nil {
		return nil
	}
	return b.wsManager.StopWithError()
}

// GetLatestPrice 獲取最新價格（合約）
// - 當請求的 symbol 與本適配器訂閱的 b.symbol 相同時，優先從 WebSocket 緩存讀取
// - 當 symbol 不同（例如價差監控查詢多個交易對）或 WebSocket 無數據時，通過 REST premiumIndex 獲取該 symbol 的標記價格
// - 確保價差監控等場景下每個交易對都能拿到對應的合約價格，而非單一訂閱的緩存
func (b *BinanceAdapter) GetLatestPrice(ctx context.Context, symbol string) (float64, error) {
	// 僅當請求的 symbol 與本適配器訂閱一致且 WebSocket 有數據時，使用緩存
	if symbol == b.symbol && b.wsManager != nil {
		price := b.wsManager.GetLatestPrice()
		if price > 0 {
			return price, nil
		}
	}

	// 其他 symbol 或無緩存時：用 REST 獲取該 symbol 的合約標記價格（GET /fapi/v1/premiumIndex）
	premiumIndexList, err := b.client.NewPremiumIndexService().Symbol(symbol).Do(ctx)
	if err != nil {
		return 0, fmt.Errorf("獲取合約價格失敗: %w", err)
	}
	if len(premiumIndexList) == 0 {
		return 0, fmt.Errorf("未找到交易對 %s 的合約價格", symbol)
	}
	markPrice, err := strconv.ParseFloat(premiumIndexList[0].MarkPrice, 64)
	if err != nil {
		return 0, fmt.Errorf("解析合約價格失敗: %w", err)
	}
	return markPrice, nil
}

// StartPriceStream 啟動價格流（WebSocket）
func (b *BinanceAdapter) StartPriceStream(ctx context.Context, symbol string, callback func(price float64)) error {
	if b.stopEvidenceOnly {
		return errStopEvidenceReadOnly
	}
	// 啟動價格流
	return b.wsManager.StartPriceStream(ctx, symbol, callback)
}

// StartKlineStream 啟動K線流（WebSocket）
func (b *BinanceAdapter) StartKlineStream(ctx context.Context, symbols []string, interval string, callback func(candle interface{})) error {
	if b.stopEvidenceOnly {
		return errStopEvidenceReadOnly
	}
	if b.klineWSManager == nil {
		b.klineWSManager = NewKlineWebSocketManager(b.useTestnet)
	}
	return b.klineWSManager.Start(ctx, symbols, interval, callback)
}

// StopKlineStream 停止K線流
func (b *BinanceAdapter) StopKlineStream() error {
	if b.klineWSManager != nil {
		b.klineWSManager.Stop()
	}
	return nil
}

// GetHistoricalKlines 獲取歷史K線數據（不帶時間範圍，返回最近 limit 根）
func (b *BinanceAdapter) GetHistoricalKlines(ctx context.Context, symbol string, interval string, limit int) ([]*Candle, error) {
	klines, err := b.client.NewKlinesService().
		Symbol(symbol).
		Interval(interval).
		Limit(limit).
		Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("獲取歷史K線失败: %w", err)
	}
	return b.klinesToCandles(klines, symbol)
}

// GetHistoricalKlinesFrom 按起始時間獲取歷史K線（用於回測按時間範圍分批拉取）
// startTimeMs 為毫秒時間戳，0 表示不限制（等同 GetHistoricalKlines）
func (b *BinanceAdapter) GetHistoricalKlinesFrom(ctx context.Context, symbol string, interval string, startTimeMs int64, limit int) ([]*Candle, error) {
	svc := b.client.NewKlinesService().
		Symbol(symbol).
		Interval(interval).
		Limit(limit)
	if startTimeMs > 0 {
		svc = svc.StartTime(startTimeMs)
	}
	klines, err := svc.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("獲取歷史K線失败: %w", err)
	}
	return b.klinesToCandles(klines, symbol)
}

func (b *BinanceAdapter) klinesToCandles(klines []*futures.Kline, symbol string) ([]*Candle, error) {
	candles := make([]*Candle, 0, len(klines))
	for _, k := range klines {
		// 正确解析價格數據，处理解析錯误
		open, err := strconv.ParseFloat(k.Open, 64)
		if err != nil {
			logger.Warn("⚠️ [Binance] K線數據解析失败 (Open): %v, 跳過該K線", err)
			continue
		}
		high, err := strconv.ParseFloat(k.High, 64)
		if err != nil {
			logger.Warn("⚠️ [Binance] K線數據解析失败 (High): %v, 跳過該K線", err)
			continue
		}
		low, err := strconv.ParseFloat(k.Low, 64)
		if err != nil {
			logger.Warn("⚠️ [Binance] K線數據解析失败 (Low): %v, 跳過該K線", err)
			continue
		}
		close, err := strconv.ParseFloat(k.Close, 64)
		if err != nil {
			logger.Warn("⚠️ [Binance] K線數據解析失败 (Close): %v, 跳過該K線", err)
			continue
		}
		volume, err := strconv.ParseFloat(k.Volume, 64)
		if err != nil {
			logger.Warn("⚠️ [Binance] K線數據解析失败 (Volume): %v, 使用0", err)
			volume = 0
		}

		candle := &Candle{
			Symbol:    symbol,
			Open:      open,
			High:      high,
			Low:       low,
			Close:     close,
			Volume:    volume,
			Timestamp: k.OpenTime,
			IsClosed:  true, // 历史K線都是已完結的
		}

		// 驗证K線數據
		if err := b.validateCandle(candle); err != nil {
			logger.Warn("⚠️ [Binance] K線數據驗证失败: %v, 跳過該K線", err)
			continue
		}

		candles = append(candles, candle)
	}

	// 检测並記錄异常價格波動（插針）
	candles = b.detectPriceSpikes(candles, 0.20) // 20% 價格變化阈值
	// 插針裁剪已統一在 web/api getKlines 中對所有交易所調用 exchange.ClipKlineSpikes

	return candles, nil
}

// validateCandle 驗证K線數據的合理性
func (b *BinanceAdapter) validateCandle(c *Candle) error {
	// 價格必須為正數
	if c.Open <= 0 || c.High <= 0 || c.Low <= 0 || c.Close <= 0 {
		return fmt.Errorf("價格必須為正數: Open=%.2f, High=%.2f, Low=%.2f, Close=%.2f", c.Open, c.High, c.Low, c.Close)
	}

	// OHLC 关系驗证
	if c.High < c.Low {
		return fmt.Errorf("最高價不能低於最低價: High=%.2f, Low=%.2f", c.High, c.Low)
	}
	if c.High < c.Open || c.High < c.Close {
		return fmt.Errorf("最高價必須大於等於开盘價和收盘價: High=%.2f, Open=%.2f, Close=%.2f", c.High, c.Open, c.Close)
	}
	if c.Low > c.Open || c.Low > c.Close {
		return fmt.Errorf("最低價必須小於等於开盘價和收盘價: Low=%.2f, Open=%.2f, Close=%.2f", c.Low, c.Open, c.Close)
	}

	// 成交量不能為负數
	if c.Volume < 0 {
		return fmt.Errorf("成交量不能為负數: Volume=%.2f", c.Volume)
	}

	return nil
}

// detectPriceSpikes 检测並記錄异常價格波動（插針），供日志排查
// threshold: 價格變化阈值（如 0.20 表示 20%）
func (b *BinanceAdapter) detectPriceSpikes(candles []*Candle, threshold float64) []*Candle {
	if len(candles) < 2 {
		return candles
	}
	for i := 1; i < len(candles); i++ {
		prev := candles[i-1]
		curr := candles[i]
		if prev.Close <= 0 {
			continue
		}
		priceChange := math.Abs(curr.Close-prev.Close) / prev.Close
		if priceChange > threshold {
			logger.Warn("⚠️ [Binance] 检测到异常價格變化: %s, 時间: %d, 变化幅度: %.2f%%, 前一根收盘價: %.2f, 當前收盘價: %.2f",
				curr.Symbol, curr.Timestamp, priceChange*100, prev.Close, curr.Close)
		}
		highChange := (curr.High - prev.Close) / prev.Close
		lowChange := (prev.Close - curr.Low) / prev.Close
		if highChange > threshold || lowChange > threshold {
			logger.Warn("⚠️ [Binance] 检测到异常價格波動（插針）: %s, 時间: %d, High变化: %.2f%%, Low变化: %.2f%%",
				curr.Symbol, curr.Timestamp, highChange*100, lowChange*100)
		}
	}
	return candles
}

// clipPriceSpikes 裁剪 K 線插針：將單根 K 線的 High/Low 限制在「鄰近收盤價與本根開收」的合理區間內，
// 避免交易所壞 tick 或異常數據導致圖表出現不合理的長影線。
// bandPct: 允許的影線幅度，如 0.03 表示相對參考價上下 3%。
func (b *BinanceAdapter) clipPriceSpikes(candles []*Candle, bandPct float64) []*Candle {
	if len(candles) == 0 || bandPct <= 0 {
		return candles
	}
	for i := range candles {
		curr := candles[i]
		refHigh := math.Max(curr.Open, curr.Close)
		refLow := math.Min(curr.Open, curr.Close)
		if i > 0 && candles[i-1].Close > 0 {
			refHigh = math.Max(refHigh, candles[i-1].Close)
			refLow = math.Min(refLow, candles[i-1].Close)
		}
		if i+1 < len(candles) && candles[i+1].Close > 0 {
			refHigh = math.Max(refHigh, candles[i+1].Close)
			refLow = math.Min(refLow, candles[i+1].Close)
		}
		allowedHigh := refHigh * (1 + bandPct)
		allowedLow := refLow * (1 - bandPct)
		if allowedLow <= 0 {
			allowedLow = refLow * 0.99
		}
		clipped := false
		if curr.High > allowedHigh {
			logger.Warn("⚠️ [Binance] K線插針已裁剪: %s, 時间: %d, High %.2f -> %.2f (上限 %.2f)",
				curr.Symbol, curr.Timestamp, curr.High, allowedHigh, allowedHigh)
			curr.High = allowedHigh
			clipped = true
		}
		if curr.Low < allowedLow {
			logger.Warn("⚠️ [Binance] K線插針已裁剪: %s, 時间: %d, Low %.2f -> %.2f (下限 %.2f)",
				curr.Symbol, curr.Timestamp, curr.Low, allowedLow, allowedLow)
			curr.Low = allowedLow
			clipped = true
		}
		if clipped {
			// 裁剪後需保證 OHLC 關係：High >= Open,Close >= Low
			if curr.High < curr.Low {
				curr.High = math.Max(curr.Open, curr.Close)
				curr.Low = math.Min(curr.Open, curr.Close)
			}
		}
	}
	return candles
}

// GetPriceDecimals 獲取價格精度（小數位數）
func (b *BinanceAdapter) GetPriceDecimals() int {
	return b.priceDecimals
}

// GetQuantityDecimals 獲取數量精度（小數位數）
func (b *BinanceAdapter) GetQuantityDecimals() int {
	return b.quantityDecimals
}

// GetBaseAsset 獲取基础资產（交易币种）
func (b *BinanceAdapter) GetBaseAsset() string {
	return b.baseAsset
}

// GetQuoteAsset 獲取计價资產（結算币种）
func (b *BinanceAdapter) GetQuoteAsset() string {
	return b.quoteAsset
}

// GetFundingRate 獲取资金费率
func (b *BinanceAdapter) GetFundingRate(ctx context.Context, symbol string) (float64, error) {
	// 使用币安期货API獲取资金费率
	// API: GET /fapi/v1/premiumIndex
	premiumIndexList, err := b.client.NewPremiumIndexService().Symbol(symbol).Do(ctx)
	if err != nil {
		return 0, fmt.Errorf("獲取资金费率失败: %w", err)
	}

	// PremiumIndexService 返回數组，取第一個元素
	if len(premiumIndexList) == 0 {
		return 0, fmt.Errorf("未找到交易對 %s 的资金费率", symbol)
	}

	premiumIndex := premiumIndexList[0]

	// 解析资金费率（字符串轉浮点數）
	fundingRate, err := strconv.ParseFloat(premiumIndex.LastFundingRate, 64)
	if err != nil {
		return 0, fmt.Errorf("解析资金费率失败: %w", err)
	}

	return fundingRate, nil
}

// GetIncomeHistory 獲取收入歷史（資金費用等）
func (b *BinanceAdapter) GetIncomeHistory(ctx context.Context, symbol, incomeType string, startTime, endTime int64) ([]*income.Income, error) {
	if b == nil || b.client == nil || strings.TrimSpace(symbol) == "" || startTime <= 0 || endTime < startTime {
		return nil, fmt.Errorf("Binance income history requires client, symbol, and a valid time range")
	}
	start := time.UnixMilli(startTime).UTC()
	if start.Before(time.Now().UTC().AddDate(0, -3, 0)) {
		return nil, fmt.Errorf("Binance income history is only reliable within the latest three months")
	}
	serverTime, err := b.equityServerTime(ctx)
	if err != nil {
		return nil, fmt.Errorf("read Binance server time for income history: %w", err)
	}
	localAnchor := time.Now()
	seen := make(map[string]struct{})
	result := make([]*income.Income, 0)
	for page := 1; page <= equityMaxPages; page++ {
		if page > 1 {
			timer := time.NewTimer(equityPageInterval)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C:
			}
		}
		query := url.Values{
			"symbol":     {strings.ToUpper(strings.TrimSpace(symbol))},
			"incomeType": {strings.ToUpper(strings.TrimSpace(incomeType))},
			"startTime":  {strconv.FormatInt(startTime, 10)},
			"endTime":    {strconv.FormatInt(endTime, 10)},
			"page":       {strconv.Itoa(page)},
			"limit":      {strconv.Itoa(equityIncomePageSize)},
		}
		var rows []*equityIncomeWire
		signedAt := serverTime.Add(time.Since(localAnchor)).UnixMilli()
		if err := b.equityGET(ctx, "/fapi/v1/income", query, signedAt, &rows); err != nil {
			return nil, fmt.Errorf("fetch Binance income history page %d: %w", page, err)
		}
		if rows == nil || len(rows) > equityIncomePageSize {
			return nil, fmt.Errorf("Binance returned an invalid income-history page %d", page)
		}
		for _, row := range rows {
			if row == nil {
				return nil, fmt.Errorf("Binance returned an empty income-history record on page %d", page)
			}
			identity := strings.ToUpper(strings.TrimSpace(row.Type)) + ":" + strconv.FormatInt(row.TransactionID, 10)
			if _, duplicate := seen[identity]; duplicate {
				return nil, fmt.Errorf("Binance income transaction %s is duplicated across pages", identity)
			}
			seen[identity] = struct{}{}
			wire := &futures.IncomeHistory{
				Asset: row.Asset, Income: row.Amount, IncomeType: row.Type, Info: row.Info, Symbol: row.Symbol,
				Time: row.Time, TranID: row.TransactionID, TradeID: row.TradeID,
			}
			entry, err := normalizeIncomeRecord(wire, symbol, incomeType, startTime, endTime)
			if err != nil {
				return nil, err
			}
			result = append(result, entry)
		}
		if len(rows) < equityIncomePageSize {
			return result, nil
		}
	}
	return nil, fmt.Errorf("Binance income history exceeded %d pages; coverage is incomplete", equityMaxPages)
}

// GetFundingIncomeWindow freezes a safe, millisecond-aligned half-open window
// using Binance server time, converts it to the endpoint's inclusive endTime,
// and requires two identical complete paginated reads before returning rows.
// It is read-only. Callers must persist the returned events and cursor through
// the durable recovery CAS; this method itself writes no application state.
func (b *BinanceAdapter) GetFundingIncomeWindow(ctx context.Context, symbol string, from time.Time, safetyLag time.Duration) (FundingIncomeWindow, error) {
	if ctx == nil || b == nil || b.client == nil || strings.TrimSpace(symbol) == "" || from.IsZero() ||
		from.Nanosecond()%int(time.Millisecond) != 0 || safetyLag < fundingIncomeMinimumSafetyLag {
		return FundingIncomeWindow{}, errors.New("Binance funding window requires context, symbol, millisecond start, and at least two minutes safety lag")
	}
	if err := ctx.Err(); err != nil {
		return FundingIncomeWindow{}, err
	}
	serverNow, err := b.equityServerTime(ctx)
	if err != nil {
		return FundingIncomeWindow{}, fmt.Errorf("freeze Binance funding window using server time: %w", err)
	}
	from = from.UTC()
	through := time.UnixMilli(serverNow.Add(-safetyLag).UnixMilli()).UTC()
	if !from.Before(through) {
		return FundingIncomeWindow{}, errors.New("funding window start must precede the frozen safe cutoff")
	}
	return b.collectFundingIncomeWindow(ctx, symbol, from, through, serverNow)
}

// GetFundingIncomeWindowRange repeats a previously accepted exact interval.
// It is used as an overlap audit before a cursor advances, detecting late or
// changed venue facts without rewriting the prior ledger window.
func (b *BinanceAdapter) GetFundingIncomeWindowRange(ctx context.Context, symbol string, from, through time.Time) (FundingIncomeWindow, error) {
	if ctx == nil || b == nil || b.client == nil || strings.TrimSpace(symbol) == "" || from.IsZero() || through.IsZero() ||
		from.Nanosecond()%int(time.Millisecond) != 0 || through.Nanosecond()%int(time.Millisecond) != 0 || !from.Before(through) {
		return FundingIncomeWindow{}, errors.New("Binance funding range requires context, symbol, and valid millisecond bounds")
	}
	serverNow, err := b.equityServerTime(ctx)
	if err != nil {
		return FundingIncomeWindow{}, fmt.Errorf("read Binance server time for overlap audit: %w", err)
	}
	from, through = from.UTC(), through.UTC()
	if through.After(serverNow.Add(-fundingIncomeMinimumSafetyLag)) {
		return FundingIncomeWindow{}, errors.New("overlap audit range is newer than the safe Binance cutoff")
	}
	return b.collectFundingIncomeWindow(ctx, symbol, from, through, serverNow)
}

// GetFundingIncomeContinuation scans from the durable initial watermark to a
// newly frozen safe cutoff, then separates the already-accepted prefix from
// the next contiguous window. Both hashes are derived from the same stable,
// fully paginated double scan.
func (b *BinanceAdapter) GetFundingIncomeContinuation(ctx context.Context, symbol string, initialFrom, previousThrough time.Time, safetyLag time.Duration) (FundingIncomeContinuation, error) {
	if ctx == nil || b == nil || b.client == nil || strings.TrimSpace(symbol) == "" || initialFrom.IsZero() || previousThrough.IsZero() ||
		initialFrom.Nanosecond()%int(time.Millisecond) != 0 || previousThrough.Nanosecond()%int(time.Millisecond) != 0 || !initialFrom.Before(previousThrough) || safetyLag < fundingIncomeMinimumSafetyLag {
		return FundingIncomeContinuation{}, errors.New("Binance funding continuation requires valid initial/cursor bounds and at least two minutes safety lag")
	}
	if err := ctx.Err(); err != nil {
		return FundingIncomeContinuation{}, err
	}
	serverNow, err := b.equityServerTime(ctx)
	if err != nil {
		return FundingIncomeContinuation{}, fmt.Errorf("freeze Binance funding continuation using server time: %w", err)
	}
	through := time.UnixMilli(serverNow.Add(-safetyLag).UnixMilli()).UTC()
	initialFrom, previousThrough = initialFrom.UTC(), previousThrough.UTC()
	if !previousThrough.Before(through) {
		return FundingIncomeContinuation{}, errors.New("funding cursor must precede the frozen safe cutoff")
	}
	full, err := b.collectFundingIncomeWindow(ctx, symbol, initialFrom, through, serverNow)
	if err != nil {
		return FundingIncomeContinuation{}, err
	}
	allRows := full.Rows
	historical := make([]*income.Income, 0, len(full.Rows))
	current := make([]*income.Income, 0, len(full.Rows))
	for _, row := range full.Rows {
		if row.TradeTime.Before(previousThrough) {
			historical = append(historical, row)
		} else {
			current = append(current, row)
		}
	}
	priorHash, err := hashFundingIncomeRows(symbol, initialFrom, previousThrough, historical)
	if err != nil {
		return FundingIncomeContinuation{}, fmt.Errorf("hash previously accepted Binance funding prefix: %w", err)
	}
	currentHash, err := hashFundingIncomeRows(symbol, previousThrough, through, current)
	if err != nil {
		return FundingIncomeContinuation{}, fmt.Errorf("hash next Binance funding window: %w", err)
	}
	cumulativeHash, err := hashFundingIncomeRows(symbol, initialFrom, through, allRows)
	if err != nil {
		return FundingIncomeContinuation{}, fmt.Errorf("hash cumulative Binance funding history: %w", err)
	}
	full.From, full.Rows, full.TotalRows, full.EvidenceHash = previousThrough, cloneIncomeRows(current), uint64(len(current)), currentHash
	return FundingIncomeContinuation{InitialFrom: initialFrom, HistoricalRows: cloneIncomeRows(historical), PriorEvidenceHash: priorHash,
		CumulativeEvidenceHash: cumulativeHash, Window: full}, nil
}

func (b *BinanceAdapter) collectFundingIncomeWindow(ctx context.Context, symbol string, from, through, readAt time.Time) (FundingIncomeWindow, error) {
	if from.Before(readAt.AddDate(0, -3, 0)) {
		return FundingIncomeWindow{}, errors.New("funding window starts before Binance income-history retention; completeness cannot be claimed")
	}
	startMS, throughMS := from.UnixMilli(), through.UnixMilli()
	if startMS <= 0 || throughMS <= startMS {
		return FundingIncomeWindow{}, errors.New("frozen Binance funding window has invalid millisecond bounds")
	}
	// Binance endTime is inclusive. Subtract one millisecond to preserve the
	// storage contract's exact [from, through) interval without boundary overlap.
	endInclusiveMS := throughMS - 1
	first, err := b.GetIncomeHistory(ctx, symbol, "FUNDING_FEE", startMS, endInclusiveMS)
	if err != nil {
		return FundingIncomeWindow{}, fmt.Errorf("read first complete Binance funding scan: %w", err)
	}
	second, err := b.GetIncomeHistory(ctx, symbol, "FUNDING_FEE", startMS, endInclusiveMS)
	if err != nil {
		return FundingIncomeWindow{}, fmt.Errorf("read confirming Binance funding scan: %w", err)
	}
	firstHash, err := hashFundingIncomeRows(symbol, from, through, first)
	if err != nil {
		return FundingIncomeWindow{}, err
	}
	secondHash, err := hashFundingIncomeRows(symbol, from, through, second)
	if err != nil {
		return FundingIncomeWindow{}, err
	}
	if firstHash != secondHash {
		return FundingIncomeWindow{}, errors.New("Binance funding pages changed between complete scans; window remains unverified")
	}
	return FundingIncomeWindow{Symbol: strings.ToUpper(strings.TrimSpace(symbol)), From: from, Through: through,
		ReadAt: readAt.UTC(), Rows: cloneIncomeRows(second), TotalRows: uint64(len(second)),
		CompletionMarker: fundingIncomeCompletionMarker, EvidenceHash: secondHash}, nil
}

func hashFundingIncomeRows(symbol string, from, through time.Time, rows []*income.Income) (string, error) {
	canonical := make([]income.Income, 0, len(rows))
	seen := make(map[int64]struct{}, len(rows))
	for _, row := range rows {
		if row == nil || row.TransactionID <= 0 || row.Symbol != strings.ToUpper(strings.TrimSpace(symbol)) || row.IncomeType != "FUNDING_FEE" ||
			row.Asset != strings.ToUpper(strings.TrimSpace(row.Asset)) || row.RawIncome == "" || row.TradeTime.IsZero() ||
			row.TradeTime.Before(from) || !row.TradeTime.Before(through) {
			return "", errors.New("Binance funding scan contains a row outside its canonical identity or half-open bounds")
		}
		if _, duplicate := seen[row.TransactionID]; duplicate {
			return "", fmt.Errorf("Binance funding scan repeats transaction %d", row.TransactionID)
		}
		seen[row.TransactionID] = struct{}{}
		canonical = append(canonical, *row)
	}
	sort.Slice(canonical, func(i, j int) bool { return canonical[i].TransactionID < canonical[j].TransactionID })
	encoded, err := json.Marshal(struct {
		Symbol string
		From   time.Time
		To     time.Time
		Rows   []income.Income
	}{strings.ToUpper(strings.TrimSpace(symbol)), from.UTC(), through.UTC(), canonical})
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(encoded)
	return fmt.Sprintf("%x", digest[:]), nil
}

func cloneIncomeRows(rows []*income.Income) []*income.Income {
	cloned := make([]*income.Income, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			cloned = append(cloned, nil)
			continue
		}
		copy := *row
		cloned = append(cloned, &copy)
	}
	return cloned
}

func normalizeIncomeRecord(row *futures.IncomeHistory, symbol, incomeType string, startTime, endTime int64) (*income.Income, error) {
	if row == nil || row.TranID <= 0 || row.Time <= 0 || strings.TrimSpace(row.Asset) == "" || strings.TrimSpace(row.IncomeType) == "" {
		return nil, fmt.Errorf("Binance returned income without complete identity or denomination")
	}
	if symbol != "" && !strings.EqualFold(strings.TrimSpace(row.Symbol), strings.TrimSpace(symbol)) {
		return nil, fmt.Errorf("Binance income transaction %d is outside requested symbol", row.TranID)
	}
	if incomeType != "" && !strings.EqualFold(strings.TrimSpace(row.IncomeType), strings.TrimSpace(incomeType)) {
		return nil, fmt.Errorf("Binance income transaction %d is outside requested income type", row.TranID)
	}
	if (startTime > 0 && row.Time < startTime) || (endTime > 0 && row.Time > endTime) {
		return nil, fmt.Errorf("Binance income transaction %d is outside requested time window", row.TranID)
	}
	amount, err := strconv.ParseFloat(row.Income, 64)
	if err != nil || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return nil, fmt.Errorf("Binance income transaction %d has invalid amount", row.TranID)
	}
	return &income.Income{Symbol: row.Symbol, IncomeType: row.IncomeType, Income: amount, RawIncome: row.Income, Asset: row.Asset,
		Info: row.Info, TransactionID: row.TranID, TradeTime: time.UnixMilli(row.Time)}, nil
}

// FundingInfo 資金費率詳細信息（本地類型，避免循環引用）
type FundingInfo struct {
	Symbol          string
	Rate            float64
	FundingInterval time.Duration
	NextFundingTime time.Time
	MarkPrice       float64
	IndexPrice      float64
}

// GetFundingInfo 獲取資金費率詳細信息
// 包含資金費率、下次結算時間、標記價格、指數價格等
func (b *BinanceAdapter) GetFundingInfo(ctx context.Context, symbol string) (*FundingInfo, error) {
	// 使用币安期货API獲取完整的 premium index 信息
	// API: GET /fapi/v1/premiumIndex
	premiumIndexList, err := b.client.NewPremiumIndexService().Symbol(symbol).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("獲取資金費率信息失敗: %w", err)
	}

	if len(premiumIndexList) == 0 {
		return nil, fmt.Errorf("未找到交易對 %s 的資金費率信息", symbol)
	}

	pi := premiumIndexList[0]
	interval := 8 * time.Hour // Binance USD-M 默认周期；fundingInfo 返回的调整周期优先覆盖。
	intervals, err := b.client.NewFundingRateInfoService().Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("獲取 Binance 資金費週期失敗: %w", err)
	}
	for _, item := range intervals {
		if item != nil && strings.EqualFold(item.Symbol, symbol) {
			if item.FundingIntervalHours <= 0 || item.FundingIntervalHours > 24 {
				return nil, fmt.Errorf("Binance 返回無效資金費週期 %d 小時: %s", item.FundingIntervalHours, symbol)
			}
			interval = time.Duration(item.FundingIntervalHours) * time.Hour
			break
		}
	}

	// 解析資金費率
	rate, err := strconv.ParseFloat(pi.LastFundingRate, 64)
	if err != nil {
		return nil, fmt.Errorf("解析資金費率失敗: %w", err)
	}

	// 解析標記價格
	markPrice, err := strconv.ParseFloat(pi.MarkPrice, 64)
	if err != nil {
		return nil, fmt.Errorf("解析標記價格失敗: %w", err)
	}

	// 解析指數價格
	indexPrice, err := strconv.ParseFloat(pi.IndexPrice, 64)
	if err != nil {
		return nil, fmt.Errorf("解析指數價格失敗: %w", err)
	}

	// 解析下次結算時間（Unix 毫秒時間戳）
	nextFundingTime := time.UnixMilli(pi.NextFundingTime)

	return &FundingInfo{
		Symbol:          symbol,
		Rate:            rate,
		FundingInterval: interval,
		NextFundingTime: nextFundingTime,
		MarkPrice:       markPrice,
		IndexPrice:      indexPrice,
	}, nil
}

// GetSpotPrice 獲取現貨市场價格
func (b *BinanceAdapter) GetSpotPrice(ctx context.Context, symbol string) (float64, error) {
	// 使用币安現貨API獲取價格
	// API: GET /api/v3/ticker/price
	// 注意: 需要使用現貨API客戶端，这里使用HTTP直接調用

	url := fmt.Sprintf("https://api.binance.com/api/v3/ticker/price?symbol=%s", symbol)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("創建请求失败: %w", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("请求現貨價格失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("API返回錯误状態 %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Symbol string `json:"symbol"`
		Price  string `json:"price"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("解析响应失败: %w", err)
	}

	price, err := strconv.ParseFloat(result.Price, 64)
	if err != nil {
		return 0, fmt.Errorf("解析價格失败: %w", err)
	}

	return price, nil
}

// CheckAPIPermissions 检查 API 密钥权限
func (b *BinanceAdapter) CheckAPIPermissions(ctx context.Context) (*APIPermissions, error) {
	accountConfig, err := b.client.NewGetAccountConfigService().Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("query Binance USDⓈ-M futures account permissions: %w", err)
	}
	if accountConfig == nil {
		return nil, fmt.Errorf("query Binance USDⓈ-M futures account permissions: empty response")
	}
	permissions := &APIPermissions{
		CanRead:      true,
		CanTrade:     accountConfig.CanTrade,
		CanWithdraw:  accountConfig.CanWithdraw,
		CanTransfer:  accountConfig.CanWithdraw,
		IPRestricted: false,
	}
	permissions.SecurityScore = 100
	if permissions.CanWithdraw {
		permissions.SecurityScore -= 50
	}
	if permissions.CanTransfer {
		permissions.SecurityScore -= 30
	}
	if !permissions.IPRestricted {
		permissions.SecurityScore -= 20
	}
	if permissions.SecurityScore >= 80 {
		permissions.RiskLevel = "low"
	} else if permissions.SecurityScore >= 50 {
		permissions.RiskLevel = "medium"
	} else {
		permissions.RiskLevel = "high"
	}
	return permissions, nil
}

// EstimateFinalOrderAmount 預估最终下單金額（USDT）
// 按 tickSize/stepSize 對齊後的名義金額；不足交易所 MIN_NOTIONAL 的訂單 PlaceOrder 會直接拒絕（不放大數量）
// 此方法用於资金分配器在下單前准确預留资金
func (b *BinanceAdapter) EstimateFinalOrderAmount(symbol string, price, quantity float64, reduceOnly bool) float64 {
	// ReduceOnly 订單不受最小名义金額限制
	if reduceOnly {
		return price * quantity
	}

	// 使用 tickSize 調整價格
	adjustedPrice := b.roundToTickSize(price, SideBuy) // 買賣方向對價格影响很小，这里用 BUY
	if adjustedPrice <= 0 {
		adjustedPrice = price
	}

	// 使用 stepSize 調整數量
	adjustedQty := b.roundToStepSize(quantity)
	if adjustedQty <= 0 {
		// 如果數量截断后為 0，用最小步進
		if b.stepSize > 0 {
			adjustedQty = b.stepSize
		} else {
			adjustedQty = math.Pow10(-b.quantityDecimals)
		}
	}

	// 與 PlaceOrder 一致：名義金額不足 MIN_NOTIONAL 時下單會被拒絕而不是放大數量，
	// 因此預估金額即按精度對齊後的名義金額
	return adjustedPrice * adjustedQty
}

// GetOrderBook 獲取訂單簿深度
func (b *BinanceAdapter) GetOrderBook(ctx context.Context, symbol string, limit int) (*OrderBook, error) {
	// 速率限制
	b.apiCallMu.Lock()
	elapsed := time.Since(b.lastAPICallTime)
	if elapsed < b.minAPIInterval {
		waitTime := b.minAPIInterval - elapsed
		b.apiCallMu.Unlock()
		time.Sleep(waitTime)
		b.apiCallMu.Lock()
	}
	b.lastAPICallTime = time.Now()
	b.apiCallMu.Unlock()

	// 調用 Binance Depth API
	depth, err := b.client.NewDepthService().
		Symbol(symbol).
		Limit(limit).
		Do(ctx)

	if err != nil {
		return nil, fmt.Errorf("獲取訂單簿深度失败: %w", err)
	}

	// 轉换買盘數據（價格從高到低）
	bids := make([]OrderBookLevel, 0, len(depth.Bids))
	for _, bid := range depth.Bids {
		price, err := strconv.ParseFloat(bid.Price, 64)
		if err != nil {
			logger.Warn("⚠️ [Binance] 订單簿買盘價格解析失败: %v", err)
			continue
		}
		quantity, err := strconv.ParseFloat(bid.Quantity, 64)
		if err != nil {
			logger.Warn("⚠️ [Binance] 订單簿買盘數量解析失败: %v", err)
			continue
		}
		bids = append(bids, OrderBookLevel{
			Price:    price,
			Quantity: quantity,
		})
	}

	// 轉换賣盘數據（價格從低到高）
	asks := make([]OrderBookLevel, 0, len(depth.Asks))
	for _, ask := range depth.Asks {
		price, err := strconv.ParseFloat(ask.Price, 64)
		if err != nil {
			logger.Warn("⚠️ [Binance] 订單簿賣盘價格解析失败: %v", err)
			continue
		}
		quantity, err := strconv.ParseFloat(ask.Quantity, 64)
		if err != nil {
			logger.Warn("⚠️ [Binance] 订單簿賣盘數量解析失败: %v", err)
			continue
		}
		asks = append(asks, OrderBookLevel{
			Price:    price,
			Quantity: quantity,
		})
	}

	return &OrderBook{
		Symbol:    symbol,
		Bids:      bids,
		Asks:      asks,
		Timestamp: depth.LastUpdateID,
	}, nil
}

// InternalTransfer 交易所內部轉帳（期货帳戶轉現貨等，調用 SAPI）
func (b *BinanceAdapter) InternalTransfer(ctx context.Context, fromAccount, toAccount, asset string, amount float64) (string, error) {
	if b.stopEvidenceOnly {
		return "", errStopEvidenceReadOnly
	}
	if b.apiKey == "" || b.secretKey == "" {
		return "", fmt.Errorf("API 密钥未配置，無法執行內部轉账")
	}
	spotClient := binancesdk.NewClient(b.apiKey, b.secretKey)
	if b.useTestnet {
		spotClient.SetApiEndpoint("https://testnet.binance.vision")
	}
	// 映射為币安 Universal Transfer 類型
	var transferType binancesdk.UserUniversalTransferType
	switch {
	case strings.EqualFold(fromAccount, "UMFUTURE") && (strings.EqualFold(toAccount, "SPOT") || strings.EqualFold(toAccount, "MAIN")):
		transferType = binancesdk.UserUniversalTransferTypeUmFuturesToMain
	case strings.EqualFold(fromAccount, "MAIN") && strings.EqualFold(toAccount, "UMFUTURE"):
		transferType = binancesdk.UserUniversalTransferTypeMainToUmFutures
	default:
		return "", fmt.Errorf("不支援的轉账類型: %s -> %s", fromAccount, toAccount)
	}
	res, err := spotClient.NewUserUniversalTransferService().
		Type(transferType).
		Asset(asset).
		Amount(strconv.FormatFloat(amount, 'f', -1, 64)).
		Do(ctx)
	return b.completeInternalTransferAttempt(res, err)
}

func (b *BinanceAdapter) completeInternalTransferAttempt(res *binancesdk.CreateUserUniversalTransferResponse, transferErr error) (string, error) {
	// The transfer may have succeeded even when the response was lost; never let
	// a pre-transfer account snapshot remain reusable after an attempted transfer.
	b.invalidateAccountCache()
	if transferErr != nil {
		return "", fmt.Errorf("內部轉帳失败: %w", transferErr)
	}
	return verifiedUniversalTransferID(res)
}

func verifiedUniversalTransferID(res *binancesdk.CreateUserUniversalTransferResponse) (string, error) {
	if res == nil || res.ID <= 0 {
		return "", fmt.Errorf("Binance universal transfer response lacks a valid transfer ID")
	}
	return strconv.FormatInt(res.ID, 10), nil
}

// UserTrade 用户成交记录
type UserTrade struct {
	ID                   int64     // 成交ID
	OrderID              int64     // 订单ID
	Symbol               string    // 交易对
	Side                 Side      // 买卖方向
	Price                float64   // 成交价格
	Quantity             float64   // 成交数量
	QuoteQuantity        float64   // 成交金额
	Commission           float64   // 手续费
	CommissionAsset      string    // 手续费资产
	CommissionQuote      float64   // 历史折算后的计价资产手续费；CommissionQuoteKnown 为 true 时有效
	CommissionQuoteRate  float64   // 手续费资产兑计价资产的历史汇率
	CommissionQuoteKnown bool      // 是否有可验证的历史折算
	RealizedPnL          float64   // 已实现盈亏（仅平仓时有效）
	Time                 time.Time // 成交时间
	IsMaker              bool      // 是否为Maker
	PositionSide         string    // 持仓方向（LONG/SHORT）
}

// OrderFill is the normalized per-trade record exposed by adapters.
type OrderFill struct {
	OrderID              int64
	TradeID              string
	Symbol               string
	Side                 Side
	Price                float64
	PriceRaw             string
	Quantity             float64
	QuantityRaw          string
	QuoteQuantity        float64
	QuoteQuantityRaw     string
	Commission           float64
	CommissionRaw        string
	CommissionKnown      bool
	CommissionAsset      string
	TradeTime            int64
	IsMaker              bool
	BaseFeeQty           float64
	CommissionQuote      float64
	CommissionQuoteRate  float64
	CommissionQuoteKnown bool
	RealizedPnL          float64
	RealizedPnLRaw       string
	RealizedPnLKnown     bool
}

// OrderFillBatch is the Binance-package representation used before the public
// exchange wrapper maps it to exchange.OrderFillBatch.
type OrderFillBatch struct {
	OrderID             int64
	ClientOrderID       string
	Symbol              string
	Side                Side
	TerminalStatus      OrderStatus
	OrderUpdateTime     int64
	ExecutedQuantityRaw string
	SourceRevision      string
	Fills               []*OrderFill
	FillHistoryComplete bool
	Complete            bool
	FeesComplete        bool
}

func exactDecimal(raw string, positive bool) (*big.Rat, bool) {
	if strings.TrimSpace(raw) != raw || raw == "" {
		return nil, false
	}
	digits := 0
	dots := 0
	for _, char := range raw {
		if char == '.' {
			dots++
			if dots > 1 {
				return nil, false
			}
			continue
		}
		if char < '0' || char > '9' {
			return nil, false
		}
		digits++
	}
	if digits == 0 {
		return nil, false
	}
	value, ok := new(big.Rat).SetString(raw)
	if !ok || (positive && value.Sign() <= 0) || (!positive && value.Sign() < 0) {
		return nil, false
	}
	return value, true
}

func terminalOrderStatus(status OrderStatus) bool {
	switch status {
	case OrderStatusFilled, OrderStatusCanceled, OrderStatusRejected, OrderStatusExpired:
		return true
	default:
		return false
	}
}

func buildOrderFillBatch(order *Order, fills []*OrderFill, fillHistoryComplete bool) (*OrderFillBatch, error) {
	if order == nil || order.OrderID <= 0 || strings.TrimSpace(order.ClientOrderID) == "" || strings.TrimSpace(order.Symbol) == "" ||
		(order.Side != SideBuy && order.Side != SideSell) {
		return nil, fmt.Errorf("Binance order snapshot has incomplete identity")
	}
	if order.UpdateTime <= 0 {
		return nil, fmt.Errorf("Binance order %d has no authoritative update time", order.OrderID)
	}
	executed, validExecuted := exactDecimal(order.ExecutedQtyRaw, false)
	if !validExecuted {
		return nil, fmt.Errorf("Binance order %d has unverifiable raw executed quantity %q", order.OrderID, order.ExecutedQtyRaw)
	}

	batch := &OrderFillBatch{
		OrderID: order.OrderID, ClientOrderID: order.ClientOrderID, Symbol: order.Symbol, Side: order.Side, TerminalStatus: order.Status,
		OrderUpdateTime: order.UpdateTime, ExecutedQuantityRaw: order.ExecutedQtyRaw, Fills: fills,
		FillHistoryComplete: fillHistoryComplete, FeesComplete: true,
	}
	seen := make(map[string]struct{}, len(fills))
	sum := new(big.Rat)
	canonicalFills := append([]*OrderFill(nil), fills...)
	sort.Slice(canonicalFills, func(i, j int) bool {
		if canonicalFills[i] == nil {
			return canonicalFills[j] != nil
		}
		if canonicalFills[j] == nil {
			return false
		}
		return canonicalFills[i].TradeID < canonicalFills[j].TradeID
	})
	for _, fill := range canonicalFills {
		if fill == nil || fill.OrderID != order.OrderID || fill.Symbol != order.Symbol || fill.Side != order.Side ||
			strings.TrimSpace(fill.TradeID) == "" {
			return nil, fmt.Errorf("Binance order %d contains a fill with mismatched identity", order.OrderID)
		}
		if _, duplicate := seen[fill.TradeID]; duplicate {
			return nil, fmt.Errorf("Binance order %d contains duplicate trade ID %q", order.OrderID, fill.TradeID)
		}
		seen[fill.TradeID] = struct{}{}
		if _, ok := exactDecimal(fill.PriceRaw, true); !ok {
			return nil, fmt.Errorf("Binance order %d trade %s has invalid raw price", order.OrderID, fill.TradeID)
		}
		quantity, ok := exactDecimal(fill.QuantityRaw, true)
		if !ok {
			return nil, fmt.Errorf("Binance order %d trade %s has invalid raw quantity", order.OrderID, fill.TradeID)
		}
		if fill.QuoteQuantityRaw != "" {
			if _, ok := exactDecimal(fill.QuoteQuantityRaw, true); !ok {
				return nil, fmt.Errorf("Binance order %d trade %s has invalid raw quote quantity", order.OrderID, fill.TradeID)
			}
		}
		sum.Add(sum, quantity)
		if fill.CommissionRaw == "" {
			if fill.CommissionKnown || fill.CommissionAsset != "" {
				return nil, fmt.Errorf("Binance order %d trade %s has inconsistent unknown commission", order.OrderID, fill.TradeID)
			}
			batch.FeesComplete = false
		} else {
			if _, ok := exactDecimal(fill.CommissionRaw, false); !ok || !fill.CommissionKnown || strings.TrimSpace(fill.CommissionAsset) == "" {
				return nil, fmt.Errorf("Binance order %d trade %s has invalid commission evidence", order.OrderID, fill.TradeID)
			}
		}
	}

	content := struct {
		OrderID             int64
		ClientOrderID       string
		Symbol              string
		Side                Side
		Status              OrderStatus
		UpdateTime          int64
		ExecutedQuantityRaw string
		FillHistoryComplete bool
		Fills               []*OrderFill
	}{order.OrderID, order.ClientOrderID, order.Symbol, order.Side, order.Status, order.UpdateTime, order.ExecutedQtyRaw, fillHistoryComplete, canonicalFills}
	encoded, err := json.Marshal(content)
	if err != nil {
		return nil, fmt.Errorf("encode Binance order %d source revision: %w", order.OrderID, err)
	}
	digest := sha256.Sum256(encoded)
	batch.SourceRevision = fmt.Sprintf("sha256:%x", digest[:])
	batch.Complete = fillHistoryComplete && terminalOrderStatus(order.Status) && sum.Cmp(executed) == 0
	return batch, nil
}

func isFinitePositive(value float64) bool {
	return value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}

func isFiniteNonNegative(value float64) bool {
	return value >= 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}

// GetUserTrades 获取用户成交记录（历史成交）
// symbol: 交易对
// startTime, endTime: 毫秒时间戳，0表示不限制
// limit: 返回数量限制，最大1000
func (b *BinanceAdapter) GetUserTrades(ctx context.Context, symbol string, startTime, endTime int64, limit int) ([]*UserTrade, error) {
	return b.GetUserTradesFromID(ctx, symbol, startTime, endTime, 0, limit)
}

// GetOrderFills returns the exchange execution ledger for one futures order.
func (b *BinanceAdapter) GetOrderFills(ctx context.Context, symbol string, orderID int64) ([]*OrderFill, error) {
	return b.getOrderFills(ctx, symbol, orderID, false)
}

func (b *BinanceAdapter) getOrderFills(ctx context.Context, symbol string, orderID int64, allowIncompleteRawFields bool) ([]*OrderFill, error) {
	if b == nil || b.client == nil || b.apiKey == "" || b.secretKey == "" || orderID <= 0 || strings.TrimSpace(symbol) == "" {
		return nil, fmt.Errorf("Binance execution lookup requires a configured adapter, symbol, and order ID")
	}
	b.apiCallMu.Lock()
	wait := b.minAPIInterval - time.Since(b.lastAPICallTime)
	if wait > 0 {
		b.apiCallMu.Unlock()
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
		b.apiCallMu.Lock()
	}
	b.lastAPICallTime = time.Now()
	b.apiCallMu.Unlock()

	rows, err := b.client.NewListAccountTradeService().Symbol(symbol).OrderID(orderID).Limit(1000).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("query Binance futures executions for order %d: %w", orderID, err)
	}
	if len(rows) == 1000 {
		return nil, fmt.Errorf("Binance futures order %d reached the execution page limit; completeness is unknown", orderID)
	}
	fills := make([]*OrderFill, 0, len(rows))
	for _, row := range rows {
		if row == nil || row.OrderID != orderID || row.Symbol != symbol || row.ID <= 0 ||
			(row.Side != futures.SideTypeBuy && row.Side != futures.SideTypeSell) {
			return nil, fmt.Errorf("Binance returned an invalid execution for order %d", orderID)
		}
		price, priceErr := strconv.ParseFloat(row.Price, 64)
		quantity, quantityErr := strconv.ParseFloat(row.Quantity, 64)
		quoteQuantity := 0.0
		var quoteErr error
		if row.QuoteQuantity != "" {
			quoteQuantity, quoteErr = strconv.ParseFloat(row.QuoteQuantity, 64)
		} else if !allowIncompleteRawFields {
			quoteErr = fmt.Errorf("quote quantity is missing")
		}
		commission := 0.0
		var commissionErr error
		commissionKnown := row.Commission != ""
		if commissionKnown {
			commission, commissionErr = strconv.ParseFloat(row.Commission, 64)
		} else if !allowIncompleteRawFields {
			commissionErr = fmt.Errorf("commission is missing")
		}
		if priceErr != nil || quantityErr != nil || quoteErr != nil || commissionErr != nil || price <= 0 || quantity <= 0 ||
			(row.QuoteQuantity != "" && quoteQuantity <= 0) || commission < 0 {
			return nil, fmt.Errorf("Binance execution %d contains invalid economic fields", row.ID)
		}
		side := SideBuy
		if row.Side == futures.SideTypeSell {
			side = SideSell
		}
		realizedPnL := 0.0
		var pnlErr error
		pnlKnown := row.RealizedPnl != ""
		if pnlKnown {
			realizedPnL, pnlErr = strconv.ParseFloat(row.RealizedPnl, 64)
		} else if !allowIncompleteRawFields {
			pnlErr = fmt.Errorf("realized PnL is missing")
		}
		if pnlErr != nil || math.IsNaN(realizedPnL) || math.IsInf(realizedPnL, 0) {
			return nil, fmt.Errorf("Binance execution %d contains invalid realized PnL", row.ID)
		}
		commissionAsset := row.CommissionAsset
		if !commissionKnown {
			commissionAsset = ""
		}
		fills = append(fills, &OrderFill{OrderID: row.OrderID, TradeID: strconv.FormatInt(row.ID, 10), Symbol: row.Symbol,
			Side: side, Price: price, PriceRaw: row.Price, Quantity: quantity, QuantityRaw: row.Quantity,
			QuoteQuantity: quoteQuantity, QuoteQuantityRaw: row.QuoteQuantity, Commission: commission, CommissionRaw: row.Commission,
			CommissionKnown: commissionKnown, CommissionAsset: commissionAsset, TradeTime: row.Time, IsMaker: row.Maker,
			RealizedPnL: realizedPnL, RealizedPnLRaw: row.RealizedPnl, RealizedPnLKnown: pnlKnown})
	}
	return fills, nil
}

// GetOrderFillBatch returns a fill snapshot whose completeness is proved by
// the venue order state and exact raw executed quantity.
func (b *BinanceAdapter) GetOrderFillBatch(ctx context.Context, symbol string, orderID int64) (*OrderFillBatch, error) {
	fills, err := b.getOrderFills(ctx, symbol, orderID, true)
	if err != nil {
		return nil, err
	}
	order, err := b.GetOrder(ctx, symbol, orderID)
	if err != nil {
		return nil, err
	}
	return buildOrderFillBatch(order, fills, true)
}

// GetUserTradesFromID 查询账户成交并支持按成交 ID 翻页；调用方应将下一页游标设为末条 ID+1。
func (b *BinanceAdapter) GetUserTradesFromID(ctx context.Context, symbol string, startTime, endTime, fromID int64, limit int) ([]*UserTrade, error) {
	if b.apiKey == "" || b.secretKey == "" {
		return nil, fmt.Errorf("API 密钥未配置")
	}

	// 速率限制
	b.apiCallMu.Lock()
	elapsed := time.Since(b.lastAPICallTime)
	if elapsed < b.minAPIInterval {
		waitTime := b.minAPIInterval - elapsed
		b.apiCallMu.Unlock()
		time.Sleep(waitTime)
		b.apiCallMu.Lock()
	}
	b.lastAPICallTime = time.Now()
	b.apiCallMu.Unlock()

	// 使用币安SDK的NewListAccountTradeService获取用户成交记录
	svc := b.client.NewListAccountTradeService().Symbol(symbol)
	if fromID > 0 {
		svc = svc.FromID(fromID)
	} else {
		if startTime > 0 {
			svc = svc.StartTime(startTime)
		}
		if endTime > 0 {
			svc = svc.EndTime(endTime)
		}
	}
	if limit > 0 {
		if limit > 1000 {
			limit = 1000
		}
		svc = svc.Limit(limit)
	} else {
		svc = svc.Limit(500) // 默认500
	}

	trades, err := svc.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("獲取用户成交記錄失败: %w", err)
	}

	result := make([]*UserTrade, 0, len(trades))
	for _, trade := range trades {
		parsed, err := parseFuturesUserTrade(trade, symbol)
		if err != nil {
			return nil, err
		}
		result = append(result, parsed)
	}

	return result, nil
}

func parseFuturesUserTrade(trade *futures.AccountTrade, symbol string) (*UserTrade, error) {
	if trade == nil {
		return nil, fmt.Errorf("Binance returned an empty futures execution")
	}
	parse := func(field, value string) (float64, error) {
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return 0, fmt.Errorf("parse Binance futures execution %d %s: %w", trade.ID, field, err)
		}
		return parsed, nil
	}
	price, err := parse("price", trade.Price)
	if err != nil {
		return nil, err
	}
	qty, err := parse("quantity", trade.Quantity)
	if err != nil {
		return nil, err
	}
	quoteQty, err := parse("quote quantity", trade.QuoteQuantity)
	if err != nil {
		return nil, err
	}
	commission, err := parse("commission", trade.Commission)
	if err != nil {
		return nil, err
	}
	realizedPnL, err := parse("realized PnL", trade.RealizedPnl)
	if err != nil {
		return nil, err
	}
	side := strings.ToUpper(strings.TrimSpace(string(trade.Side)))
	if trade.ID <= 0 || trade.OrderID <= 0 || trade.Symbol != symbol || trade.Time <= 0 || (side != "BUY" && side != "SELL") ||
		!isFinitePositive(price) || !isFinitePositive(qty) || !isFinitePositive(quoteQty) || !isFiniteNonNegative(commission) || math.IsNaN(realizedPnL) || math.IsInf(realizedPnL, 0) || (commission > 0 && strings.TrimSpace(trade.CommissionAsset) == "") {
		return nil, fmt.Errorf("Binance returned invalid futures execution economics or identity for trade %d", trade.ID)
	}
	return &UserTrade{ID: trade.ID, OrderID: trade.OrderID, Symbol: trade.Symbol, Side: Side(side), Price: price, Quantity: qty,
		QuoteQuantity: quoteQty, Commission: commission, CommissionAsset: trade.CommissionAsset, RealizedPnL: realizedPnL,
		Time: time.UnixMilli(trade.Time), IsMaker: trade.Maker, PositionSide: string(trade.PositionSide)}, nil
}
