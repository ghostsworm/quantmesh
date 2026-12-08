package web

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"quantmesh/config"
	"quantmesh/execution"
	"quantmesh/storage"
)

const putGridStatusQueryTimeout = 5 * time.Second

// PutGridAuthorityWorkerStatus captures the latest in-memory state of the
// verified_grid Put authority worker without issuing any venue requests.
type PutGridAuthorityWorkerStatus struct {
	Active             bool       `json:"active"`
	State              string     `json:"state"`
	ReasonCode         string     `json:"reason_code,omitempty"`
	AdmitUntil         *time.Time `json:"admit_until,omitempty"`
	LastTransitionAt   *time.Time `json:"last_transition_at,omitempty"`
	LastRefreshAt      *time.Time `json:"last_refresh_at,omitempty"`
	LastSuccessAt      *time.Time `json:"last_success_at,omitempty"`
	EvidenceRevision   int64      `json:"evidence_revision,omitempty"`
	AvailableSat       int64      `json:"available_sat,omitempty"`
	CoveredSat         int64      `json:"covered_sat,omitempty"`
	GridUpperSat       int64      `json:"grid_upper_sat,omitempty"`
	RequiredCoveredSat int64      `json:"required_covered_sat,omitempty"`
	ShortfallSat       int64      `json:"shortfall_sat,omitempty"`
}

// PutGridRuntimeStatus is a purely in-memory, side-effect-free snapshot of a
// running Bot's Put opening gate, exposure book and authority worker state.
type PutGridRuntimeStatus struct {
	BotID           string                          `json:"bot_id"`
	Scope           execution.IntentScope           `json:"-"`
	ScopeVerified   bool                            `json:"scope_verified"`
	OpeningBlocked  bool                            `json:"opening_blocked"`
	PutHoldActive   bool                            `json:"put_hold_active"`
	BlockSources    []string                        `json:"block_sources"`
	Book            *execution.GridExposureEvidence `json:"book,omitempty"`
	AuthorityWorker *PutGridAuthorityWorkerStatus   `json:"authority_worker,omitempty"`
}

type putGridRuntimeStatusObserver interface {
	ObservePutGridRuntimeStatus(groupID string) PutGridRuntimeStatus
}

type putGridStatusStore interface {
	ReadPutGridOpeningStatus(ctx context.Context, scopeKey, groupID string, now time.Time) (storage.PutGridOpeningStatus, error)
	ReadPutProtectionBudgetStatus(ctx context.Context, groupID string, rollingWindowSec int64, now time.Time) (storage.PutProtectionBudgetStatus, error)
}

type putGridGroupSummary struct {
	ID                   string   `json:"id"`
	Mode                 string   `json:"mode"`
	GridOpeningGate      string   `json:"grid_opening_gate,omitempty"`
	BotIDs               []string `json:"bot_ids"`
	PolicyFingerprint    string   `json:"policy_fingerprint,omitempty"`
	OptionVenue          string   `json:"option_venue"`
	OptionEnvironment    string   `json:"option_environment"`
	SubaccountID         int64    `json:"subaccount_id"`
	ContractFamily       string   `json:"contract_family"`
	MinCoveragePPM       int64    `json:"min_coverage_ppm"`
	TargetCoveragePPM    int64    `json:"target_coverage_ppm"`
	MaxExposureSat       int64    `json:"max_exposure_sat"`
	MaxOrderUSDCMicros   int64    `json:"max_order_usdc_micros"`
	MaxCycleUSDCMicros   int64    `json:"max_cycle_usdc_micros"`
	MaxRollingUSDCMicros int64    `json:"max_rolling_usdc_micros"`
	RollingWindowSec     int64    `json:"rolling_window_seconds"`
}

type putGridMemberStatus struct {
	BotID               string                            `json:"bot_id"`
	Exchange            string                            `json:"exchange,omitempty"`
	Symbol              string                            `json:"symbol,omitempty"`
	MarketType          string                            `json:"market_type,omitempty"`
	SpotInventoryPolicy string                            `json:"spot_inventory_policy,omitempty"`
	BotRunning          bool                              `json:"bot_running"`
	LiveOpeningAllowed  bool                              `json:"live_opening_allowed"`
	ReasonCode          string                            `json:"reason_code"`
	Runtime             *PutGridRuntimeStatus             `json:"runtime,omitempty"`
	Authority           *storage.PutGridAuthorityRecord   `json:"authority,omitempty"`
	Reservations        storage.PutGridReservationSummary `json:"reservations"`
	LatestObservation   *storage.PutGridObservationRecord `json:"latest_observation,omitempty"`
}

type putGridGroupStatusResponse struct {
	Group              putGridGroupSummary                `json:"group"`
	ObservedAt         time.Time                          `json:"observed_at"`
	LiveOpeningAllowed bool                               `json:"live_opening_allowed"`
	ReasonCode         string                             `json:"reason_code"`
	Budget             *storage.PutProtectionBudgetStatus `json:"budget,omitempty"`
	Members            []putGridMemberStatus              `json:"members"`
}

func getOptionProtectionGroupStatus(c *gin.Context) {
	if !protectGroupsAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "admin_session_required"})
		return
	}
	cfg, err := GetLatestConfig()
	if err != nil || cfg == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "config_unavailable"})
		return
	}
	group, found := findOptionProtectionGroup(cfg, c.Param("id"))
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "option_protection_group_not_found"})
		return
	}
	var statusStore putGridStatusStore
	if ss, ok := primaryStorageForAppConfig.(*storage.SQLStorage); ok && ss != nil {
		statusStore = ss
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), putGridStatusQueryTimeout)
	defer cancel()
	lookup := func(botID string) (putGridRuntimeStatusObserver, bool) {
		if botExtendedProvider == nil {
			return nil, false
		}
		bot, ok := botExtendedProvider.GetBot(botID)
		if !ok {
			return nil, false
		}
		obs, ok := bot.(putGridRuntimeStatusObserver)
		return obs, ok
	}
	resp := buildOptionProtectionGroupStatus(ctx, cfg, group, statusStore, lookup, time.Now)
	c.JSON(http.StatusOK, resp)
}

func findOptionProtectionGroup(cfg *config.Config, id string) (config.OptionProtectionGroup, bool) {
	if cfg != nil && id != "" {
		for _, g := range cfg.OptionProtectionGroups {
			if g.ID == id {
				return g, true
			}
		}
	}
	return config.OptionProtectionGroup{}, false
}

func buildOptionProtectionGroupStatus(
	ctx context.Context,
	cfg *config.Config,
	group config.OptionProtectionGroup,
	store putGridStatusStore,
	lookup func(botID string) (putGridRuntimeStatusObserver, bool),
	nowFn func() time.Time,
) putGridGroupStatusResponse {
	now := nowFn().UTC()
	fingerprint, _ := config.OptionProtectionFingerprint(group)
	botIDs := append([]string(nil), group.BotIDs...)
	resp := putGridGroupStatusResponse{
		Group: putGridGroupSummary{
			ID:                   group.ID,
			Mode:                 group.Mode,
			GridOpeningGate:      group.GridOpeningGate,
			BotIDs:               botIDs,
			PolicyFingerprint:    fingerprint,
			OptionVenue:          group.OptionAccount.Venue,
			OptionEnvironment:    group.OptionAccount.Environment,
			SubaccountID:         group.OptionAccount.SubaccountID,
			ContractFamily:       group.OptionAccount.ContractFamily,
			MinCoveragePPM:       group.Risk.MinCoveragePPM,
			TargetCoveragePPM:    group.Risk.TargetCoveragePPM,
			MaxExposureSat:       group.Risk.MaxExposureSat,
			MaxOrderUSDCMicros:   group.Budget.MaxOrderUSDCMicros,
			MaxCycleUSDCMicros:   group.Budget.MaxCycleUSDCMicros,
			MaxRollingUSDCMicros: group.Budget.MaxRollingUSDCMicros,
			RollingWindowSec:     group.Budget.RollingWindowSec,
		},
		ObservedAt: now,
		Members:    make([]putGridMemberStatus, 0, len(group.BotIDs)),
	}
	if store != nil && group.Budget.RollingWindowSec > 0 {
		if budgetStatus, err := store.ReadPutProtectionBudgetStatus(ctx, group.ID, group.Budget.RollingWindowSec, now); err == nil {
			resp.Budget = &budgetStatus
		}
	}

	botsByID := make(map[string]config.BotConfig, len(cfg.Bots))
	for _, b := range cfg.Bots {
		botsByID[config.BotIDOrGenerate(b)] = b
	}

	for _, botID := range group.BotIDs {
		member := putGridMemberStatus{BotID: botID}
		botCfg, hasCfg := botsByID[botID]
		var expectedScope execution.IntentScope
		var scopeKey string
		if hasCfg {
			member.Exchange = botCfg.Exchange
			member.Symbol = botCfg.Symbol
			member.MarketType = botCfg.GetMarketType()
			member.SpotInventoryPolicy = config.NormalizeSpotInventoryPolicy(botCfg.SpotInventoryPolicy)
			if strings.EqualFold(botCfg.Exchange, "binance") && botCfg.GetMarketType() == "spot" {
				expectedScope = execution.IntentScope{
					Account:  config.AccountScopeID(botCfg.Exchange, cfg.Exchanges[botCfg.Exchange]),
					Exchange: "Binance Spot",
					Market:   "spot",
					Symbol:   botCfg.Symbol,
					Bot:      botID,
				}
				if key, err := expectedScope.Key(); err == nil {
					scopeKey = key
				}
			}
		}

		var sqlErr error
		if store != nil && scopeKey != "" {
			sqlStatus, err := store.ReadPutGridOpeningStatus(ctx, scopeKey, group.ID, now)
			if err != nil {
				sqlErr = err
			} else {
				member.Authority = sqlStatus.Authority
				member.Reservations = sqlStatus.Reservations
				member.LatestObservation = sqlStatus.LatestObservation
			}
		}

		if lookup != nil {
			if observer, running := lookup(botID); running && observer != nil {
				rtStatus := observer.ObservePutGridRuntimeStatus(group.ID)
				if rtStatus.BlockSources == nil {
					rtStatus.BlockSources = []string{}
				}
				if expectedScope.Bot != "" && rtStatus.Scope != expectedScope {
					rtStatus.ScopeVerified = false
				}
				member.BotRunning = true
				member.Runtime = &rtStatus
			}
		}

		member.LiveOpeningAllowed, member.ReasonCode = evaluatePutMemberStatus(group, member, store != nil, sqlErr, now)
		resp.Members = append(resp.Members, member)
	}

	resp.LiveOpeningAllowed, resp.ReasonCode = evaluatePutGroupStatus(group, resp.Members)
	return resp
}

func evaluatePutMemberStatus(group config.OptionProtectionGroup, m putGridMemberStatus, hasStore bool, sqlErr error, now time.Time) (bool, string) {
	switch group.Mode {
	case config.OptionProtectionPaper:
		return false, "paper_mode_offline"
	case config.OptionProtectionShadow:
		if group.GridOpeningGate == config.OptionProtectionHoldUnverified {
			return false, "shadow_mode_hold_only"
		}
		return false, "shadow_mode_unarmed"
	case config.OptionProtectionVerifiedGrid:
	default:
		return false, "unsupported_protection_mode"
	}

	if len(group.BotIDs) != 1 {
		return false, "unsupported_group_cardinality"
	}
	if !hasStore {
		return false, "storage_unavailable"
	}
	if sqlErr != nil {
		return false, "storage_read_failed"
	}
	if !m.BotRunning || m.Runtime == nil {
		return false, "bot_not_running"
	}
	if !m.Runtime.ScopeVerified {
		return false, "runtime_scope_unverified"
	}
	worker := m.Runtime.AuthorityWorker
	if worker == nil || !worker.Active {
		return false, "authority_worker_unavailable"
	}
	if m.Runtime.OpeningBlocked || m.Runtime.PutHoldActive {
		if worker.ReasonCode != "" {
			return false, worker.ReasonCode
		}
		return false, "opening_gate_blocked"
	}
	if worker.AdmitUntil == nil || !now.Before(*worker.AdmitUntil) {
		return false, "lease_expired"
	}
	if m.Authority == nil || !m.Authority.Active {
		return false, "authority_missing_or_expired"
	}
	if m.Authority.EvidenceRevision != worker.EvidenceRevision {
		return false, "authority_revision_mismatch"
	}
	if m.Authority.AvailableSat <= 0 {
		if worker.ShortfallSat > 0 {
			return false, "insufficient_put_coverage"
		}
		return false, "authority_capacity_exhausted"
	}
	return true, "verified_grid_admitting"
}

func evaluatePutGroupStatus(group config.OptionProtectionGroup, members []putGridMemberStatus) (bool, string) {
	if len(members) == 0 {
		return false, "no_configured_members"
	}
	if group.Mode != config.OptionProtectionVerifiedGrid || len(members) != 1 {
		return false, members[0].ReasonCode
	}
	return members[0].LiveOpeningAllowed, members[0].ReasonCode
}
