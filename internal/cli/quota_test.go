package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"autodev-inventory-pp-cli/internal/client"
	"autodev-inventory-pp-cli/internal/config"
	"autodev-inventory-pp-cli/internal/store"
)

func TestRecordAPICallCountsPerMonth(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/data.db")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	jan := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	feb := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		if _, err := db.RecordAPICall(jan); err != nil {
			t.Fatalf("record jan: %v", err)
		}
	}
	if n, err := db.RecordAPICall(feb); err != nil || n != 1 {
		t.Fatalf("record feb = %d, %v; want 1", n, err)
	}
	calls, last, err := db.APIUsage("2026-01")
	if err != nil || calls != 3 {
		t.Fatalf("jan usage = %d, %v; want 3", calls, err)
	}
	if !last.Equal(jan) {
		t.Fatalf("jan last_call_at = %v, want %v", last, jan)
	}
	if calls, _, _ := db.APIUsage("2025-12"); calls != 0 {
		t.Fatalf("empty month should be 0, got %d", calls)
	}
}

func TestClientOnRequestFiresOnlyForRealRequests(t *testing.T) {
	var hits int
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer srv.Close()

	t.Setenv("HOME", t.TempDir())
	cfg := &config.Config{BaseURL: srv.URL}
	c := client.New(cfg, 5*time.Second, 0)
	c.NoCache = true
	var metered int
	c.OnRequest = func(method, path string, status int) {
		if method != "GET" || path != "/listings" || status != 200 {
			t.Errorf("unexpected hook args %s %s %d", method, path, status)
		}
		metered++
	}

	if _, err := c.Get("/listings", nil); err != nil {
		t.Fatalf("live get: %v", err)
	}
	c.DryRun = true
	if _, err := c.Get("/listings", nil); err != nil {
		t.Fatalf("dry-run get: %v", err)
	}
	if metered != 1 {
		t.Fatalf("hook fired %d times, want 1 (dry-run must not count)", metered)
	}
	if hits != 1 {
		t.Fatalf("server saw %d requests, want 1", hits)
	}
}

func TestRecordAPICallWarnsOnceNearLimit(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	quotaWarnOnce = sync.Once{}
	var stderr bytes.Buffer
	hook := recordAPICall(10, &stderr)
	for i := 0; i < 9; i++ {
		hook("GET", "/listings", 200)
	}
	if got := stderr.String(); strings.Count(got, "warning:") != 1 || !strings.Contains(got, "8 of 10") {
		t.Fatalf("expected a single warning at 8/10, got %q", got)
	}
}

func TestDoctorQuotaReport(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	quotaWarnOnce = sync.Once{}
	hook := recordAPICall(1000, &bytes.Buffer{})
	hook("GET", "/listings", 200)
	hook("GET", "/listings", 200)

	rep := collectQuotaReport(context.Background(), 1000)
	if rep["calls"] != 2 || rep["remaining"] != 998 || rep["status"] != "ok" {
		t.Fatalf("quota report = %v", rep)
	}
	if rep["month"] != store.UsageMonth(time.Now()) {
		t.Fatalf("month = %v", rep["month"])
	}

	exhausted := collectQuotaReport(context.Background(), 2)
	if exhausted["status"] != "exhausted" || exhausted["remaining"] != 0 {
		t.Fatalf("exhausted report = %v", exhausted)
	}

	// The doctor JSON output carries the section. Point the probe at a local
	// server so the test never touches the network.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	t.Setenv("AUTODEV_INVENTORY_BASE_URL", srv.URL)
	cmd := newDoctorCmd(&rootFlags{asJSON: true, configPath: t.TempDir() + "/none.toml"})
	cmd.SilenceUsage = true
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("doctor: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("doctor output not JSON: %v\n%s", err, stdout.String())
	}
	quota, ok := out["quota"].(map[string]any)
	if !ok {
		t.Fatalf("doctor missing quota section: %v", out)
	}
	if quota["limit"] != float64(1000) || quota["calls"] == nil {
		t.Fatalf("doctor quota section = %v", quota)
	}
}

func TestDoctorQuotaWithoutDatabase(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	rep := collectQuotaReport(context.Background(), 1000)
	if rep["calls"] != 0 || rep["status"] != "ok" {
		t.Fatalf("no-db quota report = %v", rep)
	}
}
