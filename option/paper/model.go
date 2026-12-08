// Package paper simulates opening admission for protective Put strategies. It
// has no venue, credentials, production database or live order integration.
package paper

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"time"
)

const (
	// The simulation uses integer satoshis and parts per million. These bounds
	// keep all reservations and ratio products within a signed 64-bit integer.
	maxSat     int64 = 1_000_000_000_000
	ratioScale int64 = 1_000_000
	maxBots          = 32
	maxOrders        = 10_000

	reserve       = "reserve"
	fill          = "fill"
	unknown       = "mark_unknown"
	confirmOpen   = "confirm_open"
	cancelRequest = "cancel_request"
	cancelConfirm = "cancel_confirm"
	protection    = "protection"
	tick          = "tick"
	pause         = "pause"
	resume        = "resume"
	reduce        = "reduce_inventory"

	open          = "open"
	uncertain     = "unknown"
	cancelPending = "cancel_pending"
	canceled      = "canceled"
	filled        = "filled"
	manual        = "manual"
	circuit       = "circuit_breaker"
)

var identifier = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,95}$`)
var ErrConflict = errors.New("paper identity or revision conflict")

// Protection is confirmed quantity from a simulation fixture. Deadline is the
// earliest applicable protection cutoff or evidence expiry, not the order time.
type Protection struct {
	Revision   int64     `json:"revision"`
	Verified   bool      `json:"verified"`
	CoveredSat int64     `json:"covered_sat"`
	Deadline   time.Time `json:"deadline"`
}

// Seed is the initial group snapshot, including already admitted orders. A
// group established below its limit may be seeded but starts blocked.
type Seed struct {
	GroupID            string           `json:"group_id"`
	At                 time.Time        `json:"at"`
	MinimumCoveragePPM int64            `json:"minimum_coverage_ppm"`
	MaxExposureSat     int64            `json:"max_exposure_sat"`
	Inventory          map[string]int64 `json:"inventory_sat_by_bot"`
	Orders             []Order          `json:"orders,omitempty"`
	Protection         *Protection      `json:"protection,omitempty"`
	PutWalletMicros    *int64           `json:"put_wallet_usdc_micros,omitempty"`
}

// Order preserves cumulative gross fills and its remaining reservation.
type Order struct {
	ID          string `json:"order_id"`
	BotID       string `json:"bot_id"`
	QuantitySat int64  `json:"quantity_sat"`
	FilledSat   int64  `json:"filled_sat"`
	Status      string `json:"status"`
}

func (o Order) remaining() int64 {
	if o.Status == filled || o.Status == canceled {
		return 0
	}
	return o.QuantitySat - o.FilledSat
}

// Event is a simulated economic transition. Stable event IDs are required
// for safe replay; CancelConfirm and ConfirmOpen require cumulative fill evidence.
type Event struct {
	ID            string      `json:"event_id"`
	At            time.Time   `json:"at"`
	Kind          string      `json:"kind"`
	BotID         string      `json:"bot_id,omitempty"`
	OrderID       string      `json:"order_id,omitempty"`
	QuantitySat   int64       `json:"quantity_sat,omitempty"`
	FeeSat        *int64      `json:"fee_sat,omitempty"`
	CumulativeSat *int64      `json:"cumulative_fill_sat,omitempty"`
	Protection    *Protection `json:"protection,omitempty"`
	Source        string      `json:"source,omitempty"`
	HoldRevision  int64       `json:"hold_revision,omitempty"`
	Put           *PutEvent   `json:"put,omitempty"`
}

// Snapshot exposes amounts in integer satoshis and the active admission holds.
type Snapshot struct {
	GroupID            string           `json:"group_id"`
	At                 time.Time        `json:"at"`
	InventorySat       int64            `json:"inventory_sat"`
	PendingSat         int64            `json:"pending_sat"`
	ProjectedSat       int64            `json:"projected_sat"`
	AvailableSat       int64            `json:"available_sat"`
	PolicyFingerprint  string           `json:"policy_fingerprint,omitempty"`
	MinimumCoveragePPM int64            `json:"minimum_coverage_ppm"`
	MaxExposureSat     int64            `json:"max_exposure_sat"`
	InventoryByBot     map[string]int64 `json:"inventory_sat_by_bot"`
	Protection         *Protection      `json:"protection,omitempty"`
	PutPortfolio       *PutPortfolio    `json:"put_portfolio,omitempty"`
	Holds              []string         `json:"holds,omitempty"`
	Orders             map[string]Order `json:"orders"`
}

type state struct {
	GroupID            string
	At                 time.Time
	MinimumCoveragePPM int64
	MaxExposureSat     int64
	Inventory          map[string]int64
	Orders             map[string]Order
	Protection         *Protection
	Holds              map[string]holdState
	PolicyFingerprint  string        `json:",omitempty"`
	PutPortfolio       *PutPortfolio `json:",omitempty"`
}

type holdState struct {
	Revision int64
	Paused   bool
}

func newState(seed Seed) (state, error) {
	s := state{GroupID: seed.GroupID, At: seed.At.UTC(), MinimumCoveragePPM: seed.MinimumCoveragePPM, MaxExposureSat: seed.MaxExposureSat,
		Inventory: seed.Inventory, Orders: make(map[string]Order, len(seed.Orders)), Protection: seed.Protection, Holds: map[string]holdState{}}
	if !identifier.MatchString(s.GroupID) || s.At.IsZero() || s.MinimumCoveragePPM <= 0 || s.MinimumCoveragePPM > ratioScale ||
		s.MaxExposureSat <= 0 || s.MaxExposureSat > maxSat || len(s.Inventory) == 0 || len(s.Inventory) > maxBots || len(seed.Orders) > maxOrders {
		return state{}, errors.New("invalid paper seed: scope, time, limits or size")
	}
	var total int64
	for bot, qty := range s.Inventory {
		if !identifier.MatchString(bot) || qty < 0 || qty > maxSat-total {
			return state{}, errors.New("invalid paper seed inventory")
		}
		total += qty
	}
	for _, order := range seed.Orders {
		_, hasBot := s.Inventory[order.BotID]
		_, duplicate := s.Orders[order.ID]
		if !hasBot || duplicate || !identifier.MatchString(order.ID) || order.QuantitySat <= 0 || order.QuantitySat > maxSat ||
			order.FilledSat < 0 || order.FilledSat >= order.QuantitySat || order.remaining() > maxSat-total ||
			(order.Status != open && order.Status != uncertain && order.Status != cancelPending) {
			return state{}, errors.New("invalid paper seed order")
		}
		s.Orders[order.ID] = order
		total += order.remaining()
	}
	if s.Protection != nil {
		if !validProtection(*s.Protection) {
			return state{}, errors.New("invalid paper seed protection")
		}
		p := *s.Protection
		p.Deadline = p.Deadline.UTC()
		s.Protection = &p
	}
	return s, nil
}

func validProtection(p Protection) bool {
	if p.Revision <= 0 || p.CoveredSat < 0 || p.CoveredSat > maxSat {
		return false
	}
	if p.Verified {
		return !p.Deadline.IsZero()
	}
	return p.CoveredSat == 0 && p.Deadline.IsZero()
}

func (s state) view(at time.Time) Snapshot {
	v := Snapshot{GroupID: s.GroupID, At: at, InventoryByBot: s.Inventory, Orders: s.Orders, Protection: s.Protection,
		PolicyFingerprint: s.PolicyFingerprint, MinimumCoveragePPM: s.MinimumCoveragePPM, MaxExposureSat: s.MaxExposureSat}
	for _, qty := range s.Inventory {
		v.InventorySat += qty
	}
	for _, order := range s.Orders {
		v.PendingSat += order.remaining()
		if order.Status == uncertain {
			v.Holds = addHold(v.Holds, "unresolved_order")
		}
	}
	v.ProjectedSat = v.InventorySat + v.PendingSat
	for name, hold := range s.Holds {
		if hold.Paused {
			v.Holds = addHold(v.Holds, name)
		}
	}
	if v.ProjectedSat >= s.MaxExposureSat {
		v.Holds = addHold(v.Holds, "exposure_limit")
	}
	if s.PutPortfolio != nil {
		v.PutPortfolio = s.PutPortfolio
		v.Protection = s.PutPortfolio.coverage(at)
		if s.PutPortfolio.hasUnknown() {
			v.Holds = addHold(v.Holds, "put_order_unverified")
		}
	}
	if v.Protection == nil || !v.Protection.Verified {
		v.Holds = addHold(v.Holds, "protection_unverified")
	} else if !at.Before(v.Protection.Deadline) {
		v.Holds = addHold(v.Holds, "protection_expired")
	} else {
		capacity := v.Protection.CoveredSat * ratioScale / s.MinimumCoveragePPM
		if capacity < v.ProjectedSat {
			v.Holds = addHold(v.Holds, "coverage_below_minimum")
		}
		if len(v.Holds) == 0 {
			v.AvailableSat = min(capacity, s.MaxExposureSat) - v.ProjectedSat
		}
	}
	sort.Strings(v.Holds)
	return v
}

func addHold(holds []string, hold string) []string {
	if slices.Contains(holds, hold) {
		return holds
	}
	return append(holds, hold)
}

func checkEvent(e Event) error {
	if !identifier.MatchString(e.ID) || e.At.IsZero() {
		return errors.New("paper event requires an ID and simulation time")
	}
	invalid := func() error { return fmt.Errorf("invalid fields for paper event %s", e.Kind) }
	if e.Kind == putTransition {
		if e.Put == nil || e.BotID != "" || e.OrderID != "" || e.QuantitySat != 0 || e.FeeSat != nil ||
			e.CumulativeSat != nil || e.Protection != nil || e.Source != "" || e.HoldRevision != 0 {
			return invalid()
		}
		return e.Put.validate()
	}
	if e.Put != nil || e.QuantitySat < 0 || e.QuantitySat > maxSat {
		return invalid()
	}
	var reqBot, reqOrder, qty, fee, cumulative, proof, source bool
	switch e.Kind {
	case reserve:
		reqBot, reqOrder, qty = true, true, true
	case fill:
		reqBot, reqOrder, qty, fee = true, true, true, true
	case unknown, cancelRequest:
		reqBot, reqOrder = true, true
	case cancelConfirm, confirmOpen:
		reqBot, reqOrder, cumulative = true, true, true
	case protection:
		proof = true
	case pause, resume:
		source = true
	case reduce:
		reqBot, qty = true, true
	case tick:
	default:
		return invalid()
	}
	if reqBot != (e.BotID != "") || reqOrder != (e.OrderID != "") || qty != (e.QuantitySat > 0) || fee != (e.FeeSat != nil) ||
		cumulative != (e.CumulativeSat != nil) || proof != (e.Protection != nil) || source != (e.Source != "") {
		return invalid()
	}
	if (reqBot && !identifier.MatchString(e.BotID)) || (reqOrder && !identifier.MatchString(e.OrderID)) ||
		(fee && (*e.FeeSat < 0 || *e.FeeSat > e.QuantitySat)) || (cumulative && (*e.CumulativeSat < 0 || *e.CumulativeSat > maxSat)) ||
		(proof && !validProtection(*e.Protection)) || (source && e.Source != manual && e.Source != circuit) ||
		(source && e.HoldRevision <= 0) || (!source && e.HoldRevision != 0) {
		return invalid()
	}
	return nil
}

func (s *state) apply(e Event) (string, error) {
	if e.At.Before(s.At) {
		return "", fmt.Errorf("paper event predates ledger: %w", ErrConflict)
	}
	if e.BotID != "" {
		if _, known := s.Inventory[e.BotID]; !known {
			return "", errors.New("paper event references an unknown bot")
		}
	}
	switch e.Kind {
	case tick:
	case pause:
		if e.HoldRevision <= s.Holds[e.Source].Revision {
			return "", fmt.Errorf("paper hold revision must advance: %w", ErrConflict)
		}
		s.Holds[e.Source] = holdState{Revision: e.HoldRevision, Paused: true}
	case resume:
		current := s.Holds[e.Source]
		if !current.Paused || e.HoldRevision != current.Revision {
			return "", fmt.Errorf("paper resume does not match current hold: %w", ErrConflict)
		}
		s.Holds[e.Source] = holdState{Revision: current.Revision}
	case protection:
		if s.PutPortfolio != nil {
			return "", errors.New("integrated paper protection must come from confirmed Put holdings")
		}
		if s.Protection != nil && e.Protection.Revision <= s.Protection.Revision {
			return "", fmt.Errorf("paper protection revision must advance: %w", ErrConflict)
		}
		s.Protection = e.Protection
	case reduce:
		if e.QuantitySat > s.Inventory[e.BotID] {
			return "", errors.New("paper reduction exceeds simulated net inventory")
		}
		s.Inventory[e.BotID] -= e.QuantitySat
	case reserve:
		if _, exists := s.Orders[e.OrderID]; exists {
			return "", fmt.Errorf("paper order already exists: %w", ErrConflict)
		}
		v := s.view(e.At)
		if len(v.Holds) != 0 {
			return "opening_blocked", nil
		}
		if e.QuantitySat > v.AvailableSat {
			return "insufficient_opening_capacity", nil
		}
		if len(s.Orders) >= maxOrders {
			return "simulation_order_limit", nil
		}
		s.Orders[e.OrderID] = Order{ID: e.OrderID, BotID: e.BotID, QuantitySat: e.QuantitySat, Status: open}
	default:
		order, exists := s.Orders[e.OrderID]
		if !exists || order.BotID != e.BotID || order.Status == canceled || order.Status == filled {
			return "", fmt.Errorf("paper order transition has no matching active order: %w", ErrConflict)
		}
		switch e.Kind {
		case fill:
			if e.QuantitySat > order.remaining() {
				return "", fmt.Errorf("paper fill exceeds remaining quantity: %w", ErrConflict)
			}
			order.FilledSat += e.QuantitySat
			s.Inventory[e.BotID] += e.QuantitySat - *e.FeeSat
			if order.FilledSat == order.QuantitySat {
				order.Status = filled
			}
		case unknown:
			order.Status = uncertain
		case cancelRequest:
			if order.Status != uncertain {
				order.Status = cancelPending
			}
		case confirmOpen, cancelConfirm:
			if *e.CumulativeSat != order.FilledSat {
				return "", fmt.Errorf("confirmed cumulative fill requires reconciliation: %w", ErrConflict)
			}
			if e.Kind == cancelConfirm {
				order.Status = canceled
			} else if order.Status == uncertain {
				order.Status = open
			}
		}
		s.Orders[e.OrderID] = order
	}
	return "applied", nil
}
