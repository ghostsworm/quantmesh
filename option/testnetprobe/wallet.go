package testnetprobe

import (
	"context"
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// confirmDeliveryCash verifies a single attributable delivery delta, not an
// account-wide wallet statement. Venue fields with unknown semantics fail closed.
func (c *probeClient) confirmDeliveryCash(ctx context.Context, plan Plan, delivery time.Time, accountID int64, expected decimal.Decimal, out Result) (Result, error) {
	const transactionWindow = time.Hour
	var result struct {
		Continuation json.RawMessage `json:"continuation"`
		Logs         []struct {
			ID         int64       `json:"id"`
			Account    int64       `json:"user_id"`
			Instrument string      `json:"instrument_name"`
			Type       string      `json:"type"`
			Currency   string      `json:"currency"`
			Timestamp  int64       `json:"timestamp"`
			Position   json.Number `json:"position"`
			Balance    json.Number `json:"balance"`
			Change     json.Number `json:"change"`
			Cashflow   json.Number `json:"cashflow"`
			Commission json.Number `json:"commission"`
		} `json:"logs"`
	}
	start, end := delivery.Add(-transactionWindow), delivery.Add(transactionWindow)
	if now := c.now(); end.After(now) {
		end = now
	}
	if err := c.request(ctx, "private/get_transaction_log", map[string]any{"currency": "USDC", "start_timestamp": start.UnixMilli(), "end_timestamp": end.UnixMilli(), "query": "delivery", "count": 100}, &result); err != nil {
		return out, err
	}
	if result.Logs == nil || string(result.Continuation) != "null" {
		return out, nil
	}
	count := 0
	delta := decimal.Zero
	for _, row := range result.Logs {
		if row.Type != "delivery" || row.Instrument != plan.Instrument {
			continue
		}
		when := time.UnixMilli(row.Timestamp)
		if when.Before(start) || when.After(end) {
			return out, nil
		}
		position, posOK := wire(row.Position)
		change, changeOK := wire(row.Change)
		balance, balanceOK := wire(row.Balance)
		cashflow, cashOK := wire(row.Cashflow)
		commission, feeOK := wire(row.Commission)
		if row.ID <= 0 || row.Account != accountID || row.Currency != "USDC" || !posOK || !position.IsZero() || !changeOK || !balanceOK || balance.IsNegative() ||
			!cashOK || !feeOK || commission.IsNegative() || !cashflow.Equal(expected) || !change.Equal(expected.Sub(commission)) {
			return out, nil
		}
		count++
		delta = change
	}
	if count == 1 {
		out.Status = "delivery_cash_delta_verified"
		out.WalletSettlementVerified = true
		out.DeliveryDeltaUSDC = delta.String()
	}
	return out, nil
}
