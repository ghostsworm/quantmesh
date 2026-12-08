package execution

import "testing"

func TestObserveLongGridExposurePreservesBook(t *testing.T) {
	b, now := exposureFixture(t, ExposureLimits{}, ExposurePosition{Key: "grid-inventory", Group: "grid", Leg: "LONG", Quantity: 0.1},
		ExposurePosition{Key: "other-inventory", Group: "dca", Leg: "LONG", Quantity: 0.5})
	reserve := func(id, group string, qty float64) {
		r := exposureOpen(id, qty)
		r.Group = group
		if err := b.Reserve(r, now); err != nil {
			t.Fatal(err)
		}
	}
	reserve("grid-buy", "grid", 0.02)
	reserve("dca-buy", "dca", 0.3)
	b.MarkUnknown("grid-buy")
	before := b.Snapshot(now)
	evidence := b.ObserveLongGridExposure()
	after := b.Snapshot(now)
	if before != after {
		t.Fatal("read mutated admission book")
	}
	if evidence.GrossQuantity != "0.1" || evidence.PendingQuantity != "0.02" || evidence.PendingCount != 1 || evidence.UnknownCount != 1 {
		t.Fatalf("unexpected grid-only observation: %+v", evidence)
	}
}
