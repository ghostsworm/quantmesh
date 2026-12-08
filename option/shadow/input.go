// Package shadow evaluates protective Put plans using only supplied snapshots.
package shadow

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"time"

	"github.com/shopspring/decimal"
)

const (
	schemaVersion            = 1
	maxInputBytes            = 1 << 20
	maxPolicySeconds         = 365 * 24 * 60 * 60
	maxDecimalIntegerDigits  = 18
	maxDecimalFractionDigits = 12
	outputScale              = 12

	underlyingBTC    = "BTC"
	marketSpot       = "spot"
	directionLong    = "long"
	venueDeribit     = "deribit"
	familyLinearUSDC = "btc_linear_usdc"
	currencyUSDC     = "USDC"
	rightPut         = "put"
)

var (
	decimalSyntax    = regexp.MustCompile(fmt.Sprintf(`^-?(0|[1-9][0-9]{0,%d})(\.[0-9]{1,%d})?$`, maxDecimalIntegerDigits-1, maxDecimalFractionDigits))
	identifierSyntax = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,95}$`)
)

// amount records whether a decimal was provided, so missing data cannot become a zero balance.
type amount struct {
	decimal.Decimal
	present bool
}

func (a *amount) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		*a = amount{}
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil || !decimalSyntax.MatchString(text) {
		return errors.New("expected a plain decimal string with at most 18 integer and 12 fractional digits")
	}
	value, err := decimal.NewFromString(text)
	if err != nil {
		return fmt.Errorf("parse decimal: %w", err)
	}
	*a = amount{Decimal: value, present: true}
	return nil
}

func (a amount) nonnegative() bool { return a.present && !a.IsNegative() }
func (a amount) positive() bool    { return a.present && a.IsPositive() }

// decimalText keeps an exact zero distinct from an omitted amount.
func decimalText(value decimal.Decimal) *string {
	text := value.String()
	return &text
}

type snapshot struct {
	Version     int             `json:"schema_version"`
	EvaluatedAt time.Time       `json:"evaluated_at"`
	Scope       Scope           `json:"scope"`
	Policy      policy          `json:"policy"`
	Grid        *gridSnapshot   `json:"grid"`
	Puts        *putSnapshot    `json:"puts"`
	Market      *marketSnapshot `json:"market"`
	Budget      *budgetSnapshot `json:"budget"`
	groupPolicy *GroupPolicy
}

// Scope identifies the single simulated BTC spot grid and its option account.
type Scope struct {
	BotID           string `json:"bot_id"`
	GridAccountID   string `json:"grid_account_id"`
	OptionAccountID string `json:"option_account_id"`
	Underlying      string `json:"underlying"`
	Market          string `json:"market"`
	Direction       string `json:"direction"`
}

type policy struct {
	MinimumCoverage  amount `json:"min_coverage_ratio"`
	TargetCoverage   amount `json:"target_coverage_ratio"`
	PlannedExposure  amount `json:"planned_exposure_btc"`
	MaxExposure      amount `json:"max_exposure_btc"`
	MaxOverbuy       amount `json:"max_overbuy_btc"`
	MinStrike        amount `json:"min_strike_usd"`
	MaxStrike        amount `json:"max_strike_usd"`
	MaxPrice         amount `json:"max_limit_usdc_per_btc"`
	MaxSpread        amount `json:"max_spread_ratio"`
	MaxOrderCost     amount `json:"max_order_cost_usdc"`
	MaxEvidenceAge   int64  `json:"max_evidence_age_seconds"`
	MaxQuoteAge      int64  `json:"max_quote_age_seconds"`
	ProtectionCutoff int64  `json:"protection_cutoff_seconds"`
	MinCandidateLife int64  `json:"min_candidate_life_seconds"`
	MaxCandidateLife int64  `json:"max_candidate_life_seconds"`
}

type evidence struct {
	Source   string    `json:"source"`
	At       time.Time `json:"at"`
	Complete bool      `json:"complete"`
	Detail   string    `json:"-"`
}

type gridSnapshot struct {
	Evidence   evidence  `json:"evidence"`
	BotID      string    `json:"bot_id"`
	AccountID  string    `json:"account_id"`
	Underlying string    `json:"underlying"`
	Market     string    `json:"market"`
	Direction  string    `json:"direction"`
	Inventory  amount    `json:"inventory_btc"`
	OpenBuys   []openBuy `json:"open_buys"`
}

type openBuy struct {
	ID        string `json:"id"`
	State     string `json:"state"`
	Remaining amount `json:"remaining_btc"`
}

type putSnapshot struct {
	Evidence  evidence      `json:"evidence"`
	AccountID string        `json:"account_id"`
	Positions []putPosition `json:"positions"`
	online    bool
}

type putPosition struct {
	Spec         contract `json:"spec"`
	Net          amount   `json:"net_contracts"`
	ReservedSell amount   `json:"reserved_sell_contracts"`
}

type contract struct {
	Instrument string    `json:"instrument"`
	Venue      string    `json:"venue"`
	Family     string    `json:"family"`
	Underlying string    `json:"underlying"`
	Right      string    `json:"right"`
	Quote      string    `json:"quote_currency"`
	Settlement string    `json:"settlement_currency"`
	Strike     amount    `json:"strike_usd"`
	Expiry     time.Time `json:"expires_at"`
	Multiplier amount    `json:"btc_per_contract"`
}

type marketSnapshot struct {
	Evidence   evidence    `json:"evidence"`
	Candidates []quotedPut `json:"candidates"`
	public     bool
}

type quotedPut struct {
	Spec            contract   `json:"spec"`
	At              time.Time  `json:"at"`
	Active          bool       `json:"active"`
	Step            amount     `json:"contract_step"`
	Minimum         amount     `json:"min_contracts"`
	FeeCap          amount     `json:"fee_upper_usdc_per_btc"`
	Bid             amount     `json:"bid_usdc_per_btc"`
	Asks            []askLevel `json:"asks"`
	feePremiumRatio *decimal.Decimal
}

type askLevel struct {
	Price     amount `json:"price_usdc_per_btc"`
	Contracts amount `json:"contracts"`
}

type budgetSnapshot struct {
	Evidence  evidence `json:"evidence"`
	AccountID string   `json:"account_id"`
	Currency  string   `json:"currency"`
	Cash      amount   `json:"available_cash"`
	Remaining amount   `json:"remaining_premium"`
}

type accountSnapshot struct {
	Version int             `json:"schema_version"`
	Grid    *gridSnapshot   `json:"grid"`
	Puts    *putSnapshot    `json:"puts"`
	Budget  *budgetSnapshot `json:"budget"`
}

func decodeJSON(reader io.Reader, target any) error {
	data, err := io.ReadAll(io.LimitReader(reader, maxInputBytes+1))
	if err != nil {
		return fmt.Errorf("read shadow snapshot: %w", err)
	}
	if len(data) > maxInputBytes {
		return fmt.Errorf("shadow snapshot exceeds %d bytes", maxInputBytes)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("decode shadow snapshot: %w", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return errors.New("expected exactly one JSON object")
	}
	return nil
}

func decodeSnapshot(reader io.Reader) (snapshot, error) {
	input, err := decodeSnapshotFields(reader)
	if err == nil && input.EvaluatedAt.IsZero() {
		return input, errors.New("offline shadow snapshot requires evaluated_at")
	}
	return input, err
}

func decodeSnapshotFields(reader io.Reader) (snapshot, error) {
	var input snapshot
	if err := decodeJSON(reader, &input); err != nil {
		return input, err
	}
	if input.Version != schemaVersion {
		return input, fmt.Errorf("shadow snapshot requires schema_version %d", schemaVersion)
	}
	if !identifierSyntax.MatchString(input.Scope.BotID) || !identifierSyntax.MatchString(input.Scope.GridAccountID) || !identifierSyntax.MatchString(input.Scope.OptionAccountID) {
		return input, errors.New("shadow scope requires valid bot, grid account and option account identifiers")
	}
	return input, nil
}
