package cli

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestFindLiveFixtureCachesVinDealersAndHistory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("MARKETCHECK_INVENTORY_BASE_URL", marketcheckFixtureServer(t).URL)

	findCmd := newRootCmd(&rootFlags{})
	findCmd.SetArgs([]string{
		"find",
		"--api-key", "test-key",
		"--zip", "07030",
		"--radius", "100",
		"--make", "Chevrolet",
		"--model", "Tahoe",
		"--rows", "5",
		"--json",
		"--no-cache",
	})
	findOut := &strings.Builder{}
	findCmd.SetOut(findOut)
	if err := findCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(findOut.String(), `"vin": "1GNSKPKD0RR000001"`) {
		t.Fatalf("find output = %s", findOut.String())
	}

	vinCmd := newRootCmd(&rootFlags{})
	vinCmd.SetArgs([]string{"vin", "1GNSKPKD0RR000001", "--json"})
	vinOut := &strings.Builder{}
	vinCmd.SetOut(vinOut)
	if err := vinCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(vinOut.String(), `"model": "Tahoe"`) {
		t.Fatalf("vin output = %s", vinOut.String())
	}

	dealersCmd := newRootCmd(&rootFlags{})
	dealersCmd.SetArgs([]string{"dealers", "--state", "NJ", "--json"})
	dealersOut := &strings.Builder{}
	dealersCmd.SetOut(dealersOut)
	if err := dealersCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(dealersOut.String(), `"name": "Sample Chevrolet of North Jersey"`) {
		t.Fatalf("dealers output = %s", dealersOut.String())
	}

	historyCmd := newRootCmd(&rootFlags{})
	historyCmd.SetArgs([]string{"history", "1GNSKPKD0RR000001", "--json"})
	historyOut := &strings.Builder{}
	historyCmd.SetOut(historyOut)
	if err := historyCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(historyOut.String(), `"vin": "1GNSKPKD0RR000001"`) && !strings.Contains(historyOut.String(), `"vin":"1GNSKPKD0RR000001"`) {
		t.Fatalf("history output = %s", historyOut.String())
	}
}

func TestWatchRunDryRunReturnsDryRunEnvelope(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	addCmd := newRootCmd(&rootFlags{})
	addCmd.SetArgs([]string{"watch", "add", "--zip", "07030", "--radius", "100", "--make", "Chevrolet", "--model", "Tahoe", "--json"})
	addOut := &strings.Builder{}
	addCmd.SetOut(addOut)
	if err := addCmd.Execute(); err != nil {
		t.Fatal(err)
	}

	runCmd := newRootCmd(&rootFlags{})
	runCmd.SetArgs([]string{"watch", "run", "1", "--api-key", "test-key", "--dry-run", "--agent"})
	runOut := &strings.Builder{}
	runCmd.SetOut(runOut)
	if err := runCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(runOut.String(), `"results": null`) {
		t.Fatalf("watch run dry-run returned null results: %s", runOut.String())
	}
	if !strings.Contains(runOut.String(), `"dry_run": true`) {
		t.Fatalf("watch run dry-run output = %s", runOut.String())
	}
}

func TestQuotaSafeControls(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("MARKETCHECK_INVENTORY_BASE_URL", marketcheckFixtureServer(t).URL)

	blockedCmd := newRootCmd(&rootFlags{})
	blockedCmd.SetArgs([]string{
		"find",
		"--api-key", "test-key",
		"--zip", "07030",
		"--radius", "100",
		"--make", "Chevrolet",
		"--model", "Tahoe",
		"--max-live-calls", "0",
		"--agent",
	})
	if err := blockedCmd.Execute(); err == nil || !strings.Contains(err.Error(), "live API call budget exhausted") {
		t.Fatalf("expected max-live-calls guard, got %v", err)
	}

	offlineCmd := newRootCmd(&rootFlags{})
	offlineCmd.SetArgs([]string{
		"find",
		"--zip", "07030",
		"--radius", "100",
		"--make", "Chevrolet",
		"--model", "Tahoe",
		"--offline",
		"--max-live-calls", "0",
		"--agent",
	})
	if err := offlineCmd.Execute(); err == nil || !strings.Contains(err.Error(), "no local data") {
		t.Fatalf("expected offline local-data miss, got %v", err)
	}

	refreshCmd := newRootCmd(&rootFlags{})
	refreshCmd.SetArgs([]string{
		"find",
		"--api-key", "test-key",
		"--zip", "07030",
		"--radius", "100",
		"--make", "Chevrolet",
		"--model", "Tahoe",
		"--refresh",
		"--agent",
	})
	refreshOut := &strings.Builder{}
	refreshCmd.SetOut(refreshOut)
	if err := refreshCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(refreshOut.String(), `"source": "live"`) {
		t.Fatalf("refresh output = %s", refreshOut.String())
	}
}

func TestAuthSetupReportsMarketCheckURL(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	cmd := newRootCmd(&rootFlags{})
	cmd.SetArgs([]string{"auth", "setup", "--json"})
	out := &strings.Builder{}
	cmd.SetOut(out)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), marketcheckAPISetupURL) {
		t.Fatalf("auth setup output = %s", out.String())
	}
	if !strings.Contains(out.String(), "MARKETCHECK_API_KEY") {
		t.Fatalf("auth setup output = %s", out.String())
	}
}

func marketcheckFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	payload := strings.TrimSpace(string(mustReadTestdata(t, "marketcheck_active_search.json")))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/search/car/active" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("api_key"); got != "test-key" {
			t.Fatalf("api_key = %q, want test-key", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
	t.Cleanup(server.Close)
	return server
}

func mustReadTestdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
