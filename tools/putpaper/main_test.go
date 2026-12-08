package main

import (
	"bytes"
	"encoding/json"
	"io"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPutpaperCLISameFixtureReplays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "demo.putpaper.sqlite")
	args := []string{"-db", path, "-input", "testdata/admission.json"}
	var original report
	for i := range 2 {
		var out bytes.Buffer
		if err := run(t.Context(), args, nil, &out, io.Discard); err != nil {
			t.Fatal(err)
		}
		var r report
		if err := json.Unmarshal(out.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		if r.Mode != "paper" || len(r.Receipts) != 7 || r.Receipts[0].Result != "applied" || r.Receipts[1].Result != "insufficient_opening_capacity" || r.Receipts[6].Result != "opening_blocked" || r.Snapshot.InventorySat != 10_990_000 || r.Snapshot.PendingSat != 2_000_000 || r.Snapshot.AvailableSat != 0 {
			t.Fatalf("unexpected scenario: %+v", r)
		}
		for _, receipt := range r.Receipts {
			if receipt.Replayed != (i == 1) {
				t.Fatalf("unexpected replay state: %+v", receipt)
			}
		}
		if i == 0 {
			original = r
		} else if !reflect.DeepEqual(original.Snapshot, r.Snapshot) {
			t.Fatalf("snapshot changed on replay: %+v", r.Snapshot)
		}
	}
}
