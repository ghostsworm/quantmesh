package storage

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"quantmesh/config"
	"quantmesh/execution"
	"quantmesh/option/shadow"
)

const authorityTestGroup = "btc-protection"

func TestPutAuthorityPublicationRejectsImportedEvidence(t *testing.T) {
	s, scope, key, _ := putCapacityStore(t)
	fence, err := s.CapturePutGridPublicationFence(t.Context(), scope)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	fixture, err := os.Open("../tools/putshadow/testdata/protection-groups.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()
	group, err := config.ReadOptionProtectionExport(fixture, "btc-shadow-demo")
	if err != nil {
		t.Fatal(err)
	}
	group.ID, group.BotIDs = authorityTestGroup, []string{scope.Bot}
	group.GridOpeningGate, group.Mode = config.OptionProtectionHoldUnverified, config.OptionProtectionVerifiedGrid
	puts := shadow.PutVenueEvidence{ObservedAt: now, ValidUntil: now.Add(time.Second), CoveredSat: 2_000_000}
	if _, err := s.PublishPutGridAuthority(t.Context(), fence, group, puts, now, 0); !errors.Is(err, execution.ErrPutOpeningUnverified) {
		t.Fatalf("unsealed evidence accepted: %v", err)
	}
	if err := s.SaveExecutionIntent(t.Context(), key, "blocked", 0, putPayload(t, scope, "blocked", nil)); !errors.Is(err, execution.ErrPutOpeningUnverified) {
		t.Fatalf("imported evidence granted a reservation: %v", err)
	}
}

func TestPutAuthorityPublicationRolloverRequiresNewQuiescentFence(t *testing.T) {
	s, scope, key, _ := putCapacityStore(t)
	testPutAuthorityPublicationRollover(t, s, scope, key)
}

func testPutAuthorityPublicationRollover(t *testing.T, s *SQLStorage, scope execution.IntentScope, key string) {
	t.Helper()
	ctx := t.Context()
	fence, err := s.CapturePutGridPublicationFence(ctx, scope)
	if err != nil {
		t.Fatal(err)
	}
	publish := func(f PutGridPublicationFence) (int64, error) {
		return s.publishPutGridAuthority(ctx, f, authorityTestGroup, time.Now(), f.capturedAt.Add(30*time.Second), 1_000_000)
	}
	if rev, err := publish(fence); err != nil || rev != 1 {
		t.Fatalf("initial authority revision %d: %v", rev, err)
	}
	if _, err := s.CapturePutGridPublicationFence(ctx, scope); !errors.Is(err, execution.ErrPutOpeningUnverified) {
		t.Fatalf("live revision could be replaced: %v", err)
	}
	const cid = "pending-revision"
	if err := s.SaveExecutionIntent(ctx, key, cid, 0, putPayload(t, scope, cid, nil)); err != nil {
		t.Fatal(err)
	}
	expireFixtureAuthority(t, s, key)
	if _, err := s.CapturePutGridPublicationFence(ctx, scope); !errors.Is(err, execution.ErrPutOpeningUnverified) {
		t.Fatalf("pending intent allowed authority refresh: %v", err)
	}
	settled := func(p *putIntentProjection) {
		p.Settled = true
		p.Order = &struct {
			OrderID                             int64
			ClientOrderID, Symbol, Side, Status string
			ExecutedQty                         float64
		}{1, cid, scope.Symbol, "BUY", "CANCELED", .004}
	}
	if err := s.SaveExecutionIntent(ctx, key, cid, 1, putPayload(t, scope, cid, settled)); err != nil {
		t.Fatal(err)
	}
	candidate, err := s.CapturePutGridPublicationFence(ctx, scope)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveExecutionIntent(ctx, key, cid, 2, putPayload(t, scope, cid, settled)); err != nil {
		t.Fatal(err)
	}
	if _, err := publish(candidate); !errors.Is(err, execution.ErrPutOpeningUnverified) {
		t.Fatalf("journal changed but stale authority published: %v", err)
	}
	candidate, err = s.CapturePutGridPublicationFence(ctx, scope)
	if err != nil {
		t.Fatal(err)
	}
	if rev, err := publish(candidate); err != nil || rev != 2 {
		t.Fatalf("second authority revision %d: %v", rev, err)
	}
	if err := s.VerifyPutOpeningReservation(ctx, key, cid, authorityTestGroup); !errors.Is(err, execution.ErrPutOpeningUnverified) {
		t.Fatalf("prior revision reservation usable: %v", err)
	}
	if err := s.SaveExecutionIntent(ctx, key, "next-revision", 0, putPayload(t, scope, "next-revision", nil)); err != nil {
		t.Fatalf("fresh allowance could not reserve capacity: %v", err)
	}
}

func TestPutAuthorityPublicationConcurrentClaim(t *testing.T) {
	s, scope, key, path := putCapacityStore(t)
	other, err := NewSQLStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	testPutAuthorityPublicationConcurrentClaim(t, s, other, scope, key)
}

func testPutAuthorityPublicationConcurrentClaim(t *testing.T, s, other *SQLStorage, scope execution.IntentScope, key string) {
	t.Helper()
	var wg sync.WaitGroup
	start, result := make(chan struct{}), make(chan error, 2)
	for _, store := range []*SQLStorage{s, other} {
		fence, err := store.CapturePutGridPublicationFence(t.Context(), scope)
		if err != nil {
			t.Fatal(err)
		}
		wg.Go(func() {
			<-start
			_, err := store.publishPutGridAuthority(t.Context(), fence, authorityTestGroup, time.Now(), fence.capturedAt.Add(20*time.Second), 1_000_000)
			result <- err
		})
	}
	close(start)
	wg.Wait()
	close(result)
	published := 0
	for err := range result {
		if err == nil {
			published++
		}
	}
	if published != 1 {
		t.Fatalf("published %d times, want 1", published)
	}
	var rev, available int64
	if err := s.db.QueryRowContext(t.Context(), `SELECT evidence_revision,available_sat FROM put_grid_opening_authority WHERE scope_key=?`, key).Scan(&rev, &available); err != nil || rev != 1 || available != 1_000_000 {
		t.Fatalf("invalid final authority (%d, %d): %v", rev, available, err)
	}
}

func TestPutAuthorityPublicationDetectsUnprotectedInsertion(t *testing.T) {
	s, scope, key, _ := putCapacityStore(t)
	testPutAuthorityPublicationDetectsUnprotectedInsertion(t, s, s, scope, key)
}

func testPutAuthorityPublicationDetectsUnprotectedInsertion(t *testing.T, publisher, writer *SQLStorage, scope execution.IntentScope, key string) {
	t.Helper()
	fence, err := publisher.CapturePutGridPublicationFence(t.Context(), scope)
	if err != nil {
		t.Fatal(err)
	}
	const cid = "unprotected"
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(putPayload(t, scope, cid, nil), &payload); err != nil {
		t.Fatal(err)
	}
	delete(payload, "PutOpeningGroup")
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.SaveExecutionIntent(t.Context(), key, cid, 0, encoded); err != nil {
		t.Fatal(err)
	}
	if _, err := publisher.publishPutGridAuthority(t.Context(), fence, authorityTestGroup, time.Now(), fence.capturedAt.Add(20*time.Second), 1_000_000); !errors.Is(err, execution.ErrPutOpeningUnverified) {
		t.Fatalf("unsettled unprotected intent ignored: %v", err)
	}
}

func expireFixtureAuthority(t *testing.T, s *SQLStorage, key string) {
	t.Helper()
	if _, err := s.db.ExecContext(t.Context(), `UPDATE put_grid_opening_authority SET valid_until_ms=? WHERE scope_key=?`, time.Now().Add(-time.Millisecond).UnixMilli(), key); err != nil {
		t.Fatal(err)
	}
}
