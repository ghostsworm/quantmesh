package app

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"quantmesh/config"
	"quantmesh/exchange"
	"quantmesh/execution"
	"quantmesh/order"
	"quantmesh/position"
	"quantmesh/storage"
	"quantmesh/utils"
)

const (
	spotRecoveryMaxLots  = 32
	spotRecoveryDeadline = 30 * time.Second
	spotRecoveryBase     = "BTC"
)

var spotRecoveryDecimalSyntax = regexp.MustCompile(`^[0-9]{1,20}(\.[0-9]{1,18})?$`)

func validateOwnedSpotWalletConfig(cfg *config.Config, target config.SymbolConfig) error {
	if !strings.EqualFold(target.Exchange, "binance") || target.GetMarketType() != "spot" || target.GetDirection() != "LONG" {
		return fmt.Errorf("restore_owned requires a Binance spot long-only grid")
	}
	recoveryCanCancel := config.NormalizeSpotInventoryPolicy(target.SpotInventoryPolicy) == config.SpotInventoryPolicyRestoreOwnedCancelOpenings
	targetID := spotRecoveryConfigID(target.ID, target.Exchange, target.Symbol, target.GetMarketType())
	conflicts := func(exchangeName, market, symbol, id string) bool {
		return strings.EqualFold(exchangeName, target.Exchange) && market == "spot" &&
			(!strings.EqualFold(symbol, target.Symbol) || (recoveryCanCancel && id != targetID))
	}
	for _, bot := range cfg.Bots {
		if conflicts(bot.Exchange, bot.GetMarketType(), bot.Symbol, config.BotIDOrGenerate(bot)) {
			return fmt.Errorf("owned spot recovery requires a dedicated Binance spot wallet")
		}
	}
	for _, symbol := range cfg.Trading.Symbols {
		id := spotRecoveryConfigID(symbol.ID, symbol.Exchange, symbol.Symbol, symbol.GetMarketType())
		if conflicts(symbol.Exchange, symbol.GetMarketType(), symbol.Symbol, id) {
			return fmt.Errorf("owned spot recovery requires a dedicated Binance spot wallet")
		}
	}
	return nil
}

func spotRecoveryConfigID(id, venue, symbol, market string) string {
	if id != "" {
		return id
	}
	return config.GenerateBotID(venue, symbol, market)
}

// bootstrapOwnedSpotInventory is called under the executor's position snapshot
// barrier on a dedicated Binance BTC spot wallet. An exact wallet balance
// corroborates grid lots after all working orders have reached a verified end.
func bootstrapOwnedSpotInventory(ctx context.Context, executor *order.ExchangeOrderExecutor, gate *execution.OpeningGate, venue exchange.IExchange,
	backend runtimeIntentBackend, scope execution.IntentScope, book *execution.ExposureBook, grid *position.SuperPositionManager,
	signalInventory []execution.ExposurePosition) error {
	ctx, cancel := context.WithTimeout(ctx, spotRecoveryDeadline)
	defer cancel()
	if !strings.EqualFold(scope.Exchange, "Binance Spot") || scope.Market != "spot" || venue.GetName() != scope.Exchange || venue.GetMarketType() != scope.Market ||
		venue.GetBaseAsset() != spotRecoveryBase || grid.GetDirection() != "LONG" || len(signalInventory) != 0 {
		return fmt.Errorf("owned inventory recovery requires a Binance BTC spot long-only grid")
	}
	balance, hasBalance := venue.(exchange.SpotInventoryBalanceReader)
	orders, hasOrders := venue.(exchange.AccountOpenOrdersReader)
	fills, hasFills := venue.(exchange.OrderFillBatchSource)
	if backend == nil || !hasBalance || !hasOrders || !hasFills {
		return fmt.Errorf("owned spot recovery requires scoped storage, exact wallet, order and fill readers")
	}
	working, err := orders.GetAccountOpenOrders(ctx)
	if err != nil {
		return fmt.Errorf("verify account-wide spot orders before recovery: %w", err)
	}
	if working == nil || (len(working) != 0 && !grid.CancelsOwnedSpotOpeningsOnStartup()) {
		return fmt.Errorf("owned spot recovery requires an authoritative empty account-wide open-order snapshot")
	}
	journalErr := configureRuntimeIntentJournalWithGridRecovery(ctx, executor, gate, venue, backend, scope, false, true)
	if journalErr != nil && !executor.LoadedIntentRecoveryRequired(journalErr) {
		return journalErr
	}
	if err := recoverLegacySpotTerminalOrders(ctx, executor, grid, backend, scope, journalErr != nil, orders, working); err != nil {
		return err
	}
	if journalErr != nil {
		if err := configureRuntimeIntentJournalWithGridRecovery(ctx, executor, gate, venue, backend, scope, false, true); err != nil {
			return err
		}
	}
	lots, err := grid.OwnedSpotRecoveryLots(ctx)
	if err != nil {
		return fmt.Errorf("read owned spot slots: %w", err)
	}
	if len(lots) > spotRecoveryMaxLots {
		return fmt.Errorf("owned spot recovery exceeds the verification lot limit of %d", spotRecoveryMaxLots)
	}
	// The storage proof expects the local ID, not the venue broker decoration.
	for i := range lots {
		lots[i].EntryClientOrderID = utils.RemoveBrokerPrefix(strings.ToLower(scope.Exchange), lots[i].EntryClientOrderID)
		if strings.TrimSpace(lots[i].EntryClientOrderID) == "" {
			return fmt.Errorf("restored spot lot has no local client order ID")
		}
	}
	sort.Slice(lots, func(i, j int) bool { return lots[i].EntryOrderID < lots[j].EntryOrderID })
	if len(lots) > 0 {
		verified, err := backend.HasVerifiedExecutionOrderIDs(ctx, scope, lots)
		if err != nil {
			return fmt.Errorf("verify settled spot entry intents: %w", err)
		}
		if !verified {
			return fmt.Errorf("restored spot entry lacks settled owner intent and scoped fill-ledger evidence")
		}
	}

	before, err := readUnencumberedSpotBalance(ctx, balance)
	if err != nil {
		return err
	}
	owned := new(big.Rat)
	seenTrades := make(map[string]struct{})
	for _, lot := range lots {
		batch, err := fills.GetOrderFillBatch(ctx, scope.Symbol, lot.EntryOrderID)
		if err != nil {
			return fmt.Errorf("read spot entry %d fills: %w", lot.EntryOrderID, err)
		}
		qty, err := verifyOwnedSpotLot(scope, lot, batch, seenTrades)
		if err != nil {
			return fmt.Errorf("verify spot entry %d: %w", lot.EntryOrderID, err)
		}
		owned.Add(owned, qty)
	}
	if err := requireEmptySpotWalletOrders(ctx, orders); err != nil {
		return err
	}
	after, err := readUnencumberedSpotBalance(ctx, balance)
	if err != nil {
		return err
	}
	if before.Cmp(after) != 0 || owned.Cmp(after) != 0 {
		return fmt.Errorf("spot wallet changed or its balance does not exactly match owned grid inventory")
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("owned spot verification lost coordination: %w", err)
	}
	if gate.HasBlock("grid_cost_basis_unverified") || gate.HasBlock("unknown_orders") || gate.HasBlock("grid_runtime_state_unverified") || gate.HasBlock(order.IntentRecoveryBlock) {
		return fmt.Errorf("owned spot restoration still has unresolved grid accounting evidence")
	}
	if err := book.Seed(lots); err != nil {
		return fmt.Errorf("seed verified spot inventory: %w", err)
	}
	if owned.Sign() == 0 {
		grid.MarkGridRuntimeVenueFlatVerified()
	}
	grid.CompleteReconciliation()
	gate.Unblock(runtimeExposureBootstrapBlock)
	return nil
}

type scopedOrderFillBatchWriter interface {
	SaveOrderFillsAtomic([]*storage.OrderFill) error
}

// recoverLegacySpotTerminalOrders reconciles exact restored opening buy cursors
// and unsettled owned intents after verifying account-wide working orders.
func recoverLegacySpotTerminalOrders(ctx context.Context, executor *order.ExchangeOrderExecutor, grid *position.SuperPositionManager,
	backend runtimeIntentBackend, scope execution.IntentScope, pendingJournal bool, orders exchange.AccountOpenOrdersReader, working []*exchange.Order) error {
	seen := make(map[int64]bool)
	var refs []order.GridZeroFillRecoveryRef
	slots, err := grid.RestoredGridZeroFillRefs(ctx, spotRecoveryMaxLots)
	if err != nil {
		return err
	}
	for _, s := range slots {
		if seen[s.VenueOrderID] {
			return fmt.Errorf("duplicate venue order in restored slots")
		}
		seen[s.VenueOrderID] = true
		refs = append(refs, order.GridZeroFillRecoveryRef{ExposureKey: s.ExposureKey, ClientOrderID: s.ClientOrderID, VenueOrderID: s.VenueOrderID})
	}
	if pendingJournal {
		pending, err := executor.PendingGridZeroFillRecoveryRefs(spotRecoveryMaxLots)
		if err != nil {
			return err
		}
		for _, ref := range pending {
			if seen[ref.VenueOrderID] {
				continue
			}
			if len(refs) >= spotRecoveryMaxLots {
				return fmt.Errorf("too many standing terminal slot repairs")
			}
			seen[ref.VenueOrderID] = true
			refs = append(refs, ref)
		}
	}
	writer, _ := backend.(scopedOrderFillBatchWriter)
	if len(working) > 0 {
		if writer == nil {
			return fmt.Errorf("active spot opening recovery requires an owner-scoped fill ledger")
		}
		if err := cancelRestoredSpotOpenings(ctx, executor, orders, slots, working); err != nil {
			return err
		}
	}
	for _, ref := range refs {
		if err := executor.RecoverOwnedGridTerminalBuy(ctx, ref, func(proven order.GridZeroFillRecoveryRef, batch *exchange.OrderFillBatch) error {
			cursor := position.GridZeroFillRef{ExposureKey: proven.ExposureKey, ClientOrderID: proven.ClientOrderID, VenueOrderID: proven.VenueOrderID}
			if batch == nil {
				return fmt.Errorf("no execution batch for legacy order %d", proven.VenueOrderID)
			}
			if len(batch.Fills) == 0 {
				return grid.PersistRestoredGridZeroFill(ctx, cursor)
			}
			if writer == nil {
				return fmt.Errorf("terminal fills for legacy order %d require an owner-scoped fill ledger", proven.VenueOrderID)
			}
			rows, err := scopedLegacySpotEntryFills(scope, batch)
			if err != nil {
				return err
			}
			return grid.PersistRestoredGridTerminalBuy(ctx, cursor, batch, func() error {
				if err := writer.SaveOrderFillsAtomic(rows); err != nil {
					return fmt.Errorf("persist verified legacy entry fills for order %d: %w", proven.VenueOrderID, err)
				}
				return nil
			})
		}); err != nil {
			return fmt.Errorf("reconcile owned legacy order %d: %w", ref.VenueOrderID, err)
		}
	}
	return nil
}

func scopedLegacySpotEntryFills(scope execution.IntentScope, batch *exchange.OrderFillBatch) ([]*storage.OrderFill, error) {
	if batch == nil || len(batch.Fills) == 0 {
		return nil, fmt.Errorf("legacy entry fill batch is empty")
	}
	rows := make([]*storage.OrderFill, 0, len(batch.Fills))
	for i, fill := range batch.Fills {
		if fill == nil || strings.TrimSpace(fill.TradeID) == "" || fill.TradeTime <= 0 || fill.Price <= 0 || fill.Quantity <= 0 {
			return nil, fmt.Errorf("legacy entry fill %d has no complete identity", i)
		}
		price, err := spotRecoveryFillFloat(fill.PriceRaw, fill.Price)
		if err != nil {
			return nil, fmt.Errorf("legacy entry fill %d price: %w", i, err)
		}
		quantity, err := spotRecoveryFillFloat(fill.QuantityRaw, fill.Quantity)
		if err != nil {
			return nil, fmt.Errorf("legacy entry fill %d quantity: %w", i, err)
		}
		commission, err := spotRecoveryFillFloat(fill.CommissionRaw, fill.Commission)
		if err != nil {
			return nil, fmt.Errorf("legacy entry fill %d commission: %w", i, err)
		}
		row := &storage.OrderFill{
			Exchange: scope.Exchange, MarketType: scope.Market, AccountScope: scope.Account, Account: scope.Account,
			BotID: scope.Bot, Symbol: scope.Symbol, TradeID: fill.TradeID, OrderID: fill.OrderID, Side: "BUY",
			Price: price, Quantity: quantity, QuoteQuantity: fill.QuoteQuantity,
			Commission: commission, CommissionAsset: fill.CommissionAsset,
			CommissionQuote: fill.CommissionQuote, CommissionQuoteRate: fill.CommissionQuoteRate, CommissionQuoteKnown: fill.CommissionQuoteKnown,
			RealizedPnLAsset: fill.RealizedPnLAsset, TradeTime: time.UnixMilli(fill.TradeTime).UTC(),
		}
		if fill.RealizedPnLKnown {
			pnl := fill.RealizedPnL
			row.RealizedPnL = &pnl
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func spotRecoveryFillFloat(raw string, fallback float64) (float64, error) {
	if strings.TrimSpace(raw) != "" {
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
			return 0, fmt.Errorf("invalid exact venue decimal %q", raw)
		}
		return value, nil
	}
	if math.IsNaN(fallback) || math.IsInf(fallback, 0) || fallback < 0 {
		return 0, fmt.Errorf("invalid venue decimal")
	}
	return fallback, nil
}

type recoverySpotOpeningCanceller interface {
	CancelSpotOpeningForRecovery(context.Context, string, int64, string) error
}

func cancelRestoredSpotOpenings(ctx context.Context, executor *order.ExchangeOrderExecutor, reader exchange.AccountOpenOrdersReader,
	slots []position.GridZeroFillRef, working []*exchange.Order) error {
	canceller, ok := reader.(recoverySpotOpeningCanceller)
	if !ok || len(working) > spotRecoveryMaxLots {
		return fmt.Errorf("active spot recovery requires identity-bound cancellation and a bounded order snapshot")
	}
	byOrder := make(map[int64]position.GridZeroFillRef, len(slots))
	for _, slot := range slots {
		byOrder[slot.VenueOrderID] = slot
	}
	intentRef := func(slot position.GridZeroFillRef) order.GridZeroFillRecoveryRef {
		return order.GridZeroFillRecoveryRef{ExposureKey: slot.ExposureKey, ClientOrderID: slot.ClientOrderID, VenueOrderID: slot.VenueOrderID}
	}
	seen := make(map[int64]bool, len(working))
	// Validate the entire wallet snapshot before the first mutation.
	for _, active := range working {
		if active == nil {
			return fmt.Errorf("active spot recovery received an empty order row")
		}
		ref, found := byOrder[active.OrderID]
		if !found || seen[active.OrderID] {
			return fmt.Errorf("active spot order %d lacks a unique restored opening slot", active.OrderID)
		}
		seen[active.OrderID] = true
		if active.ExecutedQty < ref.AccountedQty {
			return fmt.Errorf("active spot order %d execution is below the restored slot cursor", active.OrderID)
		}
		if err := executor.VerifyRestoredGridActiveOpening(intentRef(ref), active, false); err != nil {
			return fmt.Errorf("verify active spot order %d: %w", active.OrderID, err)
		}
	}
	for _, active := range working {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := executor.VerifyRestoredGridActiveOpening(intentRef(byOrder[active.OrderID]), active, true); err != nil {
			return err
		}
	}
	for _, active := range working {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := canceller.CancelSpotOpeningForRecovery(ctx, active.Symbol, active.OrderID, active.ClientOrderID); err != nil {
			return fmt.Errorf("reconcile cancellation of owned spot order %d on next startup: %w", active.OrderID, err)
		}
	}
	return requireEmptySpotWalletOrders(ctx, reader)
}

func requireEmptySpotWalletOrders(ctx context.Context, reader exchange.AccountOpenOrdersReader) error {
	orders, err := reader.GetAccountOpenOrders(ctx)
	if err != nil {
		return fmt.Errorf("verify account-wide spot orders: %w", err)
	}
	if orders == nil || len(orders) != 0 {
		return fmt.Errorf("owned spot recovery requires an authoritative empty account-wide open-order snapshot")
	}
	return nil
}

func readUnencumberedSpotBalance(ctx context.Context, reader exchange.SpotInventoryBalanceReader) (*big.Rat, error) {
	freeRaw, lockedRaw, err := reader.SpotInventoryBalance(ctx)
	if err != nil {
		return nil, fmt.Errorf("read authoritative spot base balance: %w", err)
	}
	free, freeOK := spotRecoveryDecimal(freeRaw)
	locked, lockedOK := spotRecoveryDecimal(lockedRaw)
	if !freeOK || !lockedOK || locked.Sign() != 0 {
		return nil, fmt.Errorf("owned spot recovery requires verified free balance and no frozen BTC")
	}
	return free, nil
}

func spotRecoveryDecimal(raw string) (*big.Rat, bool) {
	if !spotRecoveryDecimalSyntax.MatchString(raw) {
		return nil, false
	}
	return new(big.Rat).SetString(raw)
}

func verifyOwnedSpotLot(scope execution.IntentScope, lot execution.ExposurePosition, batch *exchange.OrderFillBatch,
	seen map[string]struct{}) (*big.Rat, error) {
	if batch == nil || !batch.Complete || !batch.FillHistoryComplete || !batch.FeesComplete || batch.OrderID != lot.EntryOrderID ||
		(batch.ClientOrderID != lot.EntryClientOrderID && batch.ClientOrderID != utils.AddBrokerPrefix(strings.ToLower(scope.Exchange), lot.EntryClientOrderID)) || batch.Symbol != scope.Symbol ||
		batch.Side != exchange.SideBuy || !verifiedSpotEntryTerminal(batch.TerminalStatus) || batch.OrderUpdateTime <= 0 || batch.SourceRevision == "" || len(batch.Fills) == 0 {
		return nil, fmt.Errorf("missing complete fee-bearing terminal entry proof")
	}
	gross, baseFees := new(big.Rat), new(big.Rat)
	for _, f := range batch.Fills {
		if f == nil || f.OrderID != batch.OrderID || f.Symbol != scope.Symbol || f.Side != exchange.SideBuy ||
			strings.TrimSpace(f.TradeID) == "" || !f.CommissionKnown || strings.TrimSpace(f.CommissionAsset) == "" {
			return nil, fmt.Errorf("invalid spot execution identity or fee proof")
		}
		if _, duplicate := seen[f.TradeID]; duplicate {
			return nil, fmt.Errorf("duplicate spot execution ID")
		}
		seen[f.TradeID] = struct{}{}
		qty, qtyOK := spotRecoveryDecimal(f.QuantityRaw)
		fee, feeOK := spotRecoveryDecimal(f.CommissionRaw)
		if !qtyOK || qty.Sign() <= 0 || !feeOK {
			return nil, fmt.Errorf("invalid exact spot execution quantity or fee")
		}
		gross.Add(gross, qty)
		if f.CommissionAsset == spotRecoveryBase {
			if fee.Cmp(qty) > 0 {
				return nil, fmt.Errorf("base fee exceeds executed quantity")
			}
			baseFees.Add(baseFees, fee)
		}
	}
	executed, execOK := spotRecoveryDecimal(batch.ExecutedQuantityRaw)
	net := new(big.Rat).Sub(gross, baseFees)
	slotQty, slotOK := spotRecoveryDecimal(strconv.FormatFloat(lot.Quantity, 'f', -1, 64))
	slotGross, slotGrossOK := spotRecoveryDecimal(strconv.FormatFloat(lot.EntryExecutedQty, 'f', -1, 64))
	if !execOK || executed.Cmp(gross) != 0 || !slotGrossOK || slotGross.Cmp(gross) != 0 || !slotOK || slotQty.Sign() <= 0 || net.Cmp(slotQty) != 0 {
		return nil, fmt.Errorf("slot differs from exact entry net quantity; partial exits or rounded dust need further evidence")
	}
	return net, nil
}

func verifiedSpotEntryTerminal(status exchange.OrderStatus) bool {
	switch status {
	case exchange.OrderStatusFilled, exchange.OrderStatusCanceled, exchange.OrderStatusExpired:
		return true
	default:
		return false
	}
}
