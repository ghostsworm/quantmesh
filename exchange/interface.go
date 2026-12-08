package exchange

import (
	"context"
	"errors"
	"time"

	"quantmesh/exchange/income"
)

// 錯誤定義
var (
	ErrNotImplemented = errors.New("功能未實現")
)

// IExchange 交易所介面（所有交易所必須實現）
type IExchange interface {
	// GetName 獲取交易所名称
	GetName() string

	// GetMarketType 獲取市場類型：spot 現貨 / futures 合約
	GetMarketType() string

	// === 訂單相關 ===

	// PlaceOrder 下單
	PlaceOrder(ctx context.Context, req *OrderRequest) (*Order, error)

	// BatchPlaceOrders 批量下單
	// 回傳：成功的订單列表，是否有保证金不足錯误
	BatchPlaceOrders(ctx context.Context, orders []*OrderRequest) ([]*Order, bool)

	// CancelOrder 取消訂單
	CancelOrder(ctx context.Context, symbol string, orderID int64) error

	// BatchCancelOrders 批量取消訂單
	BatchCancelOrders(ctx context.Context, symbol string, orderIDs []int64) error

	// CancelAllOrders 取消所有订單（退出時使用）
	// 各交易所根據自己的能力實現：
	// - Bitget: 使用一鍵全撤API
	// - Gate.io/Binance: 查詢所有未完成订單后批量撤銷
	CancelAllOrders(ctx context.Context, symbol string) error

	// GetOrder 查詢訂單
	GetOrder(ctx context.Context, symbol string, orderID int64) (*Order, error)

	// GetOpenOrders 查詢未完成订單
	GetOpenOrders(ctx context.Context, symbol string) ([]*Order, error)

	// GetOrderFills 查詢訂單成交記錄（用於獲取手續費）
	// orderID: 訂單ID，如果為0則查詢 symbol 的所有最近成交記錄
	// 返回: 成交記錄列表，每條記錄包含手續費信息
	// 不支援的交易所可返回 nil, nil
	GetOrderFills(ctx context.Context, symbol string, orderID int64) ([]*OrderFill, error)

	// === 帳戶與持倉 ===

	// GetAccount 獲取帳戶信息
	GetAccount(ctx context.Context) (*Account, error)

	// GetPositions 獲取持倉信息
	GetPositions(ctx context.Context, symbol string) ([]*Position, error)

	// GetBalance 獲取餘額
	GetBalance(ctx context.Context, asset string) (float64, error)

	// === WebSocket ===

	// StartOrderStream 啟動訂單流（WebSocket）
	// 使用 func(interface{}) 避免子包的循環匯入问题
	// 實際傳遞的是 OrderUpdate 類型
	StartOrderStream(ctx context.Context, callback func(interface{})) error

	// StopOrderStream 停止訂單流
	StopOrderStream() error

	// === 市场數據（如果需要） ===

	// GetLatestPrice 獲取最新價格
	GetLatestPrice(ctx context.Context, symbol string) (float64, error)

	// StartPriceStream 啟動價格流（WebSocket）
	StartPriceStream(ctx context.Context, symbol string, callback func(price float64)) error

	// StartKlineStream 啟動K線流（WebSocket）
	// symbols: 交易對列表，interval: K線週期（如 "1m"），callback: K線更新回呼
	StartKlineStream(ctx context.Context, symbols []string, interval string, callback CandleUpdateCallback) error

	// StopKlineStream 停止K線流
	StopKlineStream() error

	// GetHistoricalKlines 獲取歷史K線數據
	GetHistoricalKlines(ctx context.Context, symbol string, interval string, limit int) ([]*Candle, error)

	// === 合約信息 ===

	// GetPriceDecimals 獲取價格精度（小數位數）
	GetPriceDecimals() int

	// GetQuantityDecimals 獲取數量精度（小數位數）
	GetQuantityDecimals() int

	// GetBaseAsset 獲取基础资產（交易币种）
	// 例如: BTCUSDT -> BTC, ETHUSDT -> ETH, BTCUSD_PERP -> BTC
	GetBaseAsset() string

	// GetQuoteAsset 獲取计價资產（結算币种）
	// 例如: BTCUSDT -> USDT, ETHUSDT -> USDT, BTCUSD_PERP -> USD
	GetQuoteAsset() string

	// === 订單金額預估 ===

	// EstimateFinalOrderAmount 預估最终下單金額（USDT）
	// 用於资金分配器在下單前准确預留资金
	// 交易所可能因最小名义金額、精度對齐等原因調整數量，導致實際金額與原始金額不同
	// 参數: symbol 交易對, price 價格, quantity 數量, reduceOnly 是否只减倉
	// 返回: 預估的最终名义金額（USDT）
	EstimateFinalOrderAmount(symbol string, price, quantity float64, reduceOnly bool) float64

	// === 资金费率 ===

	// GetFundingRate 獲取资金费率
	// symbol: 交易對（如 BTCUSDT）
	// 返回: 资金费率（如 0.0001 表示 0.01%）
	GetFundingRate(ctx context.Context, symbol string) (float64, error)

	// GetIncomeHistory 獲取收入歷史（資金費用等）
	// symbol: 交易對（可選，空則查全部）
	// incomeType: FUNDING_FEE 等（可選，空則查全部類型）
	// startTime, endTime: 毫秒時間戳
	// 返回: 收入記錄列表；不支援的交易所可返回 nil, nil
	GetIncomeHistory(ctx context.Context, symbol, incomeType string, startTime, endTime int64) ([]*income.Income, error)

	// === 現貨價格 ===

	// GetSpotPrice 獲取現貨市场價格
	// symbol: 交易對（如 BTCUSDT）
	// 返回: 現貨價格
	// 注意: 此方法用於獲取現貨市场價格，與 GetLatestPrice（合約價格）区分
	GetSpotPrice(ctx context.Context, symbol string) (float64, error)

	// === 订單簿深度 ===

	// GetOrderBook 獲取訂單簿深度
	// symbol: 交易對, limit: 檔位數量 (通常支援 5/10/20/50/100)
	// 返回: 订單簿數據，包含買賣盘深度
	GetOrderBook(ctx context.Context, symbol string, limit int) (*OrderBook, error)

	// === 資金費率詳情 ===

	// GetFundingInfo 獲取資金費率詳細信息（含下次結算時間）
	// 不支援的交易所可返回 nil, ErrNotImplemented
	GetFundingInfo(ctx context.Context, symbol string) (*FundingInfo, error)

	// === 內部轉帳（盈利提取） ===

	// InternalTransfer 交易所內部轉帳
	// fromAccount: 源账戶類型 (如 "UMFUTURE" 期貨帳戶)
	// toAccount: 目標账戶類型 (如 "SPOT" 現貨账戶)
	// asset: 资產類型 (如 "USDT")
	// amount: 轉账金額
	// 返回: 轉账ID, error
	InternalTransfer(ctx context.Context, fromAccount, toAccount, asset string, amount float64) (string, error)
}

// SpotInventoryReader is implemented only by spot adapters that can return an
// authoritative total base-asset balance (including locked funds). GetBalance
// is commonly the free/transferable balance and is not sufficient for flatness.
type SpotInventoryReader interface {
	SpotInventoryQty(ctx context.Context) (float64, error)
}

// SpotInventoryBalanceReader returns authoritative, unrounded base-asset amounts
// from one wallet snapshot. Missing or malformed balance fields are errors.
type SpotInventoryBalanceReader interface {
	SpotInventoryBalance(ctx context.Context) (free, locked string, err error)
}

// AccountOpenOrdersReader returns a complete, authoritative snapshot of open
// orders for every symbol in this exchange account and market. Implementations
// must not silently fall back to the adapter's configured symbol.
type AccountOpenOrdersReader interface {
	GetAccountOpenOrders(ctx context.Context) ([]*Order, error)
}

// AccountFuturesFlatnessVerifier performs a read-only, account-wide Futures
// snapshot of positions and open orders. It does not prove margin-loan
// liabilities are zero or that separate endpoint reads are atomic.
type AccountFuturesFlatnessVerifier interface {
	VerifyAccountFuturesPositionsAndOrdersFlat(context.Context) error
}

// AccountFuturesFlatnessObserver returns completeness separately from the flat
// result so unavailable evidence cannot be confused with confirmed exposure or
// a confirmed zero snapshot.
type AccountFuturesFlatnessObserver interface {
	ObserveAccountFuturesFlatness(context.Context) (complete, flat bool, observedAt time.Time, err error)
}

// AccountOpenOrdersVerifier can authoritatively confirm that an exchange
// account has no open orders when the venue cannot enumerate them account-wide.
// It must fail closed on incomplete or inconsistent venue responses.
type AccountOpenOrdersVerifier interface {
	VerifyAccountHasNoOpenOrders(ctx context.Context) error
}

// SpotMarginFlatnessVerifier reports whether the entire cross-margin account
// has no outstanding debt and no active margin orders. Implementations must
// fail closed when the venue cannot provide authoritative account-wide data.
type SpotMarginFlatnessVerifier interface {
	VerifySpotMarginAccountFlat(ctx context.Context) error
}

// OrderHistoryPage is one bounded page of exchange execution history. Cursor is
// opaque to callers; HasMore must reflect the venue's pagination boundary.
type OrderHistoryPage struct {
	Fills      []*OrderFill
	NextCursor string
	HasMore    bool
}

// OrderHistoryPageSource is an optional capability for complete, scoped fill
// history synchronization. Implementations must honor the requested time range.
type OrderHistoryPageSource interface {
	GetOrderHistoryPage(ctx context.Context, symbol string, startTime, endTime int64, cursor string, limit int) (OrderHistoryPage, error)
}

// OrderHistoryRangeLimitedSource exposes a venue-specific maximum time range
// for a single execution-history query.
type OrderHistoryRangeLimitedSource interface {
	MaxOrderHistoryRange() time.Duration
}

// OrderByClientIDQuerier 可選介面：按自定義訂單 ID 查詢訂單（含已成交/已撤銷訂單）。
// clientOrderID 傳下單時使用的原始 ID（實現方自行處理返佣前綴）；訂單不存在時返回 nil, nil。
type OrderByClientIDQuerier interface {
	GetOrderByClientOrderID(ctx context.Context, symbol, clientOrderID string) (*Order, error)
}

// MarginBorrowRecord is a venue-confirmed margin borrow transaction.
type MarginBorrowRecord struct {
	TransferID   int64
	Asset        string
	Amount       float64
	RawAmount    string
	Principal    float64
	RawPrincipal string
	Interest     float64
	RawInterest  string
	Status       string
	Timestamp    int64
}

// MarginBorrowHistoryQuerier reads a bounded, paginated borrow history window.
type MarginBorrowHistoryQuerier interface {
	GetMarginBorrowHistory(ctx context.Context, asset string, startTime, endTime int64, page, pageSize int) ([]MarginBorrowRecord, int64, error)
}

// MarginTransactionHistoryQuerier reads bounded, paginated cross-margin BORROW or REPAY history.
type MarginTransactionHistoryQuerier interface {
	GetMarginTransactionHistory(ctx context.Context, asset, transactionType string, startTime, endTime int64, page, pageSize int) ([]MarginBorrowRecord, int64, error)
}

// MarginTransactionByIDQuerier resolves one acknowledged cross-margin borrow or
// repayment to the exchange's authoritative amount, status, and timestamp.
type MarginTransactionByIDQuerier interface {
	GetMarginTransactionByID(ctx context.Context, asset, transactionType string, transactionID int64) (MarginBorrowRecord, error)
}

// MarginInterestRecord is an exchange-confirmed interest charge. Cross-margin
// records intentionally have no symbol attribution.
type MarginInterestRecord struct {
	TransactionID   int64
	AccruedAt       int64
	Asset           string
	RawAsset        string
	Principal       float64
	RawPrincipal    string
	Interest        float64
	RawInterest     string
	Rate            float64
	RawRate         string
	Type            string
	IsolatedSymbol  string
	ValuationAsset  string
	ValuationRate   float64
	ValuationAmount float64
	ValuationStatus string
	ValuationMinute int64
	ValuationSource string
}

// MarginInterestHistoryQuerier reads a bounded, paginated interest-history window.
type MarginInterestHistoryQuerier interface {
	GetMarginInterestHistory(ctx context.Context, asset string, startTime, endTime int64, page, pageSize int) ([]MarginInterestRecord, int64, error)
}

// MarginBorrowRateProvider reports the next hourly borrowing rate for an asset.
type MarginBorrowRateProvider interface {
	GetNextHourlyBorrowRate(ctx context.Context, asset string) (float64, error)
}

// MarginLiabilityReader reads authoritative principal and accrued interest for
// the exact requested asset, independently of free/locked inventory. It does
// not establish inventory ownership or spendable funds.
type MarginLiabilityReader interface {
	GetMarginLiability(ctx context.Context, asset string) (principal, interest float64, err error)
}

// MarginRepaymentFundsReader reads debt and free balance from one authoritative
// margin account response. Available excludes locked funds, and proves no ownership.
type MarginRepaymentFundsReader interface {
	GetMarginRepaymentFunds(ctx context.Context, asset string) (principal, interest, available float64, err error)
}

// ISpotMarginExchange 現貨槓桿交易所介面（借幣做空）
// 僅 Binance Spot Margin 等支援借還的交易所實現
type ISpotMarginExchange interface {
	IExchange
	Borrow(ctx context.Context, asset string, amount float64) (int64, error)
	Repay(ctx context.Context, asset string, amount float64) (int64, error)
}
