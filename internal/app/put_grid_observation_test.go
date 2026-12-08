package app

import (
	"errors"
	"testing"

	"quantmesh/exchange"
	"quantmesh/order"
)

type auditIntentFixture struct{ intent order.OwnedIntentSnapshot }

func (a auditIntentFixture) OwnedIntentClientOrderID(cid string) (string, bool) {
	return "owned", cid == "venue-owned"
}
func (a auditIntentFixture) ReadOwnedIntentSnapshot(id int64, cid string) (order.OwnedIntentSnapshot, error) {
	if id != 5 || cid != "owned" {
		return order.OwnedIntentSnapshot{}, errors.New("owner mismatch")
	}
	return a.intent, nil
}

func TestPutObservationLegacyOrdersRequireExactIdentity(t *testing.T) {
	for _, tc := range []struct {
		name     string
		edit     func(*exchange.Order, *order.OwnedIntentSnapshot)
		expected int
	}{
		{"verified owned buy", nil, 1},
		{"other venue order ID", func(o *exchange.Order, _ *order.OwnedIntentSnapshot) { o.OrderID = 6 }, 0},
		{"foreign CID", func(o *exchange.Order, _ *order.OwnedIntentSnapshot) { o.ClientOrderID = "foreign" }, 0},
		{"unverified partial fill", func(o *exchange.Order, _ *order.OwnedIntentSnapshot) { o.ExecutedQty = .01 }, 0},
		{"unknown local intent", func(_ *exchange.Order, i *order.OwnedIntentSnapshot) { i.Unknown = true }, 0},
		{"close order", func(o *exchange.Order, i *order.OwnedIntentSnapshot) { o.Side = exchange.SideSell; i.Opening = false }, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := &exchange.Order{OrderID: 5, ClientOrderID: "venue-owned", Side: exchange.SideBuy, Status: exchange.OrderStatusNew, Symbol: "BTCUSDT", Quantity: .02}
			i := order.OwnedIntentSnapshot{Opening: true, StrategyType: "grid", Symbol: "BTCUSDT", Side: "BUY", RequestedQuantity: .02}
			if tc.edit != nil {
				tc.edit(o, &i)
			}
			n, err := classifyGridAuditOrders(auditIntentFixture{i}, "BTCUSDT", []*exchange.Order{o})
			if err != nil || n != tc.expected {
				t.Fatalf("classified %d with %v", n, err)
			}
		})
	}
}
