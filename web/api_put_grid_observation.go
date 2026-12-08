package web

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"quantmesh/config"
	"quantmesh/execution"
	"quantmesh/option/shadow"
	"quantmesh/storage"
)

const (
	maxPutCandidateSat         int64 = 1_000_000_000_000
	putCandidateRatioScale     int64 = 1_000_000
	putCandidateGridAge              = 45 * time.Second
	putCandidateRequestTimeout       = 40 * time.Second
)

var putObservationInFlight sync.Mutex

// PutGridAuditSnapshot is an internal runtime observation, not a market order
// request. Individual order identifiers are never returned by the API.
type PutGridAuditSnapshot struct {
	Scope          execution.IntentScope
	Book           *execution.GridExposureEvidence
	VenueOrders    int
	OwnedOpening   int
	Unclassified   int
	OrdersVerified bool
	WalletBTC      string
}

type putGridAuditObserver interface {
	ObservePutGridAudit(context.Context, string) (PutGridAuditSnapshot, error)
}

type putGridEvidenceResult struct {
	Status             string                      `json:"status"`
	LiveOpeningAllowed bool                        `json:"live_opening_allowed"`
	EvidenceHash       string                      `json:"evidence_hash,omitempty"`
	Observation        *storage.PutGridObservation `json:"observation,omitempty"`
	VenueOrders        int                         `json:"venue_open_orders"`
	OwnedOpening       int                         `json:"owned_opening_orders"`
	Unclassified       int                         `json:"unclassified_open_orders"`
}

func postPutGridObservation(c *gin.Context) {
	if !protectGroupsAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "admin_session_required"})
		return
	}
	// No client-supplied market evidence, quantities, account labels or tokens.
	if body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1)); err != nil || len(body) != 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "put_observation_does_not_accept_input"})
		return
	}
	if fileConfigManager == nil || botExtendedProvider == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "put_observer_unavailable"})
		return
	}
	cfg, err := fileConfigManager.GetConfig()
	if err != nil || cfg == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "config_unavailable"})
		return
	}
	group, found := findObservedPutGroup(cfg, c.Param("id"))
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "armed_mainnet_put_group_not_found"})
		return
	}
	bot, ok := botExtendedProvider.GetBot(group.BotIDs[0])
	if !ok {
		c.JSON(http.StatusConflict, gin.H{"error": "grid_runtime_unavailable"})
		return
	}
	observer, ok := bot.(putGridAuditObserver)
	if !ok {
		c.JSON(http.StatusConflict, gin.H{"error": "grid_runtime_unavailable"})
		return
	}
	ss, ok := primaryStorageForAppConfig.(*storage.SQLStorage)
	if !ok || ss == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "put_observation_storage_unavailable"})
		return
	}
	if !putObservationInFlight.TryLock() {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "put_observation_in_progress"})
		return
	}
	defer putObservationInFlight.Unlock()
	ctx, cancel := context.WithTimeout(c.Request.Context(), putCandidateRequestTimeout)
	defer cancel()
	pull := func(ctx context.Context, g config.OptionProtectionGroup) (shadow.PutVenueEvidence, error) {
		return shadow.ObserveMainnetPutCoverage(ctx, g, shadow.DeribitReadCredentials{ExpectedAccountID: g.OptionAccount.SubaccountID,
			ClientID: os.Getenv("PUTSHADOW_DERIBIT_READ_CLIENT_ID"), ClientSecret: os.Getenv("PUTSHADOW_DERIBIT_READ_CLIENT_SECRET")})
	}
	report := capturePutObservation(ctx, cfg, group, observer, pull, func(o storage.PutGridObservation) (string, error) {
		// Configuration could change while the read-only venue calls are running.
		fileConfigManager.mu.RLock()
		defer fileConfigManager.mu.RUnlock()
		current := fileConfigManager.currentConfig
		next, found := findObservedPutGroup(current, group.ID)
		fingerprint, err := config.OptionProtectionFingerprint(next)
		if err != nil || !found || fingerprint != o.PolicyFingerprint || preserveArmedPutScope(cfg, current) != nil {
			return "", errOptionProtectionRevision
		}
		return ss.SavePutGridObservation(ctx, o)
	}, time.Now)
	c.JSON(http.StatusOK, report)
}

func findObservedPutGroup(cfg *config.Config, id string) (config.OptionProtectionGroup, bool) {
	if cfg != nil {
		for _, group := range cfg.OptionProtectionGroups {
			if group.ID == id && group.Mode == config.OptionProtectionShadow && group.GridOpeningGate == config.OptionProtectionHoldUnverified &&
				group.OptionAccount.Environment == "mainnet" && len(group.BotIDs) == 1 {
				return group, true
			}
		}
	}
	return config.OptionProtectionGroup{}, false
}

func capturePutObservation(ctx context.Context, cfg *config.Config, g config.OptionProtectionGroup, observer putGridAuditObserver,
	pull func(context.Context, config.OptionProtectionGroup) (shadow.PutVenueEvidence, error), save func(storage.PutGridObservation) (string, error), now func() time.Time) putGridEvidenceResult {
	out := putGridEvidenceResult{Status: "grid_evidence_unverified"}
	before, err := observer.ObservePutGridAudit(ctx, g.ID)
	if err != nil {
		return out
	}
	out.VenueOrders, out.OwnedOpening, out.Unclassified = before.VenueOrders, before.OwnedOpening, before.Unclassified
	if !before.OrdersVerified {
		return out
	}
	if before.VenueOrders != 0 {
		out.Status = "venue_orders_require_reconciliation"
		return out
	}
	if !auditMatchesConfiguration(cfg, g, before) || !validAuditBook(before.Book, now()) {
		return out
	}
	if _, ok := auditGridUpperSat(before.Book, before.WalletBTC); !ok {
		return out
	}
	puts, err := pull(ctx, g)
	if err != nil {
		out.Status = "put_venue_evidence_unverified"
		return out
	}
	after, err := observer.ObservePutGridAudit(ctx, g.ID)
	if err != nil || before.Scope != after.Scope || before.WalletBTC != after.WalletBTC || !sameAuditBook(before.Book, after.Book) || after.VenueOrders != 0 || !after.OrdersVerified {
		out.Status = "grid_changed_during_observation"
		return out
	}
	at := now().UTC()
	if !validAuditBook(before.Book, at) || !validAuditBook(after.Book, at) || puts.ObservedAt.Before(before.Book.ObservedAt) ||
		puts.ObservedAt.After(at) || !puts.ValidUntil.After(at) || puts.CoveredSat < 0 || puts.CoveredSat > maxPutCandidateSat {
		out.Status = "observation_stale_or_inconsistent"
		return out
	}
	upper, ok := auditGridUpperSat(after.Book, after.WalletBTC)
	if !ok {
		return out
	}
	key, err := before.Scope.Key()
	if err != nil {
		return out
	}
	fingerprint, err := config.OptionProtectionFingerprint(g)
	if err != nil {
		return out
	}
	if g.Risk.MinCoveragePPM <= 0 {
		return out
	}
	capacity := puts.CoveredSat * putCandidateRatioScale / g.Risk.MinCoveragePPM
	if capacity > g.Risk.MaxExposureSat {
		capacity = g.Risk.MaxExposureSat
	}
	headroom := capacity - upper
	if headroom < 0 {
		headroom = 0
	}
	deadline := puts.ValidUntil
	if gridDeadline := before.Book.ObservedAt.Add(putCandidateGridAge); gridDeadline.Before(deadline) {
		deadline = gridDeadline
	}
	o := storage.PutGridObservation{ScopeKey: key, GroupID: g.ID, PolicyFingerprint: fingerprint, ObservedAt: at, ValidUntil: deadline, CoveredSat: puts.CoveredSat,
		GridUpperSat: upper, ProjectedHeadroomSat: headroom}
	hash, err := save(o)
	if err != nil {
		out.Status = "observation_not_persisted"
		return out
	}
	out.Status = "audit_candidate_not_authority"
	out.EvidenceHash, out.Observation = hash, &o
	return out
}

func auditMatchesConfiguration(cfg *config.Config, g config.OptionProtectionGroup, s PutGridAuditSnapshot) bool {
	if len(g.BotIDs) != 1 || s.Scope.Bot != g.BotIDs[0] || s.Scope.Exchange != "Binance Spot" || s.Scope.Market != "spot" {
		return false
	}
	for _, b := range cfg.Bots {
		if config.BotIDOrGenerate(b) != s.Scope.Bot {
			continue
		}
		return b.Symbol == s.Scope.Symbol && s.Scope.Account == config.AccountScopeID(b.Exchange, cfg.Exchanges[b.Exchange])
	}
	return false
}

func sameAuditBook(a, b *execution.GridExposureEvidence) bool {
	return a != nil && b != nil && a.GrossQuantity == b.GrossQuantity && a.PendingQuantity == b.PendingQuantity && a.PendingCount == b.PendingCount && a.UnknownCount == b.UnknownCount
}

func validAuditBook(book *execution.GridExposureEvidence, now time.Time) bool {
	return book != nil && book.BookReady && book.UnknownCount == 0 && book.PendingCount == 0 && !book.ObservedAt.IsZero() && !book.ObservedAt.After(now) && now.Sub(book.ObservedAt) < putCandidateGridAge
}

func auditGridUpperSat(book *execution.GridExposureEvidence, wallet string) (int64, bool) {
	parse := func(raw string) (decimal.Decimal, error) {
		if len(raw) > 40 {
			return decimal.Zero, fmt.Errorf("exposure amount is oversized")
		}
		for _, r := range raw {
			if (r < '0' || r > '9') && r != '.' {
				return decimal.Zero, fmt.Errorf("invalid exposure decimal")
			}
		}
		return decimal.NewFromString(raw)
	}
	g, gErr := parse(book.GrossQuantity)
	p, pErr := parse(book.PendingQuantity)
	w, wErr := parse(wallet)
	if gErr != nil || pErr != nil || wErr != nil || g.IsNegative() || p.IsNegative() || !p.IsZero() || !g.Equal(w) {
		return 0, false
	}
	v := g.Add(p).Shift(8).Ceil()
	return v.IntPart(), !v.GreaterThan(decimal.NewFromInt(maxPutCandidateSat))
}
