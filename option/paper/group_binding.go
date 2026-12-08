package paper

import (
	"context"
	"fmt"

	"quantmesh/config"
)

// OpenConfigured opens a paper ledger bound to one validated protection policy.
// Passing a policy never loads application configuration or connects to a venue.
func OpenConfigured(ctx context.Context, path, groupID string, seed *Seed, group config.OptionProtectionGroup) (*Ledger, error) {
	return openWithGroup(ctx, path, groupID, seed, group, false)
}

// OpenPortfolio enables deterministic Put execution in a separate paper DB.
func OpenPortfolio(ctx context.Context, path, groupID string, seed *Seed, group config.OptionProtectionGroup) (*Ledger, error) {
	return openWithGroup(ctx, path, groupID, seed, group, true)
}

func openWithGroup(ctx context.Context, path, groupID string, seed *Seed, group config.OptionProtectionGroup, portfolio bool) (*Ledger, error) {
	if err := config.ValidateOptionProtectionPolicies([]config.OptionProtectionGroup{group}); err != nil {
		return nil, err
	}
	if group.ID != groupID || group.Mode != config.OptionProtectionPaper {
		return nil, fmt.Errorf("selected protection group must match the scenario and use paper mode: %w", ErrConflict)
	}
	for _, member := range group.BotIDs {
		if !identifier.MatchString(member) {
			return nil, fmt.Errorf("protection group contains a Bot ID not supported by the paper ledger")
		}
	}
	// Retain an isolated membership slice for this opened ledger.
	group.BotIDs = append([]string(nil), group.BotIDs...)
	fingerprint, err := config.OptionProtectionFingerprint(group)
	if err != nil {
		return nil, err
	}
	if seed != nil {
		copySeed := *seed
		if (copySeed.MinimumCoveragePPM != 0 && copySeed.MinimumCoveragePPM != group.Risk.MinCoveragePPM) ||
			(copySeed.MaxExposureSat != 0 && copySeed.MaxExposureSat != group.Risk.MaxExposureSat) {
			return nil, fmt.Errorf("paper scenario limits disagree with the protection group: %w", ErrConflict)
		}
		if !sameMembers(copySeed.Inventory, group.BotIDs) {
			return nil, fmt.Errorf("paper seed inventory must explicitly cover every configured Bot and no others: %w", ErrConflict)
		}
		copySeed.MinimumCoveragePPM = group.Risk.MinCoveragePPM
		copySeed.MaxExposureSat = group.Risk.MaxExposureSat
		seed = &copySeed
	}
	return openLedger(ctx, path, groupID, seed, &policyBinding{fingerprint: fingerprint, group: group, portfolio: portfolio})
}

type policyBinding struct {
	fingerprint string
	group       config.OptionProtectionGroup
	portfolio   bool
}

func sameMembers(inventory map[string]int64, members []string) bool {
	if len(inventory) != len(members) {
		return false
	}
	for _, member := range members {
		if _, ok := inventory[member]; !ok {
			return false
		}
	}
	return true
}

func (binding *policyBinding) verify(s state) error {
	if binding == nil {
		if s.PolicyFingerprint != "" || s.PutPortfolio != nil {
			return fmt.Errorf("paper ledger requires its protection group configuration: %w", ErrConflict)
		}
		return nil
	}
	if s.PolicyFingerprint != binding.fingerprint || s.GroupID != binding.group.ID ||
		s.MinimumCoveragePPM != binding.group.Risk.MinCoveragePPM || s.MaxExposureSat != binding.group.Risk.MaxExposureSat ||
		!sameMembers(s.Inventory, binding.group.BotIDs) {
		return fmt.Errorf("paper ledger protection group or policy differs; create a new simulation database: %w", ErrConflict)
	}
	if binding.portfolio != (s.PutPortfolio != nil) || (s.PutPortfolio != nil && !s.PutPortfolio.validState(binding.group.Risk)) {
		return fmt.Errorf("paper Put portfolio state does not match its rule: %w", ErrConflict)
	}
	return nil
}
