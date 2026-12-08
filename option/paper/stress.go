package paper

import (
	"fmt"
	"math"
	"slices"
	"time"
)

const (
	StressModel           = "synthetic_spot_grid_touch_fill_linear_usdc_put_v1"
	maxStressCents  int64 = 1_000_000_000
	maxStressRungs        = 32
	basisPointScale int64 = 10_000
	stressBaseline        = "grid"
	stressPaused          = "grid_pause_opening"
	stressProtected       = "grid_protective_put"
)

// StressSpec documents the common initial assets and deterministic synthetic
// execution assumptions. It cannot produce venue-ready orders or prices.
type StressSpec struct {
	ReferenceCents      int64        `json:"reference_usd_cents"`
	InitialInventorySat int64        `json:"initial_inventory_sat"`
	GridCashMicros      int64        `json:"grid_cash_usdc_micros"`
	OptionCashMicros    int64        `json:"option_cash_usdc_micros"`
	FeeBPS              int64        `json:"spot_fee_bps"`
	SlippageBPS         int64        `json:"spot_slippage_bps"`
	Rungs               []StressRung `json:"rungs"`
	PutSat              int64        `json:"put_sat"`
	MinCoveragePPM      int64        `json:"min_coverage_ppm"`
	PutStrikeCents      int64        `json:"put_strike_usd_cents"`
	PutPremiumMicros    int64        `json:"put_premium_usdc_micros"`
	PutFeeMicros        int64        `json:"put_fee_usdc_micros"`
}

type StressRung struct {
	BuyCents      int64 `json:"buy_usd_cents"`
	SellCents     int64 `json:"sell_usd_cents"`
	QuantitySat   int64 `json:"quantity_sat"`
	InitiallyHeld bool  `json:"initially_held,omitempty"`
}

type StressPoint struct {
	SpotCents     int64      `json:"spot_usd_cents"`
	InventorySat  int64      `json:"inventory_sat"`
	EquityMicros  int64      `json:"equity_usdc_micros"`
	PutMarkMicros int64      `json:"put_mark_usdc_micros"`
	At            *time.Time `json:"at,omitempty"`
}

type StressRun struct {
	Path               string        `json:"path"`
	Strategy           string        `json:"strategy"`
	StartEquityMicros  int64         `json:"start_equity_usdc_micros"`
	EndPnLMicros       int64         `json:"end_pnl_usdc_micros"`
	MaxExtraLossMicros int64         `json:"max_extra_loss_usdc_micros"`
	MaxDrawdownMicros  int64         `json:"max_drawdown_usdc_micros"`
	MaxInventorySat    int64         `json:"max_inventory_sat"`
	GridBuyCount       int           `json:"grid_buy_count"`
	GridSellCount      int           `json:"grid_sell_count"`
	CoverageRejected   int           `json:"coverage_rejected"`
	PutPayoutMicros    int64         `json:"put_payout_usdc_micros"`
	Points             []StressPoint `json:"points"`
}

type StressReport struct {
	Model       string      `json:"model"`
	Synthetic   bool        `json:"synthetic"`
	Assumptions StressSpec  `json:"assumptions"`
	Runs        []StressRun `json:"runs"`
}

func validateStressSpec(spec StressSpec) error {
	if spec.ReferenceCents <= 0 || spec.ReferenceCents > maxStressCents || spec.InitialInventorySat < 0 || spec.InitialInventorySat > maxSat ||
		spec.GridCashMicros < 0 || spec.GridCashMicros > maxMoney || spec.OptionCashMicros < 0 || spec.OptionCashMicros > maxMoney ||
		spec.FeeBPS < 0 || spec.FeeBPS >= basisPointScale || spec.SlippageBPS < 0 || spec.SlippageBPS >= basisPointScale ||
		spec.PutSat <= 0 || spec.PutSat > maxSat || spec.MinCoveragePPM <= 0 || spec.MinCoveragePPM > ratioScale || spec.PutStrikeCents <= 0 || spec.PutStrikeCents > maxStressCents ||
		spec.PutPremiumMicros <= 0 || spec.PutFeeMicros < 0 || spec.PutFeeMicros > spec.OptionCashMicros || spec.PutPremiumMicros > spec.OptionCashMicros-spec.PutFeeMicros ||
		len(spec.Rungs) == 0 || len(spec.Rungs) > maxStressRungs {
		return fmt.Errorf("invalid stress inputs")
	}
	maxInventory, availableForSells := spec.InitialInventorySat, spec.InitialInventorySat
	for _, rung := range spec.Rungs {
		if rung.BuyCents <= 0 || rung.BuyCents >= spec.ReferenceCents || rung.SellCents <= rung.BuyCents || rung.SellCents > maxStressCents ||
			rung.QuantitySat <= 0 || rung.QuantitySat > maxSat-maxInventory {
			return fmt.Errorf("invalid grid rung")
		}
		if rung.InitiallyHeld {
			if rung.QuantitySat > availableForSells || rung.SellCents <= spec.ReferenceCents {
				return fmt.Errorf("initial sell orders exceed allocated BTC or cross the starting price")
			}
			availableForSells -= rung.QuantitySat
		} else {
			maxInventory += rung.QuantitySat
		}
	}
	return nil
}

func StandardStress(spec StressSpec) (StressReport, error) {
	if err := validateStressSpec(spec); err != nil {
		return StressReport{}, err
	}
	paths := []struct {
		name string
		pct  []int64
	}{
		{"down_10", []int64{100, 98, 95, 92, 90}}, {"down_20", []int64{100, 95, 90, 85, 80}},
		{"down_30", []int64{100, 92, 85, 76, 70}}, {"drop_rebound", []int64{100, 80, 85, 100, 105}},
		{"range", []int64{100, 94, 102, 94, 103}},
	}
	report := StressReport{Model: StressModel, Synthetic: true, Assumptions: spec}
	for _, path := range paths {
		frames, err := syntheticStressFrames(spec, path.pct)
		if err != nil {
			return StressReport{}, err
		}
		if err := addStressComparison(&report, path.name, frames); err != nil {
			return StressReport{}, err
		}
	}
	return report, nil
}

type stressFrame struct {
	at            *time.Time
	spotCents     int64
	putMark       int64
	putPayout     int64
	admitsWithPut bool
}

func syntheticStressFrames(spec StressSpec, path []int64) ([]stressFrame, error) {
	initialIntrinsic, ok := putIntrinsicMicros(spec, spec.ReferenceCents)
	if !ok {
		return nil, fmt.Errorf("synthetic initial valuation exceeds scale")
	}
	initialTimeValue := max(0, spec.PutPremiumMicros-initialIntrinsic)
	frames := make([]stressFrame, 0, len(path))
	for step, pct := range path {
		price := spec.ReferenceCents * pct / 100
		intrinsic, ok := putIntrinsicMicros(spec, price)
		if !ok {
			return nil, fmt.Errorf("synthetic option valuation exceeds scale")
		}
		frame := stressFrame{spotCents: price, admitsWithPut: true}
		switch remaining := int64(len(path) - step - 1); {
		case remaining == 0:
			frame.putPayout = intrinsic
		case step == 0:
			frame.putMark = spec.PutPremiumMicros
		default:
			frame.putMark = intrinsic + initialTimeValue*remaining/int64(len(path)-1)
		}
		frames = append(frames, frame)
	}
	return frames, nil
}

func putIntrinsicMicros(spec StressSpec, indexCents int64) (int64, bool) {
	return scaledProduct(spec.PutSat, max(0, spec.PutStrikeCents-indexCents)*microsPerCent, satoshisPerBTC, false)
}

func addStressComparison(report *StressReport, name string, frames []stressFrame) error {
	for _, strategy := range []string{stressBaseline, stressPaused, stressProtected} {
		run, err := stressRun(report.Assumptions, name, frames, strategy)
		if err != nil {
			return err
		}
		report.Runs = append(report.Runs, run)
	}
	return nil
}

func stressRun(spec StressSpec, name string, frames []stressFrame, strategy string) (StressRun, error) {
	r := StressRun{Path: name, Strategy: strategy, MaxInventorySat: spec.InitialInventorySat}
	inventory, gridCash, putCash := spec.InitialInventorySat, spec.GridCashMicros, spec.OptionCashMicros
	if strategy == stressProtected {
		putCash -= spec.PutPremiumMicros + spec.PutFeeMicros
	}
	baseValue, ok := scaledProduct(inventory, spec.ReferenceCents*microsPerCent, satoshisPerBTC, false)
	if !ok {
		return StressRun{}, fmt.Errorf("stress initial spot valuation exceeds scale")
	}
	r.StartEquityMicros = baseValue + spec.GridCashMicros + spec.OptionCashMicros
	peak, previous := r.StartEquityMicros, spec.ReferenceCents
	rungs := slices.Clone(spec.Rungs)
	// Numeric rung priority is deterministic, independent of caller ordering.
	slices.SortFunc(rungs, func(a, b StressRung) int {
		if a.BuyCents != b.BuyCents {
			if a.BuyCents > b.BuyCents {
				return -1
			}
			return 1
		}
		if a.SellCents != b.SellCents {
			if a.SellCents < b.SellCents {
				return -1
			}
			return 1
		}
		if a.QuantitySat < b.QuantitySat {
			return -1
		}
		if a.QuantitySat > b.QuantitySat {
			return 1
		}
		return 0
	})
	held := make([]bool, len(rungs))
	for i, rung := range rungs {
		held[i] = rung.InitiallyHeld
	}
	for _, frame := range frames {
		price := frame.spotCents
		for i, g := range rungs {
			buy := strategy != stressPaused && !held[i] && previous > g.BuyCents && price <= g.BuyCents
			sell := held[i] && previous < g.SellCents && price >= g.SellCents
			if !buy && !sell {
				continue
			}
			if buy && strategy == stressProtected && (!frame.admitsWithPut || spec.PutSat*ratioScale < (inventory+g.QuantitySat)*spec.MinCoveragePPM) {
				r.CoverageRejected++
				continue
			}
			level, slip := g.BuyCents, basisPointScale+spec.SlippageBPS
			if sell {
				level, slip = g.SellCents, basisPointScale-spec.SlippageBPS
			}
			priceMicros, ok := scaledProduct(level*microsPerCent, slip, basisPointScale, buy)
			gross, grossOK := scaledProduct(g.QuantitySat, priceMicros, satoshisPerBTC, buy)
			fee, feeOK := scaledProduct(gross, spec.FeeBPS, basisPointScale, true)
			if !ok || !grossOK || !feeOK {
				return StressRun{}, fmt.Errorf("simulated grid fill exceeds scale")
			}
			if buy && gross+fee <= gridCash {
				gridCash -= gross + fee
				inventory += g.QuantitySat
				held[i] = true
				r.GridBuyCount++
			}
			if sell {
				proceeds := max(0, gross-fee)
				if proceeds > math.MaxInt64-gridCash {
					return StressRun{}, fmt.Errorf("simulated grid cash exceeds scale")
				}
				gridCash += proceeds
				inventory -= g.QuantitySat
				held[i] = false
				r.GridSellCount++
			}
		}
		previous = price
		var putMark int64
		if strategy == stressProtected {
			putMark = frame.putMark
			putCash += frame.putPayout
			r.PutPayoutMicros += frame.putPayout
		}
		spotMark, ok := scaledProduct(inventory, price*microsPerCent, satoshisPerBTC, false)
		if !ok {
			return StressRun{}, fmt.Errorf("stress spot valuation exceeds scale")
		}
		otherEquity := spotMark + putCash + putMark
		if otherEquity > math.MaxInt64-gridCash {
			return StressRun{}, fmt.Errorf("combined stress equity exceeds scale")
		}
		equity := otherEquity + gridCash
		peak = max(peak, equity)
		r.MaxExtraLossMicros = max(r.MaxExtraLossMicros, r.StartEquityMicros-equity)
		r.MaxDrawdownMicros = max(r.MaxDrawdownMicros, peak-equity)
		r.MaxInventorySat = max(r.MaxInventorySat, inventory)
		r.EndPnLMicros = equity - r.StartEquityMicros
		r.Points = append(r.Points, StressPoint{SpotCents: price, InventorySat: inventory, EquityMicros: equity, PutMarkMicros: putMark, At: frame.at})
	}
	return r, nil
}
