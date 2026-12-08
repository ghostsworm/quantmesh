package main

import (
	"context"
	"io"
	"path/filepath"
	"testing"
	"time"

	"quantmesh/option/testnetprobe"
)

func TestPuttestnetPreflightRejectsWriteFlagsAndReceipt(t *testing.T) {
	args := []string{"-group-config", "../putshadow/testdata/testnet-protection.yaml", "-group-id", "btc-testnet-public-demo", "-action", "preflight"}
	called := 0
	fake := func(_ context.Context, _ testnetprobe.Credentials, in testnetprobe.Input) (testnetprobe.Result, error) {
		called++
		if in.Plan != nil || in.StorePlan != nil || in.Action != testnetprobe.Preflight {
			t.Fatalf("preflight received a receipt capability: %+v", in)
		}
		return testnetprobe.Result{Environment: "testnet", Status: "testnet_account_verified"}, nil
	}
	for _, flags := range [][]string{{"-confirm-testnet-write"}, {"-receipt", "unexpected.puttestnet.json"}, {"-order-id", "id"}} {
		if err := run(t.Context(), append(append([]string(nil), args...), flags...), io.Discard, io.Discard, fake); err == nil || called != 0 {
			t.Fatalf("preflight accepted incompatible flags %v: %v", flags, err)
		}
	}
	if err := run(t.Context(), args, io.Discard, io.Discard, fake); err != nil || called != 1 {
		t.Fatalf("preflight without receipt failed: %v", err)
	}
}

func TestPuttestnetWriteConfirmationAndExclusiveReceipt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "checkout.puttestnet.json")
	args := []string{"-group-config", "../putshadow/testdata/testnet-protection.yaml", "-group-id", "btc-testnet-public-demo", "-receipt", path,
		"-action", "submit", "-instrument", "BTC_USDC-25DEC26-90000-P", "-quantity-sat", "1000000", "-limit-micros-per-btc", "1195000000"}
	called := 0
	fake := func(_ context.Context, _ testnetprobe.Credentials, in testnetprobe.Input) (testnetprobe.Result, error) {
		called++
		p := testnetprobe.Plan{GroupID: in.Group.ID, Instrument: in.Instrument, CreatedAt: time.Now().UTC()}
		if err := in.StorePlan(p); err != nil {
			return testnetprobe.Result{}, err
		}
		return testnetprobe.Result{Environment: "testnet", Plan: &p}, nil
	}
	if err := run(t.Context(), args, io.Discard, io.Discard, fake); err == nil || called != 0 {
		t.Fatal("write was allowed without explicit testnet opt-in")
	}
	withConfirmation := append(args, "-confirm-testnet-write")
	if err := run(t.Context(), withConfirmation, io.Discard, io.Discard, fake); err != nil || called != 1 {
		t.Fatalf("confirmed testnet invocation: %v", err)
	}
	if err := run(t.Context(), withConfirmation, io.Discard, io.Discard, fake); err == nil || called != 1 {
		t.Fatal("existing receipt could be resubmitted")
	}
	p, err := readReceipt(path)
	if err != nil || p.GroupID != "btc-testnet-public-demo" {
		t.Fatalf("stored receipt cannot be read: %+v %v", p, err)
	}
	if err := writeReceipt(path, p); err == nil {
		t.Fatal("journal receipt was overwritten")
	}
}
