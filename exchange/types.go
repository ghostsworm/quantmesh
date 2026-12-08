package exchange

import (
	"context"
	"fmt"
	"time"
)

// Side 交易方向
type Side string

const (
	SideBuy  Side = "BUY"
	SideSell Side = "SELL"
)

// OrderType 订單類型
type OrderType string

const (
	OrderTypeLimit  OrderType = "LIMIT"
	OrderTypeMarket OrderType = "MARKET"
)

// OrderStatus 订單状態
type OrderStatus string

const (
	OrderStatusNew             OrderStatus = "NEW"
	OrderStatusPartiallyFilled OrderStatus = "PARTIALLY_FILLED"
	OrderStatusFilled          OrderStatus = "FILLED"
	OrderStatusCanceled        OrderStatus = "CANCELED"
	OrderStatusRejected        OrderStatus = "REJECTED"
	OrderStatusExpired         OrderStatus = "EXPIRED"
)

// TimeInForce 订單有效期
type TimeInForce string

const (
	TimeInForceGTC TimeInForce = "GTC" // Good Till Cancel
	TimeInForceIOC TimeInForce = "IOC" // Immediate or Cancel
	TimeInForceFOK TimeInForce = "FOK" // Fill or Kill
	TimeInForceGTX TimeInForce = "GTX" // Good Till Crossing (Post Only)
)

// OrderRequest 下單请求（通用）
type OrderRequest struct {
	Symbol               string
	Side                 Side
	Type                 OrderType
	TimeInForce          TimeInForce
	Quantity             float64
	Price                float64 // 市價單可為0
	ReduceOnly           bool    // 是否只减倉
	PostOnly             bool    // 是否只做 Maker（Post Only）
	PriceDecimals        int     // 價格精度（用於格式化）
	ClientOrderID        string  // 自定义订單ID
	StrategyName         string  // 策略名称（可選，用於日志追踪）
	StrategyType         string  // 策略類型（可選，如 "grid", "dca", "martingale"）
	RequireExactQuantity bool    // Venue normalization cannot change a protected reservation's size.
}

// Order 订單信息（通用）
type Order struct {
	OrderID        int64
	ClientOrderID  string
	Symbol         string
	Side           Side
	Type           OrderType
	Price          float64
	Quantity       float64
	ExecutedQty    float64
	ExecutedQtyRaw string // 交易所原始已成交数量文本；空值表示来源未提供
	AvgPrice       float64
	Status         OrderStatus
	CreatedAt      time.Time
	UpdateTime     int64
}

// OrderFillBatch is an exchange snapshot of one order and its execution ledger.
// Complete describes only the fill set: the source proved its terminal page,
// order status is terminal, and raw fill quantities equal ExecutedQuantityRaw.
// FeesComplete is separate and must be required before accounting/unlock.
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

// OrderFillBatchSource is an optional capability for adapters that can prove
// completeness of a single order's fill ledger. It does not alter IExchange.
type OrderFillBatchSource interface {
	GetOrderFillBatch(ctx context.Context, symbol string, orderID int64) (*OrderFillBatch, error)
}

// Position 持倉資訊（通用）
type Position struct {
	Symbol          string
	Size            float64 // 正數表示多倉，负數表示空倉
	MarginBorrowed  float64 // Margin account principal liability, when provided
	MarginInterest  float64 // Accrued margin interest, when provided
	MarginDebtKnown bool    // True when borrowed and interest are authoritative
	PositionSide    string  // LONG/SHORT 仅在交易所提供逐腿权威快照时填写；BOTH/NET 表示净仓模式
	EntryPrice      float64
	MarkPrice       float64
	UnrealizedPNL   float64
	Leverage        int
	MarginType      string
	IsolatedMargin  float64
}

// Account 帳戶資訊（通用）
type Account struct {
	TotalWalletBalance float64
	TotalMarginBalance float64
	AvailableBalance   float64
	// MaxWithdrawAmount is the exchange-confirmed maximum transferable amount.
	// Zero means the adapter cannot prove a transferable amount.
	MaxWithdrawAmount float64
	// BalanceAsset identifies the unit used by all three balance fields.
	// Empty means the adapter cannot prove a single valuation currency.
	BalanceAsset    string
	Positions       []*Position
	AccountLeverage int // 账戶级别的杠杆倍數（部分交易所支援）
}

// OrderUpdate WebSocket 订單更新事件（通用）
type OrderUpdate struct {
	OrderID         int64
	ClientOrderID   string
	Symbol          string
	Side            Side
	Type            OrderType
	Status          OrderStatus
	Price           float64
	Quantity        float64
	ExecutedQty     float64
	AvgPrice        float64
	UpdateTime      int64
	Commission      float64 // 本次成交手續費
	CommissionAsset string  // 手續費幣種
	CommissionKnown bool    // true 表示该成交事件含权威手续费字段（包括明确零手续费）
	RealizedPnL     float64 // 已實現盈虧（交易所計算）
}

// OrderFill 訂單成交記錄（用於查詢手續費）
type OrderFill struct {
	OrderID          int64   // 訂單ID
	TradeID          string  // 成交ID（交易所內部）
	Symbol           string  // 交易對
	Side             Side    // 買賣方向
	Price            float64 // 成交價格
	PriceRaw         string  // 交易所原始价格十进制文本；为空表示来源未提供
	Quantity         float64 // 成交數量
	QuantityRaw      string  // 交易所原始数量十进制文本；为空表示来源未提供
	QuoteQuantity    float64 // 交易所回報的計價幣成交金額；0 表示交易所未提供
	QuoteQuantityRaw string  // 交易所原始计价币成交金额文本；为空表示来源未提供
	Commission       float64 // 手續費
	CommissionRaw    string  // 交易所原始手续费十进制文本；为空表示来源未提供
	CommissionKnown  bool    // true 表示交易所明确返回了手续费字段（包括明确零）
	CommissionAsset  string  // 手續費幣種
	TradeTime        int64   // 成交時間（毫秒）
	RealizedPnL      float64 // 交易所逐筆已實現盈虧
	RealizedPnLRaw   string  // 交易所原始逐笔已实现盈亏文本；为空表示来源未提供
	RealizedPnLKnown bool    // true 表示交易所明確返回了逐筆盈虧（包括 0）
	RealizedPnLAsset string  // 已實現盈虧資產；仅适用于交易所回报能证明与结算/费用币种一致的合约
	IsMaker          bool    // 是否為 Maker 訂單
	// BaseFeeQty 本筆成交以「基礎幣」扣收的手續費數量（基礎幣單位，>=0；0 表示未按基礎幣收費）。
	// 僅現貨有意義：其計價幣價值已包含在 Commission 中，上層只用它把買單到帳數量扣減為淨額。
	BaseFeeQty           float64 `json:"base_fee_qty,omitempty"`
	CommissionQuote      float64 `json:"commission_quote,omitempty"`
	CommissionQuoteRate  float64 `json:"commission_quote_rate,omitempty"`
	CommissionQuoteKnown bool    `json:"commission_quote_known,omitempty"`
}

// OrderUpdateCallback 订單更新回呼函數
type OrderUpdateCallback func(update OrderUpdate)

// Candle K線數據
type Candle struct {
	Symbol    string
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    float64
	Timestamp int64
	IsClosed  bool // K線是否完結
}

// Validate 驗证K線數據的合理性
func (c *Candle) Validate() error {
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

// CandleUpdateCallback K線更新回呼函數
type CandleUpdateCallback func(candle *Candle)

// OrderBookLevel 订單簿檔位
type OrderBookLevel struct {
	Price    float64 // 價格
	Quantity float64 // 數量
}

// OrderBook 订單簿
type OrderBook struct {
	Symbol    string           // 交易對
	Bids      []OrderBookLevel // 買盘 (價格從高到低)
	Asks      []OrderBookLevel // 賣盘 (價格從低到高)
	Timestamp int64            // 時间戳
}

// FundingInfo 資金費率詳細信息
type FundingInfo struct {
	Symbol          string        // 交易對
	Rate            float64       // 當前資金費率
	FundingInterval time.Duration // 該費率對應的資金費結算間隔；未知時為零
	NextFundingTime time.Time     // 下次結算時間
	MarkPrice       float64       // 標記價格
	IndexPrice      float64       // 指數價格
	EstSettlePnl    float64       // 預估結算 PnL（可選）
}
