package paper

import (
	"errors"
	"fmt"
	"math/big"
	"time"

	"quantmesh/config"
)

const (
	putTransition        = "put"
	putPlan              = "plan"
	putFill              = "fill"
	putMatch             = "match"
	putReduce            = "reduce"
	putUnknown           = "mark_unknown"
	putCancel            = "cancel_confirm"
	putSettle            = "settle"
	putReconcile         = "reconcile"
	maxMoney       int64 = 1_000_000_000_000_000
	satoshisPerBTC int64 = 100_000_000
	microsPerCent  int64 = 10_000
	maxQuotes            = 32
	maxDepth             = 32
	maxPutFills          = 10_000
)

// PutEvent is an explicitly synthetic observation or execution fact. An order
// plan alone reserves money but never changes the confirmed holding.
type PutEvent struct {
	Action          string           `json:"action"`
	OrderID         string           `json:"order_id,omitempty"`
	TradeID         string           `json:"trade_id,omitempty"`
	ExecutedAt      *time.Time       `json:"executed_at,omitempty"`
	QuantitySat     int64            `json:"quantity_sat,omitempty"`
	PriceMicros     int64            `json:"price_micros_per_btc,omitempty"`
	FeeMicros       *int64           `json:"fee_micros,omitempty"`
	CumulativeSat   *int64           `json:"cumulative_fill_sat,omitempty"`
	PlannedSat      int64            `json:"planned_exposure_sat,omitempty"`
	Quotes          []PutQuote       `json:"quotes,omitempty"`
	Instrument      string           `json:"instrument,omitempty"`
	SettlementCents *int64           `json:"settlement_usd_cents,omitempty"`
	ObservedLots    map[string]int64 `json:"observed_lots_sat,omitempty"`
}

type PutQuote struct {
	Instrument   string    `json:"instrument"`
	At           time.Time `json:"at"`
	Expiry       time.Time `json:"expiry"`
	StrikeCents  int64     `json:"strike_usd_cents"`
	StepSat      int64     `json:"step_sat"`
	MinSat       int64     `json:"min_sat"`
	BidMicros    int64     `json:"bid_micros_per_btc"`
	FeeCapMicros int64     `json:"fee_cap_micros_per_btc"`
	Asks         []PutAsk  `json:"asks"`
}

type PutAsk struct {
	PriceMicros int64 `json:"price_micros_per_btc"`
	QuantitySat int64 `json:"quantity_sat"`
}

type PutOrder struct {
	Instrument         string     `json:"instrument"`
	Expiry             time.Time  `json:"expiry"`
	CreatedAt          time.Time  `json:"created_at"`
	StrikeCents        int64      `json:"strike_usd_cents"`
	QuantitySat        int64      `json:"quantity_sat"`
	FilledSat          int64      `json:"filled_sat"`
	LimitMicros        int64      `json:"limit_micros_per_btc"`
	FeeCapMicros       int64      `json:"fee_cap_micros_per_btc"`
	ReservedMicros     int64      `json:"reserved_usdc_micros"`
	LastMatchedQuoteAt *time.Time `json:"last_matched_quote_at,omitempty"`
	Status             string     `json:"status"`
}

type PutHolding struct {
	Expiry      time.Time      `json:"expiry"`
	StrikeCents int64          `json:"strike_usd_cents"`
	QuantitySat int64          `json:"quantity_sat"`
	Settlement  *PutSettlement `json:"settlement,omitempty"`
}

type PutSettlement struct {
	At           time.Time `json:"at"`
	IndexCents   int64     `json:"index_usd_cents"`
	PayoutMicros int64     `json:"payout_usdc_micros"`
}

type PutSpend struct {
	At           time.Time `json:"at"`
	Expiry       time.Time `json:"expiry"`
	AmountMicros int64     `json:"amount_usdc_micros"`
}

// PutPortfolio is durable state embedded in the same simulated transaction as
// spot inventory, pending orders and event receipts.
type PutPortfolio struct {
	CashMicros       int64                 `json:"cash_usdc_micros"`
	EvidenceAt       time.Time             `json:"evidence_at"`
	EvidenceRevision int64                 `json:"evidence_revision"`
	Drift            bool                  `json:"drift"`
	EvidenceAgeSec   int64                 `json:"evidence_age_seconds"`
	CutoffSec        int64                 `json:"protection_cutoff_seconds"`
	Orders           map[string]PutOrder   `json:"orders"`
	Holdings         map[string]PutHolding `json:"holdings"`
	Spends           map[string]PutSpend   `json:"spends_by_trade"`
	Sales            map[string]PutSale    `json:"sales_by_trade,omitempty"`
}

func newPutPortfolio(cash int64, at time.Time, rules config.OptionProtectionRisk) *PutPortfolio {
	return &PutPortfolio{CashMicros: cash, EvidenceAt: at, EvidenceRevision: 1, EvidenceAgeSec: rules.MaxEvidenceAgeSec, CutoffSec: rules.ProtectionCutoffSec,
		Orders: map[string]PutOrder{}, Holdings: map[string]PutHolding{}, Spends: map[string]PutSpend{}}
}

func (p *PutPortfolio) validState(risk config.OptionProtectionRisk) bool {
	return p.CashMicros >= 0 && p.CashMicros <= maxMoney && !p.EvidenceAt.IsZero() && p.EvidenceRevision > 0 && p.EvidenceAgeSec == risk.MaxEvidenceAgeSec && p.CutoffSec == risk.ProtectionCutoffSec &&
		p.Orders != nil && p.Holdings != nil && p.Spends != nil && len(p.Orders) <= maxOrders && len(p.Holdings) <= maxOrders && len(p.Spends) <= maxPutFills && len(p.Sales) <= maxPutFills
}

func (p *PutPortfolio) hasUnknown() bool {
	for _, order := range p.Orders {
		if order.Status == uncertain {
			return true
		}
	}
	return false
}

func (p *PutPortfolio) covered(at time.Time, aheadSec int64) int64 {
	cutoff := at.Add(time.Duration(aheadSec) * time.Second)
	var qty int64
	for _, holding := range p.Holdings {
		if holding.Settlement == nil && holding.Expiry.After(cutoff) {
			qty += min(holding.QuantitySat, maxSat-qty)
		}
	}
	return qty
}

func (p *PutPortfolio) coverage(at time.Time) *Protection {
	cutoff := p.EvidenceAt.Add(time.Duration(p.EvidenceAgeSec) * time.Second)
	if p.Drift || p.EvidenceAt.After(at) {
		return nil
	}
	return &Protection{Revision: p.EvidenceRevision, Verified: true, CoveredSat: p.covered(at, p.CutoffSec), Deadline: cutoff}
}

func (e PutEvent) validate() error {
	order, trade := e.OrderID != "", e.TradeID != ""
	if e.ExecutedAt != nil && (e.Action != putFill || e.ExecutedAt.IsZero()) {
		return errors.New("executed_at requires a confirmed Put fill")
	}
	if (order && !identifier.MatchString(e.OrderID)) || (trade && !identifier.MatchString(e.TradeID)) ||
		e.QuantitySat < 0 || e.QuantitySat > maxSat || e.PriceMicros < 0 || e.PriceMicros > maxMoney || e.PlannedSat < 0 || e.PlannedSat > maxSat ||
		(e.FeeMicros != nil && (*e.FeeMicros < 0 || *e.FeeMicros > maxMoney)) || (e.CumulativeSat != nil && (*e.CumulativeSat < 0 || *e.CumulativeSat > maxSat)) ||
		(e.SettlementCents != nil && (*e.SettlementCents < 0 || *e.SettlementCents > maxMoney/microsPerCent)) || len(e.ObservedLots) > maxOrders {
		return errors.New("invalid Put simulation amounts or identity")
	}
	var needOrder, needTrade, needFill, needCumulative, needQuotes, needSettlement, needHoldings bool
	switch e.Action {
	case putPlan, putMatch:
		needOrder, needQuotes = true, true
	case putFill:
		needOrder, needTrade, needFill = true, true, true
	case putReduce:
		needTrade, needFill = true, true
	case putUnknown:
		needOrder = true
	case putCancel:
		needOrder, needCumulative = true, true
	case putSettle:
		needSettlement = true
	case putReconcile:
		needHoldings = true
	default:
		return errors.New("unsupported Put simulation event")
	}
	if order != needOrder || trade != needTrade || (e.QuantitySat > 0) != needFill || (e.PriceMicros > 0) != needFill || (e.FeeMicros != nil) != needFill ||
		(e.CumulativeSat != nil) != needCumulative || (e.Quotes != nil) != needQuotes || len(e.Quotes) > maxQuotes || (!needQuotes && e.PlannedSat != 0) ||
		(e.SettlementCents != nil) != needSettlement || (e.Instrument != "") != (needSettlement || e.Action == putReduce) || (e.ObservedLots != nil) != needHoldings ||
		(e.Instrument != "" && !identifier.MatchString(e.Instrument)) {
		return errors.New("invalid fields for Put simulation event")
	}
	return nil
}

func (s *state) applyPut(e Event, group config.OptionProtectionGroup) (string, error) {
	p, x := s.PutPortfolio, *e.Put
	switch x.Action {
	case putPlan:
		return p.plan(e.At, x, s.view(e.At).ProjectedSat, group)
	case putSettle:
		return p.settle(e.At, x)
	case putReconcile:
		return p.reconcile(e.At, x.ObservedLots)
	case putReduce:
		return p.reduce(e.At, x, s.view(e.At).ProjectedSat, s.MinimumCoveragePPM)
	}
	order, ok := p.Orders[x.OrderID]
	if !ok || order.Status == filled || order.Status == canceled {
		return "", fmt.Errorf("no active Put order for observation: %w", ErrConflict)
	}
	switch x.Action {
	case putUnknown:
		order.Status = uncertain
	case putCancel:
		if *x.CumulativeSat != order.FilledSat {
			return "", fmt.Errorf("Put cancellation has unmatched fills: %w", ErrConflict)
		}
		order.Status, order.ReservedMicros = canceled, 0
	case putMatch:
		result, err := p.match(e, &order, group.Risk.MaxQuoteAgeSec)
		if err != nil {
			return "", err
		}
		p.Orders[x.OrderID] = order
		return result, nil
	case putFill:
		if err := p.applyFill(e.At, x, &order); err != nil {
			return "", err
		}
	}
	p.Orders[x.OrderID] = order
	return "put_applied", nil
}

func scaledProduct(a, b int64, scale int64, ceil bool) (int64, bool) {
	n := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	q, r := n.QuoRem(n, big.NewInt(scale), new(big.Int))
	if ceil && r.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	return q.Int64(), q.IsInt64() && q.Sign() >= 0 && q.Cmp(big.NewInt(maxMoney)) <= 0
}

// Queue a simulated cancellation when existing possible exposure loses its
// protection. Only explicit terminal evidence releases the reservation.
func (s *state) queueUnprotectedGridCancels(at time.Time) {
	view := s.view(at)
	p := view.Protection
	if p != nil && p.Verified && at.Before(p.Deadline) && p.CoveredSat*ratioScale >= view.ProjectedSat*s.MinimumCoveragePPM {
		return
	}
	for id, o := range s.Orders {
		if o.Status == open {
			o.Status = cancelPending
			s.Orders[id] = o
		}
	}
}

func (p *PutPortfolio) observeExecution(at time.Time) {
	// An isolated fill or settlement is not evidence that stale, unrelated
	// positions remain intact. Only an explicit full reconciliation repairs it.
	if !p.Drift && at.Before(p.EvidenceAt.Add(time.Duration(p.EvidenceAgeSec)*time.Second)) {
		p.observe(at)
	}
}

func (p *PutPortfolio) observe(at time.Time) {
	p.EvidenceAt = at
	p.EvidenceRevision++
}
