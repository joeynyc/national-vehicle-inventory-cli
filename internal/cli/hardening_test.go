package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"autodev-inventory-pp-cli/internal/store"
)

type cappedPageClient struct {
	calls []map[string]string
}

func (c *cappedPageClient) GetWithHeaders(_ string, params map[string]string, _ map[string]string) (json.RawMessage, error) {
	copyParams := make(map[string]string, len(params))
	for key, value := range params {
		copyParams[key] = value
	}
	c.calls = append(c.calls, copyParams)

	page, _ := strconv.Atoi(params["page"])
	if page == 0 {
		page = 1
	}
	counts := map[int]int{1: 20, 2: 20, 3: 5}
	items := make([]map[string]any, counts[page])
	for i := range items {
		items[i] = map[string]any{"vin": fmt.Sprintf("VIN-%d-%d", page, i)}
	}
	next := fmt.Sprintf("https://api.auto.dev/listings?page=%d&limit=100", page+1)
	body, err := json.Marshal(map[string]any{
		"data":  items,
		"links": map[string]any{"next": next},
		"total": 45,
	})
	return body, err
}

func TestPaginatedGetUsesReportedTotalWhenServerCapsPageSize(t *testing.T) {
	client := &cappedPageClient{}
	data, err := paginatedGet(client, "/listings", map[string]string{"page": "1", "limit": "100"}, nil, true, "page", "", "")
	if err != nil {
		t.Fatalf("paginatedGet() error = %v", err)
	}
	var items []json.RawMessage
	if err := json.Unmarshal(data, &items); err != nil {
		t.Fatalf("unmarshal result: %v", err)
	}
	if len(items) != 45 {
		t.Fatalf("paginatedGet() returned %d items, want 45", len(items))
	}
	if len(client.calls) != 3 {
		t.Fatalf("paginatedGet() made %d calls, want 3", len(client.calls))
	}
	if got := client.calls[0]["includes"]; got != "total" {
		t.Fatalf("first call includes = %q, want total", got)
	}
}

func TestDottedValueReadsListingFields(t *testing.T) {
	listing := map[string]any{
		"vehicle": map[string]any{"make": "Chevrolet"},
	}
	if got := dottedValue(listing, "vehicle.make"); got != "Chevrolet" {
		t.Fatalf("dottedValue() = %v, want Chevrolet", got)
	}
	if got := dottedValue(listing, "retailListing.state"); got != nil {
		t.Fatalf("dottedValue(missing) = %v, want nil", got)
	}
}

func TestUnsupportedGeneratedCommandsAreNotRegistered(t *testing.T) {
	root := RootCmd()
	for _, name := range []string{"import", "tail", "workflow"} {
		cmd, _, err := root.Find([]string{name})
		if err == nil && cmd != nil && cmd.Name() == name {
			t.Fatalf("unsupported command %q is still registered", name)
		}
	}
}

func TestExportReadsSyncedListingsWithoutAPI(t *testing.T) {
	path := t.TempDir() + "/data.db"
	db, err := store.Open(path)
	if err != nil {
		t.Fatalf("store.Open() error = %v", err)
	}
	items := []json.RawMessage{
		json.RawMessage(`{"vin":"VIN1","vehicle":{"make":"Chevrolet"}}`),
		json.RawMessage(`{"vin":"VIN2","vehicle":{"make":"Chevrolet"}}`),
	}
	if stored, failed, err := db.UpsertBatch(listingsResourceType, items); err != nil || stored != 2 || failed != 0 {
		t.Fatalf("UpsertBatch() = stored %d, failed %d, err %v", stored, failed, err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("store.Close() error = %v", err)
	}

	cmd := newExportCmd(&rootFlags{})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"listings", "--db", path, "--format", "jsonl"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("export Execute() error = %v", err)
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("export emitted %d lines, want 2: %q", len(lines), stdout.String())
	}
}

func TestWatchDryRunDoesNotUpdateLastRunAt(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	add := newWatchAddCmd(&rootFlags{asJSON: true})
	add.SetOut(&bytes.Buffer{})
	add.SetErr(&bytes.Buffer{})
	add.SetArgs([]string{"--zip", "07030", "--make", "Chevrolet"})
	if err := add.Execute(); err != nil {
		t.Fatalf("watch add error = %v", err)
	}

	run := newWatchRunCmd(&rootFlags{asJSON: true, dryRun: true, dataSource: "auto"})
	run.SetOut(&bytes.Buffer{})
	run.SetErr(&bytes.Buffer{})
	run.SetArgs([]string{"1"})
	if err := run.Execute(); err != nil {
		t.Fatalf("watch dry-run error = %v", err)
	}

	watches, err := loadWatches()
	if err != nil {
		t.Fatalf("loadWatches() error = %v", err)
	}
	if len(watches) != 1 {
		t.Fatalf("watch count = %d, want 1", len(watches))
	}
	if !watches[0].LastRunAt.IsZero() {
		t.Fatalf("dry-run updated last_run_at to %s", watches[0].LastRunAt)
	}
}
