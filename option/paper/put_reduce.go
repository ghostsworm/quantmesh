package paper

import (
	"fmt"
	"time"
)

// PutSale is a confirmed synthetic sale. Its proceeds replenish simulated
// cash but never erase gross spend from renewal and rolling budget history.
type PutSale struct {
	Instrument     string    `json:"instrument"`
	At             time.Time `json:"at"`
	QuantitySat    int64     `json:"quantity_sat"`
	ProceedsMicros int64     `json:"proceeds_usdc_micros"`
}

func (p *PutPortfolio) reduce(at time.Time, e PutEvent, projected, minimumPPM int64) (string, error) {
	if p.hasUnknown() || p.Drift || !at.Before(p.EvidenceAt.Add(time.Duration(p.EvidenceAgeSec)*time.Second)) {
		return "put_reduce_evidence_unverified", nil
	}
	if _, duplicate := p.Spends[e.TradeID]; duplicate {
		return "", fmt.Errorf("duplicate Put trade identity: %w", ErrConflict)
	}
	if _, duplicate := p.Sales[e.TradeID]; duplicate || len(p.Sales) >= maxPutFills {
		return "", fmt.Errorf("duplicate Put sale or history limit: %w", ErrConflict)
	}
	h, ok := p.Holdings[e.Instrument]
	if !ok || h.Settlement != nil || !at.Before(h.Expiry) || e.QuantitySat > h.QuantitySat {
		return "", fmt.Errorf("Put sale exceeds existing unexpired long inventory: %w", ErrConflict)
	}
	remaining := p.covered(at, p.CutoffSec)
	if h.Expiry.After(at.Add(time.Duration(p.CutoffSec) * time.Second)) {
		// Recompute before the cap so surplus above maxSat does not vanish early.
		remaining = 0
		cutoff := at.Add(time.Duration(p.CutoffSec) * time.Second)
		for id, lot := range p.Holdings {
			if lot.Settlement != nil || !lot.Expiry.After(cutoff) {
				continue
			}
			qty := lot.QuantitySat
			if id == e.Instrument {
				qty -= e.QuantitySat
			}
			remaining += min(qty, maxSat-remaining)
		}
	}
	if remaining*ratioScale < projected*minimumPPM {
		return "put_reduce_would_uncover_grid", nil
	}
	gross, valid := scaledProduct(e.QuantitySat, e.PriceMicros, satoshisPerBTC, false)
	if !valid || *e.FeeMicros > gross || gross-*e.FeeMicros > maxMoney-p.CashMicros {
		return "", fmt.Errorf("invalid simulated Put sale proceeds")
	}
	proceeds := gross - *e.FeeMicros
	p.CashMicros += proceeds
	h.QuantitySat -= e.QuantitySat
	p.Holdings[e.Instrument] = h
	if p.Sales == nil {
		p.Sales = make(map[string]PutSale)
	}
	p.Sales[e.TradeID] = PutSale{Instrument: e.Instrument, At: at, QuantitySat: e.QuantitySat, ProceedsMicros: proceeds}
	p.observeExecution(at)
	return "put_surplus_reduced", nil
}
