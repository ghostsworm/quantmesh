package app

import (
	"fmt"
	"strings"

	"quantmesh/config"
	"quantmesh/execution"
)

func installGridPutOpeningHold(gate *execution.OpeningGate, source string) {
	if source != "" {
		gate.Block(source)
	}
}

// gridPutStartupHold resolves only an explicitly armed group against the final
// runtime scope, after independent Bot configuration snapshots were merged.
// No shadow or paper artifact is inspected or used as an opening permit.
func gridPutStartupHold(cfg *config.Config, runtime config.SymbolConfig) (string, error) {
	if cfg == nil {
		return "", nil
	}
	botID := runtime.ID
	if botID == "" {
		botID = config.GenerateBotID(runtime.Exchange, runtime.Symbol, runtime.GetMarketType())
	}
	groups := config.ActiveOptionProtectionGridHolds(cfg.OptionProtectionGroups)
	if len(groups) == 0 {
		return "", nil
	}
	groupID, armed := groups[botID]
	if !armed {
		// A replacement Bot ID must not bypass the hold on the same spot market.
		if config.IsSpotMarketType(runtime.GetMarketType()) {
			for _, saved := range cfg.Bots {
				if _, ok := groups[config.BotIDOrGenerate(saved)]; ok && saved.GetMarketType() == "spot" &&
					strings.EqualFold(runtime.Exchange, saved.Exchange) && strings.EqualFold(runtime.Symbol, saved.Symbol) {
					return "", fmt.Errorf("spot market is assigned to a different Bot with an armed Put opening hold")
				}
			}
		}
		return "", nil
	}
	if err := cfg.ValidateOptionProtectionGroups(); err != nil {
		return "", fmt.Errorf("verify armed grid protection configuration: %w", err)
	}
	for _, saved := range cfg.Bots {
		if config.BotIDOrGenerate(saved) != botID {
			continue
		}
		if !strings.EqualFold(runtime.Exchange, saved.Exchange) || !strings.EqualFold(runtime.Symbol, saved.Symbol) ||
			runtime.GetMarketType() != "spot" || runtime.GetDirection() != "LONG" ||
			!config.IsOwnedSpotInventoryPolicy(runtime.SpotInventoryPolicy) || config.NormalizeSpotInventoryPolicy(runtime.SpotInventoryPolicy) != config.NormalizeSpotInventoryPolicy(saved.SpotInventoryPolicy) ||
			len(runtime.Strategies) > 1 || (len(runtime.Strategies) == 1 && !strings.EqualFold(strings.TrimSpace(runtime.Strategies[0].Type), "grid")) ||
			(len(runtime.Strategies) == 0 && cfg.Strategies.Enabled) {
			return "", fmt.Errorf("final Bot configuration does not match the armed Put grid scope")
		}
		return execution.OptionProtectionOpeningSourcePrefix + groupID, nil
	}
	return "", fmt.Errorf("armed Put opening hold has no verified configured Bot")
}
