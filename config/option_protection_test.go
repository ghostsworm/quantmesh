package config

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const protectionFixtureYAML = `app:
  current_exchange: binance
exchanges:
  binance:
    api_key: fixture-key
    secret_key: fixture-secret
bots:
  - id: "001"
    exchange: binance
    symbol: BTCUSDT
    market_type: spot
    direction: LONG
    price_interval: 100
    order_quantity: 20
    buy_window_size: 2
option_protection_groups:
  - schema_version: 1
    id: test-group
    mode: shadow
    bot_ids: ["001"]
    option_account:
      venue: deribit
      environment: mainnet
      subaccount_id: 70001
      contract_family: btc_linear_usdc
    risk:
      min_coverage_ppm: 500000
      target_coverage_ppm: 600000
      max_exposure_sat: 20000000
      max_overbuy_sat: 1000000
      min_strike_usd_cents: 8500000
      max_strike_usd_cents: 9500000
      max_limit_usdc_micros_per_btc: 1300000000
      max_spread_ppm: 50000
      max_evidence_age_seconds: 300
      max_quote_age_seconds: 60
      protection_cutoff_seconds: 86400
      renew_ahead_seconds: 259200
      min_remaining_seconds: 604800
      max_remaining_seconds: 2592000
    budget:
      max_order_usdc_micros: 25000000
      max_cycle_usdc_micros: 75000000
      max_rolling_usdc_micros: 150000000
      rolling_window_seconds: 2592000
`

func TestOptionProtectionRoundTrip(t *testing.T) {
	cfg, err := LoadConfigFromBytes([]byte(protectionFixtureYAML))
	if err != nil {
		t.Fatal(err)
	}
	want := cfg.OptionProtectionGroups
	if len(want) != 1 || !cfg.BotHasOptionProtectionGroup("001") {
		t.Fatal("missing protection group")
	}
	for _, format := range []struct {
		name   string
		encode func(any) ([]byte, error)
		read   func([]byte) (*Config, error)
	}{
		{"yaml", yaml.Marshal, LoadConfigFromBytes}, {"database json", json.Marshal, LoadConfigFromJSON},
	} {
		t.Run(format.name, func(t *testing.T) {
			encoded, err := format.encode(cfg)
			if err != nil {
				t.Fatal(err)
			}
			loaded, err := format.read(encoded)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(loaded.OptionProtectionGroups, want) {
				t.Fatal("config roundtrip lost protection policies")
			}
		})
	}
}

func TestOptionProtectionRejectsUnsafeGroups(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Config)
	}{
		{"live", func(c *Config) { c.OptionProtectionGroups[0].Mode = "live" }},
		{"missing member", func(c *Config) { c.OptionProtectionGroups[0].BotIDs = []string{"missing"} }},
		{"duplicate member", func(c *Config) {
			c.OptionProtectionGroups[0].BotIDs = append(c.OptionProtectionGroups[0].BotIDs, "001")
		}},
		{"reused account", func(c *Config) {
			g := c.OptionProtectionGroups[0]
			g.ID = "another"
			c.OptionProtectionGroups = append(c.OptionProtectionGroups, g)
		}},
		{"cross-group reused bot", func(c *Config) {
			g := c.OptionProtectionGroups[0]
			g.ID = "another"
			g.OptionAccount.SubaccountID++
			c.OptionProtectionGroups = append(c.OptionProtectionGroups, g)
		}},
		{"margin bot", func(c *Config) { c.Bots[0].UseSpotMargin = true }},
		{"short bot", func(c *Config) { c.Bots[0].Direction = "SHORT" }},
		{"not BTC", func(c *Config) { c.Bots[0].Symbol = "ETHUSDT" }},
		{"multi-strategy bot", func(c *Config) { c.Bots[0].Strategies = []StrategyInstance{{Type: "grid"}, {Type: "dca"}} }},
		{"wrong environment", func(c *Config) { c.Bots[0].Testnet = true }},
		{"minimum greater than target", func(c *Config) { c.OptionProtectionGroups[0].Risk.MinCoveragePPM = 700000 }},
		{"renewal window cannot fit", func(c *Config) { c.OptionProtectionGroups[0].Risk.RenewAheadSec = 700000 }},
		{"budget sublimit exceeds cycle", func(c *Config) { c.OptionProtectionGroups[0].Budget.MaxCycleUSDCMicros = 1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := LoadConfigFromBytes([]byte(protectionFixtureYAML))
			if err != nil {
				t.Fatal(err)
			}
			tc.edit(cfg)
			if err := cfg.ValidateOptionProtectionGroups(); err == nil {
				t.Fatal("unsafe protection settings accepted")
			}
		})
	}
}

func TestOptionProtectionDecodingRejectsUnknownFields(t *testing.T) {
	unsafe := strings.Replace(protectionFixtureYAML, "      venue: deribit", "      venue: deribit\n      unknown_field: false", 1)
	if _, err := LoadConfigFromBytes([]byte(unsafe)); err == nil {
		t.Fatal("unknown YAML field accepted")
	}
	var cfg Config
	if err := json.Unmarshal([]byte(`{"option_protection_groups":[{"mode":"paper","enable_live":true}]}`), &cfg); err == nil {
		t.Fatal("unknown JSON execution flag accepted")
	}
}
