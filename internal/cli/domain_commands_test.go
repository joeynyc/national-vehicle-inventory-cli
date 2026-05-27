package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"marketcheck-inventory-pp-cli/internal/store"
)

func TestExtractResponseDataUnwrapsMarketCheckListings(t *testing.T) {
	got := extractResponseData(json.RawMessage(`{"num_found":1,"listings":[{"vin":"VIN1"}]}`))

	if string(got) != `[{"vin":"VIN1"}]` {
		t.Fatalf("extractResponseData() = %s", got)
	}
}

func TestCachedVinAndDealersCommands(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dbPath := defaultDBPath("marketcheck-inventory-pp-cli")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatal(err)
	}

	db, err := store.OpenWithContext(context.Background(), dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	items := []json.RawMessage{
		json.RawMessage(`{
			"vin":"1GCUDEED0PZ000000",
			"build":{"make":"Chevrolet","model":"Tahoe"},
			"dealer":{"id":"dealer-1","name":"Example Chevrolet","city":"Newark","state":"NJ","zip":"07102"}
		}`),
	}
	stored, extractFailures, err := db.UpsertBatch(inventoryResourceType, items)
	if err != nil {
		t.Fatal(err)
	}
	if stored != 1 || extractFailures != 0 {
		t.Fatalf("UpsertBatch stored=%d extractFailures=%d", stored, extractFailures)
	}
	if _, _, err := db.UpsertBatch(inventoryResourceType, items); err != nil {
		t.Fatal(err)
	}

	vinCmd := newRootCmd(&rootFlags{})
	vinCmd.SetArgs([]string{"vin", "1GCUDEED0PZ000000", "--json"})
	vinOut := &strings.Builder{}
	vinCmd.SetOut(vinOut)
	if err := vinCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(vinOut.String(), `"vin": "1GCUDEED0PZ000000"`) {
		t.Fatalf("vin output = %s", vinOut.String())
	}

	dealersCmd := newRootCmd(&rootFlags{})
	dealersCmd.SetArgs([]string{"dealers", "--state", "NJ", "--json"})
	dealersOut := &strings.Builder{}
	dealersCmd.SetOut(dealersOut)
	if err := dealersCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(dealersOut.String(), `"name": "Example Chevrolet"`) {
		t.Fatalf("dealers output = %s", dealersOut.String())
	}

	historyCmd := newRootCmd(&rootFlags{})
	historyCmd.SetArgs([]string{"history", "1GCUDEED0PZ000000", "--json"})
	historyOut := &strings.Builder{}
	historyCmd.SetOut(historyOut)
	if err := historyCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if strings.Count(historyOut.String(), "1GCUDEED0PZ000000") != 2 {
		t.Fatalf("history output = %s", historyOut.String())
	}
}

func TestWatchAddAndListCommands(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	addCmd := newRootCmd(&rootFlags{})
	addCmd.SetArgs([]string{"watch", "add", "--zip", "07030", "--radius", "100", "--model", "Tahoe", "--json"})
	addOut := &strings.Builder{}
	addCmd.SetOut(addOut)
	if err := addCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(addOut.String(), `"model": "Tahoe"`) {
		t.Fatalf("watch add output = %s", addOut.String())
	}

	listCmd := newRootCmd(&rootFlags{})
	listCmd.SetArgs([]string{"watch", "list", "--json"})
	listOut := &strings.Builder{}
	listCmd.SetOut(listOut)
	if err := listCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(listOut.String(), `"id": 1`) {
		t.Fatalf("watch list output = %s", listOut.String())
	}
}
