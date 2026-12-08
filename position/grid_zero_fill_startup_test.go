package position

import (
	"math"
	"testing"

	"quantmesh/exchange"
)

func TestRestoredSpotOpeningCostUsesNetInventory(t *testing.T) {
	spm := &SuperPositionManager{exchange: &MockExchange{}}
	state, err := spm.restoredTerminalBuyState(&exchange.OrderFillBatch{
		TerminalStatus: exchange.OrderStatusCanceled,
		Fills: []*exchange.OrderFill{
			{PriceRaw: "100", QuantityRaw: "0.1", CommissionRaw: "0.001", CommissionAsset: "BTC"},
			{PriceRaw: "80", QuantityRaw: "0.2", CommissionRaw: "0.05", CommissionAsset: "USDT"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if state.grossFloat != .3 || state.netFloat != .299 || state.notionalFloat != 26 || state.quoteFeeFloat != .15 ||
		math.Abs(state.netFloat*state.avgPriceFloat+state.quoteFeeFloat-26.05) > 1e-12 {
		t.Fatalf("recovered basis and fees do not reconcile to spent quote amount: %+v", state)
	}
}
