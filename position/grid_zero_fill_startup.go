package position

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"quantmesh/exchange"
)

// GridZeroFillRef identifies a restored opening slot and the quantity already
// applied to it. Venue state and durable ownership require separate proof.
type GridZeroFillRef struct {
	ExposureKey   string
	ClientOrderID string
	VenueOrderID  int64
	AccountedQty  float64
}

func (spm *SuperPositionManager) RestoredGridZeroFillRefs(ctx context.Context, maxOrders int) ([]GridZeroFillRef, error) {
	if !spm.gridRuntimeStateRestored.Load() {
		return nil, nil
	}
	var refs []GridZeroFillRef
	var failed error
	spm.slots.Range(func(key, value any) bool {
		price, ok := key.(float64)
		slot, slotOK := value.(*InventorySlot)
		if !ok || !positiveFinite(price) || !slotOK || slot == nil {
			failed = errors.New("invalid restored slot identity")
			return false
		}
		if failed = lockGridFlatnessSlot(ctx, slot); failed != nil {
			return false
		}
		defer slot.mu.RUnlock()
		if slot.OrderID == 0 && slot.ClientOID == "" {
			return true
		}
		if len(refs) >= maxOrders || (!cleanUnfilledOpeningSlot(slot) && !spm.recoverablePartialOpeningSlot(slot)) || slot.OrderID <= 0 || slot.ClientOID == "" {
			failed = errors.New("restored grid contains an order that is not an eligible opening buy cursor")
			return false
		}
		refs = append(refs, GridZeroFillRef{ExposureKey: gridExposureKey(price, PositionLegLong), ClientOrderID: slot.ClientOID,
			VenueOrderID: slot.OrderID, AccountedQty: slot.OrderFilledQty})
		return true
	})
	if failed != nil {
		return nil, failed
	}
	return refs, ctx.Err()
}

func cleanUnfilledOpeningSlot(slot *InventorySlot) bool {
	return slot.PositionStatus == PositionStatusEmpty && slot.PositionQty == 0 && slot.PositionLeg == PositionLegNone &&
		slot.PositionEntryOrderID == 0 && !slot.PositionEntryOrderAmbiguous && slot.OrderSide == "BUY" &&
		slot.OrderFilledQty == 0 && slot.OrderFilledNotional == 0 && slot.BuyFee == 0 && slot.AvgBuyPrice == 0 && slot.AllocatedMargin == 0 &&
		slot.orderCommission == 0 && slot.orderBaseFeeQty == 0 && !slot.orderFeeIncomplete && !slot.feeValuationUnknown && !slot.baseFeeUnfloored &&
		!slot.baseFeeReconciliationRequired && !slot.CostBasisUnverified && slot.pendingFeeSupplementCount == 0 && slot.feeSupplementUntil.IsZero()
}

// recoverablePartialOpeningSlot checks the local shape. The corresponding
// execution prefix must still match the venue before the slot is updated.
func (spm *SuperPositionManager) recoverablePartialOpeningSlot(slot *InventorySlot) bool {
	return spm.CancelsOwnedSpotOpeningsOnStartup() && slot.OrderStatus == OrderStatusPartiallyFilled && slot.SlotStatus == SlotStatusLocked &&
		slot.OrderSide == "BUY" && slot.OrderID > 0 && slot.PositionEntryOrderID == slot.OrderID && !slot.PositionEntryOrderAmbiguous &&
		(slot.PositionLeg == PositionLegNone || slot.PositionLeg == PositionLegLong) && positiveFinite(slot.OrderFilledQty) &&
		positiveFinite(slot.OrderFilledNotional) && positiveFinite(slot.PositionQty) && positiveFinite(slot.AvgBuyPrice) &&
		slot.AllocatedMargin == 0 && !slot.CostBasisUnverified && !slot.orderFeeIncomplete && !slot.feeValuationUnknown &&
		!slot.baseFeeReconciliationRequired && slot.pendingFeeSupplementCount == 0 && slot.feeSupplementUntil.IsZero() &&
		spm.sameClientOrderID(slot.feeClientOID, slot.ClientOID) && !spm.sameClientOrderID(slot.lastFilledClientOID, slot.ClientOID)
}

// PersistRestoredGridZeroFill applies only an already verified zero-fill entry
// cursor. It runs before workers start and persists a replay marker before the
// caller settles the intent journal. A failed save aborts startup.
func (spm *SuperPositionManager) PersistRestoredGridZeroFill(ctx context.Context, ref GridZeroFillRef) error {
	return spm.persistRestoredOpeningCursor(ctx, ref, nil, nil, nil)
}

// PersistRestoredGridTerminalBuy applies an already verified terminal opening
// buy batch to a clean slot or an economically verified partial fill cursor.
// It writes the exact gross/net quantities, cost basis and fee state, persists a replay marker, and
// returns before the caller settles the intent journal. It never adopts an
// order that is still active at the venue.
func (spm *SuperPositionManager) PersistRestoredGridTerminalBuy(ctx context.Context, ref GridZeroFillRef, batch *exchange.OrderFillBatch, persistFills func() error) error {
	if batch == nil || len(batch.Fills) == 0 || persistFills == nil {
		return errors.New("terminal fill recovery requires a non-empty execution batch")
	}
	state, err := spm.restoredTerminalBuyState(batch)
	if err != nil {
		return err
	}
	return spm.persistRestoredOpeningCursor(ctx, ref, &state, batch, persistFills)
}

func (spm *SuperPositionManager) persistRestoredOpeningCursor(ctx context.Context, ref GridZeroFillRef, state *restoredTerminalBuyState, batch *exchange.OrderFillBatch, persistFills func() error) error {
	spm.gridRuntimeStateMu.RLock()
	store := spm.gridRuntimeStateStore
	spm.gridRuntimeStateMu.RUnlock()
	if store == nil || !spm.gridRuntimeStateRestored.Load() || spm.isInitialized.Load() {
		return errors.New("opening cursor recovery requires a persisted startup snapshot")
	}
	var failed error
	matched := false
	spm.slots.Range(func(key, value any) bool {
		price, ok := key.(float64)
		slot, slotOK := value.(*InventorySlot)
		if !ok || !slotOK || slot == nil {
			failed = errors.New("invalid snapshot slot")
			return false
		}
		if gridExposureKey(price, PositionLegLong) != ref.ExposureKey {
			return true
		}
		if failed = ctx.Err(); failed != nil {
			return false
		}
		slot.mu.Lock()
		defer slot.mu.Unlock()
		matched = true
		if state == nil {
			if gridSlotIsVerifiedEmpty(slot) && slot.OrderStatus == OrderStatusCanceled && spm.sameClientOrderID(slot.lastFilledClientOID, ref.ClientOrderID) {
				return false // durable replay marker already exists
			}
		} else if slot.PositionStatus == PositionStatusFilled && slot.OrderID == 0 && slot.ClientOID == "" &&
			slot.PositionEntryOrderID == ref.VenueOrderID && spm.sameClientOrderID(slot.lastFilledClientOID, ref.ClientOrderID) {
			if !state.matches(slot) {
				failed = errors.New("restored terminal lot conflicts with the verified execution batch")
				return false
			}
			failed = persistFills() // Verify ledger equality on replay, too.
			return false            // durable replay marker already exists
		}
		if slot.OrderID != ref.VenueOrderID || !spm.sameClientOrderID(slot.ClientOID, ref.ClientOrderID) {
			failed = errors.New("terminal proof does not match the restored opening slot")
			return false
		}
		if !cleanUnfilledOpeningSlot(slot) {
			if state == nil || !spm.recoverablePartialOpeningSlot(slot) {
				failed = errors.New("terminal proof does not match a recoverable opening slot")
				return false
			}
			if failed = spm.verifyRestoredOpeningPrefix(slot, batch); failed != nil {
				return false
			}
		}
		if persistFills != nil {
			if failed = persistFills(); failed != nil {
				return false
			}
		}
		slot.OrderID, slot.ClientOID = 0, ""
		slot.OrderFilledQty, slot.OrderFilledNotional = 0, 0
		slot.OrderStatus, slot.SlotStatus = OrderStatusCanceled, SlotStatusFree
		slot.lastFilledClientOID = ref.ClientOrderID
		slot.feeClientOID = ""
		slot.baseFeeUnfloored = false
		slot.orderCommission, slot.orderBaseFeeQty, slot.orderFeeIncomplete = 0, 0, false
		slot.feeValuationUnknown = false
		slot.baseFeeReconciliationRequired = false
		slot.pendingFeeSupplementCount = 0
		slot.feeSupplementUntil = time.Time{}
		if state == nil {
			slot.OrderPrice = 0
			return false
		}
		slot.PositionStatus = PositionStatusFilled
		slot.PositionQty = state.netFloat
		slot.PositionLeg = PositionLegLong
		slot.PositionEntryOrderID = ref.VenueOrderID
		slot.PositionEntryOrderAmbiguous = false
		slot.CostBasisUnverified = false
		slot.AvgBuyPrice = state.avgPriceFloat
		slot.BuyFee = state.quoteFeeFloat
		if state.quoteFeeFloat > 0 {
			slot.FeeAsset = state.quoteAsset
		}
		slot.lastTerminalFill = FillProgress{Quantity: state.grossFloat, Notional: state.notionalFloat}
		slot.PostOnlyFailCount = 0
		if state.status == "FILLED" {
			slot.OrderStatus = OrderStatusNotPlaced
		}
		return false
	})
	if failed != nil {
		return failed
	}
	if !matched {
		return errors.New("terminal intent has no restored grid slot")
	}
	if err := spm.PersistGridRuntimeState(); err != nil {
		spm.openingGate.Block("grid_runtime_state_unverified")
		return err
	}
	spm.refreshCostBasisOpeningGate()
	return nil
}

func (spm *SuperPositionManager) verifyRestoredOpeningPrefix(slot *InventorySlot, batch *exchange.OrderFillBatch) error {
	type orderedFill struct {
		id   uint64
		fill *exchange.OrderFill
	}
	ordered := make([]orderedFill, 0, len(batch.Fills))
	for _, fill := range batch.Fills {
		id, err := strconv.ParseUint(fill.TradeID, 10, 64)
		if err != nil || id == 0 || strconv.FormatUint(id, 10) != fill.TradeID || fill.TradeTime <= 0 {
			return errors.New("partial opening recovery requires ordered Binance trade identities")
		}
		ordered = append(ordered, orderedFill{id, fill})
	}
	slices.SortFunc(ordered, func(a, b orderedFill) int {
		return cmp.Compare(a.id, b.id)
	})
	for i := 1; i < len(ordered); i++ {
		if ordered[i-1].id == ordered[i].id || ordered[i-1].fill.TradeTime > ordered[i].fill.TradeTime {
			return errors.New("Binance trade identity and timestamps disagree")
		}
	}
	cursor := decimal.NewFromFloat(slot.OrderFilledQty)
	prefix, total := make([]*exchange.OrderFill, 0, len(ordered)), decimal.Zero
	for _, trade := range ordered {
		qty, err := decimal.NewFromString(trade.fill.QuantityRaw)
		if err != nil {
			return fmt.Errorf("parse partial opening prefix quantity: %w", err)
		}
		total = total.Add(qty)
		if total.GreaterThan(cursor) {
			break
		}
		prefix = append(prefix, trade.fill)
		if total.Equal(cursor) {
			break
		}
	}
	if !total.Equal(cursor) {
		return errors.New("local partial fill cursor does not end on a complete venue fill")
	}
	prefixBatch := *batch
	prefixBatch.Fills = prefix
	state, err := spm.restoredTerminalBuyState(&prefixBatch)
	if err != nil {
		return err
	}
	if !floatsMatch(slot.PositionQty, state.netFloat) || !floatsMatch(slot.OrderFilledNotional, state.notionalFloat) ||
		!floatsMatch(slot.AvgBuyPrice, state.avgPriceFloat) || !floatsMatch(slot.BuyFee, state.quoteFeeFloat) ||
		!floatsMatch(slot.orderCommission, state.quoteFeeFloat) || !floatsMatch(slot.orderBaseFeeQty, state.baseFeeFloat) ||
		(slot.baseFeeUnfloored != (state.baseFeeFloat > 0)) || (state.quoteFeeFloat > 0 && !strings.EqualFold(slot.FeeAsset, state.quoteAsset)) {
		return errors.New("local partial opening economics do not match its venue fill prefix")
	}
	return nil
}

type restoredTerminalBuyState struct {
	status        string
	grossFloat    float64
	baseFeeFloat  float64
	netFloat      float64
	notionalFloat float64
	avgPriceFloat float64
	quoteFeeFloat float64
	quoteAsset    string
}

func (st restoredTerminalBuyState) matches(slot *InventorySlot) bool {
	if st.quoteFeeFloat > 0 && !strings.EqualFold(slot.FeeAsset, st.quoteAsset) {
		return false
	}
	return floatsMatch(slot.PositionQty, st.netFloat) && floatsMatch(slot.AvgBuyPrice, st.avgPriceFloat) &&
		floatsMatch(slot.BuyFee, st.quoteFeeFloat) && floatsMatch(slot.lastTerminalFill.Quantity, st.grossFloat) &&
		floatsMatch(slot.lastTerminalFill.Notional, st.notionalFloat) &&
		((slot.OrderStatus == OrderStatusNotPlaced) == (st.status == "FILLED"))
}

func floatsMatch(a, b float64) bool {
	if math.IsNaN(a) || math.IsNaN(b) || math.IsInf(a, 0) || math.IsInf(b, 0) {
		return false
	}
	return math.Abs(a-b) <= math.Max(1e-12, math.Max(math.Abs(a), math.Abs(b))*1e-12)
}

// restoredTerminalBuyState re-validates the exact batch economics from the
// venue's raw decimals. Only quote- or base-asset commissions are understood;
// any other fee asset keeps startup blocked rather than guessing a valuation.
func (spm *SuperPositionManager) restoredTerminalBuyState(batch *exchange.OrderFillBatch) (restoredTerminalBuyState, error) {
	status := strings.ToUpper(strings.TrimSpace(string(batch.TerminalStatus)))
	switch status {
	case "FILLED", "CANCELED", "CANCELLED", "EXPIRED":
	default:
		return restoredTerminalBuyState{}, fmt.Errorf("terminal fill recovery requires a terminal buy batch, got %q", status)
	}
	if status == "CANCELLED" {
		status = "CANCELED"
	}
	if spm.exchange == nil {
		return restoredTerminalBuyState{}, errors.New("terminal fill recovery requires exchange asset identity")
	}
	quote := strings.ToUpper(strings.TrimSpace(spm.exchange.GetQuoteAsset()))
	base := strings.ToUpper(strings.TrimSpace(spm.exchange.GetBaseAsset()))
	if quote == "" || base == "" {
		return restoredTerminalBuyState{}, errors.New("terminal fill recovery requires verified base and quote assets")
	}
	gross, baseFees, notional := decimal.Zero, decimal.Zero, decimal.Zero
	baseFeeValue, quoteFee := decimal.Zero, decimal.Zero
	for i, fill := range batch.Fills {
		if fill == nil {
			return restoredTerminalBuyState{}, fmt.Errorf("terminal fill recovery batch item %d is nil", i)
		}
		qty, err := decimal.NewFromString(fill.QuantityRaw)
		if err != nil || qty.Sign() <= 0 {
			return restoredTerminalBuyState{}, fmt.Errorf("terminal fill %d has an invalid exact quantity", i)
		}
		fee, err := decimal.NewFromString(fill.CommissionRaw)
		if err != nil || fee.Sign() < 0 {
			return restoredTerminalBuyState{}, fmt.Errorf("terminal fill %d has an invalid exact commission", i)
		}
		price, err := exactFillPrice(fill)
		if err != nil {
			return restoredTerminalBuyState{}, fmt.Errorf("terminal fill %d: %w", i, err)
		}
		switch strings.ToUpper(strings.TrimSpace(fill.CommissionAsset)) {
		case quote:
			quoteFee = quoteFee.Add(fee)
		case base:
			if fee.GreaterThan(qty) {
				return restoredTerminalBuyState{}, fmt.Errorf("terminal fill %d base commission exceeds quantity", i)
			}
			baseFees = baseFees.Add(fee)
			baseFeeValue = baseFeeValue.Add(fee.Mul(price))
		default:
			return restoredTerminalBuyState{}, fmt.Errorf("terminal fill %d uses unsupported commission asset %q", i, fill.CommissionAsset)
		}
		gross = gross.Add(qty)
		notional = notional.Add(qty.Mul(price))
	}
	net := gross.Sub(baseFees)
	if gross.Sign() <= 0 || net.Sign() <= 0 || notional.Sign() <= 0 {
		return restoredTerminalBuyState{}, errors.New("terminal fill batch has no positive net quantity")
	}
	// The slot realizes PnL against net BTC and charges fees separately.
	state := restoredTerminalBuyState{
		status:        status,
		grossFloat:    gross.InexactFloat64(),
		baseFeeFloat:  baseFees.InexactFloat64(),
		netFloat:      net.InexactFloat64(),
		notionalFloat: notional.InexactFloat64(),
		avgPriceFloat: notional.Sub(baseFeeValue).Div(net).InexactFloat64(),
		quoteFeeFloat: quoteFee.Add(baseFeeValue).InexactFloat64(),
		quoteAsset:    quote,
	}
	if !positiveFinite(state.grossFloat) || !positiveFinite(state.netFloat) || !positiveFinite(state.notionalFloat) ||
		!positiveFinite(state.avgPriceFloat) || !finiteGridValue(state.quoteFeeFloat) {
		return restoredTerminalBuyState{}, errors.New("terminal fill economics exceed supported scale")
	}
	return state, nil
}

func exactFillPrice(fill *exchange.OrderFill) (decimal.Decimal, error) {
	if raw := strings.TrimSpace(fill.PriceRaw); raw != "" {
		price, err := decimal.NewFromString(raw)
		if err != nil || price.Sign() <= 0 {
			return decimal.Zero, errors.New("invalid exact fill price")
		}
		return price, nil
	}
	if math.IsNaN(fill.Price) || math.IsInf(fill.Price, 0) || fill.Price <= 0 {
		return decimal.Zero, errors.New("invalid fill price")
	}
	return decimal.NewFromFloat(fill.Price), nil
}
