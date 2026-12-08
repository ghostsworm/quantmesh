package paper

import (
	"crypto/sha256"
	"fmt"
	"time"
)

// match consumes one explicitly supplied synthetic book observation. It uses
// the existing durable limit and never resubmits an UNKNOWN order.
func (p *PutPortfolio) match(e Event, order *PutOrder, maxQuoteAge int64) (string, error) {
	if order.Status != open {
		return "put_match_requires_known_order", nil
	}
	if len(e.Put.Quotes) != 1 || e.Put.PlannedSat != 0 {
		return "", fmt.Errorf("Put match requires exactly one quote")
	}
	quote := e.Put.Quotes[0]
	if quote.Instrument != order.Instrument || !quote.Expiry.Equal(order.Expiry) || quote.StrikeCents != order.StrikeCents ||
		quote.At.IsZero() || quote.At.After(e.At) || e.At.Sub(quote.At) > time.Duration(maxQuoteAge)*time.Second ||
		!e.At.Before(order.Expiry) || len(quote.Asks) > maxDepth || quote.FeeCapMicros < 0 || quote.FeeCapMicros > order.FeeCapMicros {
		return "", fmt.Errorf("Put match has invalid contract, quote time, depth or fee bound")
	}
	if order.LastMatchedQuoteAt != nil && !quote.At.After(*order.LastMatchedQuoteAt) {
		return "put_quote_already_used", nil
	}
	var prior int64
	for _, ask := range quote.Asks {
		if ask.PriceMicros <= prior || ask.PriceMicros > maxMoney || ask.QuantitySat <= 0 || ask.QuantitySat > maxSat {
			return "", fmt.Errorf("invalid synthetic ask ladder")
		}
		prior = ask.PriceMicros
	}
	var count int
	for level, ask := range quote.Asks {
		if ask.PriceMicros > order.LimitMicros || order.FilledSat == order.QuantitySat {
			break
		}
		qty := min(order.QuantitySat-order.FilledSat, ask.QuantitySat)
		fee, ok := scaledProduct(qty, quote.FeeCapMicros, satoshisPerBTC, false)
		if !ok {
			return "", fmt.Errorf("invalid synthetic fee scale")
		}
		h := sha256.Sum256([]byte(e.ID))
		fill := PutEvent{TradeID: fmt.Sprintf("match-%x-%d", h, level), QuantitySat: qty, PriceMicros: ask.PriceMicros, FeeMicros: &fee}
		if err := p.applyFill(e.At, fill, order); err != nil {
			return "", err
		}
		count++
	}
	quoteAt := quote.At.UTC()
	order.LastMatchedQuoteAt = &quoteAt
	if count == 0 {
		return "put_no_match", nil
	}
	if order.Status == filled {
		return "put_matched", nil
	}
	return "put_partially_matched", nil
}
