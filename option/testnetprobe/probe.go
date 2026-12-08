package testnetprobe

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"quantmesh/config"
)

const (
	Preflight          = "preflight"
	Inspect            = "inspect"
	Submit             = "submit"
	Cancel             = "cancel"
	Settlement         = "settlement"
	maxProbeSat        = 2_000_000
	maxProbeCostMicros = 100_000_000
	probeLabelPrefix   = "qm-put-testnet-"
	probeVersion       = 1
)

var probeID = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,94}$`)
var probeContract = regexp.MustCompile(`^BTC_USDC-[A-Z0-9-]+-P$`)

// Plan belongs to one testnet account and exact protection policy. Its receipt
// is written once, before the one submit attempt; repeats must use inspect.
type Plan struct {
	Version        int       `json:"schema_version"`
	GroupID        string    `json:"group_id"`
	Fingerprint    string    `json:"policy_fingerprint"`
	Instrument     string    `json:"instrument"`
	Label          string    `json:"label"`
	Expiry         time.Time `json:"expires_at"`
	StrikeUSDCents int64     `json:"strike_usd_cents"`
	QuantitySat    int64     `json:"quantity_sat"`
	LimitMicros    int64     `json:"limit_usdc_micros_per_btc"`
	MaxCostMicros  int64     `json:"max_cost_usdc_micros"`
	TimeInForce    string    `json:"time_in_force"`
	CreatedAt      time.Time `json:"created_at"`
	QuoteAt        time.Time `json:"quote_at"`
}

type Input struct {
	Action      string
	Group       config.OptionProtectionGroup
	Plan        *Plan
	Instrument  string
	OrderID     string
	QuantitySat int64
	LimitMicros int64
	IOC         bool
	// StorePlan must durably create an exclusive receipt before sending; it
	// must refuse any existing path. The probe itself never retries buy RPCs.
	StorePlan func(Plan) error
}

type PreflightReport struct {
	Instrument    string    `json:"instrument"`
	Expiry        time.Time `json:"expires_at"`
	QuoteAt       time.Time `json:"quote_at"`
	QuantitySat   int64     `json:"quantity_sat"`
	LimitMicros   int64     `json:"limit_usdc_micros_per_btc"`
	MaxCostMicros int64     `json:"max_cost_usdc_micros"`
	TimeInForce   string    `json:"time_in_force"`
}

type Result struct {
	Preflight                *PreflightReport `json:"preflight,omitempty"`
	Environment              string           `json:"environment"`
	Status                   string           `json:"status"`
	Plan                     *Plan            `json:"plan,omitempty"`
	OrderID                  string           `json:"order_id,omitempty"`
	OrderState               string           `json:"order_state,omitempty"`
	FilledSat                int64            `json:"filled_sat"`
	CostUSDC                 string           `json:"cost_usdc,omitempty"`
	TerminalVerified         bool             `json:"terminal_verified"`
	DeliveryObserved         bool             `json:"delivery_observed"`
	WalletSettlementVerified bool             `json:"wallet_settlement_verified"`
	DeliveryDeltaUSDC        string           `json:"delivery_wallet_delta_usdc,omitempty"`
}

// Run fixes the destination to Deribit testnet. All observable mutations
// require a specific action from the calling operator.
func Run(ctx context.Context, creds Credentials, input Input) (Result, error) {
	c := newProbeClient()
	defer c.client.CloseIdleConnections()
	return c.run(ctx, creds, input)
}

func (c *probeClient) run(ctx context.Context, creds Credentials, in Input) (Result, error) {
	out := Result{Environment: "testnet", Status: "blocked"}
	if err := config.ValidateOptionProtectionPolicies([]config.OptionProtectionGroup{in.Group}); err != nil {
		return out, err
	}
	if in.Group.Mode != config.OptionProtectionShadow || in.Group.OptionAccount.Environment != "testnet" || len(in.Group.BotIDs) != 1 {
		return out, errors.New("probe requires an explicit single-Bot Deribit testnet shadow group")
	}
	accountOnly := in.Instrument == "" && in.QuantitySat == 0 && in.LimitMicros == 0 && !in.IOC
	switch in.Action {
	case Preflight, Submit:
		if in.Plan != nil || in.OrderID != "" || (in.StorePlan != nil) != (in.Action == Submit) {
			return out, errors.New("only submit accepts a fresh receipt writer")
		}
		if (in.Action == Submit || !accountOnly) && (!probeContract.MatchString(in.Instrument) || len(in.Instrument) > 94 ||
			in.QuantitySat <= 0 || in.QuantitySat > maxProbeSat || in.LimitMicros <= 0 || in.LimitMicros > in.Group.Risk.MaxLimitUSDCMicrosPerBTC) {
			return out, errors.New("order verification requires a BTC linear USDC Put and bounded limit/quantity")
		}
	case Inspect, Cancel, Settlement:
		if in.Plan == nil || in.Instrument != "" || in.QuantitySat != 0 || in.LimitMicros != 0 || in.IOC || (in.OrderID != "" && !probeID.MatchString(in.OrderID)) {
			return out, errors.New("inspect/cancel/settlement require only a recorded receipt and optional order ID")
		}
		if err := validatePlan(*in.Plan, in.Group); err != nil {
			return out, err
		}
		out.Plan = in.Plan
	default:
		return out, errors.New("unsupported testnet probe action")
	}
	if err := c.authenticate(ctx, creds, in.Group.OptionAccount.SubaccountID, in.Action == Submit || in.Action == Cancel); err != nil {
		return out, err
	}
	switch in.Action {
	case Submit:
		return c.submit(ctx, in, out)
	case Preflight:
		if accountOnly {
			if err := c.verifyEmptyProbeAccount(ctx); err != nil {
				return out, err
			}
			out.Status = "testnet_account_verified"
			return out, nil
		}
		plan, err := c.prepare(ctx, in)
		if err != nil {
			return out, err
		}
		out.Preflight = &PreflightReport{Instrument: plan.Instrument, Expiry: plan.Expiry, QuoteAt: plan.QuoteAt,
			QuantitySat: plan.QuantitySat, LimitMicros: plan.LimitMicros, MaxCostMicros: plan.MaxCostMicros, TimeInForce: plan.TimeInForce}
		out.Status = "testnet_order_preflight_verified"
		return out, nil
	}
	order, err := c.find(ctx, *in.Plan, in.OrderID)
	if err != nil {
		return out.asUnknown(), err
	}
	out.OrderID = order.ID
	if in.Action == Cancel && !order.terminal() {
		var response probeOrder
		if err := c.request(ctx, "private/cancel", map[string]any{"order_id": order.ID}, &response); err != nil {
			return out.asUnknown(), err
		}
		// Cancel ACK is not terminal proof. Query the exact order again.
		order, err = c.find(ctx, *in.Plan, order.ID)
		if err != nil {
			return out.asUnknown(), err
		}
	}
	out, err = c.verifyFills(ctx, *in.Plan, order, out)
	if err != nil {
		return out, err
	}
	if in.Action == Cancel && !out.TerminalVerified {
		return out.asUnknown(), errors.New("testnet cancellation is not yet terminal")
	}
	if in.Action == Settlement {
		return c.delivery(ctx, *in.Plan, in.Group.OptionAccount.SubaccountID, out)
	}
	return out, nil
}

func (r Result) asUnknown() Result { r.Status = "unknown_reconcile_before_next_action"; return r }

func validatePlan(plan Plan, group config.OptionProtectionGroup) error {
	fingerprint, err := config.OptionProtectionFingerprint(group)
	if err != nil {
		return err
	}
	if plan.Version != probeVersion || plan.GroupID != group.ID || plan.Fingerprint != fingerprint || len(plan.Instrument) > 94 || !probeContract.MatchString(plan.Instrument) ||
		!probeID.MatchString(plan.Label) || !strings.HasPrefix(plan.Label, probeLabelPrefix) || len(plan.Label) != len(probeLabelPrefix)+32 ||
		plan.QuantitySat <= 0 || plan.QuantitySat > maxProbeSat || plan.LimitMicros <= 0 || plan.LimitMicros > group.Risk.MaxLimitUSDCMicrosPerBTC ||
		plan.StrikeUSDCents < group.Risk.MinStrikeUSDCents || plan.StrikeUSDCents > group.Risk.MaxStrikeUSDCents ||
		plan.MaxCostMicros != maxCost(plan.QuantitySat, plan.LimitMicros) || plan.MaxCostMicros > min(maxProbeCostMicros, group.Budget.MaxOrderUSDCMicros) ||
		plan.CreatedAt.IsZero() || plan.QuoteAt.IsZero() || plan.QuoteAt.After(plan.CreatedAt) || !plan.Expiry.After(plan.CreatedAt) || (plan.TimeInForce != "good_til_cancelled" && plan.TimeInForce != "immediate_or_cancel") {
		return errors.New("testnet receipt does not match the protection group or probe limits")
	}
	return nil
}

func (c *probeClient) submit(ctx context.Context, in Input, out Result) (Result, error) {
	plan, err := c.prepare(ctx, in)
	if err != nil {
		return out, err
	}
	if err := in.StorePlan(plan); err != nil {
		return out, fmt.Errorf("persist unique testnet receipt before submit: %w", err)
	}
	out.Plan = &plan
	if now := c.now(); now.Before(plan.QuoteAt) || now.Sub(plan.QuoteAt) > time.Duration(in.Group.Risk.MaxQuoteAgeSec)*time.Second || !now.Before(plan.Expiry) {
		out.Status = "not_sent_quote_expired"
		return out, errors.New("testnet quote is no longer valid after receipt persistence; no order was sent")
	}
	var birth struct {
		Order probeOrder `json:"order"`
	}
	ioc := plan.TimeInForce == "immediate_or_cancel"
	args := map[string]any{"instrument_name": plan.Instrument, "label": plan.Label, "type": "limit",
		"amount": json.Number(decimal.New(plan.QuantitySat, -8).String()), "price": json.Number(decimal.New(plan.LimitMicros, -6).String()),
		"time_in_force": plan.TimeInForce, "post_only": !ioc}
	if !ioc {
		args["reject_post_only"] = true
	}
	if err := c.request(ctx, "private/buy", args, &birth); err != nil {
		return out.asUnknown(), err
	}
	if err := validateOrder(plan, birth.Order, ""); err != nil {
		return out.asUnknown(), err
	}
	out.OrderID = birth.Order.ID
	authoritative, err := c.find(ctx, plan, birth.Order.ID)
	if err != nil {
		return out.asUnknown(), err
	}
	return c.verifyFills(ctx, plan, authoritative, out)
}

func newLabel() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", errors.New("cannot generate a testnet receipt label")
	}
	return probeLabelPrefix + hex.EncodeToString(bytes), nil
}

func maxCost(qty, price int64) int64 {
	return decimal.New(qty, -8).Mul(decimal.NewFromInt(price)).Mul(decimal.New(1125, -3)).Ceil().IntPart()
}
