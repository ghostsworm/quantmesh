package shadow

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// GridReadAccess selects an explicitly trusted QuantMesh origin. Use a
// session ID supplied separately, never a credential in the URL.
type GridReadAccess struct {
	Origin    string
	SessionID string
}

// GridAccountObservation reports the gross runtime book separately from the
// verified inventory used for decisions. QuantMesh does not yet certify net BTC.
type GridAccountObservation struct {
	Status string               `json:"status"`
	Book   *GridBookObservation `json:"book,omitempty"`
}

type GridBookObservation struct {
	ObservedAt   time.Time `json:"observed_at"`
	Ready        bool      `json:"book_ready"`
	GrossBTC     string    `json:"gross_inventory_btc"`
	PendingBTC   string    `json:"pending_buys_btc"`
	PendingCount int       `json:"pending_count"`
	UnknownCount int       `json:"unknown_count"`
}

func quantMeshURL(origin, botID string) (*url.URL, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" || (u.Path != "" && u.Path != "/") || !identifierSyntax.MatchString(botID) {
		return nil, errors.New("invalid QuantMesh origin or Bot ID")
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	if u.Scheme != "https" && !(u.Scheme == "http" && (strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback()))) {
		return nil, errors.New("QuantMesh evidence requires HTTPS or a local loopback address")
	}
	u.Path = "/api/bots/" + botID + "/put-shadow-evidence"
	return u, nil
}

func collectGridAccount(ctx context.Context, client *http.Client, scope Scope, access GridReadAccess, now time.Time) GridAccountObservation {
	u, err := quantMeshURL(access.Origin, scope.BotID)
	if err != nil {
		return GridAccountObservation{Status: "invalid_grid_origin"}
	}
	cookie := &http.Cookie{Name: "session_id", Value: access.SessionID}
	if !safeHeaderToken(access.SessionID) || cookie.Valid() != nil {
		return GridAccountObservation{Status: "missing_grid_admin_session"}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return GridAccountObservation{Status: "grid_request_unavailable"}
	}
	req.AddCookie(cookie)
	resp, err := client.Do(req)
	if err != nil {
		return GridAccountObservation{Status: "grid_request_unavailable"}
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return GridAccountObservation{Status: "grid_admin_session_rejected"}
	}
	if resp.StatusCode != http.StatusOK {
		return GridAccountObservation{Status: "grid_request_unavailable"}
	}
	var data struct {
		BotID     string               `json:"bot_id"`
		AccountID string               `json:"account_id"`
		Book      *GridBookObservation `json:"book"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxInputBytes)).Decode(&data); err != nil {
		return GridAccountObservation{Status: "grid_response_unverified"}
	}
	if data.BotID != scope.BotID || data.AccountID != scope.GridAccountID {
		return GridAccountObservation{Status: "grid_scope_mismatch"}
	}
	if data.Book == nil || !data.Book.Ready {
		return GridAccountObservation{Status: "grid_book_unverified"}
	}
	// Allow a small request/response interval, while rejecting stale/cached observations.
	if data.Book.ObservedAt.Before(now.Add(-deribitRequestTimeout)) || data.Book.ObservedAt.After(now.Add(deribitRequestTimeout)) ||
		!decimalSyntax.MatchString(data.Book.GrossBTC) || strings.HasPrefix(data.Book.GrossBTC, "-") ||
		!decimalSyntax.MatchString(data.Book.PendingBTC) || strings.HasPrefix(data.Book.PendingBTC, "-") || data.Book.PendingCount < 0 || data.Book.UnknownCount < 0 {
		return GridAccountObservation{Status: "grid_response_unverified"}
	}
	return GridAccountObservation{Status: "net_inventory_unverified", Book: data.Book}
}

func matchesPendingBuys(grid *gridSnapshot, book *GridBookObservation) bool {
	if grid.OpenBuys == nil {
		return false
	}
	want, err := decimal.NewFromString(book.PendingBTC)
	if err != nil {
		return false
	}
	got := decimal.Zero
	count := 0
	for _, buy := range grid.OpenBuys {
		if !buy.Remaining.nonnegative() {
			return false
		}
		got = got.Add(buy.Remaining.Decimal)
		if buy.Remaining.IsPositive() {
			count++
		}
	}
	return count == book.PendingCount && got.Equal(want)
}
