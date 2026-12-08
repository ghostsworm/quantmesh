package shadow

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

const (
	deribitAPIBase             = "https://www.deribit.com/api/v2/"
	deribitAuth                = "public/auth"
	deribitSummary             = "private/get_account_summary"
	deribitPositions           = "private/get_positions"
	deribitOrders              = "private/get_open_orders"
	deribitAccountCatalog      = "public/get_instruments"
	deribitReadScope           = "account:read trade:read wallet:none block_trade:none block_rfq:none expires:300"
	deribitAccountSource       = "deribit_account"
	maxDeribitAccountPositions = 12
	deribitAccountTimeout      = 25 * time.Second
)

// DeribitReadCredentials must come from a dedicated read-only subaccount key.
// The expected account ID is checked independently against the API response.
type DeribitReadCredentials struct {
	ClientID          string
	ClientSecret      string
	ExpectedAccountID int64
}

type accountReader struct {
	client *http.Client
	base   string
	now    func() time.Time
}

type authReply struct {
	Scope string `json:"scope"`
	Token string `json:"access_token"`
	Type  string `json:"token_type"`
}

type accountSummary struct {
	ID       int64  `json:"id"`
	Type     string `json:"type"`
	Currency string `json:"currency"`
}

type venuePosition struct {
	ID         int64       `json:"user_id"`
	Instrument string      `json:"instrument_name"`
	Kind       string      `json:"kind"`
	Direction  string      `json:"direction"`
	Size       json.Number `json:"size"`
}

type collectionStatus struct {
	Status    string    `json:"status"`
	At        time.Time `json:"at"`
	Positions *int      `json:"positions,omitempty"`
}

func readonlyScope(scope string) bool {
	seen := map[string]bool{}
	for field := range strings.FieldsSeq(scope) {
		key, value, ok := strings.Cut(field, ":")
		if !ok || seen[key] || value == "" {
			return false
		}
		seen[key] = true
		switch key {
		case "account", "trade":
			if value != "read" {
				return false
			}
		case "wallet", "block_trade", "block_rfq":
			if value != "none" {
				return false
			}
		case "session":
			if !identifierSyntax.MatchString(value) {
				return false
			}
		case "ip":
			if ip := net.ParseIP(value); ip == nil {
				if _, _, err := net.ParseCIDR(value); err != nil {
					return false
				}
			}
		case "expires":
			n, err := strconv.Atoi(value)
			if err != nil || n <= 0 || n > 300 {
				return false
			}
		default:
			return false
		}
	}
	return seen["account"] && seen["trade"]
}

func (c accountReader) authenticate(ctx context.Context, credentials DeribitReadCredentials) (string, string) {
	if credentials.ClientID == "" || credentials.ClientSecret == "" || credentials.ExpectedAccountID <= 0 {
		return "", "missing_read_credentials"
	}
	nonceBytes := make([]byte, 16)
	if _, err := rand.Read(nonceBytes); err != nil {
		return "", "auth_unavailable"
	}
	nonce := hex.EncodeToString(nonceBytes)
	timestamp := c.now().UnixMilli()
	signed := hmac.New(sha256.New, []byte(credentials.ClientSecret))
	signed.Write([]byte(strconv.FormatInt(timestamp, 10) + "\n" + nonce + "\n"))
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": deribitAuth, "params": map[string]any{
		"grant_type": "client_signature", "client_id": credentials.ClientID, "timestamp": timestamp, "nonce": nonce,
		"signature": hex.EncodeToString(signed.Sum(nil)), "scope": deribitReadScope,
	}})
	if err != nil {
		return "", "auth_unavailable"
	}
	var auth authReply
	if err := c.request(ctx, deribitAuth, nil, body, "", &auth); err != nil {
		return "", "auth_unavailable"
	}
	if !readonlyScope(auth.Scope) || !strings.EqualFold(auth.Type, "bearer") || !safeHeaderToken(auth.Token) {
		return "", "read_scope_unverified"
	}
	return auth.Token, ""
}

func safeHeaderToken(token string) bool {
	if len(token) == 0 || len(token) > 8192 {
		return false
	}
	for i := range len(token) {
		if token[i] < '!' || token[i] > '~' {
			return false
		}
	}
	return true
}

func (c accountReader) collect(ctx context.Context, scope Scope, credentials DeribitReadCredentials) (*putSnapshot, collectionStatus) {
	begin := c.now().UTC()
	status := collectionStatus{Status: "unavailable", At: begin}
	snapshot := &putSnapshot{AccountID: scope.OptionAccountID, Evidence: evidence{Source: deribitAccountSource, At: begin}}
	fail := func(code string) (*putSnapshot, collectionStatus) {
		status.Status = code
		snapshot.Evidence.Detail = code
		return snapshot, status
	}
	token, authFailure := c.authenticate(ctx, credentials)
	if authFailure != "" {
		return fail(authFailure)
	}
	var identity accountSummary
	if err := c.request(ctx, deribitSummary, url.Values{"currency": {currencyUSDC}, "extended": {"true"}}, nil, token, &identity); err != nil {
		return fail("account_identity_unavailable")
	}
	if identity.ID != credentials.ExpectedAccountID || identity.Type != "subaccount" || identity.Currency != currencyUSDC {
		return fail("account_scope_mismatch")
	}
	ordersEmpty := func() string {
		var orders []json.RawMessage
		if err := c.request(ctx, deribitOrders, url.Values{"type": {"all"}}, nil, token, &orders); err != nil || orders == nil {
			return "open_orders_unavailable"
		}
		if len(orders) != 0 {
			return "open_orders_require_reconciliation"
		}
		return ""
	}
	if code := ordersEmpty(); code != "" {
		return fail(code)
	}
	positions, code := c.readPositions(ctx, credentials.ExpectedAccountID, token)
	if code != "" {
		return fail(code)
	}
	proved := make([]putPosition, 0, len(positions))
	if len(positions) > 0 {
		var rows []instrumentRow
		// Request the entire public catalog without disclosing held instruments.
		if err := c.request(ctx, deribitAccountCatalog, url.Values{"currency": {currencyUSDC}, "kind": {"option"}, "expired": {"false"}}, nil, "", &rows); err != nil || rows == nil {
			return fail("position_contract_unavailable")
		}
		specs := make(map[string]contract, len(positions))
		for _, row := range rows {
			if _, held := positions[row.Instrument]; !held {
				continue
			}
			spec, _, verified := linearContract(row)
			if _, duplicate := specs[row.Instrument]; duplicate || !verified {
				return fail("position_contract_unverified")
			}
			specs[row.Instrument] = spec
		}
		for _, id := range slices.Sorted(maps.Keys(positions)) {
			spec, verified := specs[id]
			if !verified {
				return fail("position_contract_unverified")
			}
			// The first supported series is exactly 1 BTC per contract.
			proved = append(proved, putPosition{Spec: spec, Net: positions[id], ReservedSell: amount{Decimal: decimal.Zero, present: true}})
		}
	}
	confirm, code := c.readPositions(ctx, credentials.ExpectedAccountID, token)
	if code != "" {
		return fail(code)
	}
	if len(confirm) != len(positions) {
		return fail("position_changed_during_collection")
	}
	for id, qty := range confirm {
		before, found := positions[id]
		if !found || !qty.Equal(before.Decimal) {
			return fail("position_changed_during_collection")
		}
	}
	if code := ordersEmpty(); code != "" {
		return fail(code)
	}
	snapshot.Positions = proved
	snapshot.online = true
	snapshot.Evidence.Complete = true
	status.Status = "observed"
	count := len(proved)
	status.Positions = &count
	return snapshot, status
}

func (c accountReader) readPositions(ctx context.Context, accountID int64, token string) (map[string]amount, string) {
	var positions []venuePosition
	if err := c.request(ctx, deribitPositions, url.Values{"currency": {"any"}}, nil, token, &positions); err != nil || positions == nil {
		return nil, "positions_unavailable"
	}
	if len(positions) > maxDeribitAccountPositions {
		return nil, "position_count_exceeds_collection_limit"
	}
	quantities := make(map[string]amount, len(positions))
	for _, p := range positions {
		qty := wireAmount(p.Size)
		if p.ID != accountID || !qty.nonnegative() {
			return nil, "position_owner_or_size_unverified"
		}
		if qty.IsZero() && p.Direction == "zero" {
			continue
		}
		if !qty.positive() || p.Kind != "option" || p.Direction != "buy" || !identifierSyntax.MatchString(p.Instrument) || !strings.HasPrefix(p.Instrument, "BTC_USDC-") || !strings.HasSuffix(p.Instrument, "-P") {
			return nil, "unsupported_position_in_subaccount"
		}
		if _, exists := quantities[p.Instrument]; exists {
			return nil, "duplicate_account_position"
		}
		quantities[p.Instrument] = qty
	}
	return quantities, ""
}

func (c accountReader) request(ctx context.Context, op string, query url.Values, authBody []byte, token string, dst any) error {
	method := http.MethodGet
	switch op {
	case deribitAuth:
		if len(authBody) == 0 || token != "" {
			return errors.New("invalid auth request")
		}
		method = http.MethodPost
	case deribitSummary, deribitPositions, deribitOrders:
		if token == "" || len(authBody) != 0 {
			return errors.New("read token required")
		}
	case deribitAccountCatalog:
		if token != "" || len(authBody) != 0 {
			return errors.New("public read must be anonymous")
		}
	default:
		return errors.New("unsupported account operation")
	}
	path := c.base + op
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, path, bytes.NewReader(authBody))
	if err != nil {
		return err
	}
	if op == deribitAuth {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return readDeribitReply(c.client, req, dst)
}
