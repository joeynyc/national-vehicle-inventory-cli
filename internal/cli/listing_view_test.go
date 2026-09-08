package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"autodev-inventory-pp-cli/internal/store"
)

func sampleListing(vin string, price float64) map[string]any {
	return map[string]any{
		"vin":       vin,
		"createdAt": "2026-08-09 04:35:46",
		"vehicle":   map[string]any{"year": float64(2026), "make": "Chevrolet", "model": "Tahoe", "trim": "High Country"},
		"retailListing": map[string]any{
			"price": price, "miles": float64(1757), "used": true,
			"dealer": "Faulkner Cadillac", "city": "Trevose", "state": "PA", "zip": "19053",
			"vdp": "https://example.test/vdp",
		},
	}
}

func TestCompactListingsKeepBuyerFields(t *testing.T) {
	raw, _ := json.Marshal([]map[string]any{sampleListing("VIN1", 89486)})
	var out []map[string]any
	if err := json.Unmarshal(compactFields(raw), &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("got %d items, want 1", len(out))
	}
	for _, key := range []string{"vin", "year", "make", "model", "trim", "price", "miles", "dealer", "state", "vdp"} {
		if _, ok := out[0][key]; !ok {
			t.Errorf("compact listing missing %q: %v", key, out[0])
		}
	}
	if _, ok := out[0]["vehicle"]; ok {
		t.Errorf("compact listing should be flat, still has nested vehicle")
	}
	if _, ok := out[0]["createdAt"]; ok {
		t.Errorf("compact listing should drop createdAt noise")
	}
}

func TestCompactSingleListingFlattens(t *testing.T) {
	raw, _ := json.Marshal(sampleListing("VIN1", 50000))
	var out map[string]any
	if err := json.Unmarshal(compactFields(raw), &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out["price"] != float64(50000) || out["make"] != "Chevrolet" {
		t.Fatalf("single listing not flattened: %v", out)
	}
}

func TestCompactNonListingsUseGenericAllowlist(t *testing.T) {
	raw, _ := json.Marshal([]map[string]any{{"id": "1", "name": "x", "description": "long"}})
	var out []map[string]any
	if err := json.Unmarshal(compactFields(raw), &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := out[0]["description"]; ok {
		t.Fatalf("generic compact should drop description")
	}
	if out[0]["name"] != "x" {
		t.Fatalf("generic compact should keep name")
	}
}

func TestListingTableOneRowPerCar(t *testing.T) {
	var buf bytes.Buffer
	items := []map[string]any{sampleListing("1GNS6TKL1TR119960", 89486), sampleListing("1GNS6TKL4TR190375", 88551)}
	if err := printAutoTable(&buf, items); err != nil {
		t.Fatalf("printAutoTable: %v", err)
	}
	out := buf.String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 {
		t.Fatalf("want header + 2 rows, got %d lines:\n%s", len(lines), out)
	}
	for _, want := range []string{"1GNS6TKL1TR119960", "2026", "Chevrolet Tahoe High Country", "$89,486", "1,757 mi", "Faulkner Cadillac · PA"} {
		if !strings.Contains(out, want) {
			t.Errorf("table missing %q:\n%s", want, out)
		}
	}
}

func TestGroupThousands(t *testing.T) {
	cases := map[int64]string{0: "0", 999: "999", 1000: "1,000", 89486: "89,486", 1234567: "1,234,567", -5000: "-5,000"}
	for in, want := range cases {
		if got := groupThousands(in); got != want {
			t.Errorf("groupThousands(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestVinLocalMissReturnsNotFound(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	db, err := store.Open(defaultDBPath("autodev-inventory-pp-cli"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	cmd := newVinCmd(&rootFlags{asJSON: true, dataSource: "local"})
	cmd.SilenceUsage = true
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"1GNS6TKL1TR119960"})
	err = cmd.Execute()
	if err == nil {
		t.Fatalf("vin on empty cache returned nil error; stdout=%q", stdout.String())
	}
	if code := ExitCode(err); code != 3 {
		t.Fatalf("exit code = %d, want 3 (not found); err=%v", code, err)
	}
	if !strings.Contains(err.Error(), "no cached listing") {
		t.Fatalf("error should explain the cache miss, got %v", err)
	}
	if strings.Contains(stdout.String(), "null") {
		t.Fatalf("vin miss must not print null to stdout, got %q", stdout.String())
	}
}

func TestVinCachedHitPrintsCompactListing(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	db, err := store.Open(defaultDBPath("autodev-inventory-pp-cli"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	raw, _ := json.Marshal(sampleListing("1GNS6TKL1TR119960", 89486))
	if stored, _, err := db.UpsertBatch(listingsResourceType, []json.RawMessage{raw}); err != nil || stored != 1 {
		t.Fatalf("UpsertBatch stored=%d err=%v", stored, err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	cmd := newVinCmd(&rootFlags{asJSON: true, compact: true, dataSource: "local"})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"1gns6tkl1tr119960"}) // lower-case input is normalized
	if err := cmd.Execute(); err != nil {
		t.Fatalf("vin cached hit error: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("output not JSON: %v\n%s", err, stdout.String())
	}
	if out["price"] != float64(89486) || out["dealer"] != "Faulkner Cadillac" {
		t.Fatalf("compact vin output missing price/dealer: %v", out)
	}
}

func TestExtractResponseDataUnwrapsSingleListingEnvelope(t *testing.T) {
	envelope := json.RawMessage(`{"api":{"name":"api.auto.dev"},"links":{"self":"x"},"data":{"vin":"VIN1","vehicle":{"make":"Toyota"}}}`)
	var out map[string]any
	if err := json.Unmarshal(extractResponseData(envelope), &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out["vin"] != "VIN1" {
		t.Fatalf("single-listing envelope not unwrapped: %v", out)
	}
	// A plain record with its own "data" field and no envelope markers is untouched.
	plain := json.RawMessage(`{"id":"1","data":{"nested":true}}`)
	if string(extractResponseData(plain)) != string(plain) {
		t.Fatalf("plain record with data field was altered: %s", extractResponseData(plain))
	}
}

func TestDealersEmptyCacheExplainsItself(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cmd := newDealersCmd(&rootFlags{asJSON: true})
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("dealers error: %v", err)
	}
	if !strings.Contains(stderr.String(), "run 'sync'") {
		t.Fatalf("expected empty-cache hint on stderr, got %q", stderr.String())
	}
	if strings.TrimSpace(stdout.String()) != "[]" {
		t.Fatalf("stdout should be an empty JSON array, got %q", stdout.String())
	}
}
