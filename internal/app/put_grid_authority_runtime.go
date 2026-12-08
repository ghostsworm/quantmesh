package app

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"quantmesh/config"
	"quantmesh/exchange"
	"quantmesh/execution"
	"quantmesh/logger"
	"quantmesh/option/shadow"
	"quantmesh/order"
	"quantmesh/storage"
	"quantmesh/web"
)

const (
	putAuthorityCaptureTimeout = 22 * time.Second
	putAuthorityCancelTimeout  = 15 * time.Second
	putAuthorityRetryDelay     = 5 * time.Second
	putAuthorityMaxSatoshis    = 1_000_000_000_000
	putAuthoritySatoshisPerBTC = 100_000_000
)

type putAuthorityDiagnostics struct {
	state            string
	reasonCode       string
	lastTransitionAt *time.Time
	lastRefreshAt    *time.Time
	lastSuccessAt    *time.Time
	lastLease        *storage.PutGridAuthorityLease
}

type gridPutAuthorityRuntime struct {
	gate       *execution.OpeningGate
	source     string
	leaseMu    sync.Mutex
	admitUntil atomic.Pointer[time.Time]
	diagMu     sync.RWMutex
	diag       putAuthorityDiagnostics
	refresh    func(context.Context) (storage.PutGridAuthorityLease, error)
	cancel     func(context.Context) error
}

func configureGridPutAuthorityRuntime(cfg *config.Config, source string, gate *execution.OpeningGate, executor *order.ExchangeOrderExecutor,
	venue exchange.IExchange, backend runtimeIntentBackend, scope execution.IntentScope) (*gridPutAuthorityRuntime, error) {
	if source == "" || cfg == nil {
		return nil, nil
	}
	for _, group := range cfg.OptionProtectionGroups {
		if group.Mode != config.OptionProtectionVerifiedGrid || source != execution.OptionProtectionOpeningSourcePrefix+group.ID {
			continue
		}
		if os.Getenv("QUANTMESH_ENABLE_VERIFIED_PUT_GRID") != "1" {
			return nil, fmt.Errorf("verified_grid requires explicit process authorization")
		}
		store, hasStore := backend.(*storage.SQLStorage)
		orders, hasOrders := venue.(exchange.AccountOpenOrdersReader)
		wallet, hasWallet := venue.(exchange.SpotInventoryBalanceReader)
		if !hasStore || store == nil || !hasOrders || !hasWallet || gate == nil || executor == nil || len(group.BotIDs) != 1 ||
			venue.GetBaseAsset() != spotRecoveryBase || scope.Bot != group.BotIDs[0] || scope.Exchange != "Binance Spot" || scope.Market != "spot" {
			return nil, fmt.Errorf("verified_grid requires a scoped Binance spot wallet and primary SQL storage")
		}
		credentials := shadow.DeribitReadCredentials{ExpectedAccountID: group.OptionAccount.SubaccountID,
			ClientID: os.Getenv("PUTSHADOW_DERIBIT_READ_CLIENT_ID"), ClientSecret: os.Getenv("PUTSHADOW_DERIBIT_READ_CLIENT_SECRET")}
		if credentials.ClientID == "" || credentials.ClientSecret == "" {
			return nil, fmt.Errorf("verified_grid requires configured Deribit read-only credentials")
		}
		runtime := &gridPutAuthorityRuntime{gate: gate, source: source, cancel: executor.CancelOwnedOpeningOrders}
		runtime.refresh = func(ctx context.Context) (storage.PutGridAuthorityLease, error) {
			return captureRuntimePutAuthority(ctx, executor, store, scope, group, orders, wallet, func(ctx context.Context) (shadow.PutVenueEvidence, error) {
				return shadow.ObserveMainnetPutCoverage(ctx, group, credentials)
			})
		}
		gate.ConstrainAdmission(runtime.allowsOpenings)
		return runtime, nil
	}
	return nil, nil
}

func (r *gridPutAuthorityRuntime) allowsOpenings() bool {
	deadline := r.admitUntil.Load()
	return deadline != nil && time.Now().Before(*deadline)
}

func (r *gridPutAuthorityRuntime) hold() {
	r.holdWithReason("holding", "startup_hold")
}

func (r *gridPutAuthorityRuntime) holdWithReason(state, reason string) {
	r.leaseMu.Lock()
	defer r.leaseMu.Unlock()
	r.admitUntil.Store(nil)
	r.gate.Block(r.source)
	r.setState(state, reason)
}

func (r *gridPutAuthorityRuntime) setState(state, reason string) {
	now := time.Now().UTC()
	r.diagMu.Lock()
	defer r.diagMu.Unlock()
	if r.diag.state != state || r.diag.reasonCode != reason || r.diag.lastTransitionAt == nil {
		r.diag.lastTransitionAt = &now
	}
	r.diag.state = state
	r.diag.reasonCode = reason
}

func (r *gridPutAuthorityRuntime) recordRefreshFailure(state, reason string) {
	now := time.Now().UTC()
	r.diagMu.Lock()
	defer r.diagMu.Unlock()
	if r.diag.state != state || r.diag.reasonCode != reason || r.diag.lastTransitionAt == nil {
		r.diag.lastTransitionAt = &now
	}
	r.diag.state = state
	r.diag.reasonCode = reason
	r.diag.lastRefreshAt = &now
}

func (r *gridPutAuthorityRuntime) recordLeaseOutcome(state, reason string, lease storage.PutGridAuthorityLease) {
	now := time.Now().UTC()
	copied := lease
	r.diagMu.Lock()
	defer r.diagMu.Unlock()
	if r.diag.state != state || r.diag.reasonCode != reason || r.diag.lastTransitionAt == nil {
		r.diag.lastTransitionAt = &now
	}
	r.diag.state = state
	r.diag.reasonCode = reason
	r.diag.lastRefreshAt = &now
	r.diag.lastSuccessAt = &now
	r.diag.lastLease = &copied
}

func (r *gridPutAuthorityRuntime) snapshot(now time.Time) web.PutGridAuthorityWorkerStatus {
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	admit := r.admitUntil.Load()
	r.diagMu.RLock()
	d := r.diag
	r.diagMu.RUnlock()

	out := web.PutGridAuthorityWorkerStatus{
		Active:     true,
		State:      d.state,
		ReasonCode: d.reasonCode,
	}
	if out.State == "" {
		out.State = "holding"
		if out.ReasonCode == "" {
			out.ReasonCode = "startup_hold"
		}
	}
	if admit != nil {
		t := admit.UTC()
		out.AdmitUntil = &t
		if out.State == "admitting" && !now.Before(t) {
			out.State = "holding"
			out.ReasonCode = "lease_expired"
		}
	}
	if d.lastTransitionAt != nil {
		t := d.lastTransitionAt.UTC()
		out.LastTransitionAt = &t
	}
	if d.lastRefreshAt != nil {
		t := d.lastRefreshAt.UTC()
		out.LastRefreshAt = &t
	}
	if d.lastSuccessAt != nil {
		t := d.lastSuccessAt.UTC()
		out.LastSuccessAt = &t
	}
	if d.lastLease != nil {
		out.EvidenceRevision = d.lastLease.Revision
		out.AvailableSat = d.lastLease.AvailableSat
		out.CoveredSat = d.lastLease.CoveredSat
		out.GridUpperSat = d.lastLease.GridUpperSat
		out.RequiredCoveredSat = d.lastLease.RequiredCoveredSat
		out.ShortfallSat = d.lastLease.ShortfallSat
	}
	return out
}

func (r *gridPutAuthorityRuntime) openForLease(ctx context.Context, lease storage.PutGridAuthorityLease) bool {
	r.leaseMu.Lock()
	defer r.leaseMu.Unlock()
	if lease.Revision <= 0 || lease.AvailableSat <= 0 || !time.Now().Before(lease.AdmitUntil) || ctx.Err() != nil || r.gate.HasBlock(order.RuntimeShutdownBlock) {
		return false
	}
	deadline := lease.AdmitUntil
	r.admitUntil.Store(&deadline)
	r.gate.Unblock(r.source)
	r.recordLeaseOutcome("admitting", "", lease)
	return true
}

func (r *gridPutAuthorityRuntime) start(parent context.Context) func(context.Context) error {
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer r.holdWithReason("stopping", "runtime_shutdown")
		if err := r.run(ctx); err != nil && ctx.Err() == nil {
			logger.ErrorCtx(ctx, "Put 网格额度运行停止，开仓保持封锁: %v", err)
		}
	}()
	return func(stopCtx context.Context) error {
		cancel()
		r.holdWithReason("stopping", "runtime_shutdown")
		select {
		case <-done:
			return nil
		case <-stopCtx.Done():
			return fmt.Errorf("wait for Put authority worker shutdown: %w", stopCtx.Err())
		}
	}
}

func (r *gridPutAuthorityRuntime) run(ctx context.Context) error {
	// Keep the same hold through initial proof, residual cancellation and each
	// subsequent proof. Each successful publication is a distinct lease.
	r.holdWithReason("holding", "startup_hold")
	for ctx.Err() == nil && !r.gate.HasBlock(order.RuntimeShutdownBlock) {
		r.setState("cancelling_openings", "verifying_openings_cancelled")
		cctx, cancel := context.WithTimeout(ctx, putAuthorityCancelTimeout)
		cancelErr := r.cancel(cctx)
		cancel()
		if ctx.Err() != nil || r.gate.HasBlock(order.RuntimeShutdownBlock) {
			break
		}
		if cancelErr == nil {
			r.setState("refreshing", "refreshing_put_authority")
			proofCtx, cancel := context.WithTimeout(ctx, putAuthorityCaptureTimeout)
			lease, err := r.refresh(proofCtx)
			cancel()
			if err == nil {
				if r.openForLease(ctx, lease) {
					waitForPutAuthority(ctx, time.Until(lease.AdmitUntil))
					r.holdWithReason("holding", "lease_expired")
					continue
				}
				state, reason := classifyUnopenedPutLease(ctx, r.gate, lease)
				r.recordLeaseOutcome(state, reason, lease)
				if lease.Revision > 0 && lease.AvailableSat <= 0 && time.Now().Before(lease.AdmitUntil) {
					waitForPutAuthority(ctx, time.Until(lease.AdmitUntil))
					continue
				}
			} else {
				r.recordRefreshFailure("blocked", "authority_refresh_failed")
				if ctx.Err() == nil {
					logger.DebugCtx(ctx, "Put 网格额度尚未可用: %v", err)
				}
			}
		} else {
			r.recordRefreshFailure("blocked", "cancel_openings_unverified")
			logger.WarnCtx(ctx, "Put 额度封锁后开仓委托未核实终止: %v", cancelErr)
		}
		waitForPutAuthority(ctx, putAuthorityRetryDelay)
	}
	return ctx.Err()
}

func classifyUnopenedPutLease(ctx context.Context, gate *execution.OpeningGate, lease storage.PutGridAuthorityLease) (string, string) {
	if ctx.Err() != nil || (gate != nil && gate.HasBlock(order.RuntimeShutdownBlock)) {
		return "stopping", "runtime_shutdown"
	}
	if lease.ShortfallSat > 0 {
		return "insufficient_coverage", "insufficient_put_coverage"
	}
	if lease.AvailableSat <= 0 {
		return "blocked", "exposure_limit_reached"
	}
	return "blocked", "lease_expired"
}

func waitForPutAuthority(ctx context.Context, delay time.Duration) {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

func captureRuntimePutAuthority(ctx context.Context, executor *order.ExchangeOrderExecutor, store *storage.SQLStorage,
	scope execution.IntentScope, group config.OptionProtectionGroup, orders exchange.AccountOpenOrdersReader, wallet exchange.SpotInventoryBalanceReader,
	observe func(context.Context) (shadow.PutVenueEvidence, error)) (storage.PutGridAuthorityLease, error) {
	snapshotCtx, release, err := executor.BeginPositionSnapshot(ctx)
	if err != nil {
		return storage.PutGridAuthorityLease{}, err
	}
	defer release()
	fence, err := store.CapturePutGridPublicationFence(snapshotCtx, scope)
	if err != nil {
		return storage.PutGridAuthorityLease{}, err
	}
	read := func() (int64, time.Time, error) {
		if err := requireEmptySpotWalletOrders(snapshotCtx, orders); err != nil {
			return 0, time.Time{}, err
		}
		free, err := readUnencumberedSpotBalance(snapshotCtx, wallet)
		if err != nil {
			return 0, time.Time{}, err
		}
		return confirmedPutGridSatoshis(executor.ObserveLongGridExposure(), free)
	}
	before, _, err := read()
	if err != nil {
		return storage.PutGridAuthorityLease{}, err
	}
	puts, err := observe(snapshotCtx)
	if err != nil {
		return storage.PutGridAuthorityLease{}, err
	}
	after, at, err := read()
	if err != nil {
		return storage.PutGridAuthorityLease{}, err
	}
	if before != after || snapshotCtx.Err() != nil {
		return storage.PutGridAuthorityLease{}, execution.ErrPutOpeningUnverified
	}
	return store.PublishPutGridAuthority(snapshotCtx, fence, group, puts, at, after)
}

func confirmedPutGridSatoshis(book *execution.GridExposureEvidence, wallet *big.Rat) (int64, time.Time, error) {
	if book == nil || !book.BookReady || book.PendingCount != 0 || book.UnknownCount != 0 || book.ObservedAt.IsZero() {
		return 0, time.Time{}, execution.ErrPutOpeningUnverified
	}
	gross, grossOK := spotRecoveryDecimal(book.GrossQuantity)
	pending, pendingOK := spotRecoveryDecimal(book.PendingQuantity)
	if wallet == nil || !grossOK || !pendingOK || pending.Sign() != 0 || gross.Cmp(wallet) != 0 {
		return 0, time.Time{}, execution.ErrPutOpeningUnverified
	}
	satoshis := new(big.Rat).Mul(gross, big.NewRat(putAuthoritySatoshisPerBTC, 1))
	if !satoshis.IsInt() || !satoshis.Num().IsInt64() || satoshis.Num().Int64() > putAuthorityMaxSatoshis {
		return 0, time.Time{}, execution.ErrPutOpeningUnverified
	}
	return satoshis.Num().Int64(), book.ObservedAt, nil
}
