package testnetprobe

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/shopspring/decimal"
	"quantmesh/config"
)

func (c *probeClient) prepare(ctx context.Context, in Input) (Plan, error) {
	var instruments struct {
		Name       string      `json:"instrument_name"`
		Base       string      `json:"base_currency"`
		Quote      string      `json:"quote_currency"`
		Settlement string      `json:"settlement_currency"`
		Kind       string      `json:"kind"`
		Type       string      `json:"instrument_type"`
		Right      string      `json:"option_type"`
		Index      string      `json:"price_index"`
		Active     bool        `json:"is_active"`
		Expiry     int64       `json:"expiration_timestamp"`
		Size       json.Number `json:"contract_size"`
		Minimum    json.Number `json:"min_trade_amount"`
		Strike     json.Number `json:"strike"`
		Tick       json.Number `json:"tick_size"`
		Steps      []struct {
			Above json.Number `json:"above_price"`
			Tick  json.Number `json:"tick_size"`
		} `json:"tick_size_steps"`
	}
	query := map[string]string{"instrument_name": in.Instrument}
	if err := c.request(ctx, "public/get_instrument", query, &instruments); err != nil {
		return Plan{}, err
	}
	size, sizeOK := wire(instruments.Size)
	minOrder, minOK := wire(instruments.Minimum)
	strike, strikeOK := wire(instruments.Strike)
	step, stepOK := wire(instruments.Tick)
	qty, limit := decimal.New(in.QuantitySat, -8), decimal.New(in.LimitMicros, -6)
	expiry, at := time.UnixMilli(instruments.Expiry).UTC(), c.now().UTC()
	risk := in.Group.Risk
	if instruments.Name != in.Instrument || instruments.Base != "BTC" || instruments.Quote != "USDC" || instruments.Settlement != "USDC" || instruments.Kind != "option" ||
		instruments.Type != "linear" || instruments.Right != "put" || instruments.Index != "btc_usdc" || !instruments.Active || !sizeOK || !size.Equal(decimal.NewFromInt(1)) ||
		!minOK || !minOrder.IsPositive() || qty.LessThan(minOrder) || !qty.Mod(minOrder).IsZero() || !strikeOK ||
		strike.LessThan(decimal.New(risk.MinStrikeUSDCents, -2)) || strike.GreaterThan(decimal.New(risk.MaxStrikeUSDCents, -2)) ||
		expiry.Sub(at) < time.Duration(risk.MinRemainingSec)*time.Second || expiry.Sub(at) > time.Duration(risk.MaxRemainingSec)*time.Second ||
		!stepOK || !step.IsPositive() || instruments.Steps == nil {
		return Plan{}, errors.New("testnet contract terms, expiration, amount or supported units not verified")
	}
	previous := decimal.Zero
	for _, entry := range instruments.Steps {
		threshold, ok := wire(entry.Above)
		tick, tickOK := wire(entry.Tick)
		if !ok || !tickOK || !tick.IsPositive() || !threshold.GreaterThan(previous) {
			return Plan{}, errors.New("invalid testnet price ticks")
		}
		if limit.GreaterThan(threshold) {
			step = tick
		}
		previous = threshold
	}
	strikeCents := strike.Shift(2)
	if !strikeCents.Equal(strikeCents.Truncate(0)) {
		return Plan{}, errors.New("testnet strike is not an exact USD cent amount")
	}
	if !limit.Mod(step).IsZero() {
		return Plan{}, errors.New("testnet limit is not on the verified price tick")
	}
	cost := maxCost(in.QuantitySat, in.LimitMicros)
	if cost > min(in.Group.Budget.MaxOrderUSDCMicros, maxProbeCostMicros) {
		return Plan{}, errors.New("testnet order exceeds premium plus fee allowance")
	}
	var book struct {
		Name  string          `json:"instrument_name"`
		State string          `json:"state"`
		At    int64           `json:"timestamp"`
		Bids  [][]json.Number `json:"bids"`
		Asks  [][]json.Number `json:"asks"`
	}
	if err := c.request(ctx, "public/get_order_book", map[string]any{"instrument_name": in.Instrument, "depth": 1}, &book); err != nil {
		return Plan{}, err
	}
	at = c.now().UTC()
	quoteTime := time.UnixMilli(book.At)
	if book.Name != in.Instrument || book.State != "open" || quoteTime.After(at) || at.Sub(quoteTime) > time.Duration(risk.MaxQuoteAgeSec)*time.Second ||
		len(book.Asks) == 0 || len(book.Asks[0]) != 2 || len(book.Bids) == 0 || len(book.Bids[0]) != 2 {
		return Plan{}, errors.New("testnet quote is missing or stale")
	}
	ask, askOK := wire(book.Asks[0][0])
	bid, bidOK := wire(book.Bids[0][0])
	if !askOK || !bidOK || !bid.IsPositive() || ask.LessThan(bid) || ask.Sub(bid).GreaterThan(ask.Mul(decimal.New(risk.MaxSpreadPPM, -6))) ||
		(!in.IOC && !limit.LessThan(ask)) || (in.IOC && limit.LessThan(ask)) {
		return Plan{}, errors.New("testnet quote exceeds spread or requested GTC/IOC limit does not match")
	}
	if err := c.verifyEmptyProbeAccount(ctx); err != nil {
		return Plan{}, err
	}
	if c.now().Sub(quoteTime) > time.Duration(risk.MaxQuoteAgeSec)*time.Second {
		return Plan{}, errors.New("testnet quote expired during preflight")
	}
	var label, fingerprint string
	if in.Action == Submit {
		var err error
		label, err = newLabel()
		if err != nil {
			return Plan{}, err
		}
		fingerprint, err = config.OptionProtectionFingerprint(in.Group)
		if err != nil {
			return Plan{}, err
		}
	}
	tif := "good_til_cancelled"
	if in.IOC {
		tif = "immediate_or_cancel"
	}
	return Plan{Version: probeVersion, GroupID: in.Group.ID, Fingerprint: fingerprint, Instrument: in.Instrument, Label: label, Expiry: expiry,
		QuantitySat: in.QuantitySat, StrikeUSDCents: strikeCents.IntPart(), LimitMicros: in.LimitMicros, MaxCostMicros: cost, TimeInForce: tif, CreatedAt: at, QuoteAt: quoteTime.UTC()}, nil
}

func (c *probeClient) verifyEmptyProbeAccount(ctx context.Context) error {
	var orders []json.RawMessage
	if err := c.request(ctx, "private/get_open_orders", map[string]string{"type": "all"}, &orders); err != nil {
		return err
	}
	if orders == nil || len(orders) != 0 {
		return errors.New("testnet probe requires a dedicated subaccount with no open orders")
	}
	var positions []json.RawMessage
	if err := c.request(ctx, "private/get_positions", map[string]string{"currency": "any"}, &positions); err != nil {
		return err
	}
	if positions == nil || len(positions) != 0 {
		return errors.New("testnet probe requires a dedicated empty subaccount")
	}
	return nil
}
