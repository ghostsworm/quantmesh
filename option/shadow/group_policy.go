package shadow

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/shopspring/decimal"
	"quantmesh/config"
)

const (
	satoshiExponent    = -8
	ppmExponent        = -6
	centsExponent      = -2
	usdcMicrosExponent = -6
)

// GroupPolicy describes the exported configuration applied to a report.
// Financial observations remain independent of this declaration.
type GroupPolicy struct {
	ID               string `json:"id"`
	Fingerprint      string `json:"policy_fingerprint"`
	MinimumCoverage  string `json:"min_coverage_ratio"`
	TargetCoverage   string `json:"target_coverage_ratio"`
	MaxExposureBTC   string `json:"max_exposure_btc"`
	MaxOrderCostUSDC string `json:"max_order_cost_usdc"`
}

// PreviewConfigured evaluates a local snapshot using a single-Bot shadow group.
func PreviewConfigured(input io.Reader, group config.OptionProtectionGroup) (Report, error) {
	s, err := decodeSnapshot(input)
	if err != nil {
		return Report{}, err
	}
	if err := applyGroupPolicy(&s, group); err != nil {
		return Report{}, err
	}
	return evaluate(s), nil
}

// PreviewConfiguredWithAccounts validates the exported rule and all target
// bindings before contacting the existing mainnet-only read-only collectors.
func PreviewConfiguredWithAccounts(ctx context.Context, input, accounts io.Reader, collection AccountCollection, group config.OptionProtectionGroup) (Report, error) {
	s, err := decodeDeribitInput(input, accounts)
	if err != nil {
		return Report{}, err
	}
	if err := applyGroupPolicy(&s, group); err != nil {
		return Report{}, err
	}
	if collection.Testnet != (group.OptionAccount.Environment == "testnet") {
		return Report{}, errors.New("selected Deribit endpoint environment does not match the protection group")
	}
	if collection.Deribit != nil && collection.Deribit.ExpectedAccountID != group.OptionAccount.SubaccountID {
		return Report{}, errors.New("read-only Deribit account does not match the shadow group")
	}
	return collectShadowInputs(ctx, s, collection), nil
}

func applyGroupPolicy(s *snapshot, group config.OptionProtectionGroup) error {
	if err := config.ValidateOptionProtectionPolicies([]config.OptionProtectionGroup{group}); err != nil {
		return err
	}
	if group.Mode != config.OptionProtectionShadow || len(group.BotIDs) != 1 {
		return errors.New("shadow preview requires a shadow-mode group with exactly one Bot")
	}
	account := group.OptionAccount
	expectedAccount := venueDeribit + ":" + account.Environment + ":" + strconv.FormatInt(account.SubaccountID, 10)
	if s.Scope.BotID != group.BotIDs[0] || s.Scope.OptionAccountID != expectedAccount || s.Scope.Underlying != underlyingBTC ||
		s.Scope.Market != marketSpot || s.Scope.Direction != directionLong {
		return errors.New("shadow snapshot Bot, market or option account does not match the protection group")
	}
	risk := group.Risk
	money := group.Budget
	policy := policy{
		MinimumCoverage:  groupAmount(risk.MinCoveragePPM, ppmExponent),
		TargetCoverage:   groupAmount(risk.TargetCoveragePPM, ppmExponent),
		PlannedExposure:  s.Policy.PlannedExposure,
		MaxExposure:      groupAmount(risk.MaxExposureSat, satoshiExponent),
		MaxOverbuy:       groupAmount(risk.MaxOverbuySat, satoshiExponent),
		MinStrike:        groupAmount(risk.MinStrikeUSDCents, centsExponent),
		MaxStrike:        groupAmount(risk.MaxStrikeUSDCents, centsExponent),
		MaxPrice:         groupAmount(risk.MaxLimitUSDCMicrosPerBTC, usdcMicrosExponent),
		MaxSpread:        groupAmount(risk.MaxSpreadPPM, ppmExponent),
		MaxOrderCost:     groupAmount(money.MaxOrderUSDCMicros, usdcMicrosExponent),
		MaxEvidenceAge:   risk.MaxEvidenceAgeSec,
		MaxQuoteAge:      risk.MaxQuoteAgeSec,
		ProtectionCutoff: risk.ProtectionCutoffSec,
		MinCandidateLife: risk.MinRemainingSec,
		MaxCandidateLife: risk.MaxRemainingSec,
	}
	if err := compatibleGroupPolicy(s.Policy, policy); err != nil {
		return err
	}
	// A scope-only report can still show existing capacity. Missing planned
	// exposure leaves the purchase decision unknown rather than assuming zero.
	if policy.PlannedExposure.present && (!policy.PlannedExposure.nonnegative() || policy.PlannedExposure.GreaterThan(policy.MaxExposure.Decimal)) {
		return errors.New("planned exposure must be non-negative and within the protection group's limit")
	}
	fingerprint, err := config.OptionProtectionFingerprint(group)
	if err != nil {
		return err
	}
	s.Policy = policy
	s.groupPolicy = &GroupPolicy{ID: group.ID, Fingerprint: fingerprint, MinimumCoverage: policy.MinimumCoverage.String(),
		TargetCoverage: policy.TargetCoverage.String(), MaxExposureBTC: policy.MaxExposure.String(), MaxOrderCostUSDC: policy.MaxOrderCost.String()}
	return nil
}

func groupAmount(value int64, exponent int32) amount {
	return amount{Decimal: decimal.New(value, exponent), present: true}
}

func compatibleGroupPolicy(input, group policy) error {
	for _, field := range []struct {
		name              string
		supplied, applied amount
	}{
		{"min_coverage_ratio", input.MinimumCoverage, group.MinimumCoverage},
		{"target_coverage_ratio", input.TargetCoverage, group.TargetCoverage},
		{"max_exposure_btc", input.MaxExposure, group.MaxExposure},
		{"max_overbuy_btc", input.MaxOverbuy, group.MaxOverbuy},
		{"min_strike_usd", input.MinStrike, group.MinStrike},
		{"max_strike_usd", input.MaxStrike, group.MaxStrike},
		{"max_limit_usdc_per_btc", input.MaxPrice, group.MaxPrice},
		{"max_spread_ratio", input.MaxSpread, group.MaxSpread},
		{"max_order_cost_usdc", input.MaxOrderCost, group.MaxOrderCost},
	} {
		if field.supplied.present && !field.supplied.Equal(field.applied.Decimal) {
			return fmt.Errorf("snapshot policy %s conflicts with the protection group", field.name)
		}
	}
	for _, field := range []struct {
		name              string
		supplied, applied int64
	}{
		{"max_evidence_age_seconds", input.MaxEvidenceAge, group.MaxEvidenceAge},
		{"max_quote_age_seconds", input.MaxQuoteAge, group.MaxQuoteAge},
		{"protection_cutoff_seconds", input.ProtectionCutoff, group.ProtectionCutoff},
		{"min_candidate_life_seconds", input.MinCandidateLife, group.MinCandidateLife},
		{"max_candidate_life_seconds", input.MaxCandidateLife, group.MaxCandidateLife},
	} {
		if field.supplied != 0 && field.supplied != field.applied {
			return fmt.Errorf("snapshot policy %s conflicts with the protection group", field.name)
		}
	}
	return nil
}
