package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"autodev-inventory-pp-cli/internal/config"
	"autodev-inventory-pp-cli/internal/store"
)

func seedListings(t *testing.T, path string, items ...json.RawMessage) {
	t.Helper()
	db, err := store.Open(path)
	if err != nil {
		t.Fatalf("store.Open() error = %v", err)
	}
	if stored, _, err := db.UpsertBatch(listingsResourceType, items); err != nil || stored != len(items) {
		t.Fatalf("UpsertBatch() stored %d, err %v", stored, err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("store.Close() error = %v", err)
	}
}

func TestExportZeroLimitExportsEveryListing(t *testing.T) {
	path := t.TempDir() + "/data.db"
	items := make([]json.RawMessage, 250)
	for i := range items {
		items[i] = json.RawMessage(fmt.Sprintf(`{"vin":"VIN%03d"}`, i))
	}
	seedListings(t, path, items...)

	cmd := newExportCmd(&rootFlags{})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"listings", "--db", path})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("export: %v", err)
	}
	if n := len(strings.Split(strings.TrimSpace(stdout.String()), "\n")); n != 250 {
		t.Fatalf("export emitted %d lines, want 250", n)
	}
}

func TestExportMissingVINIsNotFound(t *testing.T) {
	path := t.TempDir() + "/data.db"
	seedListings(t, path, json.RawMessage(`{"vin":"VINCACHED"}`))

	cmd := newExportCmd(&rootFlags{})
	cmd.SilenceUsage = true
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"listings", "NOPE", "--db", path})
	err := cmd.Execute()
	if code := ExitCode(err); code != 3 {
		t.Fatalf("exit code = %d, want 3; err=%v", code, err)
	}
	if stdout.Len() != 0 {
		t.Fatalf("missing VIN must not print anything, got %q", stdout.String())
	}

	// Lower-case input resolves the cached (upper-case) VIN.
	cmd = newExportCmd(&rootFlags{})
	stdout.Reset()
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"listings", "vincached", "--db", path, "--format", "jsonl"})
	if err := cmd.Execute(); err != nil || !strings.Contains(stdout.String(), "VINCACHED") {
		t.Fatalf("lower-case VIN export: err=%v out=%q", err, stdout.String())
	}
}

func runLogout(t *testing.T, cfgPath string) string {
	t.Helper()
	cmd := newAuthLogoutCmd(&rootFlags{configPath: cfgPath})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs(nil)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("logout: %v", err)
	}
	return stdout.String()
}

func TestLogoutDoesNotPersistEnvToken(t *testing.T) {
	t.Setenv("AUTO_DEV_VEHICLE_TOKEN", "env-secret")
	cfgPath := filepath.Join(t.TempDir(), "config.toml")
	runLogout(t, cfgPath)
	raw, _ := os.ReadFile(cfgPath)
	if strings.Contains(string(raw), "env-secret") {
		t.Fatalf("logout wrote the env token into the config:\n%s", raw)
	}
}

func TestLogoutClearsFileStoredToken(t *testing.T) {
	t.Setenv("AUTO_DEV_VEHICLE_TOKEN", "")
	cfgPath := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(cfgPath, []byte("dev_vehicle_token = 'file-secret'\nauth_header = 'Bearer hdr-secret'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runLogout(t, cfgPath)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if h := cfg.AuthHeader(); h != "" {
		t.Fatalf("still authenticated after logout: %q", h)
	}
}

func TestVinLiveBypassesCacheAndWritesThrough(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		listing := sampleListing("1GNS6TKL1TR119960", 70000)
		_ = json.NewEncoder(w).Encode(map[string]any{"api": map[string]any{"name": "api.auto.dev"}, "links": map[string]any{"self": r.URL.Path}, "data": listing})
	}))
	defer srv.Close()
	t.Setenv("AUTODEV_INVENTORY_BASE_URL", srv.URL)
	t.Setenv("AUTO_DEV_VEHICLE_TOKEN", "test")

	raw, _ := json.Marshal(sampleListing("1GNS6TKL1TR119960", 89486))
	seedListings(t, defaultDBPath(), raw)

	cmd := newVinCmd(&rootFlags{asJSON: true, compact: true, dataSource: "live", noCache: true, configPath: filepath.Join(home, "config.toml")})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"1GNS6TKL1TR119960"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("vin live: %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("live vin made %d API calls, want 1", hits.Load())
	}
	if !strings.Contains(stdout.String(), "70000") {
		t.Fatalf("live vin should print the live price, got %q", stdout.String())
	}

	db, err := store.Open(defaultDBPath())
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = db.Close() }()
	cached, _ := db.Get(listingsResourceType, "1GNS6TKL1TR119960")
	if !strings.Contains(string(cached), "70000") {
		t.Fatalf("live result was not written through to the cache: %s", cached)
	}
}
