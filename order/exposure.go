package order

import (
	"context"
	"fmt"
	"strings"
	"time"

	"quantmesh/execution"
	"quantmesh/logger"
)

const ExposureLimitBlock = "exposure_limit_reduction"

// SetExposureBook must run before submissions start. A book is deliberately not
// auto-seeded: zero local orders cannot prove that a restarted owner is flat.
func (oe *ExchangeOrderExecutor) SetExposureBook(book *execution.ExposureBook) {
	oe.exposureBook = book
}

// RequireExposureBook makes missing admission accounting an opening failure.
// Configure it before the executor is published to runtime workers.
func (oe *ExchangeOrderExecutor) RequireExposureBook() {
	oe.exposureRequired = true
}

func (oe *ExchangeOrderExecutor) ExposureSnapshot() *execution.ExposureSnapshot {
	if oe.exposureBook == nil {
		return nil
	}
	oe.refreshExposureMark()
	snapshot := oe.exposureBook.Snapshot(time.Now())
	return &snapshot
}

// SetExposureMarkProvider is configured before runtime submissions, like the book.
func (oe *ExchangeOrderExecutor) SetExposureMarkProvider(provider func() (float64, time.Time)) {
	oe.exposureMarkProvider = provider
}

func (oe *ExchangeOrderExecutor) refreshExposureMark() {
	if oe.exposureBook != nil && oe.exposureMarkProvider != nil {
		price, at := oe.exposureMarkProvider()
		_ = oe.ObserveExposureMark(price, at) // readiness records a rejected quote
		oe.reconcileExposureLimitBlock()
	}
}

func (oe *ExchangeOrderExecutor) exposureRequest(req *OrderRequest) (execution.ExposureRequest, error) {
	opening := oe.isOpeningOrder(req)
	leg := "LONG"
	if (opening && req.Side == "SELL") || (!opening && req.Side == "BUY") {
		leg = "SHORT"
	}
	if explicit := strings.ToUpper(strings.TrimSpace(req.PositionSide)); explicit != "" && explicit != leg {
		return execution.ExposureRequest{}, fmt.Errorf("exposure side and inventory leg disagree")
	}
	group := strings.TrimSpace(req.StrategyName)
	if group == "" || (oe.putOpeningGroup != "" && req.StrategyType == "grid" && strings.HasPrefix(req.ExposureKey, "grid:")) {
		group = "grid"
	}
	if req.BotWideClose && (opening || req.StrategyName != "manual_close" || req.OrderSource != "liquidation") {
		return execution.ExposureRequest{}, fmt.Errorf("bot-wide inventory allocation requires an explicit managed close")
	}
	return execution.ExposureRequest{ID: req.ClientOrderID, Group: group, Lot: req.ExposureKey, Leg: leg, Opening: opening, Quantity: req.Quantity, Price: req.Price, BotWideClose: req.BotWideClose}, nil
}

func (oe *ExchangeOrderExecutor) SetExposureLimits(limits execution.ExposureLimits) error {
	if oe.exposureBook == nil {
		return fmt.Errorf("cannot apply exposure limits without an exposure book: %w", execution.ErrExposureUnverified)
	}
	if err := oe.exposureBook.SetLimits(limits); err != nil {
		return err
	}
	oe.reconcileExposureLimitBlock()
	return nil
}

func (oe *ExchangeOrderExecutor) ReconcileExposureGroup(group string, positions []execution.ExposurePosition) error {
	if oe.exposureBook == nil {
		return fmt.Errorf("cannot reconcile exposure without an exposure book: %w", execution.ErrExposureUnverified)
	}
	return oe.exposureBook.ReconcileGroupPositions(group, positions)
}

func (oe *ExchangeOrderExecutor) RefreshExposureRisk() {
	oe.reconcileExposureLimitBlock()
}

func (oe *ExchangeOrderExecutor) reconcileExposureLimitBlock() {
	oe.exposureLimitMu.Lock()
	defer oe.exposureLimitMu.Unlock()
	if oe.exposureBook == nil || oe.openingGate == nil {
		return
	}
	blocked, cancelOpenings := oe.exposureBook.OpeningRisk(time.Now())
	if !blocked {
		if oe.exposureCancellationPending {
			return
		}
		oe.openingGate.Unblock(ExposureLimitBlock)
		return
	}
	oe.openingGate.Block(ExposureLimitBlock)
	oe.openingGate.Block(ExposureLimitBlock)
	if cancelOpenings && !oe.exposureCancellationPending {
		oe.exposureCancellationPending = true
		go oe.cancelOpeningsForExposureRisk()
	}
}

func (oe *ExchangeOrderExecutor) cancelOpeningsForExposureRisk() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := oe.CancelOwnedOpeningOrders(ctx)
	if err != nil {
		logger.ErrorCtx(oe.logCtx(), "exposure limit reduction requires reconciliation; owned opening cancellation incomplete: %v", err)
	} else {
		oe.exposureLimitMu.Lock()
		oe.exposureCancellationPending = false
		oe.exposureLimitMu.Unlock()
	}
	oe.reconcileExposureLimitBlock()
}

func (oe *ExchangeOrderExecutor) ObserveExposureMark(price float64, at time.Time) error {
	if oe.exposureBook == nil {
		return nil
	}
	err := oe.exposureBook.ObserveMark(price, at, time.Now())
	oe.reconcileExposureLimitBlock()
	return err
}

func (oe *ExchangeOrderExecutor) InvalidateExposure(reason string) {
	if oe.exposureBook != nil {
		oe.exposureBook.RequireReconciliation(reason)
	}
}

func (oe *ExchangeOrderExecutor) observeExposureLocked(cid string, order *Order) error {
	if oe.exposureBook == nil || order == nil {
		return nil
	}
	return oe.exposureBook.Observe(cid, execution.ExposureUpdate{CumulativeQty: order.ExecutedQty, OrderQty: order.Quantity, Price: order.Price, Status: order.Status})
}

func (oe *ExchangeOrderExecutor) markExposureUnknownLocked(cid string) {
	if oe.exposureBook != nil {
		oe.exposureBook.MarkUnknown(cid)
	}
	if oe.openingGate != nil {
		oe.openingGate.Block("unknown_orders")
	}
}
