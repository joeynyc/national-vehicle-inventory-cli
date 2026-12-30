package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

const testVIN = "1GNS6TKL1TR119960"

// startPriceAPI serves one car at the current price, alone or as a one-page
// search, and counts requests.
func startPriceAPI(t *testing.T) (price, calls *atomic.Int64) {
	t.Helper()
	startFakeAPI(t, &fakeAPI{})
	price, calls = new(atomic.Int64), new(atomic.Int64)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var data any = sampleListing(testVIN, float64(price.Load()))
		if r.URL.Path == "/listings" {
			data = []any{data}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data, "total": 1})
	}))
	t.Cleanup(srv.Close)
	t.Setenv("AUTODEV_INVENTORY_BASE_URL", srv.URL)
	return price, calls
}

func mustRun(t *testing.T, args ...string) string {
	t.Helper()
	out, err := runCLI(t, args...)
	if err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return out
}

func TestReusedResponsesNeverReplaceNewerPrices(t *testing.T) {
	for _, read := range [][]string{
		{"listings", "get-by-vin", testVIN},
		{"listings", "search-vehicle", "--vehicle-make", "Chevrolet"},
		{"listings", "search-vehicle", "--vehicle-make", "Chevrolet", "--all"},
	} {
		price, calls := startPriceAPI(t)
		price.Store(50000)
		mustRun(t, read...)
		price.Store(40000)
		mustRun(t, "sync", "--full")

		// Within five minutes the default mode may reuse the earlier answer,
		// but it must not save it over the synced price.
		before := calls.Load()
		mustRun(t, read...)
		if calls.Load() != before {
			t.Fatalf("%v: expected the earlier response to be reused", read)
		}
		if got := mustRun(t, "vin", testVIN, "--data-source", "local"); !strings.Contains(got, "40000") {
			t.Errorf("%v put an old price back: %s", read, got)
		}

		if got := mustRun(t, append(read, "--data-source", "live")...); !strings.Contains(got, "40000") || calls.Load() != before+1 {
			t.Errorf("%v --data-source live reused an old response: %s", read, got)
		}
	}
}

func TestInterruptedAllIsNotReportedAsComplete(t *testing.T) {
	startFakeAPI(t, &fakeAPI{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			// Send later requests to a port nothing listens on.
			http.Redirect(w, r, "http://127.0.0.1:1/", http.StatusFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []any{sampleListing(testVIN, 40000)}, "total": 2, "links": map[string]any{"next": "https://api.auto.dev/listings?page=2"},
		})
	}))
	t.Cleanup(srv.Close)
	t.Setenv("AUTODEV_INVENTORY_BASE_URL", srv.URL)

	if out, err := runCLI(t, "listings", "search-vehicle", "--vehicle-make", "Chevrolet", "--all"); err == nil {
		t.Fatalf("a search that lost its connection reported success: %s", out)
	}
	// The page that did arrive is still kept.
	mustRun(t, "vin", testVIN, "--data-source", "local")
}

func TestLiveVinWorksWithDamagedDatabase(t *testing.T) {
	price, _ := startPriceAPI(t)
	price.Store(40000)
	if err := os.MkdirAll(filepath.Dir(defaultDBPath()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(defaultDBPath(), []byte(strings.Repeat("not a database ", 100)), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := mustRun(t, "vin", testVIN, "--data-source", "live"); !strings.Contains(got, "40000") {
		t.Errorf("got %s", got)
	}
}

func TestFileOutputRefusesDatabase(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	db := filepath.Join(dir, "cars.db")
	seedListings(t, db, json.RawMessage(`{"vin":"VIN1"}`))
	symlink, hardlink := filepath.Join(dir, "symlink"), filepath.Join(dir, "hardlink")
	if err := os.Symlink(db, symlink); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(db, hardlink); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{db, symlink, hardlink, db + "-wal", db + "-shm"} {
		if _, err := runCLI(t, "export", "listings", "--db", db, "--output", target); err == nil {
			t.Errorf("export --output %s was allowed", filepath.Base(target))
		}
		if err := Deliver(DeliverSink{Scheme: "file", Target: target}, []byte("x"), false); err == nil {
			t.Errorf("--deliver file:%s was allowed", filepath.Base(target))
		}
	}
	if got := mustRun(t, "export", "listings", "--db", db); got != "{\"vin\":\"VIN1\"}\n" {
		t.Errorf("the database changed: %q", got)
	}
}

func TestExportWritesOneListingPerLine(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	seedListings(t, defaultDBPath(), json.RawMessage("{\n  \"vin\": \"VIN1\",\n  \"dealer\": \"A & B\"\n}"))
	out := filepath.Join(t.TempDir(), "cars.jsonl")
	mustRun(t, "export", "listings", "--output", out)
	want := `{"vin":"VIN1","dealer":"A & B"}` + "\n"
	if got, _ := os.ReadFile(out); string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}

	// Exporting through a link replaces the file it points to and keeps its mode.
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(out, link); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(out, 0o640); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "export", "listings", "--output", link)
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link was replaced (err %v)", err)
	}
	if fi, err := os.Stat(out); err != nil || fi.Mode().Perm() != 0o640 {
		t.Errorf("the file mode changed (err %v)", err)
	}
	mustRun(t, "export", "listings", "--output", os.DevNull)

	// A write that fails partway leaves the previous file and nothing else.
	if err := writeExportFile(out, []json.RawMessage{json.RawMessage(`{"vin":"X"}`), json.RawMessage(`{broken`)}, "jsonl"); err == nil {
		t.Fatal("writing a broken listing must fail")
	}
	if files, _ := os.ReadDir(filepath.Dir(out)); len(files) != 1 {
		t.Errorf("a failed export left %d files, want 1", len(files))
	}

	// So does one that fails before writing.
	if _, err := runCLI(t, "export", "listings", "MISSING", "--output", out); err == nil {
		t.Fatal("exporting a missing VIN must fail")
	}
	if got, _ := os.ReadFile(out); string(got) != want {
		t.Errorf("a failed export changed the file to %q", got)
	}
}

func TestDoctorWarnsAboutReadableKeyFile(t *testing.T) {
	startFakeAPI(t, &fakeAPI{})
	for mode, want := range map[os.FileMode]string{0o644: "WARN", 0o600: "OK"} {
		path := os.Getenv("AUTODEV_INVENTORY_CONFIG")
		if err := os.WriteFile(path, []byte("access_token = 'x'\n"), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(mustRun(t, "doctor"), "\n") {
			if strings.Contains(line, " Config: ") && !strings.Contains(line, want) {
				t.Errorf("mode %o: got %q, want %s", mode, line, want)
			}
		}
	}
}
