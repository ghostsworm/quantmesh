package paper

import (
	"fmt"
	"strings"
	"time"
)

const (
	HistoryStressModel = "historical_spot_and_put_quotes_simulated_fills_v1"
	maxHistoryFrames   = 4096
	maxHistoryStepSec  = 3600
)

// StressHistory uses an aligned BTC spot series and the bid/asks of a single
// linear BTC/USDC Put. The recorder supplies the settlement index separately.
type StressHistory struct {
	Version     int              `json:"version"`
	Source      string           `json:"source"`
	Instrument  string           `json:"instrument"`
	StrikeCents int64            `json:"strike_usd_cents"`
	Expiry      time.Time        `json:"expiry"`
	StepSec     int64            `json:"step_sec"`
	CutoffSec   int64            `json:"protection_cutoff_sec"`
	MinimumSat  int64            `json:"minimum_sat"`
	StepSat     int64            `json:"step_sat"`
	Quotes      []HistoryQuote   `json:"quotes"`
	Delivery    *HistoryDelivery `json:"delivery"`
}

type HistoryQuote struct {
	At        time.Time `json:"at"`
	BookAt    time.Time `json:"book_observed_at"`
	SpotCents int64     `json:"spot_usd_cents"`
	BidMicros int64     `json:"bid_micros_per_btc"`
	Asks      []PutAsk  `json:"asks"`
}

type HistoryDelivery struct {
	At         time.Time `json:"at"`
	SpotCents  int64     `json:"spot_usd_cents"`
	IndexCents int64     `json:"index_usd_cents"`
	FeeMicros  int64     `json:"fee_usdc_micros"`
}

// HistoricalStress compares the same three grid variants over imported prices.
// The opening Put is priced against the first ask ladder. Marks use the
// observed midpoint. Spot fills and the applied fee schedule are simulations.
func HistoricalStress(spec StressSpec, history StressHistory) (StressReport, error) {
	if history.Version != 1 || strings.TrimSpace(history.Source) != history.Source || history.Source == "" || len(history.Source) > 128 ||
		!strings.HasPrefix(history.Instrument, "BTC_USDC-") || !strings.HasSuffix(history.Instrument, "-P") || len(history.Instrument) > 64 ||
		history.Expiry.IsZero() || history.StrikeCents != spec.PutStrikeCents || spec.PutPremiumMicros != 0 ||
		history.StepSec <= 0 || history.StepSec > maxHistoryStepSec || history.CutoffSec < 0 || history.CutoffSec > int64((365*24*time.Hour)/time.Second) ||
		history.StepSat <= 0 || history.MinimumSat <= 0 || spec.PutSat < history.MinimumSat || spec.PutSat > maxSat || spec.PutSat%history.StepSat != 0 ||
		len(history.Quotes) < 2 || len(history.Quotes) > maxHistoryFrames || history.Delivery == nil {
		return StressReport{}, fmt.Errorf("invalid historical stress inputs")
	}
	step := time.Duration(history.StepSec) * time.Second
	cutoff := history.Expiry.Add(-time.Duration(history.CutoffSec) * time.Second)
	first := history.Quotes[0]
	if first.SpotCents != spec.ReferenceCents || !first.At.Before(cutoff) {
		return StressReport{}, fmt.Errorf("first quote does not match the starting mark or precede the protection cutoff")
	}
	frames := make([]stressFrame, 0, len(history.Quotes)+1)
	for i, quote := range history.Quotes {
		if quote.At.IsZero() || !quote.At.Before(history.Expiry) || quote.BookAt.IsZero() || quote.BookAt.After(quote.At) || quote.At.Sub(quote.BookAt) > step ||
			quote.SpotCents <= 0 || quote.SpotCents > maxStressCents ||
			(i > 0 && !quote.At.Equal(history.Quotes[i-1].At.Add(step))) {
			return StressReport{}, fmt.Errorf("history frame %d has a missing or invalid time or spot mark", i)
		}
		if err := validateHistoryBook(quote); err != nil {
			return StressReport{}, fmt.Errorf("history frame %d: %w", i, err)
		}
		midpoint := quote.BidMicros + (quote.Asks[0].PriceMicros-quote.BidMicros)/2
		mark, ok := scaledProduct(spec.PutSat, midpoint, satoshisPerBTC, false)
		if !ok || mark > maxMoney {
			return StressReport{}, fmt.Errorf("history frame %d option mark exceeds supported scale", i)
		}
		at := quote.At.UTC()
		frames = append(frames, stressFrame{at: &at, spotCents: quote.SpotCents, putMark: mark, admitsWithPut: quote.At.Before(cutoff)})
	}
	premium, err := priceHistoryOpening(first.Asks, spec.PutSat)
	if err != nil {
		return StressReport{}, err
	}
	spec.PutPremiumMicros = premium
	if err := validateStressSpec(spec); err != nil {
		return StressReport{}, err
	}
	delivery := *history.Delivery
	if !delivery.At.Equal(history.Expiry) || !delivery.At.Equal(history.Quotes[len(history.Quotes)-1].At.Add(step)) ||
		delivery.SpotCents <= 0 || delivery.SpotCents > maxStressCents || delivery.IndexCents <= 0 || delivery.IndexCents > maxStressCents {
		return StressReport{}, fmt.Errorf("history requires aligned delivery with an explicit settlement index")
	}
	payout, ok := putIntrinsicMicros(spec, delivery.IndexCents)
	if !ok || delivery.FeeMicros < 0 || delivery.FeeMicros > payout {
		return StressReport{}, fmt.Errorf("invalid historical delivery value or fee")
	}
	at := delivery.At.UTC()
	frames = append(frames, stressFrame{at: &at, spotCents: delivery.SpotCents, putPayout: payout - delivery.FeeMicros})
	report := StressReport{Model: HistoryStressModel, Synthetic: true, Assumptions: spec}
	if err := addStressComparison(&report, "historical", frames); err != nil {
		return StressReport{}, err
	}
	return report, nil
}

func validateHistoryBook(quote HistoryQuote) error {
	if quote.BidMicros <= 0 || len(quote.Asks) == 0 || len(quote.Asks) > maxDepth {
		return fmt.Errorf("missing or invalid Put book")
	}
	previous := quote.BidMicros
	for _, ask := range quote.Asks {
		if ask.PriceMicros <= previous || ask.PriceMicros > maxMoney || ask.QuantitySat <= 0 || ask.QuantitySat > maxSat {
			return fmt.Errorf("crossed or invalid Put ask ladder")
		}
		previous = ask.PriceMicros
	}
	return nil
}

func priceHistoryOpening(asks []PutAsk, quantity int64) (int64, error) {
	remaining, total := quantity, int64(0)
	for _, ask := range asks {
		used := min(remaining, ask.QuantitySat)
		cost, ok := scaledProduct(used, ask.PriceMicros, satoshisPerBTC, true)
		if !ok || cost > maxMoney-total {
			return 0, fmt.Errorf("historical opening premium exceeds supported scale")
		}
		total += cost
		remaining -= used
		if remaining == 0 {
			return total, nil
		}
	}
	return 0, fmt.Errorf("initial Put ask ladder cannot fill the requested size")
}
