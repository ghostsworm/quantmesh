package position

import (
	"context"
	"fmt"
	"strings"

	"quantmesh/config"
	"quantmesh/execution"
)

// UsesOwnedSpotInventoryRecovery selects the strict opt-in. It does not
// authorize a wallet-balance import or modify inventory.
func (spm *SuperPositionManager) UsesOwnedSpotInventoryRecovery() bool {
	return spm != nil && config.IsOwnedSpotInventoryPolicy(spm.config.Trading.SpotInventoryPolicy)
}

func (spm *SuperPositionManager) CancelsOwnedSpotOpeningsOnStartup() bool {
	return spm != nil && config.NormalizeSpotInventoryPolicy(spm.config.Trading.SpotInventoryPolicy) == config.SpotInventoryPolicyRestoreOwnedCancelOpenings
}

// OwnedSpotRecoveryLots reads only restored, untouched grid lots. An exact
// exchange/intent/fee proof is still required before using these quantities.
func (spm *SuperPositionManager) OwnedSpotRecoveryLots(ctx context.Context) ([]execution.ExposurePosition, error) {
	if !spm.gridRuntimeStateRestored.Load() {
		return nil, nil // no owner inventory; a non-empty wallet will fail reconciliation
	}
	var positions []execution.ExposurePosition
	var proofErr error
	spm.slots.Range(func(key, raw any) bool {
		price, ok := key.(float64)
		slot, slotOK := raw.(*InventorySlot)
		if !ok || !finiteGridValue(price) || price <= 0 || !slotOK || slot == nil {
			proofErr = fmt.Errorf("invalid restored spot slot identity")
			return false
		}
		if proofErr = lockGridFlatnessSlot(ctx, slot); proofErr != nil {
			return false
		}
		defer slot.mu.RUnlock()
		if gridSlotIsVerifiedEmpty(slot) {
			return true
		}
		if slot.PositionStatus != PositionStatusFilled || !positiveFinite(slot.PositionQty) || slot.SlotStatus != SlotStatusFree ||
			slot.OrderID != 0 || slot.ClientOID != "" || slot.OrderFilledQty != 0 || slot.OrderFilledNotional != 0 ||
			(slot.OrderStatus != OrderStatusNotPlaced && slot.OrderStatus != OrderStatusCanceled) ||
			(slot.PositionLeg != PositionLegNone && slot.PositionLeg != PositionLegLong) ||
			(slot.StrategyType != "" && slot.StrategyType != "grid") || (slot.StrategyName != "" && slot.StrategyName != "grid") ||
			slot.PositionEntryOrderID <= 0 || slot.PositionEntryOrderAmbiguous || strings.TrimSpace(slot.lastFilledClientOID) == "" || !positiveFinite(slot.lastTerminalFill.Quantity) ||
			slot.CostBasisUnverified || !positiveFinite(slot.AvgBuyPrice) || !finiteGridValue(slot.BuyFee) || slot.BuyFee < 0 ||
			(slot.BuyFee > 0 && (spm.feeQuoteAsset() == "" || !strings.EqualFold(slot.FeeAsset, spm.feeQuoteAsset()))) ||
			slot.orderFeeIncomplete || slot.feeValuationUnknown || slot.pendingFeeSupplementCount != 0 ||
			!slot.feeSupplementUntil.IsZero() || slot.baseFeeUnfloored || slot.baseFeeReconciliationRequired {
			proofErr = fmt.Errorf("restored spot slot is not an idle, fee-verified grid lot")
			return false
		}
		positions = append(positions, execution.ExposurePosition{
			Key: gridExposureKey(price, PositionLegLong), Group: "grid", Leg: PositionLegLong,
			Quantity: slot.PositionQty, EntryOrderID: slot.PositionEntryOrderID, EntryClientOrderID: slot.lastFilledClientOID,
			EntryExecutedQty: slot.lastTerminalFill.Quantity,
		})
		return true
	})
	if proofErr != nil {
		return nil, proofErr
	}
	return positions, ctx.Err()
}
