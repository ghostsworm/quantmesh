// Package testnetprobe exercises a bounded BTC Put lifecycle on Deribit testnet.
// There is no mainnet endpoint or spot grid order capability in this package.
package testnetprobe

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	testnetBase     = "https://test.deribit.com/api/v2/"
	probeTimeout    = 15 * time.Second
	responseLimit   = 2 << 20
	probeReadScope  = "account:read trade:read wallet:none block_trade:none block_rfq:none expires:300"
	probeWriteScope = "account:read trade:read_write wallet:none block_trade:none block_rfq:none expires:300"
)

// Credentials must belong to the explicitly selected dedicated testnet subaccount.
// They are never included in a receipt, log, query string or command argument.
type Credentials struct{ ClientID, Secret string }

type probeClient struct {
	base       string
	client     *http.Client
	now        func() time.Time
	token      string
	allowWrite bool
}

func newProbeClient() probeClient {
	transport := new(http.Transport)
	if defaults, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = defaults.Clone()
	}
	transport.Proxy = nil
	return probeClient{base: testnetBase, now: time.Now, client: &http.Client{Transport: transport, Timeout: probeTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *probeClient) request(ctx context.Context, op string, args any, dst any) error {
	private := false
	switch op {
	case "public/get_time", "public/auth", "public/get_instrument", "public/get_order_book":
	case "private/get_account_summary", "private/get_positions", "private/get_open_orders", "private/get_order_state_by_label",
		"private/get_order_state", "private/buy", "private/cancel", "private/get_user_trades_by_order", "private/get_settlement_history_by_instrument", "private/get_transaction_log":
		private = true
	default:
		return errors.New("unsupported testnet action")
	}
	if (op == "private/buy" || op == "private/cancel") && !c.allowWrite {
		return errors.New("testnet mutation is not enabled for this session")
	}
	if private && c.token == "" {
		return errors.New("testnet account has not been verified")
	}
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": op, "params": args})
	if err != nil {
		return errors.New("cannot encode testnet request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+op, bytes.NewReader(body))
	if err != nil {
		return errors.New("cannot construct testnet request")
	}
	req.Header.Set("Content-Type", "application/json")
	if private {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("testnet %s transport unavailable", op)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("testnet %s HTTP status %d", op, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, responseLimit+1))
	if err != nil || len(data) > responseLimit {
		return fmt.Errorf("testnet %s response unavailable or oversized", op)
	}
	var envelope struct {
		Version string          `json:"jsonrpc"`
		ID      int             `json:"id"`
		Testnet *bool           `json:"testnet"`
		Error   json.RawMessage `json:"error"`
		Result  json.RawMessage `json:"result"`
	}
	if json.Unmarshal(data, &envelope) != nil || envelope.Version != "2.0" || envelope.ID != 1 ||
		(envelope.Testnet != nil && !*envelope.Testnet) || (op == "public/get_time" && (envelope.Testnet == nil || !*envelope.Testnet)) ||
		(len(envelope.Error) != 0 && string(envelope.Error) != "null") || len(envelope.Result) == 0 || string(envelope.Result) == "null" {
		return fmt.Errorf("testnet %s response could not be verified", op)
	}
	if err := json.Unmarshal(envelope.Result, dst); err != nil {
		return fmt.Errorf("testnet %s response has an invalid shape", op)
	}
	return nil
}

func (c *probeClient) authenticate(ctx context.Context, creds Credentials, expected int64, write bool) error {
	c.token, c.allowWrite = "", false
	if creds.ClientID == "" || creds.Secret == "" || expected <= 0 {
		return errors.New("testnet credentials and expected subaccount are required")
	}
	var clock int64
	if err := c.request(ctx, "public/get_time", struct{}{}, &clock); err != nil {
		return err
	}
	timestamp := c.now().UnixMilli()
	if clock <= 0 || clock-timestamp > 30_000 || timestamp-clock > 30_000 {
		return errors.New("testnet clock is outside the probe tolerance")
	}
	nonceBytes := make([]byte, 16)
	if _, err := rand.Read(nonceBytes); err != nil {
		return errors.New("cannot create testnet signing nonce")
	}
	nonce := hex.EncodeToString(nonceBytes)
	sig := hmac.New(sha256.New, []byte(creds.Secret))
	sig.Write([]byte(strconv.FormatInt(timestamp, 10) + "\n" + nonce + "\n"))
	var auth struct {
		Scope string `json:"scope"`
		Token string `json:"access_token"`
		Type  string `json:"token_type"`
	}
	scope, trade := probeReadScope, "read"
	if write {
		scope, trade = probeWriteScope, "read_write"
	}
	if err := c.request(ctx, "public/auth", map[string]any{"grant_type": "client_signature", "client_id": creds.ClientID, "timestamp": timestamp,
		"nonce": nonce, "signature": hex.EncodeToString(sig.Sum(nil)), "scope": scope}, &auth); err != nil {
		return err
	}
	if !validProbeScope(auth.Scope, trade) || !strings.EqualFold(auth.Type, "bearer") || !tokenShape(auth.Token) {
		return errors.New("testnet token scope could not be verified")
	}
	c.token = auth.Token
	var identity struct {
		ID       int64  `json:"id"`
		Type     string `json:"type"`
		Currency string `json:"currency"`
	}
	if err := c.request(ctx, "private/get_account_summary", map[string]any{"currency": "USDC", "extended": true}, &identity); err != nil {
		c.token = ""
		return err
	}
	if identity.ID != expected || identity.Type != "subaccount" || identity.Currency != "USDC" {
		c.token = ""
		return errors.New("testnet subaccount identity does not match")
	}
	c.allowWrite = write
	return nil
}

func validProbeScope(scope, trade string) bool {
	seen := map[string]bool{}
	for field := range strings.FieldsSeq(scope) {
		key, value, ok := strings.Cut(field, ":")
		if !ok || seen[key] || value == "" {
			return false
		}
		seen[key] = true
		switch key {
		case "account":
			if value != "read" {
				return false
			}
		case "trade":
			if value != trade {
				return false
			}
		case "wallet", "block_trade", "block_rfq":
			if value != "none" {
				return false
			}
		case "session", "ip":
			if !tokenShape(value) {
				return false
			}
		case "expires":
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 300 {
				return false
			}
		default:
			return false
		}
	}
	return seen["account"] && seen["trade"]
}

func tokenShape(token string) bool {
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
