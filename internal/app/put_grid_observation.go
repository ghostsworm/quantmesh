package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"quantmesh/exchange"
	"quantmesh/execution"
	"quantmesh/order"
	"quantmesh/web"
)

const putAuditMaxVenueOrders = 500

// ObservePutGridAudit only reads the runtime book and account-level open
// orders. It never adopts a working order, applies a fill or calls Cancel.
func (br *BotRuntime) ObservePutGridAudit(ctx context.Context, groupID string) (web.PutGridAuditSnapshot, error) {
	out := web.PutGridAuditSnapshot{}
	if br == nil || br.Inner == nil {
		return out, errors.New("Put grid runtime unavailable")
	}
	rt := br.Inner
	if rt.SuperPositionManager == nil || rt.ExchangeExecutor == nil || rt.Exchange == nil {
		return out, errors.New("Put grid executor unavailable")
	}
	stable := func() bool {
		return !br.stopTransitionPending() && !rt.controllerStopCompleted.Load() && rt.shutdownCloseUnverifiedReason() == "" &&
			rt.SuperPositionManager.OpeningGate().HasBlock(execution.OptionProtectionOpeningSourcePrefix+groupID)
	}
	if !stable() {
		return out, errors.New("Put grid runtime is not under its dedicated opening hold")
	}
	scope := rt.capitalReleaseScope
	if scope.Bot != br.BotID || scope.Account == "" || scope.Account != rt.AccountScope || scope.Market != "spot" || scope.Exchange != rt.Exchange.GetName() ||
		rt.Exchange.GetBaseAsset() != "BTC" || rt.SuperPositionManager.GetDirection() != "LONG" {
		return out, errors.New("Put grid runtime owner is unverified")
	}
	reader, ok := rt.Exchange.(exchange.AccountOpenOrdersReader)
	if !ok {
		return out, errors.New("Put grid requires account-wide open-order observation")
	}
	orders, err := reader.GetAccountOpenOrders(ctx)
	if err != nil || orders == nil || len(orders) > putAuditMaxVenueOrders {
		return out, errors.New("grid account open-order snapshot unusable")
	}
	out.Scope = scope
	out.VenueOrders = len(orders)
	classified, err := classifyGridAuditOrders(rt.ExchangeExecutor, scope.Symbol, orders)
	if err != nil {
		return out, err
	}
	out.OwnedOpening = classified
	out.Unclassified = out.VenueOrders - classified
	out.OrdersVerified = true
	if len(orders) == 0 {
		balance, ok := rt.Exchange.(exchange.SpotInventoryBalanceReader)
		if !ok {
			return out, errors.New("Put audit requires exact venue base balance")
		}
		free, err := readUnencumberedSpotBalance(ctx, balance)
		if err != nil {
			return out, err
		}
		scale, _ := free.FloatPrec()
		out.WalletBTC = free.FloatString(scale)
	}
	out.Book = rt.ExchangeExecutor.ObserveLongGridExposure()
	if !stable() {
		return web.PutGridAuditSnapshot{}, errors.New("Put grid runtime changed during observation")
	}
	return out, ctx.Err()
}

type gridAuditIntentReader interface {
	OwnedIntentClientOrderID(string) (string, bool)
	ReadOwnedIntentSnapshot(int64, string) (order.OwnedIntentSnapshot, error)
}

func classifyGridAuditOrders(reader gridAuditIntentReader, symbol string, orders []*exchange.Order) (int, error) {
	owned := 0
	seen := make(map[int64]bool, len(orders))
	for _, o := range orders {
		if o == nil || o.OrderID <= 0 || o.Symbol == "" || seen[o.OrderID] {
			return 0, errors.New("missing or duplicate order identity in grid observation")
		}
		seen[o.OrderID] = true
		if o.Symbol != symbol || o.Side != exchange.SideBuy || o.ClientOrderID == "" {
			continue
		}
		cid, ok := reader.OwnedIntentClientOrderID(o.ClientOrderID)
		if !ok {
			continue
		}
		intent, err := reader.ReadOwnedIntentSnapshot(o.OrderID, cid)
		if err != nil || !intent.Opening || intent.Unknown || intent.Settled || intent.Rejected || intent.Terminal || intent.LedgerPending || intent.StrategyType != "grid" ||
			intent.Symbol != symbol || intent.Side != "BUY" || intent.RequestedQuantity != o.Quantity || intent.ExecutedQuantity != o.ExecutedQty {
			continue
		}
		switch o.Status {
		case exchange.OrderStatusNew, exchange.OrderStatusPartiallyFilled:
			owned++
		default:
			return 0, fmt.Errorf("unsupported venue order state in grid observation")
		}
	}
	return owned, nil
}

// ObservePutGridRuntimeStatus reads only local in-memory runtime state for a
// protection group status view. It never calls exchange APIs or modifies state.
func (br *BotRuntime) ObservePutGridRuntimeStatus(groupID string) web.PutGridRuntimeStatus {
	out := web.PutGridRuntimeStatus{
		OpeningBlocked: true,
		BlockSources:   []string{},
	}
	if br == nil {
		return out
	}
	out.BotID = br.BotID
	rt := br.Inner
	if rt == nil || br.stopTransitionPending() || rt.controllerStopCompleted.Load() || rt.shutdownCloseUnverifiedReason() != "" {
		return out
	}
	if rt.SuperPositionManager == nil || rt.ExchangeExecutor == nil || rt.Exchange == nil {
		return out
	}
	scope := rt.capitalReleaseScope
	out.Scope = scope
	out.ScopeVerified = scope.Bot == br.BotID && scope.Account != "" && scope.Account == rt.AccountScope &&
		scope.Market == "spot" && strings.EqualFold(rt.Exchange.GetBaseAsset(), "BTC") &&
		rt.SuperPositionManager.GetDirection() == "LONG"
	gate := rt.SuperPositionManager.OpeningGate()
	source := execution.OptionProtectionOpeningSourcePrefix + groupID
	out.OpeningBlocked = gate.Blocked()
	out.PutHoldActive = gate.HasBlock(source)
	if sources := gate.Sources(); len(sources) > 0 {
		out.BlockSources = sources
	}
	out.Book = rt.ExchangeExecutor.ObserveLongGridExposure()
	if rt.putAuthorityRuntime != nil && rt.putAuthorityRuntime.source == source {
		worker := rt.putAuthorityRuntime.snapshot(time.Now().UTC())
		out.AuthorityWorker = &worker
	}
	if br.stopTransitionPending() || rt.controllerStopCompleted.Load() || rt.shutdownCloseUnverifiedReason() != "" {
		out.ScopeVerified = false
		out.OpeningBlocked = true
	}
	return out
}
