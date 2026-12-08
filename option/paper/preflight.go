package paper

import "quantmesh/config"

// PutPreflight is an offline inspection report, not a submission capability.
type PutPreflight struct {
	GroupID           string   `json:"group_id"`
	PolicyFingerprint string   `json:"policy_fingerprint,omitempty"`
	Status            string   `json:"status"`
	LiveOrdersAllowed bool     `json:"live_orders_allowed"`
	Blockers          []string `json:"blockers"`
}

// CheckPutReadiness does not infer exchange or operator authorization from a
// synthetic stress report. There is intentionally no successful live state.
func CheckPutReadiness(group config.OptionProtectionGroup, stress StressReport) PutPreflight {
	result := PutPreflight{GroupID: group.ID, Status: "blocked",
		Blockers: []string{"private_testnet_lifecycle_not_verified", "live_put_execution_not_enabled", "verified_protection_and_intent_ledger_not_available", "independent_live_authorization_required"}}
	if err := config.ValidateOptionProtectionPolicies([]config.OptionProtectionGroup{group}); err != nil {
		result.Blockers = append(result.Blockers, "invalid_protection_group")
		return result
	}
	id, err := config.OptionProtectionFingerprint(group)
	if err == nil {
		result.PolicyFingerprint = id
	}
	if len(group.BotIDs) != 1 || group.Mode != config.OptionProtectionShadow || group.OptionAccount.Environment != "mainnet" {
		result.Blockers = append(result.Blockers, "requires_one_mainnet_shadow_grid")
	}
	if group.GridOpeningGate != config.OptionProtectionHoldUnverified {
		result.Blockers = append(result.Blockers, "configured_deny_only_grid_hold_required")
	}
	if !stress.Synthetic || stress.Model != StressModel || len(stress.Runs) != 15 {
		result.Blockers = append(result.Blockers, "synthetic_stress_comparison_incomplete")
		return result
	}
	s := stress.Assumptions
	if s.MinCoveragePPM != group.Risk.MinCoveragePPM || s.PutStrikeCents < group.Risk.MinStrikeUSDCents || s.PutStrikeCents > group.Risk.MaxStrikeUSDCents ||
		s.PutFeeMicros > group.Budget.MaxOrderUSDCMicros || s.PutPremiumMicros > group.Budget.MaxOrderUSDCMicros-s.PutFeeMicros {
		result.Blockers = append(result.Blockers, "synthetic_scenario_does_not_match_policy")
	}
	for _, r := range stress.Runs {
		if r.Strategy == stressProtected && r.MaxInventorySat > group.Risk.MaxExposureSat {
			result.Blockers = append(result.Blockers, "protected_stress_inventory_exceeds_policy")
			break
		}
	}
	return result
}
