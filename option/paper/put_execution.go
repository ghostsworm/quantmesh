package paper

import (
	"fmt"
	"time"

	"quantmesh/config"
)

func (p *PutPortfolio) plan(at time.Time, e PutEvent, projected int64, group config.OptionProtectionGroup) (string, error) {
	if _, ok := p.Orders[e.OrderID]; ok {
		return "", fmt.Errorf("Put order ID already used: %w", ErrConflict)
	}
	if p.Drift || !at.Before(p.EvidenceAt.Add(time.Duration(p.EvidenceAgeSec)*time.Second)) {
		return "put_evidence_unverified", nil
	}
	for _, o := range p.Orders {
		if o.Status != filled && o.Status != canceled {
			return "put_existing_order_unresolved", nil
		}
	}
	if e.PlannedSat > group.Risk.MaxExposureSat || len(p.Orders) >= maxOrders {
		return "put_plan_limit", nil
	}
	required := (max(projected, e.PlannedSat)*group.Risk.TargetCoveragePPM + ratioScale - 1) / ratioScale
	gap := required - p.covered(at, group.Risk.RenewAheadSec)
	if gap <= 0 {
		return "put_target_met", nil
	}
	var best PutOrder
	seen := make(map[string]bool, len(e.Quotes))
	for _, q := range e.Quotes {
		if seen[q.Instrument] {
			return "", fmt.Errorf("duplicate Put quote identity: %w", ErrConflict)
		}
		seen[q.Instrument] = true
		o, ok := candidateOrder(at, gap, q, group.Risk)
		if !ok {
			continue
		}
		if h, ok := p.Holdings[o.Instrument]; ok && (!h.Expiry.Equal(o.Expiry) || h.StrikeCents != o.StrikeCents || h.Settlement != nil) {
			continue
		}
		if o.ReservedMicros > p.budget(at, o.Expiry, group.Budget) {
			continue
		}
		if best.Instrument == "" || o.ReservedMicros < best.ReservedMicros || (o.ReservedMicros == best.ReservedMicros && o.Instrument < best.Instrument) {
			best = o
		}
	}
	if best.Instrument == "" {
		return "put_no_eligible_quote_or_budget", nil
	}
	p.Orders[e.OrderID] = best
	return "put_limit_reserved", nil
}

func candidateOrder(at time.Time, gap int64, q PutQuote, risk config.OptionProtectionRisk) (PutOrder, bool) {
	life := q.Expiry.Sub(at)
	if !identifier.MatchString(q.Instrument) || q.At.IsZero() || q.At.After(at) || at.Sub(q.At) > time.Duration(risk.MaxQuoteAgeSec)*time.Second ||
		life < time.Duration(risk.MinRemainingSec)*time.Second || life > time.Duration(risk.MaxRemainingSec)*time.Second ||
		q.StrikeCents < risk.MinStrikeUSDCents || q.StrikeCents > risk.MaxStrikeUSDCents || q.MinSat <= 0 || q.MinSat > maxSat || q.StepSat <= 0 || q.StepSat > maxSat ||
		q.BidMicros <= 0 || q.BidMicros > maxMoney || q.FeeCapMicros < 0 || q.FeeCapMicros > maxMoney || len(q.Asks) == 0 || len(q.Asks) > maxDepth {
		return PutOrder{}, false
	}
	want := max(gap, q.MinSat)
	want = (want + q.StepSat - 1) / q.StepSat * q.StepSat
	if want > maxSat || want-gap > risk.MaxOverbuySat {
		return PutOrder{}, false
	}
	remaining, prev, limit := want, int64(0), int64(0)
	for _, ask := range q.Asks {
		if ask.PriceMicros <= prev || ask.PriceMicros > maxMoney || ask.QuantitySat <= 0 || ask.QuantitySat > maxSat {
			return PutOrder{}, false
		}
		if prev == 0 {
			if q.BidMicros > ask.PriceMicros {
				return PutOrder{}, false
			}
			spreadLimit, ok := scaledProduct(ask.PriceMicros, risk.MaxSpreadPPM, ratioScale, false)
			if !ok || ask.PriceMicros-q.BidMicros > spreadLimit {
				return PutOrder{}, false
			}
		}
		prev = ask.PriceMicros
		if remaining > 0 {
			if ask.PriceMicros > risk.MaxLimitUSDCMicrosPerBTC {
				return PutOrder{}, false
			}
			remaining -= min(remaining, ask.QuantitySat)
			limit = ask.PriceMicros
		}
	}
	cost, ok := putReserve(want, limit, q.FeeCapMicros)
	if !ok || remaining != 0 {
		return PutOrder{}, false
	}
	return PutOrder{Instrument: q.Instrument, Expiry: q.Expiry.UTC(), CreatedAt: at, StrikeCents: q.StrikeCents, QuantitySat: want, LimitMicros: limit, FeeCapMicros: q.FeeCapMicros, ReservedMicros: cost, Status: open}, true
}

func putReserve(qty, price, fee int64) (int64, bool) {
	premium, ok := scaledProduct(qty, price, satoshisPerBTC, true)
	fees, feeOK := scaledProduct(qty, fee, satoshisPerBTC, true)
	return premium + fees, ok && feeOK && premium+fees <= maxMoney
}

func (p *PutPortfolio) budget(at, expiry time.Time, cfg config.OptionProtectionBudget) int64 {
	cycle, rolling, cash := cfg.MaxCycleUSDCMicros, cfg.MaxRollingUSDCMicros, p.CashMicros
	windowStart := at.Add(-time.Duration(cfg.RollingWindowSec) * time.Second)
	for _, entry := range p.Spends {
		if entry.Expiry.Equal(expiry) {
			cycle -= min(cycle, entry.AmountMicros)
		}
		if !entry.At.Before(windowStart) {
			rolling -= min(rolling, entry.AmountMicros)
		}
	}
	for _, order := range p.Orders {
		cash -= min(cash, order.ReservedMicros)
		rolling -= min(rolling, order.ReservedMicros)
		if order.Expiry.Equal(expiry) {
			cycle -= min(cycle, order.ReservedMicros)
		}
	}
	return min(cycle, rolling, cash, cfg.MaxOrderUSDCMicros)
}

func (p *PutPortfolio) applyFill(at time.Time, e PutEvent, o *PutOrder) error {
	_, previouslySold := p.Sales[e.TradeID]
	if _, exists := p.Spends[e.TradeID]; exists || previouslySold || len(p.Spends) >= maxPutFills {
		return fmt.Errorf("duplicate Put execution or history limit: %w", ErrConflict)
	}
	executedAt := at
	if e.ExecutedAt != nil {
		executedAt = e.ExecutedAt.UTC()
	}
	if e.QuantitySat > o.QuantitySat-o.FilledSat || e.PriceMicros > o.LimitMicros || executedAt.Before(o.CreatedAt) || executedAt.After(at) || !executedAt.Before(o.Expiry) {
		return fmt.Errorf("Put execution conflicts with the limit/remaining quantity: %w", ErrConflict)
	}
	premium, ok := scaledProduct(e.QuantitySat, e.PriceMicros, satoshisPerBTC, false)
	feeCap, capOK := scaledProduct(e.QuantitySat, o.FeeCapMicros, satoshisPerBTC, false)
	paid := premium + *e.FeeMicros
	remaining := o.QuantitySat - o.FilledSat - e.QuantitySat
	left, leftOK := putReserve(remaining, o.LimitMicros, o.FeeCapMicros)
	if !ok || !capOK || !leftOK || *e.FeeMicros > feeCap || paid > p.CashMicros || paid+left > o.ReservedMicros {
		return fmt.Errorf("Put execution would exceed reserved premium, fees or wallet cash: %w", ErrConflict)
	}
	h, exists := p.Holdings[o.Instrument]
	if !exists {
		h = PutHolding{Expiry: o.Expiry, StrikeCents: o.StrikeCents}
	}
	if h.Settlement != nil || !h.Expiry.Equal(o.Expiry) || h.StrikeCents != o.StrikeCents || e.QuantitySat > maxSat-h.QuantitySat {
		return fmt.Errorf("Put execution conflicts with confirmed holdings: %w", ErrConflict)
	}
	p.CashMicros -= paid
	h.QuantitySat += e.QuantitySat
	p.Holdings[o.Instrument] = h
	p.Spends[e.TradeID] = PutSpend{At: executedAt, Expiry: o.Expiry, AmountMicros: paid}
	o.FilledSat += e.QuantitySat
	o.ReservedMicros = left
	if remaining == 0 {
		o.Status = filled
	}
	p.observeExecution(at)
	return nil
}

func (p *PutPortfolio) settle(at time.Time, e PutEvent) (string, error) {
	h, ok := p.Holdings[e.Instrument]
	if !ok || h.Settlement != nil || at.Before(h.Expiry) {
		return "", fmt.Errorf("Put holding is not eligible for settlement: %w", ErrConflict)
	}
	for _, order := range p.Orders {
		if order.Instrument == e.Instrument && order.Status != filled && order.Status != canceled {
			return "", fmt.Errorf("Put settlement requires terminal order reconciliation: %w", ErrConflict)
		}
	}
	payout, valid := scaledProduct(h.QuantitySat, max(0, h.StrikeCents-*e.SettlementCents)*microsPerCent, satoshisPerBTC, false)
	if !valid || payout > maxMoney-p.CashMicros {
		return "", fmt.Errorf("Put payout exceeds paper wallet scale")
	}
	h.Settlement = &PutSettlement{At: at, IndexCents: *e.SettlementCents, PayoutMicros: payout}
	p.CashMicros += payout
	p.Holdings[e.Instrument] = h
	p.observeExecution(at)
	return "put_settled", nil
}

func (p *PutPortfolio) reconcile(at time.Time, observed map[string]int64) (string, error) {
	for id, qty := range observed {
		if !identifier.MatchString(id) || qty <= 0 || qty > maxSat {
			return "", fmt.Errorf("invalid Put reconciliation row")
		}
	}
	match := true
	count := 0
	for id, h := range p.Holdings {
		if h.Settlement != nil || h.QuantitySat == 0 {
			continue
		}
		count++
		if observed[id] != h.QuantitySat {
			match = false
		}
	}
	p.Drift = !match || count != len(observed)
	if p.Drift {
		return "put_position_drift", nil
	}
	p.observe(at)
	return "put_evidence_reconciled", nil
}
