package app

import (
	"errors"
	"strings"
	"testing"
	"time"

	"quantmesh/accounting"
	"quantmesh/config"
	"quantmesh/execution"
	"quantmesh/order"
	"quantmesh/position"
)

func putHoldFixture() (*config.Config, config.SymbolConfig) {
	bot := config.BotConfig{ID: "grid-fixture", Symbol: "BTCUSDT", MarketType: "spot", Direction: "LONG", Exchange: "binance", SpotInventoryPolicy: config.SpotInventoryPolicyRestoreOwned}
	group := config.OptionProtectionGroup{SchemaVersion: 1, ID: "grid-put", BotIDs: []string{bot.ID}, Mode: config.OptionProtectionShadow, GridOpeningGate: config.OptionProtectionHoldUnverified,
		OptionAccount: config.OptionProtectionAccount{Venue: "deribit", Environment: "mainnet", SubaccountID: 123, ContractFamily: "btc_linear_usdc"},
		Risk: config.OptionProtectionRisk{MinCoveragePPM: 500000, TargetCoveragePPM: 500000, MaxExposureSat: 20000000, MaxOverbuySat: 0, MinStrikeUSDCents: 5000000,
			MaxStrikeUSDCents: 6000000, MaxLimitUSDCMicrosPerBTC: 800000000, MaxSpreadPPM: 50000, MaxEvidenceAgeSec: 300, MaxQuoteAgeSec: 60,
			ProtectionCutoffSec: 86400, RenewAheadSec: 259200, MinRemainingSec: 604800, MaxRemainingSec: 2592000},
		Budget: config.OptionProtectionBudget{MaxOrderUSDCMicros: 100000000, MaxCycleUSDCMicros: 100000000, MaxRollingUSDCMicros: 100000000, RollingWindowSec: 2592000}}
	return &config.Config{Bots: []config.BotConfig{bot}, OptionProtectionGroups: []config.OptionProtectionGroup{group}}, config.BotConfigToSymbolConfig(bot)
}

func TestGridPutHoldStartupScope(t *testing.T) {
	for _, tc := range []struct {
		name    string
		change  func(*config.Config, *config.SymbolConfig)
		source  string
		rejects bool
	}{
		{"armed", nil, "option_protection:grid-put", false},
		{"unarmed shadow", func(c *config.Config, _ *config.SymbolConfig) { c.OptionProtectionGroups[0].GridOpeningGate = "" }, "", false},
		{"unarmed paper", func(c *config.Config, _ *config.SymbolConfig) {
			c.OptionProtectionGroups[0].GridOpeningGate = ""
			c.OptionProtectionGroups[0].Mode = "paper"
		}, "", false},
		{"armed paper", func(c *config.Config, _ *config.SymbolConfig) { c.OptionProtectionGroups[0].Mode = "paper" }, "", true},
		{"mirror changes market", func(_ *config.Config, s *config.SymbolConfig) { s.MarketType = "futures" }, "", true},
		{"mirror drops inventory verification", func(_ *config.Config, s *config.SymbolConfig) { s.SpotInventoryPolicy = "adopt_all" }, "", true},
		{"same-market replacement", func(_ *config.Config, s *config.SymbolConfig) { s.ID = "replacement" }, "", true},
		{"unrelated market", func(_ *config.Config, s *config.SymbolConfig) { s.ID, s.Symbol = "other", "ETHUSDT" }, "", false},
		{"mirror adds a strategy", func(_ *config.Config, s *config.SymbolConfig) {
			s.Strategies = []config.StrategyInstance{{Type: "grid"}, {Type: "dca"}}
		}, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, s := putHoldFixture()
			if tc.change != nil {
				tc.change(cfg, &s)
			}
			source, err := gridPutStartupHold(cfg, s)
			if source != tc.source || (err != nil) != tc.rejects {
				t.Fatalf("source=%q err=%v", source, err)
			}
		})
	}
}

func TestGridPutHoldBlocksPhysicalBuysWithoutBlockingReduction(t *testing.T) {
	cfg, symbol := putHoldFixture()
	source, err := gridPutStartupHold(cfg, symbol)
	if err != nil {
		t.Fatal(err)
	}
	ex := &ownedSpotVenue{runtimeJournalVenue: &runtimeJournalVenue{}}
	physical, _ := newJournalRuntime(ex, runtimeJournalScope())
	cfg.Trading.Symbol, cfg.Trading.MarketType, cfg.Trading.Direction = "BTCUSDT", "spot", "LONG"
	grid := &exchangeExecutorAdapter{executor: physical}
	spm := position.NewSuperPositionManager(cfg, grid, &positionExchangeAdapter{exchange: ex}, 2, 4)
	gate := spm.OpeningGate()
	installGridPutOpeningHold(gate, source)
	physical.SetOpeningGate(gate, "LONG")
	book, err := configureRuntimeExposure(physical, func() (float64, time.Time) { return 100, time.Now() })
	if err != nil {
		t.Fatal(err)
	}
	if err := book.Seed([]execution.ExposurePosition{{Key: "grid:LONG:100", Group: "grid", Leg: "LONG", Quantity: 0.1}}); err != nil {
		t.Fatal(err)
	}

	spm.PauseOpeningManually("operator")
	if err := spm.ReleaseManualOpeningPause(); err != nil {
		t.Fatal(err)
	}
	spm.SetMarketRiskPaused(true)
	spm.SetMarketRiskPaused(false)
	if !gate.HasBlock(source) || !strings.Contains(spm.GetOpeningPauseReason(), "Put") {
		t.Fatal("independent Put hold not visible after unrelated resume")
	}
	if err := accounting.ValidateGateSourceExceptions([]string{source}); err == nil {
		t.Fatal("recovery permit can bypass Put hold")
	}

	open := &order.OrderRequest{Symbol: "BTCUSDT", Side: "BUY", Price: 100, Quantity: 0.1, ClientOrderID: "blocked", PositionSide: "LONG"}
	if _, err := physical.PlaceOrder(open); !errors.Is(err, execution.ErrOpeningPaused) {
		t.Fatalf("buy err=%v", err)
	}
	if r := grid.BatchPlaceOrdersWithDetails([]*position.OrderRequest{{Symbol: "BTCUSDT", Side: "BUY", Price: 100, Quantity: 0.1, ClientOrderID: "blocked-batch"}}); len(r.PlacedOrders) != 0 {
		t.Fatalf("batch result: %+v", r)
	}
	if ex.sends != 0 {
		t.Fatalf("blocked requests reached venue: %d", ex.sends)
	}
	if _, err := physical.PlaceOrder(&order.OrderRequest{Symbol: "BTCUSDT", Side: "SELL", Price: 101, Quantity: 0.2, ClientOrderID: "oversell", PositionSide: "LONG", ExposureKey: "grid:LONG:100"}); err == nil || ex.sends != 0 {
		t.Fatalf("sell without sufficient inventory reached venue: %v", err)
	}
	close := &order.OrderRequest{Symbol: "BTCUSDT", Side: "SELL", Price: 101, Quantity: 0.1, ClientOrderID: "close", PositionSide: "LONG", ExposureKey: "grid:LONG:100"}
	if _, err := physical.PlaceOrder(close); err != nil || ex.sends != 1 {
		t.Fatalf("reducing sell: %v, sent %d", err, ex.sends)
	}
}
