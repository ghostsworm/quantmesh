package web

import (
	"context"
	"errors"
	"slices"
	"strings"

	"quantmesh/config"
)

var (
	errOptionProtectionExplicitDisarm = errors.New("armed Put protection group must be explicitly disarmed before removal or reassignment")
	errOptionProtectionGridRunning    = errors.New("stop affected Bot before changing its Put opening hold")
	errOptionProtectionGridLifecycle  = errors.New("Put opening hold lifecycle coordination unavailable")
)

// putHoldChanges identifies cold changes before persistence. An armed group
// cannot disappear or lose its membership in a bulk replacement. First clear
// the hold on the existing group in a separate, explicit configuration update.
func putHoldChanges(before, after []config.OptionProtectionGroup) ([]string, error) {
	oldHolds, newHolds := config.ActiveOptionProtectionGridHolds(before), config.ActiveOptionProtectionGridHolds(after)
	newGroups := make(map[string]config.OptionProtectionGroup, len(after))
	for _, g := range after {
		newGroups[g.ID] = g
	}
	oldGroups := make(map[string]config.OptionProtectionGroup, len(before))
	for _, g := range before {
		oldGroups[g.ID] = g
	}
	var changed []string
	for botID, id := range oldHolds {
		if newHolds[botID] == id {
			old, next := oldGroups[id], newGroups[id]
			if old.Mode == config.OptionProtectionVerifiedGrid || next.Mode == config.OptionProtectionVerifiedGrid {
				oldFingerprint, oldErr := config.OptionProtectionFingerprint(old)
				nextFingerprint, nextErr := config.OptionProtectionFingerprint(next)
				if oldErr != nil || nextErr != nil || oldFingerprint != nextFingerprint {
					changed = append(changed, botID)
				}
			}
			continue
		}
		group, found := newGroups[id]
		if !found || group.GridOpeningGate != "" || !slices.Contains(group.BotIDs, botID) || newHolds[botID] != "" {
			return nil, errOptionProtectionExplicitDisarm
		}
		changed = append(changed, botID)
	}
	for botID, id := range newHolds {
		if oldHolds[botID] != id {
			changed = append(changed, botID)
		}
	}
	slices.Sort(changed)
	return changed, nil
}

// An armed hold stays attached to the configured venue/account/symbol. Ordinary
// edits must not move it away from the original risk (even if the new Bot still
// qualifies as a grid). Disarm the old binding first via the stopped-Bot API.
func preserveArmedPutScope(before, after *config.Config) error {
	if before == nil || len(config.ActiveOptionProtectionGridHolds(before.OptionProtectionGroups)) == 0 {
		return nil
	}
	index := func(cfg *config.Config) map[string]config.BotConfig {
		out := make(map[string]config.BotConfig, len(cfg.Bots))
		for _, bot := range cfg.Bots {
			out[config.BotIDOrGenerate(bot)] = bot
		}
		return out
	}
	oldBots, newBots := index(before), index(after)
	for id := range config.ActiveOptionProtectionGridHolds(before.OptionProtectionGroups) {
		old, oldOK := oldBots[id]
		next, nextOK := newBots[id]
		if !oldOK || !nextOK || old.Exchange != next.Exchange || !strings.EqualFold(old.Symbol, next.Symbol) ||
			old.GetMarketType() != next.GetMarketType() || old.Testnet != next.Testnet || old.GetDirection() != next.GetDirection() ||
			config.AccountScopeID(old.Exchange, before.Exchanges[old.Exchange]) != config.AccountScopeID(next.Exchange, after.Exchanges[next.Exchange]) {
			return errOptionProtectionExplicitDisarm
		}
	}
	return nil
}

// withStoppedPutHoldBots holds the same lifecycle locks used by Bot start/stop
// before the config manager takes its own lock. No trade is stopped for the caller.
func withStoppedPutHoldBots(ctx context.Context, ids []string, persist func() error) error {
	if len(ids) == 0 {
		return persist()
	}
	coordinator, ok := botManagerProvider().(BotStrategyConfigurationCoordinator)
	if !ok {
		return errOptionProtectionGridLifecycle
	}
	var acquire func(int) error
	acquire = func(index int) error {
		if index == len(ids) {
			return persist()
		}
		id := ids[index]
		entered := false
		err := withBotStrategyPersistenceContext(ctx, coordinator, id, func(managed bool) error {
			entered = true
			if managed {
				return errOptionProtectionGridRunning
			}
			reserved, err := botHasAccountWalletCapitalReservation(ctx, id)
			if err != nil {
				return errors.Join(errOptionProtectionGridLifecycle, err)
			}
			if reserved {
				return errOptionProtectionGridRunning
			}
			return acquire(index + 1)
		})
		if err != nil && !entered && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			return errors.Join(errOptionProtectionGridLifecycle, err)
		}
		return err
	}
	return acquire(0)
}
