package app

import (
	"strings"

	"quantmesh/web"
)

// ObservePutShadowGrid samples the startup-bound owner's book without using
// position status, executor reconciliation or the order submission path.
func (br *BotRuntime) ObservePutShadowGrid() web.PutShadowGridEvidence {
	out := web.PutShadowGridEvidence{BotID: br.BotID, ReasonCode: "grid_owner_unverified"}
	rt := br.Inner
	if rt == nil || br.stopTransitionPending() || rt.controllerStopCompleted.Load() || rt.shutdownCloseUnverifiedReason() != "" {
		return out
	}
	scope := rt.capitalReleaseScope
	if scope.Bot != br.BotID || scope.Account == "" || scope.Account != rt.AccountScope {
		return out
	}
	out.AccountID = scope.Account
	if scope.Market != "spot" || rt.SuperPositionManager == nil || rt.Exchange == nil || !strings.EqualFold(rt.Exchange.GetBaseAsset(), "BTC") || rt.SuperPositionManager.GetDirection() != "LONG" {
		out.ReasonCode = "unsupported_grid_scope"
		return out
	}
	out.Book = rt.ExchangeExecutor.ObserveLongGridExposure()
	if br.stopTransitionPending() || rt.controllerStopCompleted.Load() || rt.shutdownCloseUnverifiedReason() != "" {
		out.Book = nil
		return out
	}
	out.ReasonCode = "grid_book_unverified"
	if out.Book != nil && out.Book.BookReady {
		out.ReasonCode = "net_inventory_unverified"
	}
	return out
}
