package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	OptionProtectionSchemaVersion        = 1
	OptionProtectionShadow               = "shadow"
	OptionProtectionPaper                = "paper"
	OptionProtectionVerifiedGrid         = "verified_grid"
	OptionProtectionHoldUnverified       = "hold_unverified"
	optionProtectionMaxGroups            = 64
	optionProtectionMaxMembers           = 32
	optionProtectionRatioScale           = 1_000_000
	optionProtectionMaxExposureSat int64 = 1_000_000_000_000
	optionProtectionMaxMoneyMicros int64 = 1_000_000_000_000_000
	optionProtectionMaxDurationSec int64 = 365 * 24 * 60 * 60
	optionProtectionMaxStrikeCents int64 = 1_000_000_000
	maxJSONExactInteger            int64 = 1<<53 - 1
)

var optionProtectionID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// OptionProtectionGroup binds a planning policy or a single controlled grid to observed Put coverage.
type OptionProtectionGroup struct {
	SchemaVersion int                     `yaml:"schema_version" json:"schema_version"`
	ID            string                  `yaml:"id" json:"id"`
	Mode          string                  `yaml:"mode" json:"mode"`
	BotIDs        []string                `yaml:"bot_ids" json:"bot_ids"`
	OptionAccount OptionProtectionAccount `yaml:"option_account" json:"option_account"`
	Risk          OptionProtectionRisk    `yaml:"risk" json:"risk"`
	Budget        OptionProtectionBudget  `yaml:"budget" json:"budget"`
	// GridOpeningGate installs the initial hold before any grid submission.
	GridOpeningGate string `yaml:"grid_opening_gate,omitempty" json:"grid_opening_gate,omitempty"`
}

// OptionProtectionAccount deliberately has no credential fields.
type OptionProtectionAccount struct {
	Venue          string `yaml:"venue" json:"venue"`
	Environment    string `yaml:"environment" json:"environment"`
	SubaccountID   int64  `yaml:"subaccount_id" json:"subaccount_id"`
	ContractFamily string `yaml:"contract_family" json:"contract_family"`
}

type OptionProtectionRisk struct {
	MinCoveragePPM           int64 `yaml:"min_coverage_ppm" json:"min_coverage_ppm"`
	TargetCoveragePPM        int64 `yaml:"target_coverage_ppm" json:"target_coverage_ppm"`
	MaxExposureSat           int64 `yaml:"max_exposure_sat" json:"max_exposure_sat"`
	MaxOverbuySat            int64 `yaml:"max_overbuy_sat" json:"max_overbuy_sat"`
	MinStrikeUSDCents        int64 `yaml:"min_strike_usd_cents" json:"min_strike_usd_cents"`
	MaxStrikeUSDCents        int64 `yaml:"max_strike_usd_cents" json:"max_strike_usd_cents"`
	MaxLimitUSDCMicrosPerBTC int64 `yaml:"max_limit_usdc_micros_per_btc" json:"max_limit_usdc_micros_per_btc"`
	MaxSpreadPPM             int64 `yaml:"max_spread_ppm" json:"max_spread_ppm"`
	MaxEvidenceAgeSec        int64 `yaml:"max_evidence_age_seconds" json:"max_evidence_age_seconds"`
	MaxQuoteAgeSec           int64 `yaml:"max_quote_age_seconds" json:"max_quote_age_seconds"`
	ProtectionCutoffSec      int64 `yaml:"protection_cutoff_seconds" json:"protection_cutoff_seconds"`
	RenewAheadSec            int64 `yaml:"renew_ahead_seconds" json:"renew_ahead_seconds"`
	MinRemainingSec          int64 `yaml:"min_remaining_seconds" json:"min_remaining_seconds"`
	MaxRemainingSec          int64 `yaml:"max_remaining_seconds" json:"max_remaining_seconds"`
}

type OptionProtectionBudget struct {
	MaxOrderUSDCMicros   int64 `yaml:"max_order_usdc_micros" json:"max_order_usdc_micros"`
	MaxCycleUSDCMicros   int64 `yaml:"max_cycle_usdc_micros" json:"max_cycle_usdc_micros"`
	MaxRollingUSDCMicros int64 `yaml:"max_rolling_usdc_micros" json:"max_rolling_usdc_micros"`
	RollingWindowSec     int64 `yaml:"rolling_window_seconds" json:"rolling_window_seconds"`
}

// Decode protection groups strictly even when the containing legacy config
// accepts unknown fields. This prevents a misspelled limit or execution toggle
// from being silently ignored, and keeps credential fields out of the document.
func (g *OptionProtectionGroup) UnmarshalYAML(node *yaml.Node) error {
	type plain OptionProtectionGroup
	data, err := yaml.Marshal(node)
	if err != nil {
		return fmt.Errorf("read protection group YAML: %w", err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	var value plain
	if err := decoder.Decode(&value); err != nil {
		return errors.New("invalid option protection group YAML fields or types")
	}
	*g = OptionProtectionGroup(value)
	return nil
}

func (g *OptionProtectionGroup) UnmarshalJSON(data []byte) error {
	type plain OptionProtectionGroup
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var value plain
	if err := decoder.Decode(&value); err != nil {
		return errors.New("invalid option protection group JSON fields or types")
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return errors.New("expected exactly one option protection group")
	}
	*g = OptionProtectionGroup(value)
	return nil
}

// ValidateOptionProtectionGroups checks declarations and Bot compatibility
// without accessing keys, wallets, market APIs or any runtime.
func (c *Config) ValidateOptionProtectionGroups() error {
	if err := ValidateOptionProtectionPolicies(c.OptionProtectionGroups); err != nil {
		return err
	}
	if len(c.OptionProtectionGroups) == 0 {
		return nil
	}
	bots := make(map[string]*BotConfig, len(c.Bots))
	duplicates := make(map[string]bool)
	for i := range c.Bots {
		b := &c.Bots[i]
		id := BotIDOrGenerate(*b)
		if _, ok := bots[id]; ok {
			duplicates[id] = true
		}
		bots[id] = b
	}
	for i, group := range c.OptionProtectionGroups {
		for j, id := range group.BotIDs {
			path := fmt.Sprintf("option_protection_groups[%d].bot_ids[%d]", i, j)
			if duplicates[id] {
				return fmt.Errorf("%s: ambiguous Bot", path)
			}
			b := bots[id]
			if b == nil {
				return fmt.Errorf("%s: member must exist in the main configuration", path)
			}
			if !isOptionProtectionGrid(b, c.Strategies.Enabled) {
				return fmt.Errorf("%s: member must be a Binance BTC ordinary spot long-only single grid", path)
			}
			if b.Testnet != (group.OptionAccount.Environment == "testnet") {
				return fmt.Errorf("%s: grid and option account environments must match", path)
			}
			if group.GridOpeningGate == OptionProtectionHoldUnverified {
				if group.Mode == OptionProtectionVerifiedGrid && NormalizeSpotInventoryPolicy(b.SpotInventoryPolicy) != SpotInventoryPolicyRestoreOwnedCancelOpenings {
					return fmt.Errorf("%s: verified_grid requires startup recovery of owned opening orders", path)
				}
				if !IsOwnedSpotInventoryPolicy(b.SpotInventoryPolicy) ||
					c.EffectiveTestnetForExchange(b.Exchange, b.Testnet) != b.Testnet {
					return fmt.Errorf("%s: an armed grid hold requires an owned spot inventory recovery policy and a matching venue environment", path)
				}
				for otherID, other := range bots {
					if otherID != id && strings.EqualFold(other.Exchange, b.Exchange) && strings.EqualFold(other.Symbol, b.Symbol) && IsSpotMarketType(other.GetMarketType()) {
						return fmt.Errorf("%s: an armed grid hold cannot share the spot symbol with another configured Bot", path)
					}
				}
			}
		}
	}
	return nil
}

// ValidateOptionProtectionPolicies checks an exported group list without
// looking up members in the containing application configuration.
func ValidateOptionProtectionPolicies(groups []OptionProtectionGroup) error {
	if len(groups) > optionProtectionMaxGroups {
		return errors.New("too many option protection groups")
	}
	groupIDs := make(map[string]bool)
	members := make(map[string]bool)
	type accountKey struct {
		environment string
		id          int64
	}
	accounts := make(map[accountKey]bool)
	for i, group := range groups {
		if err := group.validatePolicy(); err != nil {
			return fmt.Errorf("option_protection_groups[%d]: %w", i, err)
		}
		key := accountKey{group.OptionAccount.Environment, group.OptionAccount.SubaccountID}
		if groupIDs[group.ID] || accounts[key] {
			return fmt.Errorf("option_protection_groups[%d]: duplicate group ID or Deribit subaccount", i)
		}
		groupIDs[group.ID], accounts[key] = true, true
		for j, id := range group.BotIDs {
			if ValidateBotConfigID(id) != nil || members[id] {
				return fmt.Errorf("option_protection_groups[%d].bot_ids[%d]: invalid or duplicate Bot", i, j)
			}
			members[id] = true
		}
	}
	return nil
}

func isOptionProtectionGrid(bot *BotConfig, inheritedStrategiesEnabled bool) bool {
	if !strings.EqualFold(bot.Exchange, "binance") || bot.GetMarketType() != "spot" ||
		(bot.Direction != "" && !strings.EqualFold(strings.TrimSpace(bot.Direction), "LONG")) ||
		(bot.Symbol != "BTCUSDT" && bot.Symbol != "BTCUSDC") {
		return false
	}
	if len(bot.Strategies) == 0 {
		return !inheritedStrategiesEnabled
	}
	return len(bot.Strategies) == 1 && strings.EqualFold(strings.TrimSpace(bot.Strategies[0].Type), "grid")
}

// ActiveOptionProtectionGridHolds selects explicit startup hold bindings.
func ActiveOptionProtectionGridHolds(groups []OptionProtectionGroup) map[string]string {
	holds := make(map[string]string)
	for _, group := range groups {
		if group.GridOpeningGate != OptionProtectionHoldUnverified {
			continue
		}
		for _, id := range group.BotIDs {
			holds[id] = group.ID
		}
	}
	return holds
}

// BotHasOptionProtectionGroup is a pure membership check for config mutations.
func (c *Config) BotHasOptionProtectionGroup(botID string) bool {
	if c == nil {
		return false
	}
	for _, group := range c.OptionProtectionGroups {
		if slices.Contains(group.BotIDs, botID) {
			return true
		}
	}
	return false
}

func (g OptionProtectionGroup) validatePolicy() error {
	if g.SchemaVersion != OptionProtectionSchemaVersion || !optionProtectionID.MatchString(g.ID) || len(g.BotIDs) == 0 || len(g.BotIDs) > optionProtectionMaxMembers {
		return errors.New("invalid schema_version, group id or member count")
	}
	if g.Mode != OptionProtectionShadow && g.Mode != OptionProtectionPaper && g.Mode != OptionProtectionVerifiedGrid {
		return errors.New("unsupported option protection mode")
	}
	if g.GridOpeningGate != "" && g.GridOpeningGate != OptionProtectionHoldUnverified {
		return errors.New("grid_opening_gate only supports hold_unverified or omission")
	}
	if g.GridOpeningGate != "" && (g.Mode == OptionProtectionPaper || len(g.BotIDs) != 1) {
		return errors.New("hold_unverified requires a single-Bot shadow or verified_grid protection group")
	}
	if g.Mode == OptionProtectionVerifiedGrid && (g.GridOpeningGate != OptionProtectionHoldUnverified || g.OptionAccount.Environment != "mainnet") {
		return errors.New("verified_grid requires an armed mainnet protection group")
	}
	a := g.OptionAccount
	if a.Venue != "deribit" || a.ContractFamily != "btc_linear_usdc" || (a.Environment != "mainnet" && a.Environment != "testnet") || a.SubaccountID <= 0 || a.SubaccountID > maxJSONExactInteger {
		return errors.New("option_account requires a Deribit BTC linear USDC subaccount and environment")
	}
	r := g.Risk
	if r.MinCoveragePPM <= 0 || r.MinCoveragePPM > r.TargetCoveragePPM || r.TargetCoveragePPM > optionProtectionRatioScale {
		return errors.New("risk coverage must satisfy 0 < min_coverage_ppm <= target_coverage_ppm <= 1000000")
	}
	if r.MaxExposureSat <= 0 || r.MaxExposureSat > optionProtectionMaxExposureSat || r.MaxOverbuySat < 0 || r.MaxOverbuySat > r.MaxExposureSat {
		return errors.New("risk contains invalid max exposure or overbuy quantity")
	}
	if r.MinStrikeUSDCents <= 0 || r.MinStrikeUSDCents > r.MaxStrikeUSDCents || r.MaxStrikeUSDCents > optionProtectionMaxStrikeCents ||
		r.MaxLimitUSDCMicrosPerBTC <= 0 || r.MaxLimitUSDCMicrosPerBTC > optionProtectionMaxMoneyMicros || r.MaxSpreadPPM < 0 || r.MaxSpreadPPM >= optionProtectionRatioScale {
		return errors.New("risk contains invalid strike, limit price or spread")
	}
	if r.MaxQuoteAgeSec <= 0 || r.MaxQuoteAgeSec > r.MaxEvidenceAgeSec || r.MaxEvidenceAgeSec > optionProtectionMaxDurationSec ||
		r.ProtectionCutoffSec <= 0 || r.ProtectionCutoffSec >= r.RenewAheadSec || r.RenewAheadSec >= r.MinRemainingSec ||
		r.MinRemainingSec > r.MaxRemainingSec || r.MaxRemainingSec > optionProtectionMaxDurationSec {
		return errors.New("risk contains invalid evidence age or protection/renewal windows")
	}
	b := g.Budget
	if b.MaxOrderUSDCMicros <= 0 || b.MaxOrderUSDCMicros > b.MaxCycleUSDCMicros || b.MaxCycleUSDCMicros > b.MaxRollingUSDCMicros ||
		b.MaxRollingUSDCMicros > optionProtectionMaxMoneyMicros || b.RollingWindowSec <= 0 || b.RollingWindowSec > optionProtectionMaxDurationSec {
		return errors.New("budget requires positive ordered spend caps and a bounded rolling window")
	}
	return nil
}
