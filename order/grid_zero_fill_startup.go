package order

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/shopspring/decimal"
	"quantmesh/exchange"
	"quantmesh/execution"
)

// GridZeroFillRecoveryRef ties a restored grid slot to a durable intent. It
// contains no cancellation or order placement capability.
type GridZeroFillRecoveryRef struct {
	ExposureKey   string
	ClientOrderID string
	VenueOrderID  int64
}

// PendingGridZeroFillRecoveryRefs also covers an interruption between saving
// the slot replay marker and settling the owned intent. Prepared IDs without a
// venue identity deliberately remain unresolved.
func (oe *ExchangeOrderExecutor) PendingGridZeroFillRecoveryRefs(limit int) ([]GridZeroFillRecoveryRef, error) {
	oe.intentMu.Lock()
	defer oe.intentMu.Unlock()
	if !oe.journalLoaded || limit <= 0 {
		return nil, errors.New("grid startup journal must be loaded")
	}
	var refs []GridZeroFillRecoveryRef
	for cid, intent := range oe.intents {
		if intent == nil || intent.settled || intent.rejected || !intent.opening || intent.request.Side != "BUY" || !explicitOrLegacyGrid(intent.request) ||
			intent.order == nil || intent.order.OrderID <= 0 || intent.request.ExposureKey == "" || intent.ledgerPending {
			continue
		}
		if len(refs) >= limit {
			return nil, errors.New("too many unresolved grid terminal-order candidates")
		}
		refs = append(refs, GridZeroFillRecoveryRef{ClientOrderID: cid, VenueOrderID: intent.order.OrderID, ExposureKey: intent.request.ExposureKey})
	}
	return refs, nil
}

// RecoverOwnedGridTerminalBuy verifies an exact, complete terminal batch,
// persists the matching empty-slot cleanup or missing fill accounting, and
// then settles the old journal row. Caller holds the startup snapshot barrier.
// It never adopts an active order and never releases the Put deny-only hold.
func (oe *ExchangeOrderExecutor) RecoverOwnedGridTerminalBuy(ctx context.Context, ref GridZeroFillRecoveryRef, persistSlot func(GridZeroFillRecoveryRef, *exchange.OrderFillBatch) error) error {
	if persistSlot == nil || !oe.openingGate.Blocked() || oe.exposureBook == nil || oe.exposureBook.Initialized() ||
		oe.exchange == nil || oe.exchange.GetMarketType() != "spot" || !strings.EqualFold(oe.exchange.GetName(), "Binance Spot") {
		return errors.New("grid terminal-order recovery is restricted to blocked Binance spot startup")
	}
	reader, ok := oe.exchange.(exchange.OrderFillBatchSource)
	if !ok {
		return errors.New("venue cannot verify complete execution batch")
	}
	owner, err := oe.readExactGridTerminalOwner(ref)
	if err != nil {
		return err
	}
	batch, err := reader.GetOrderFillBatch(ctx, oe.symbol, ref.VenueOrderID)
	if err != nil {
		return fmt.Errorf("read owned legacy order execution evidence: %w", err)
	}
	gross, err := verifyGridTerminalBatch(batch, ref.VenueOrderID, oe.symbol, owner.ClientOrderID, oe, owner.Quantity)
	if err != nil {
		return err
	}
	if gross.LessThan(owner.Executed) || (terminalOrderStatus(owner.PriorStatus) &&
		(!gross.Equal(owner.Executed) || recZeroFillStatus(owner.PriorStatus) != recZeroFillStatus(string(batch.TerminalStatus)))) {
		return errors.New("fresh terminal batch conflicts with durable legacy order status")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	ref.ClientOrderID = owner.ClientOrderID
	if err := persistSlot(ref, batch); err != nil {
		return fmt.Errorf("persist legacy grid terminal state before intent settlement: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	oe.intentMu.Lock()
	defer oe.intentMu.Unlock()
	current := oe.intents[owner.ClientOrderID]
	if current == nil || current.revision != owner.Revision || current.ledgerPending || current.rejected || current.order == nil || current.order.OrderID != ref.VenueOrderID ||
		current.order.ExecutedQty != owner.Executed.InexactFloat64() || oe.exposureBook.Initialized() || !oe.openingGate.Blocked() {
		return fmt.Errorf("legacy grid intent changed before settlement: %w", execution.ErrOrderUnknown)
	}
	if current.settled {
		return nil
	}
	previous, wasUnknown := current.order, current.unknown
	updated := *previous
	updated.Status, updated.ClientOrderID = string(batch.TerminalStatus), owner.ClientOrderID
	updated.ExecutedQty = gross.InexactFloat64()
	current.order, current.unknown, current.settled = &updated, false, true
	if err := oe.saveJournalIntentLocked(current); err != nil {
		current.order, current.unknown, current.settled = previous, wasUnknown, false
		oe.blockJournalFailureLocked()
		return fmt.Errorf("commit legacy grid terminal intent settlement: %w", err)
	}
	return nil
}

func explicitOrLegacyGrid(req OrderRequest) bool {
	return (req.StrategyType == "grid" || (req.StrategyType == "" && req.StrategyName == "")) &&
		strings.HasPrefix(req.ExposureKey, "grid:LONG:") && (req.PositionSide == "" || req.PositionSide == "LONG")
}

type gridTerminalOwner struct {
	ClientOrderID string
	Revision      int64
	PriorStatus   string
	Quantity      decimal.Decimal
	Executed      decimal.Decimal
	Settled       bool
}

func (oe *ExchangeOrderExecutor) readExactGridTerminalOwner(ref GridZeroFillRecoveryRef) (gridTerminalOwner, error) {
	oe.intentMu.Lock()
	defer oe.intentMu.Unlock()
	if !oe.journalLoaded || !oe.journalRequired || ref.VenueOrderID <= 0 || ref.ClientOrderID == "" {
		return gridTerminalOwner{}, errors.New("terminal recovery requires journal-loaded owner identity")
	}
	var matched *ownedIntent
	var cid string
	for id, i := range oe.intents {
		if i == nil {
			continue
		}
		matchesID := i.order != nil && i.order.OrderID == ref.VenueOrderID
		matchesCID := oe.matchesOwnedClientOrderID(id, ref.ClientOrderID)
		if !matchesID && !matchesCID {
			continue
		}
		if matched != nil || !matchesID || !matchesCID {
			return gridTerminalOwner{}, errors.New("terminal recovery order ID or CID is ambiguous")
		}
		matched, cid = i, id
	}
	if matched == nil || !matched.opening || matched.ledgerPending || matched.rejected || matched.revision <= 0 || len(matched.durablePayload) == 0 ||
		!explicitOrLegacyGrid(matched.request) || matched.request.ClientOrderID != cid || matched.request.ExposureKey != ref.ExposureKey ||
		matched.request.Symbol != oe.symbol || matched.request.Side != "BUY" || matched.order.Symbol != oe.symbol ||
		matched.order.Side != "BUY" || matched.order.ClientOrderID != cid || (matched.settled && matched.order.ExecutedQty != 0) ||
		math.IsNaN(matched.order.ExecutedQty) || matched.order.ExecutedQty < 0 || matched.order.ExecutedQty > matched.order.Quantity ||
		math.IsInf(matched.order.Quantity, 0) || math.IsNaN(matched.order.Quantity) || matched.order.Quantity <= 0 || matched.order.Quantity != matched.request.Quantity {
		return gridTerminalOwner{}, errors.New("terminal slot conflicts with the durable grid intent")
	}
	return gridTerminalOwner{
		ClientOrderID: cid,
		Revision:      matched.revision,
		PriorStatus:   matched.order.Status,
		Quantity:      decimal.NewFromFloat(matched.order.Quantity),
		Executed:      decimal.NewFromFloat(matched.order.ExecutedQty),
		Settled:       matched.settled,
	}, nil
}

// VerifyRestoredGridActiveOpening binds one account snapshot row to the unique
// durable intent and to the caller's still-unaccounted slot cursor.
func (oe *ExchangeOrderExecutor) VerifyRestoredGridActiveOpening(ref GridZeroFillRecoveryRef, active *exchange.Order, persistCursor bool) error {
	if !oe.openingGate.Blocked() || !oe.submissionGate.Blocked() || oe.exposureBook == nil || oe.exposureBook.Initialized() ||
		oe.exchange == nil || oe.exchange.GetMarketType() != "spot" || oe.exchange.GetName() != "Binance Spot" {
		return errors.New("active order recovery requires blocked Binance spot startup")
	}
	owner, err := oe.readExactGridTerminalOwner(ref)
	if err != nil {
		return err
	}
	if active == nil || owner.Settled || terminalOrderStatus(owner.PriorStatus) || active.OrderID != ref.VenueOrderID ||
		active.Symbol != oe.symbol || active.Side != exchange.SideBuy || !oe.matchesOwnedClientOrderID(owner.ClientOrderID, active.ClientOrderID) ||
		active.Quantity != owner.Quantity.InexactFloat64() {
		return errors.New("active spot opening conflicts with its durable owner")
	}
	executed, err := parseGridTerminalQuantity(active.ExecutedQtyRaw)
	if err != nil || executed.LessThan(owner.Executed) || !executed.LessThan(owner.Quantity) || math.IsNaN(active.ExecutedQty) || math.IsInf(active.ExecutedQty, 0) ||
		!executed.Equal(decimal.NewFromFloat(active.ExecutedQty)) ||
		!(active.Status == exchange.OrderStatusNew && executed.IsZero() || active.Status == exchange.OrderStatusPartiallyFilled && executed.IsPositive()) {
		return errors.New("active spot opening has an invalid execution cursor")
	}
	if !persistCursor {
		return nil
	}
	oe.intentMu.Lock()
	defer oe.intentMu.Unlock()
	intent := oe.intents[owner.ClientOrderID]
	if intent == nil || intent.revision != owner.Revision || intent.order == nil || intent.settled || !intent.unknown {
		return fmt.Errorf("active spot opening changed before cancellation: %w", execution.ErrOrderUnknown)
	}
	previous := intent.order
	observed := *previous
	observed.ExecutedQty, observed.Status = active.ExecutedQty, string(active.Status)
	intent.order = &observed
	if err := oe.saveJournalIntentLocked(intent); err != nil {
		intent.order = previous
		oe.blockJournalFailureLocked()
		return fmt.Errorf("persist active spot opening cursor: %w", err)
	}
	return nil
}

func parseGridTerminalQuantity(raw string) (decimal.Decimal, error) {
	if raw == "" || len(raw) > 40 || strings.Trim(raw, "0123456789.") != "" {
		return decimal.Zero, errors.New("invalid exact venue decimal")
	}
	return decimal.NewFromString(raw)
}

func recZeroFillStatus(raw string) string {
	status := strings.ToUpper(strings.TrimSpace(raw))
	if status == "CANCELLED" {
		return "CANCELED"
	}
	return status
}

// verifyGridTerminalBatch accepts only a complete terminal batch that is either
// an exact zero-fill cancellation or a fully evidenced fill set never observed
// locally. It returns the exact gross executed quantity.
func verifyGridTerminalBatch(batch *exchange.OrderFillBatch, orderID int64, symbol, cid string, oe *ExchangeOrderExecutor, quantity decimal.Decimal) (decimal.Decimal, error) {
	if batch == nil || batch.OrderID != orderID || batch.Symbol != symbol || batch.Side != exchange.SideBuy ||
		!oe.matchesOwnedClientOrderID(cid, batch.ClientOrderID) || !batch.Complete || !batch.FillHistoryComplete ||
		!batch.FeesComplete || batch.OrderUpdateTime <= 0 || batch.SourceRevision == "" || batch.Fills == nil {
		return decimal.Zero, fmt.Errorf("legacy grid order %d lacks a complete execution batch", orderID)
	}
	status := recZeroFillStatus(string(batch.TerminalStatus))
	switch status {
	case "FILLED", "CANCELED", "EXPIRED":
	case "REJECTED":
		if len(batch.Fills) != 0 {
			return decimal.Zero, errors.New("rejected legacy grid order cannot carry executions")
		}
	default:
		return decimal.Zero, fmt.Errorf("legacy grid order %d is not verified terminal: %s", orderID, status)
	}
	executed, err := parseGridTerminalQuantity(batch.ExecutedQuantityRaw)
	if err != nil || executed.Sign() < 0 {
		return decimal.Zero, errors.New("legacy grid order has an invalid exact executed quantity")
	}
	gross := decimal.Zero
	seen := make(map[string]struct{}, len(batch.Fills))
	for i, fill := range batch.Fills {
		if fill == nil || fill.OrderID != orderID || fill.Symbol != symbol || fill.Side != exchange.SideBuy || fill.TradeTime <= 0 ||
			strings.TrimSpace(fill.TradeID) == "" || !fill.CommissionKnown || strings.TrimSpace(fill.CommissionAsset) == "" ||
			math.IsNaN(fill.Price) || math.IsInf(fill.Price, 0) || fill.Price <= 0 {
			return decimal.Zero, fmt.Errorf("legacy grid fill %d lacks complete identity or fee evidence", i)
		}
		if _, duplicate := seen[fill.TradeID]; duplicate {
			return decimal.Zero, errors.New("legacy grid order has duplicate execution IDs")
		}
		seen[fill.TradeID] = struct{}{}
		fillQty, err := parseGridTerminalQuantity(fill.QuantityRaw)
		if err != nil || fillQty.Sign() <= 0 {
			return decimal.Zero, fmt.Errorf("legacy grid fill %d has an invalid exact quantity", i)
		}
		fee, err := parseGridTerminalQuantity(fill.CommissionRaw)
		if err != nil || fee.Sign() < 0 || (fill.CommissionAsset != "" && fee.GreaterThan(fillQty) && strings.EqualFold(fill.CommissionAsset, baseAssetOf(oe))) {
			return decimal.Zero, fmt.Errorf("legacy grid fill %d has an invalid exact commission", i)
		}
		gross = gross.Add(fillQty)
	}
	if gross.IsZero() {
		if status == "FILLED" || !validGridZeroFillBatch(batch, orderID, symbol, cid, oe) {
			return decimal.Zero, errors.New("legacy grid order has no verifiable execution fills")
		}
		return decimal.Zero, nil
	}
	if !executed.Equal(gross) {
		return decimal.Zero, errors.New("legacy grid fill batch does not sum to the venue executed quantity")
	}
	if quantity.Sign() <= 0 {
		return decimal.Zero, errors.New("legacy grid intent has no durable original quantity")
	}
	if status == "FILLED" {
		if !gross.Equal(quantity) {
			return decimal.Zero, errors.New("legacy grid filled batch does not equal the original order quantity")
		}
	} else if gross.Cmp(quantity) >= 0 {
		return decimal.Zero, errors.New("legacy grid terminal cancellation must leave part of the order unfilled")
	}
	return gross, nil
}

func baseAssetOf(oe *ExchangeOrderExecutor) string {
	if oe == nil || oe.exchange == nil {
		return ""
	}
	return oe.exchange.GetBaseAsset()
}

func validGridZeroFillBatch(batch *exchange.OrderFillBatch, orderID int64, symbol, cid string, oe *ExchangeOrderExecutor) bool {
	if batch == nil || batch.OrderID != orderID || batch.Symbol != symbol || batch.Side != exchange.SideBuy || !oe.matchesOwnedClientOrderID(cid, batch.ClientOrderID) ||
		!batch.Complete || !batch.FillHistoryComplete || !batch.FeesComplete || batch.OrderUpdateTime <= 0 || batch.SourceRevision == "" ||
		batch.Fills == nil || len(batch.Fills) != 0 || !zeroFillTerminalStatus(string(batch.TerminalStatus)) {
		return false
	}
	raw := batch.ExecutedQuantityRaw
	if raw == "" || len(raw) > 42 || strings.Trim(raw, "0.") != "" {
		return false
	}
	executed, err := decimal.NewFromString(raw)
	return err == nil && executed.IsZero()
}
