package shadow

import (
	"io"
	"time"

	"github.com/shopspring/decimal"
)

const (
	decisionUnknown   = "unknown"
	decisionBlocked   = "blocked"
	decisionAvailable = "available"
	decisionCandidate = "candidate"
	decisionNotNeeded = "not_needed"
)

// Report contains hypothetical decisions. Unknown amounts are omitted; known zeros are emitted as "0".
type Report struct {
	Version        int                     `json:"schema_version"`
	Mode           string                  `json:"mode"`
	EvaluatedAt    time.Time               `json:"evaluated_at"`
	Scope          Scope                   `json:"scope"`
	GroupPolicy    *GroupPolicy            `json:"protection_group,omitempty"`
	Evidence       map[string]Observation  `json:"evidence"`
	PublicMarket   *PublicMarket           `json:"public_market,omitempty"`
	DeribitAccount *collectionStatus       `json:"deribit_account,omitempty"`
	GridAccount    *GridAccountObservation `json:"grid_account,omitempty"`
	Inventory      *string                 `json:"inventory_btc,omitempty"`
	Pending        *string                 `json:"pending_buys_btc,omitempty"`
	Projected      *string                 `json:"projected_exposure_btc,omitempty"`
	Protected      *string                 `json:"eligible_put_coverage_btc,omitempty"`
	Coverage       *string                 `json:"quantity_coverage_ratio,omitempty"`
	Opening        OpeningDecision         `json:"opening_preview"`
	Purchase       PurchaseDecision        `json:"purchase_preview"`
}

// Observation describes a supplied snapshot's validity, not a fresh account check.
type Observation struct {
	Source     string     `json:"source,omitempty"`
	At         *time.Time `json:"at,omitempty"`
	Status     string     `json:"status"`
	ReasonCode string     `json:"reason_code,omitempty"`
}

// OpeningDecision estimates the remaining capacity using existing protection only.
type OpeningDecision struct {
	Status       string  `json:"status"`
	ReasonCode   string  `json:"reason_code"`
	AvailableBTC *string `json:"available_btc,omitempty"`
}

// PurchaseDecision estimates the cost of covering the full target gap with one instrument.
type PurchaseDecision struct {
	Status       string      `json:"status"`
	ReasonCode   string      `json:"reason_code"`
	TargetBTC    *string     `json:"target_coverage_btc,omitempty"`
	ShortfallBTC *string     `json:"shortfall_btc,omitempty"`
	Candidate    *Candidate  `json:"candidate,omitempty"`
	Excluded     []Exclusion `json:"excluded_candidates,omitempty"`
}

// Candidate details the hypothetical order and its cost bounds in USDC.
type Candidate struct {
	Instrument       string    `json:"instrument"`
	ExpiresAt        time.Time `json:"expires_at"`
	QuoteAt          time.Time `json:"quote_at"`
	StrikeUSD        string    `json:"strike_usd"`
	Contracts        string    `json:"contracts"`
	CoverageBTC      string    `json:"coverage_btc"`
	LimitUSDCPerBTC  string    `json:"limit_usdc_per_btc"`
	EstimatedPremium string    `json:"estimated_premium_usdc"`
	FeeUpperBound    string    `json:"fee_upper_bound_usdc"`
	MaximumSpend     string    `json:"max_spend_usdc"`
}

// Exclusion explains why an instrument did not qualify for a purchase preview.
type Exclusion struct {
	Instrument string `json:"instrument,omitempty"`
	ReasonCode string `json:"reason_code"`
}

// Preview evaluates a versioned JSON snapshot. It never contacts a data source.
func Preview(reader io.Reader) (Report, error) {
	input, err := decodeSnapshot(reader)
	if err != nil {
		return Report{}, err
	}
	return evaluate(input), nil
}

func evaluate(input snapshot) Report {
	now, rules := input.EvaluatedAt.UTC(), input.Policy
	report := Report{
		Version: schemaVersion, Mode: "shadow", EvaluatedAt: now, Scope: input.Scope, GroupPolicy: input.groupPolicy,
		Evidence: map[string]Observation{
			"grid": {Status: "missing"}, "puts": {Status: "missing"},
			"market": {Status: "missing"}, "budget": {Status: "missing"},
		},
		Opening:  OpeningDecision{Status: decisionUnknown, ReasonCode: "missing_exposure_evidence"},
		Purchase: PurchaseDecision{Status: decisionUnknown, ReasonCode: "missing_exposure_evidence"},
	}

	if input.Grid != nil {
		report.Evidence["grid"] = observe(input.Grid.Evidence, now, rules.MaxEvidenceAge)
	}
	if input.Puts != nil {
		raw := input.Puts.Evidence
		if input.Puts.online {
			raw.Source = "imported"
		}
		observation := observe(raw, now, rules.MaxEvidenceAge)
		if input.Puts.Evidence.Source == deribitAccountSource && (input.Puts.online || raw.Detail != "") {
			observation.Source = deribitAccountSource
		}
		report.Evidence["puts"] = observation
	}
	if input.Market != nil {
		marketEvidence := input.Market.Evidence
		if input.Market.public {
			marketEvidence.Source = "imported"
		}
		observation := observe(marketEvidence, now, rules.MaxQuoteAge)
		if input.Market.public {
			observation.Source = publicMarketSource
		}
		report.Evidence["market"] = observation
	}
	if input.Budget != nil {
		report.Evidence["budget"] = observe(input.Budget.Evidence, now, rules.MaxEvidenceAge)
	}
	if input.Scope.Underlying != underlyingBTC || input.Scope.Market != marketSpot || input.Scope.Direction != directionLong {
		report.Opening.ReasonCode = "unsupported_grid_scope"
		report.Purchase.ReasonCode = "unsupported_grid_scope"
		return report
	}

	projected, gridOK := collectGrid(input, &report)
	protected, putsOK := collectProtection(input, now, &report)
	if !validCoveragePolicy(rules) {
		report.Opening.ReasonCode = "invalid_coverage_policy"
		report.Purchase.ReasonCode = "invalid_coverage_policy"
		return report
	}
	if !gridOK || !putsOK {
		return report
	}
	if projected.IsPositive() {
		ratio, _ := protected.QuoRem(projected, outputScale)
		report.Coverage = decimalText(ratio)
	}
	report.Opening = openingDecision(projected, protected, rules)
	report.Purchase = purchaseDecision(input, &report, projected, protected, now)
	return report
}

func validSeconds(seconds int64) bool {
	return seconds > 0 && seconds <= maxPolicySeconds
}

func withinAge(at, now time.Time, age int64) bool {
	return validSeconds(age) && !at.IsZero() && !at.After(now) && now.Sub(at) <= time.Duration(age)*time.Second
}

func observe(e evidence, now time.Time, age int64) Observation {
	o := Observation{Status: "incomplete", ReasonCode: e.Detail}
	if e.Source == "fixture" || e.Source == "imported" {
		o.Source = e.Source
	}
	if !e.At.IsZero() {
		at := e.At.UTC()
		o.At = &at
	}
	if e.Complete && o.Source != "" && o.At != nil {
		o.Status = "stale_or_future"
		if withinAge(e.At, now, age) {
			o.Status = "ready"
		}
	}
	return o
}

func markObservation(report *Report, key, status string) {
	observation := report.Evidence[key]
	observation.Status = status
	report.Evidence[key] = observation
}

func collectGrid(input snapshot, report *Report) (decimal.Decimal, bool) {
	grid := input.Grid
	if grid == nil || report.Evidence["grid"].Status != "ready" {
		return decimal.Zero, false
	}
	scope := input.Scope
	if grid.BotID != scope.BotID || grid.AccountID != scope.GridAccountID || grid.Underlying != scope.Underlying || grid.Market != scope.Market || grid.Direction != scope.Direction {
		markObservation(report, "grid", "scope_mismatch")
		return decimal.Zero, false
	}
	if !grid.Inventory.nonnegative() {
		markObservation(report, "grid", "invalid_inventory")
		return decimal.Zero, false
	}
	report.Inventory = decimalText(grid.Inventory.Decimal)
	if grid.OpenBuys == nil {
		markObservation(report, "grid", "incomplete")
		return decimal.Zero, false
	}
	seen := make(map[string]bool, len(grid.OpenBuys))
	pending := decimal.Zero
	for _, buy := range grid.OpenBuys {
		if !identifierSyntax.MatchString(buy.ID) || seen[buy.ID] || !buy.Remaining.nonnegative() || !validPendingState(buy.State) {
			markObservation(report, "grid", "unverified_pending_buys")
			return decimal.Zero, false
		}
		seen[buy.ID] = true
		pending = pending.Add(buy.Remaining.Decimal)
	}
	projected := grid.Inventory.Add(pending)
	report.Pending = decimalText(pending)
	report.Projected = decimalText(projected)
	return projected, true
}

func validPendingState(state string) bool {
	switch state {
	case "open", "in_flight", "unknown", "cancel_pending":
		return true
	default:
		return false
	}
}

func validStrikePolicy(rules policy) bool {
	return rules.MinStrike.positive() && rules.MaxStrike.positive() && !rules.MinStrike.GreaterThan(rules.MaxStrike.Decimal) && validSeconds(rules.ProtectionCutoff)
}

func validCoveragePolicy(rules policy) bool {
	return validStrikePolicy(rules) && rules.MinimumCoverage.positive() && !rules.MinimumCoverage.GreaterThan(decimal.NewFromInt(1)) && rules.MaxExposure.positive()
}

func boundedByStrikeAndCutoff(spec contract, rules policy, now time.Time) bool {
	return !spec.Strike.LessThan(rules.MinStrike.Decimal) && !spec.Strike.GreaterThan(rules.MaxStrike.Decimal) &&
		spec.Expiry.After(now.Add(time.Duration(rules.ProtectionCutoff)*time.Second))
}

func (c contract) hasIdentity() bool {
	return identifierSyntax.MatchString(c.Instrument) && c.Venue != "" && c.Family != "" && c.Underlying != "" && c.Right != "" && c.Quote != "" && c.Settlement != ""
}

func (c contract) matches() bool {
	return c.Venue == venueDeribit && c.Family == familyLinearUSDC && c.Underlying == underlyingBTC && c.Right == rightPut && c.Quote == currencyUSDC && c.Settlement == currencyUSDC
}

func (c contract) hasTerms() bool {
	return c.Strike.positive() && c.Multiplier.positive() && !c.Expiry.IsZero()
}

func sameTerms(left, right contract) bool {
	return left.Venue == right.Venue && left.Family == right.Family && left.Underlying == right.Underlying &&
		left.Right == right.Right && left.Quote == right.Quote && left.Settlement == right.Settlement &&
		left.Strike.Equal(right.Strike.Decimal) && left.Expiry.Equal(right.Expiry) && left.Multiplier.Equal(right.Multiplier.Decimal)
}

func collectProtection(input snapshot, now time.Time, report *Report) (decimal.Decimal, bool) {
	puts := input.Puts
	if puts == nil || report.Evidence["puts"].Status != "ready" || !validStrikePolicy(input.Policy) {
		return decimal.Zero, false
	}
	if puts.AccountID != input.Scope.OptionAccountID {
		markObservation(report, "puts", "scope_mismatch")
		return decimal.Zero, false
	}
	if puts.Positions == nil {
		markObservation(report, "puts", "incomplete")
		return decimal.Zero, false
	}
	var quotedTerms map[string]contract
	if input.Market != nil && report.Evidence["market"].Status == "ready" {
		quotedTerms = make(map[string]contract, len(input.Market.Candidates))
		for _, quote := range input.Market.Candidates {
			spec := quote.Spec
			if !spec.hasIdentity() || !spec.hasTerms() {
				continue
			}
			if previous, ok := quotedTerms[spec.Instrument]; ok && !sameTerms(previous, spec) {
				// An empty contract records contradictory metadata for this identifier.
				spec = contract{}
			}
			quotedTerms[quote.Spec.Instrument] = spec
		}
	}
	seen := make(map[string]bool, len(puts.Positions))
	protected := decimal.Zero
	for _, position := range puts.Positions {
		spec := position.Spec
		if !spec.hasIdentity() || seen[spec.Instrument] {
			markObservation(report, "puts", "unverified_positions")
			return decimal.Zero, false
		}
		seen[spec.Instrument] = true
		if other, ok := quotedTerms[spec.Instrument]; ok && !sameTerms(spec, other) {
			markObservation(report, "puts", "conflicting_contract_terms")
			return decimal.Zero, false
		}
		if !spec.matches() {
			continue
		}
		if !spec.hasTerms() || !position.Net.nonnegative() || !position.ReservedSell.nonnegative() || position.ReservedSell.GreaterThan(position.Net.Decimal) {
			markObservation(report, "puts", "unverified_positions")
			return decimal.Zero, false
		}
		if boundedByStrikeAndCutoff(spec, input.Policy, now) {
			protected = protected.Add(position.Net.Sub(position.ReservedSell.Decimal).Mul(spec.Multiplier.Decimal))
		}
	}
	report.Protected = decimalText(protected)
	return protected, true
}

func openingDecision(projected, protected decimal.Decimal, rules policy) OpeningDecision {
	coverageCap, _ := protected.QuoRem(rules.MinimumCoverage.Decimal, outputScale)
	capacity := decimal.Min(coverageCap, rules.MaxExposure.Decimal).Sub(projected)
	available := decimal.Max(decimal.Zero, capacity).Truncate(outputScale)
	decision := OpeningDecision{Status: decisionAvailable, ReasonCode: "within_preview_limits", AvailableBTC: decimalText(available)}
	switch {
	case projected.GreaterThanOrEqual(rules.MaxExposure.Decimal):
		decision.Status, decision.ReasonCode = decisionBlocked, "exposure_limit"
	case protected.LessThan(projected.Mul(rules.MinimumCoverage.Decimal)):
		decision.Status, decision.ReasonCode = decisionBlocked, "coverage_below_minimum"
	case !available.IsPositive():
		decision.Status, decision.ReasonCode = decisionBlocked, "no_opening_capacity"
	}
	return decision
}
