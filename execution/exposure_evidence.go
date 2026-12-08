package execution

import (
	"math/big"
	"time"
)

// GridExposureEvidence is an observation of the admission book, not a verified
// spot inventory. GrossQuantity does not account for all base-currency fees.
type GridExposureEvidence struct {
	ObservedAt      time.Time `json:"observed_at"`
	BookReady       bool      `json:"book_ready"`
	GrossQuantity   string    `json:"gross_inventory_btc"`
	PendingQuantity string    `json:"pending_buys_btc"`
	PendingCount    int       `json:"pending_count"`
	UnknownCount    int       `json:"unknown_count"`
}

// ObserveLongGridExposure takes a coherent, read-only view of the grid's lots
// and remaining order intents. It does not refresh marks or invoke the executor.
func (b *ExposureBook) ObserveLongGridExposure() GridExposureEvidence {
	b.mu.Lock()
	defer b.mu.Unlock()
	const group, leg = "grid", "LONG"
	now := time.Now().UTC()
	out := GridExposureEvidence{ObservedAt: now, BookReady: b.readyErrorLocked(now) == nil && len(b.reconcileBlocks) == 0}
	gross, pending := new(big.Rat), new(big.Rat)
	for _, lot := range b.lots {
		if lot.group == group && lot.leg == leg {
			gross.Add(gross, lot.quantity)
		}
	}
	for _, item := range b.intents {
		if !item.request.Opening || item.request.Group != group || item.request.Leg != leg || (item.terminal && !item.unknown) {
			continue
		}
		qty, err := exposureNumber(item.request.Quantity)
		if err != nil {
			out.BookReady = false
			continue
		}
		if item.venueQuantity > item.request.Quantity {
			qty, err = exposureNumber(item.venueQuantity)
			if err != nil {
				out.BookReady = false
				continue
			}
		}
		qty.Sub(qty, item.filled)
		if qty.Sign() > 0 {
			pending.Add(pending, qty)
			out.PendingCount++
		}
		if item.unknown {
			out.UnknownCount++
		}
	}
	grossScale, _ := gross.FloatPrec()
	pendingScale, _ := pending.FloatPrec()
	out.GrossQuantity, out.PendingQuantity = gross.FloatString(grossScale), pending.FloatString(pendingScale)
	return out
}
