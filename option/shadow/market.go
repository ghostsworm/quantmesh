package shadow

import (
	"sort"
	"time"

	"github.com/shopspring/decimal"
)

func validTargetPolicy(rules policy) bool {
	return rules.TargetCoverage.nonnegative() && !rules.TargetCoverage.LessThan(rules.MinimumCoverage.Decimal) &&
		!rules.TargetCoverage.GreaterThan(decimal.NewFromInt(1)) && rules.PlannedExposure.nonnegative() &&
		!rules.PlannedExposure.GreaterThan(rules.MaxExposure.Decimal)
}

func validQuotePolicy(rules policy) bool {
	return rules.MaxOverbuy.nonnegative() && rules.MaxPrice.positive() && rules.MaxOrderCost.positive() &&
		rules.MaxSpread.nonnegative() && rules.MaxSpread.LessThan(decimal.NewFromInt(1)) && validSeconds(rules.MaxQuoteAge) &&
		validSeconds(rules.MinCandidateLife) && validSeconds(rules.MaxCandidateLife) && rules.MinCandidateLife <= rules.MaxCandidateLife &&
		rules.ProtectionCutoff < rules.MaxCandidateLife
}

func purchaseDecision(input snapshot, report *Report, projected, protected decimal.Decimal, now time.Time) PurchaseDecision {
	rules := input.Policy
	decision := PurchaseDecision{Status: decisionUnknown, ReasonCode: "invalid_purchase_policy"}
	if input.groupPolicy != nil && !rules.PlannedExposure.present {
		decision.ReasonCode = "missing_planned_exposure"
		return decision
	}
	if !validTargetPolicy(rules) {
		return decision
	}
	target := decimal.Max(projected, rules.PlannedExposure.Decimal).Mul(rules.TargetCoverage.Decimal)
	gap := decimal.Max(decimal.Zero, target.Sub(protected))
	decision.TargetBTC, decision.ShortfallBTC = decimalText(target), decimalText(gap)
	if gap.IsZero() {
		decision.Status, decision.ReasonCode = decisionNotNeeded, "target_coverage_met"
		return decision
	}
	if !validQuotePolicy(rules) {
		return decision
	}

	spendCap, budgetOK := purchaseBudget(input, report)
	if !budgetOK {
		decision.ReasonCode = "missing_budget_evidence"
		return decision
	}
	if spendCap.IsZero() {
		decision.Status, decision.ReasonCode = decisionBlocked, "budget_exhausted"
		return decision
	}
	market := input.Market
	if market == nil || report.Evidence["market"].Status != "ready" || market.Candidates == nil {
		if market != nil && market.Candidates == nil && report.Evidence["market"].Status == "ready" {
			markObservation(report, "market", "incomplete")
		}
		decision.ReasonCode = "missing_market_evidence"
		return decision
	}

	counts := make(map[string]int, len(market.Candidates))
	for _, quote := range market.Candidates {
		counts[quote.Spec.Instrument]++
	}
	var cheapest *Candidate
	var lowestCost decimal.Decimal
	unverified := false
	for _, quote := range market.Candidates {
		candidate, maximum, reason := assessCandidate(quote, market.Evidence.At, counts, now, rules, gap, spendCap)
		if reason != "" {
			label := quote.Spec.Instrument
			if !identifierSyntax.MatchString(label) {
				label = ""
			}
			decision.Excluded = append(decision.Excluded, Exclusion{Instrument: label, ReasonCode: reason})
			if reason == "unverified_contract" || reason == "unverified_quote" || reason == "stale_or_future_quote" {
				unverified = true
			}
			continue
		}
		if cheapest == nil || maximum.LessThan(lowestCost) || (maximum.Equal(lowestCost) && candidate.Instrument < cheapest.Instrument) {
			cheapest, lowestCost = candidate, maximum
		}
	}
	sort.Slice(decision.Excluded, func(i, j int) bool {
		left, right := decision.Excluded[i], decision.Excluded[j]
		if left.Instrument == right.Instrument {
			return left.ReasonCode < right.ReasonCode
		}
		return left.Instrument < right.Instrument
	})
	if cheapest != nil {
		decision.Status, decision.ReasonCode = decisionCandidate, "candidate_found"
		decision.Candidate = cheapest
	} else if unverified {
		decision.ReasonCode = "no_verified_candidate"
	} else {
		decision.Status, decision.ReasonCode = decisionBlocked, "no_eligible_candidate"
	}
	return decision
}

func purchaseBudget(input snapshot, report *Report) (decimal.Decimal, bool) {
	budget := input.Budget
	if budget == nil || report.Evidence["budget"].Status != "ready" {
		return decimal.Zero, false
	}
	if budget.AccountID != input.Scope.OptionAccountID {
		markObservation(report, "budget", "scope_mismatch")
		return decimal.Zero, false
	}
	if budget.Currency != currencyUSDC {
		markObservation(report, "budget", "unsupported_currency")
		return decimal.Zero, false
	}
	if !budget.Cash.nonnegative() || !budget.Remaining.nonnegative() {
		markObservation(report, "budget", "unverified_amounts")
		return decimal.Zero, false
	}
	return decimal.Min(budget.Cash.Decimal, budget.Remaining.Decimal, input.Policy.MaxOrderCost.Decimal), true
}

func assessCandidate(quote quotedPut, observedAt time.Time, counts map[string]int, now time.Time, rules policy, gap, spendCap decimal.Decimal) (*Candidate, decimal.Decimal, string) {
	spec := quote.Spec
	if !spec.hasIdentity() || counts[spec.Instrument] != 1 {
		return nil, decimal.Zero, "unverified_contract"
	}
	if !spec.matches() || !quote.Active {
		return nil, decimal.Zero, "unsupported_contract"
	}
	if !spec.hasTerms() || !quote.Step.positive() || !quote.Minimum.positive() {
		return nil, decimal.Zero, "unverified_contract"
	}
	life := spec.Expiry.Sub(now)
	if !boundedByStrikeAndCutoff(spec, rules, now) || life < time.Duration(rules.MinCandidateLife)*time.Second || life > time.Duration(rules.MaxCandidateLife)*time.Second {
		return nil, decimal.Zero, "strike_or_expiry_out_of_range"
	}
	if !withinAge(quote.At, now, rules.MaxQuoteAge) || quote.At.After(observedAt) {
		return nil, decimal.Zero, "stale_or_future_quote"
	}

	stepBTC := quote.Step.Mul(spec.Multiplier.Decimal)
	wantedBTC := decimal.Max(gap, quote.Minimum.Mul(spec.Multiplier.Decimal))
	steps, remainder := wantedBTC.QuoRem(stepBTC, 0)
	if remainder.IsPositive() {
		steps = steps.Add(decimal.NewFromInt(1))
	}
	contracts := steps.Mul(quote.Step.Decimal)
	cover := contracts.Mul(spec.Multiplier.Decimal)
	if cover.Sub(gap).GreaterThan(rules.MaxOverbuy.Decimal) {
		return nil, decimal.Zero, "rounded_quantity_exceeds_overbuy_limit"
	}
	premium, worst, reason := pricedAsks(quote, contracts, rules)
	if reason != "" {
		return nil, decimal.Zero, reason
	}
	limitPremium := cover.Mul(worst)
	fee := cover.Mul(quote.FeeCap.Decimal)
	if quote.feePremiumRatio != nil {
		fee = limitPremium.Mul(*quote.feePremiumRatio)
	}
	maximum := limitPremium.Add(fee)
	if maximum.GreaterThan(spendCap) {
		return nil, decimal.Zero, "budget_exceeded"
	}
	return &Candidate{
		Instrument: spec.Instrument, ExpiresAt: spec.Expiry.UTC(), QuoteAt: quote.At.UTC(), StrikeUSD: spec.Strike.String(),
		Contracts: contracts.String(), CoverageBTC: cover.String(), LimitUSDCPerBTC: worst.String(),
		EstimatedPremium: premium.String(), FeeUpperBound: fee.String(), MaximumSpend: maximum.String(),
	}, maximum, ""
}

func pricedAsks(quote quotedPut, contracts decimal.Decimal, rules policy) (decimal.Decimal, decimal.Decimal, string) {
	if (quote.feePremiumRatio == nil && !quote.FeeCap.nonnegative()) || !quote.Bid.nonnegative() || quote.Asks == nil {
		return decimal.Zero, decimal.Zero, "unverified_quote"
	}
	if len(quote.Asks) == 0 {
		return decimal.Zero, decimal.Zero, "insufficient_ask_depth"
	}
	best := quote.Asks[0].Price
	if !best.positive() || quote.Bid.GreaterThan(best.Decimal) {
		return decimal.Zero, decimal.Zero, "unverified_quote"
	}
	if best.Sub(quote.Bid.Decimal).GreaterThan(best.Mul(rules.MaxSpread.Decimal)) {
		return decimal.Zero, decimal.Zero, "spread_limit"
	}
	remaining, premium, highest, previous := contracts, decimal.Zero, decimal.Zero, decimal.Zero
	for _, level := range quote.Asks {
		if !level.Price.positive() || !level.Price.GreaterThan(previous) || !level.Contracts.positive() {
			return decimal.Zero, decimal.Zero, "unverified_quote"
		}
		previous = level.Price.Decimal
		if remaining.IsPositive() {
			if level.Price.GreaterThan(rules.MaxPrice.Decimal) {
				return decimal.Zero, decimal.Zero, "price_limit"
			}
			fill := decimal.Min(remaining, level.Contracts.Decimal)
			premium = premium.Add(fill.Mul(quote.Spec.Multiplier.Decimal).Mul(level.Price.Decimal))
			remaining = remaining.Sub(fill)
			highest = level.Price.Decimal
		}
	}
	if remaining.IsPositive() {
		return decimal.Zero, decimal.Zero, "insufficient_ask_depth"
	}
	return premium, highest, ""
}
