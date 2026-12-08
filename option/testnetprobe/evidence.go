package testnetprobe

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

type probeOrder struct {
	ID         string      `json:"order_id"`
	Label      string      `json:"label"`
	Instrument string      `json:"instrument_name"`
	State      string      `json:"order_state"`
	Side       string      `json:"direction"`
	Type       string      `json:"order_type"`
	Amount     json.Number `json:"amount"`
	Filled     json.Number `json:"filled_amount"`
	Price      json.Number `json:"price"`
}

func (o probeOrder) terminal() bool {
	return o.State == "filled" || o.State == "cancelled" || o.State == "rejected"
}

func wire(value json.Number) (decimal.Decimal, bool) {
	if value == "" || len(value) > 48 {
		return decimal.Zero, false
	}
	d, err := decimal.NewFromString(string(value))
	if err != nil || d.Exponent() < -40 || d.Exponent() > 18 || d.Abs().GreaterThan(decimal.New(1, 15)) {
		return decimal.Zero, false
	}
	return d, true
}

func validateOrder(plan Plan, o probeOrder, expectedID string) error {
	a, aOK := wire(o.Amount)
	f, fOK := wire(o.Filled)
	price, pOK := wire(o.Price)
	if !probeID.MatchString(o.ID) || (expectedID != "" && o.ID != expectedID) || o.Instrument != plan.Instrument || o.Label != plan.Label ||
		o.Side != "buy" || o.Type != "limit" || (!o.terminal() && o.State != "open") || !aOK || !fOK || !pOK || f.IsNegative() || f.GreaterThan(a) ||
		!a.Equal(decimal.New(plan.QuantitySat, -8)) || !price.Equal(decimal.New(plan.LimitMicros, -6)) || (o.State == "filled" && !f.Equal(a)) {
		return errors.New("testnet order does not match recorded limit order identity or quantities")
	}
	return nil
}

func (c *probeClient) find(ctx context.Context, plan Plan, id string) (probeOrder, error) {
	var order probeOrder
	if id == "" {
		var candidates []probeOrder
		if err := c.request(ctx, "private/get_order_state_by_label", map[string]any{"currency": "USDC", "label": plan.Label}, &candidates); err != nil {
			return order, err
		}
		if len(candidates) != 1 {
			return order, errors.New("recent label lookup is empty or ambiguous; locate a unique order ID without resubmitting")
		}
		if err := validateOrder(plan, candidates[0], ""); err != nil {
			return order, err
		}
		id = candidates[0].ID
	}
	if err := c.request(ctx, "private/get_order_state", map[string]string{"order_id": id}, &order); err != nil {
		return order, err
	}
	return order, validateOrder(plan, order, id)
}

func (c *probeClient) verifyFills(ctx context.Context, plan Plan, order probeOrder, out Result) (Result, error) {
	out.OrderID, out.OrderState = order.ID, order.State
	var trades []struct {
		ID          string      `json:"trade_id"`
		OrderID     string      `json:"order_id"`
		Instrument  string      `json:"instrument_name"`
		Side        string      `json:"direction"`
		Amount      json.Number `json:"amount"`
		Price       json.Number `json:"price"`
		Fee         json.Number `json:"fee"`
		FeeCurrency string      `json:"fee_currency"`
	}
	if err := c.request(ctx, "private/get_user_trades_by_order", map[string]string{"order_id": order.ID, "sorting": "asc"}, &trades); err != nil {
		return out.asUnknown(), err
	}
	if trades == nil {
		return out.asUnknown(), errors.New("missing testnet trade array")
	}
	seen := map[string]bool{}
	qty, cost := decimal.Zero, decimal.Zero
	for _, trade := range trades {
		a, aOK := wire(trade.Amount)
		p, pOK := wire(trade.Price)
		f, fOK := wire(trade.Fee)
		if !probeID.MatchString(trade.ID) || seen[trade.ID] || trade.OrderID != order.ID || trade.Instrument != plan.Instrument || trade.Side != "buy" ||
			!aOK || !pOK || !fOK || !a.IsPositive() || !p.IsPositive() || p.GreaterThan(decimal.New(plan.LimitMicros, -6)) ||
			trade.FeeCurrency != "USDC" || f.IsNegative() {
			return out.asUnknown(), errors.New("invalid or duplicate testnet fill evidence")
		}
		seen[trade.ID] = true
		qty = qty.Add(a)
		cost = cost.Add(a.Mul(p).Add(f))
	}
	expected, _ := wire(order.Filled)
	sats := qty.Shift(8)
	if !qty.Equal(expected) || !sats.Equal(sats.Truncate(0)) || cost.GreaterThan(decimal.New(plan.MaxCostMicros, -6)) {
		return out.asUnknown(), errors.New("testnet trades do not reconcile to reported fill size and spend cap")
	}
	out.FilledSat, out.CostUSDC = sats.IntPart(), cost.String()
	out.TerminalVerified = order.terminal()
	out.Status = "order_open_verified"
	if out.TerminalVerified {
		out.Status = "order_terminal_verified"
	}
	return out, nil
}

func (c *probeClient) delivery(ctx context.Context, plan Plan, accountID int64, out Result) (Result, error) {
	if !out.TerminalVerified || out.FilledSat <= 0 || c.now().Before(plan.Expiry) {
		return out, errors.New("delivery observation requires a filled or partially filled terminal order past expiry")
	}
	var result struct {
		Continuation string `json:"continuation"`
		Settlements  []struct {
			Instrument string      `json:"instrument_name"`
			Type       string      `json:"type"`
			Timestamp  int64       `json:"timestamp"`
			Index      json.Number `json:"index_price"`
			Position   json.Number `json:"position"`
		} `json:"settlements"`
	}
	if err := c.request(ctx, "private/get_settlement_history_by_instrument", map[string]any{"instrument_name": plan.Instrument, "type": "delivery", "count": 20}, &result); err != nil {
		return out, err
	}
	if result.Settlements == nil || result.Continuation != "" {
		return out, errors.New("testnet delivery history is missing or incomplete")
	}
	matches := 0
	indexAtDelivery := decimal.Zero
	var deliveryAt time.Time
	for _, row := range result.Settlements {
		index, ok := wire(row.Index)
		qty, qtyOK := wire(row.Position)
		when := time.UnixMilli(row.Timestamp)
		if row.Instrument == plan.Instrument && row.Type == "delivery" && !when.Before(plan.Expiry) && !when.After(c.now()) &&
			ok && index.IsPositive() && qtyOK && qty.Equal(decimal.New(out.FilledSat, -8)) {
			matches++
			indexAtDelivery, deliveryAt = index, when
		}
	}
	if matches != 1 {
		return out, errors.New("no unique delivery event matched the testnet holding; wallet funds remain unverified")
	}
	var positions []struct {
		Instrument string      `json:"instrument_name"`
		Size       json.Number `json:"size"`
	}
	if err := c.request(ctx, "private/get_positions", map[string]string{"currency": "any"}, &positions); err != nil {
		return out, err
	}
	if positions == nil {
		return out, errors.New("missing post-delivery testnet positions")
	}
	for _, p := range positions {
		if strings.EqualFold(p.Instrument, plan.Instrument) {
			v, ok := wire(p.Size)
			if !ok || !v.IsZero() {
				return out, errors.New("testnet delivered contract has unresolved position")
			}
		}
	}
	out.DeliveryObserved = true
	out.Status = "delivery_observed_wallet_unverified"
	expected := decimal.Max(decimal.Zero, decimal.New(plan.StrikeUSDCents, -2).Sub(indexAtDelivery)).Mul(decimal.New(out.FilledSat, -8))
	return c.confirmDeliveryCash(ctx, plan, deliveryAt, accountID, expected, out)
}
