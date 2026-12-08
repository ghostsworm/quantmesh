package shadow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

const (
	deribitPublicBase        = "https://www.deribit.com/api/v2/public/"
	deribitTestnetAPIBase    = "https://test.deribit.com/api/v2/"
	deribitCatalog           = "get_instruments"
	deribitBook              = "get_order_book"
	publicMarketSource       = "deribit_public"
	premiumFeeCapMilli       = 125
	maxDeribitResponse       = 8 << 20
	maxDeribitQuotes         = 8
	deribitBookDepth         = "20"
	deribitRequestTimeout    = 8 * time.Second
	deribitCollectionTimeout = 20 * time.Second
	maxWireNumberLength      = 64
)

// PreviewDeribit refreshes only public BTC linear-USDC option data. Account
// evidence remains the caller's imported snapshot, with its original timestamps.
func PreviewDeribit(ctx context.Context, input, accounts io.Reader) (Report, error) {
	return PreviewWithAccounts(ctx, input, accounts, AccountCollection{})
}

// AccountCollection opts into authenticated observation independently of public quotes.
// Neither connection offers order entry or a Bot mutation.
type AccountCollection struct {
	Deribit *DeribitReadCredentials
	Grid    *GridReadAccess
	// Testnet selects the isolated read-only endpoint. It requires a matching protection group.
	Testnet bool
}

// PreviewWithAccounts merges freshly collected evidence only into this evaluation.
func PreviewWithAccounts(ctx context.Context, input, accounts io.Reader, collection AccountCollection) (Report, error) {
	if collection.Testnet {
		return Report{}, errors.New("Deribit testnet observation requires a matching shadow protection group")
	}
	s, err := decodeDeribitInput(input, accounts)
	if err != nil {
		return Report{}, err
	}
	return collectShadowInputs(ctx, s, collection), nil
}

func collectShadowInputs(ctx context.Context, s snapshot, collection AccountCollection) Report {
	apiBase, publicBase, environment := deribitAPIBase, deribitPublicBase, "mainnet"
	if collection.Testnet {
		apiBase, publicBase, environment = deribitTestnetAPIBase, deribitTestnetAPIBase+"public/", "testnet"
	}
	client := readClient(false)
	defer client.CloseIdleConnections()
	var optionObservation *collectionStatus
	var gridObservation *GridAccountObservation
	if collection.Deribit != nil || collection.Grid != nil {
		privateClient := readClient(true)
		defer privateClient.CloseIdleConnections()
		if collection.Deribit != nil {
			accountCtx, cancel := context.WithTimeout(ctx, deribitAccountTimeout)
			reader := accountReader{client: privateClient, base: apiBase, now: time.Now}
			var status collectionStatus
			s.Puts, status = reader.collect(accountCtx, s.Scope, *collection.Deribit)
			cancel()
			optionObservation = &status
		}
		if collection.Grid != nil {
			status := collectGridAccount(ctx, privateClient, s.Scope, *collection.Grid, time.Now().UTC())
			gridObservation = &status
			if s.Grid != nil {
				if status.Book == nil {
					s.Grid.Evidence.Complete = false
					s.Grid.Evidence.Detail = status.Status
				} else if !matchesPendingBuys(s.Grid, status.Book) {
					s.Grid.Evidence.Complete = false
					s.Grid.Evidence.Detail = "grid_pending_disagrees_with_import"
				}
			}
		}
	}
	ctx, cancel := context.WithTimeout(ctx, deribitCollectionTimeout)
	defer cancel()
	r := previewDeribit(ctx, s, deribitPublic{client: client, base: publicBase, now: time.Now})
	r.PublicMarket.Environment = environment
	r.DeribitAccount, r.GridAccount = optionObservation, gridObservation
	return r
}

func readClient(private bool) *http.Client {
	transport := new(http.Transport)
	if defaultTransport, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = defaultTransport.Clone()
	}
	if private {
		transport.Proxy = nil
	}
	return &http.Client{Transport: transport, Timeout: deribitRequestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func decodeDeribitInput(input, accounts io.Reader) (snapshot, error) {
	s, err := decodeSnapshotFields(input)
	if err != nil || accounts == nil {
		return s, err
	}
	var supplied accountSnapshot
	if err := decodeJSON(accounts, &supplied); err != nil {
		return snapshot{}, fmt.Errorf("read imported account evidence: %w", err)
	}
	if supplied.Version != schemaVersion {
		return snapshot{}, fmt.Errorf("imported account evidence requires schema_version %d", schemaVersion)
	}
	// Replacing all three prevents stale data silently surviving an import.
	s.Grid, s.Puts, s.Budget = supplied.Grid, supplied.Puts, supplied.Budget
	return s, nil
}

type deribitPublic struct {
	client *http.Client
	base   string
	now    func() time.Time
}

type instrumentRow struct {
	Instrument string      `json:"instrument_name"`
	Base       string      `json:"base_currency"`
	Quote      string      `json:"quote_currency"`
	Settlement string      `json:"settlement_currency"`
	Kind       string      `json:"kind"`
	Type       string      `json:"instrument_type"`
	Index      string      `json:"price_index"`
	Right      string      `json:"option_type"`
	Active     bool        `json:"is_active"`
	Expiry     int64       `json:"expiration_timestamp"`
	Strike     json.Number `json:"strike"`
	Size       json.Number `json:"contract_size"`
	Min        json.Number `json:"min_trade_amount"`
}

type orderBook struct {
	Instrument string          `json:"instrument_name"`
	State      string          `json:"state"`
	At         int64           `json:"timestamp"`
	Bids       [][]json.Number `json:"bids"`
	Asks       [][]json.Number `json:"asks"`
}

// PublicMarket describes the bounded set of order books actually observed.
// An incomplete search does not prove the absence of a possible candidate.
type PublicMarket struct {
	Environment         string        `json:"environment,omitempty"`
	Status              string        `json:"status"`
	EligibleInstruments int           `json:"eligible_instruments"`
	QuotedBooks         int           `json:"quoted_books"`
	FailedBooks         int           `json:"failed_books"`
	Truncated           bool          `json:"truncated"`
	Books               []PublicQuote `json:"books,omitempty"`
}

// PublicQuote is a market observation, independent of whether account data is available.
type PublicQuote struct {
	Instrument    string    `json:"instrument"`
	At            time.Time `json:"quote_at"`
	State         string    `json:"state"`
	Fresh         bool      `json:"fresh"`
	ExpiresAt     time.Time `json:"expires_at"`
	StrikeUSD     string    `json:"strike_usd"`
	BidUSDCPerBTC *string   `json:"bid_usdc_per_btc,omitempty"`
	AskUSDCPerBTC *string   `json:"ask_usdc_per_btc,omitempty"`
}

func previewDeribit(ctx context.Context, s snapshot, c deribitPublic) Report {
	// Never fall back to the input's (possibly simulated) option book in online mode.
	s.Market, s.EvaluatedAt = nil, c.now().UTC()
	// A simulated account cannot provide evidence about an online preview.
	if s.Grid != nil && s.Grid.Evidence.Source != "imported" {
		s.Grid.Evidence.Complete = false
	}
	if s.Puts != nil && !s.Puts.online && s.Puts.Evidence.Source != "imported" {
		s.Puts.Evidence.Complete = false
	}
	if s.Budget != nil && s.Budget.Evidence.Source != "imported" {
		s.Budget.Evidence.Complete = false
	}
	public := PublicMarket{Status: "unsupported_scope_or_policy"}
	if s.Scope.Underlying == underlyingBTC && s.Scope.Market == marketSpot && s.Scope.Direction == directionLong && validStrikePolicy(s.Policy) && validQuotePolicy(s.Policy) {
		s.Market, public = collectMarket(ctx, c, s.Policy, s.EvaluatedAt)
	}
	s.EvaluatedAt = c.now().UTC()
	for i := range public.Books {
		book := &public.Books[i]
		book.Fresh = withinAge(book.At, s.EvaluatedAt, s.Policy.MaxQuoteAge) && !book.At.After(s.Market.Evidence.At)
		if !book.Fresh && public.Status == "ready" {
			public.Status = "partial"
		}
	}
	r := evaluate(s)
	r.PublicMarket = &public
	if s.Market == nil {
		r.Evidence["market"] = Observation{Source: publicMarketSource, Status: public.Status}
	}
	if r.Purchase.ReasonCode == "no_eligible_candidate" && (public.Truncated || public.Status == "partial") {
		r.Purchase.Status, r.Purchase.ReasonCode = decisionUnknown, "market_search_incomplete"
	}
	return r
}

func collectMarket(ctx context.Context, c deribitPublic, rules policy, at time.Time) (*marketSnapshot, PublicMarket) {
	var rows []instrumentRow
	p := PublicMarket{Status: "unavailable"}
	if err := c.get(ctx, deribitCatalog, url.Values{"currency": {currencyUSDC}, "kind": {"option"}, "expired": {"false"}}, &rows); err != nil || rows == nil {
		return nil, p
	}
	type listed struct {
		spec    contract
		minimum amount
	}
	seen := make(map[string]bool, len(rows))
	list := make([]listed, 0)
	for _, row := range rows {
		if !isLinearPut(row) || !row.Active {
			continue
		}
		spec, minimum, verified := linearContract(row)
		if !verified || seen[row.Instrument] {
			return nil, p
		}
		seen[row.Instrument] = true
		life := spec.Expiry.Sub(at)
		if boundedByStrikeAndCutoff(spec, rules, at) && life >= time.Duration(rules.MinCandidateLife)*time.Second && life <= time.Duration(rules.MaxCandidateLife)*time.Second {
			list = append(list, listed{spec, minimum})
		}
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i].spec, list[j].spec
		if !a.Expiry.Equal(b.Expiry) {
			return a.Expiry.Before(b.Expiry)
		}
		if !a.Strike.Equal(b.Strike.Decimal) {
			return a.Strike.GreaterThan(b.Strike.Decimal)
		}
		return a.Instrument < b.Instrument
	})
	p.EligibleInstruments = len(list)
	p.Truncated = len(list) > maxDeribitQuotes
	p.Status = "ready"
	market := &marketSnapshot{public: true, Candidates: make([]quotedPut, 0, min(len(list), maxDeribitQuotes))}
	for _, item := range list[:min(len(list), maxDeribitQuotes)] {
		var book orderBook
		if err := c.get(ctx, deribitBook, url.Values{"instrument_name": {item.spec.Instrument}, "depth": {deribitBookDepth}}, &book); err != nil {
			p.FailedBooks++
			continue
		}
		quote, summary, ok := convertBook(book, item.spec, item.minimum)
		if !ok {
			p.FailedBooks++
			continue
		}
		market.Candidates = append(market.Candidates, quote)
		p.Books = append(p.Books, summary)
	}
	p.QuotedBooks = len(p.Books)
	if p.FailedBooks != 0 {
		p.Status = "partial"
	}
	if p.QuotedBooks == 0 && p.FailedBooks != 0 {
		return nil, p
	}
	market.Evidence = evidence{Source: publicMarketSource, At: c.now().UTC(), Complete: true}
	return market, p
}

func isLinearPut(row instrumentRow) bool {
	return row.Base == underlyingBTC && row.Quote == currencyUSDC && row.Settlement == currencyUSDC &&
		row.Kind == "option" && row.Type == "linear" && row.Index == "btc_usdc" && row.Right == rightPut
}

func linearContract(row instrumentRow) (contract, amount, bool) {
	spec := contract{Instrument: row.Instrument, Venue: venueDeribit, Family: familyLinearUSDC, Underlying: row.Base,
		Right: row.Right, Quote: row.Quote, Settlement: row.Settlement, Strike: wireAmount(row.Strike), Expiry: time.UnixMilli(row.Expiry).UTC(), Multiplier: wireAmount(row.Size)}
	minimum := wireAmount(row.Min)
	valid := isLinearPut(row) && strings.HasPrefix(row.Instrument, "BTC_USDC-") && spec.hasIdentity() && spec.hasTerms() &&
		row.Expiry > 0 && minimum.positive() && spec.Multiplier.Equal(decimal.NewFromInt(1))
	return spec, minimum, valid
}

func convertBook(book orderBook, spec contract, minimum amount) (quotedPut, PublicQuote, bool) {
	if book.Instrument != spec.Instrument || book.At <= 0 || book.State == "" || book.Asks == nil || book.Bids == nil {
		return quotedPut{}, PublicQuote{}, false
	}
	at := time.UnixMilli(book.At).UTC()
	summary := PublicQuote{Instrument: spec.Instrument, At: at, ExpiresAt: spec.Expiry, StrikeUSD: spec.Strike.String()}
	switch book.State {
	case "open", "closed", "locked", "settlement", "delivered", "inactive":
		summary.State = book.State
	default:
		summary.State = "unrecognized"
	}
	// For the supported series one contract is one BTC. Deribit reports the
	// amount increment and order-book sizes in base BTC, never in USDC.
	feeRatio := decimal.New(premiumFeeCapMilli, -3)
	quote := quotedPut{Spec: spec, At: at, Active: book.State == "open", Step: minimum, Minimum: minimum,
		feePremiumRatio: &feeRatio, Asks: []askLevel{}}
	if len(book.Bids) > 0 {
		if len(book.Bids[0]) != 2 {
			return quotedPut{}, PublicQuote{}, false
		}
		quote.Bid = wireAmount(book.Bids[0][0])
		if !quote.Bid.positive() || !wireAmount(book.Bids[0][1]).positive() {
			return quotedPut{}, PublicQuote{}, false
		}
		summary.BidUSDCPerBTC = decimalText(quote.Bid.Decimal)
	}
	previous := decimal.Zero
	for _, level := range book.Asks {
		if len(level) != 2 {
			return quotedPut{}, PublicQuote{}, false
		}
		price, quantity := wireAmount(level[0]), wireAmount(level[1])
		if !price.positive() || !quantity.positive() || !price.GreaterThan(previous) {
			return quotedPut{}, PublicQuote{}, false
		}
		if summary.AskUSDCPerBTC == nil {
			summary.AskUSDCPerBTC = decimalText(price.Decimal)
		}
		previous = price.Decimal
		quote.Asks = append(quote.Asks, askLevel{Price: price, Contracts: quantity})
	}
	if quote.Bid.present && summary.AskUSDCPerBTC != nil && quote.Bid.GreaterThan(quote.Asks[0].Price.Decimal) {
		return quotedPut{}, PublicQuote{}, false
	}
	if len(quote.Asks) == 0 {
		quote.Bid = amount{Decimal: decimal.Zero, present: true}
	}
	return quote, summary, true
}

func wireAmount(n json.Number) amount {
	text := string(n)
	if len(text) == 0 || len(text) > maxWireNumberLength {
		return amount{}
	}
	value, err := decimal.NewFromString(text)
	if err != nil || value.Exponent() < -maxDecimalFractionDigits-maxWireNumberLength || value.Exponent() > maxDecimalIntegerDigits {
		return amount{}
	}
	if !decimalSyntax.MatchString(value.String()) {
		return amount{}
	}
	return amount{Decimal: value, present: true}
}

func (c deribitPublic) get(ctx context.Context, method string, query url.Values, result any) error {
	if method != deribitCatalog && method != deribitBook {
		return errors.New("unsupported public operation")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+method+"?"+query.Encode(), nil)
	if err != nil {
		return err
	}
	return readDeribitReply(c.client, req, result)
}

func readDeribitReply(client *http.Client, req *http.Request, result any) error {
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("public market HTTP status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDeribitResponse+1))
	if err != nil {
		return err
	}
	if len(data) > maxDeribitResponse {
		return errors.New("public market response too large")
	}
	var envelope struct {
		Version string          `json:"jsonrpc"`
		Error   json.RawMessage `json:"error"`
		Result  json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return err
	}
	if envelope.Version != "2.0" || (len(envelope.Error) != 0 && string(envelope.Error) != "null") || len(envelope.Result) == 0 || string(envelope.Result) == "null" {
		return errors.New("invalid public market response")
	}
	return json.Unmarshal(envelope.Result, result)
}
