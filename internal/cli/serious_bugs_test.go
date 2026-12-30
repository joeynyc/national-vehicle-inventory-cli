package cli

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"autodev-inventory-pp-cli/internal/store"
)

// fakeAPI rejects unknown parameters like the real service and serves pages of
// VINs. It records every query it receives.
type fakeAPI struct {
	pages   map[string][]string // page number -> VINs
	failOn  string              // page number that answers HTTP 500
	queries []url.Values
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f.queries = append(f.queries, q)
	for name := range q {
		switch name {
		case "page", "limit", "includes", "updatedAt", "sort", "distance", "vehicle.make":
		default:
			http.Error(w, `{"code":"INVALID_PARAMETER"}`, http.StatusBadRequest)
			return
		}
	}
	page := q.Get("page")
	if page == "" {
		page = "1"
	}
	if page == f.failOn {
		http.Error(w, "broken", http.StatusForbidden)
		return
	}
	items := []any{}
	for _, vin := range f.pages[page] {
		items = append(items, sampleListing(vin, 30000))
	}
	next := map[string]string{"1": "2", "2": "3", "3": "4"}[page]
	_ = json.NewEncoder(w).Encode(map[string]any{
		"data": items, "total": 1000, "links": map[string]any{"next": "https://api.auto.dev/listings?page=" + next},
	})
}

func startFakeAPI(t *testing.T, api *fakeAPI) {
	t.Helper()
	home := t.TempDir()
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	t.Setenv("HOME", home)
	t.Setenv("AUTODEV_INVENTORY_CONFIG", filepath.Join(home, "config.toml"))
	t.Setenv("AUTODEV_INVENTORY_BASE_URL", srv.URL)
	t.Setenv("AUTO_DEV_VEHICLE_TOKEN", "test")
}

func runCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := RootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&bytes.Buffer{})
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func TestSecondSyncAsksOnlyForUpdatedListings(t *testing.T) {
	api := &fakeAPI{pages: map[string][]string{"1": {"VIN1", "VIN2"}}}
	startFakeAPI(t, api)
	before := time.Now().UTC().Truncate(time.Second)
	if _, err := runCLI(t, "sync"); err != nil {
		t.Fatalf("first sync: %v", err)
	}
	after := time.Now().UTC()

	// Nothing changed since: an empty page is a successful sync.
	api.pages, api.queries = nil, nil
	if _, err := runCLI(t, "sync"); err != nil {
		t.Fatalf("second sync: %v", err)
	}
	if len(api.queries) != 1 {
		t.Fatalf("second sync made %d requests, want 1", len(api.queries))
	}
	got := api.queries[0].Get("updatedAt")
	since, err := time.Parse("2006-01-02T15:04:05-", got)
	if err != nil || since.Before(before) || since.After(after) {
		t.Fatalf("updatedAt = %q, want an open range from the first sync (%s)", got, before)
	}

	// The cached cars are still counted and still there.
	db, err := store.Open(defaultDBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, _, rows, err := db.GetSyncState("listings"); err != nil || rows != 2 {
		t.Fatalf("sync state says %d rows (err %v), want 2", rows, err)
	}
}

func TestInterruptedSyncResumesAtFailedPage(t *testing.T) {
	api := &fakeAPI{pages: map[string][]string{"1": {"VIN1"}, "2": {"VIN2"}}, failOn: "2"}
	startFakeAPI(t, api)
	if _, err := runCLI(t, "sync"); err == nil {
		t.Fatal("sync with a failing page must fail")
	}
	api.failOn, api.queries = "", nil
	if _, err := runCLI(t, "sync"); err != nil {
		t.Fatalf("resumed sync: %v", err)
	}
	if q := api.queries[0]; q.Get("page") != "2" || q.Get("updatedAt") != "" {
		t.Fatalf("resumed with %v, want page 2 and no date filter", q)
	}
}

func TestFailedFullSyncKeepsLastSyncTime(t *testing.T) {
	api := &fakeAPI{pages: map[string][]string{"1": {"VIN1"}}}
	startFakeAPI(t, api)
	if _, err := runCLI(t, "sync"); err != nil {
		t.Fatal(err)
	}
	state := func() time.Time {
		db, err := store.Open(defaultDBPath())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = db.Close() }()
		_, at, _, err := db.GetSyncState("listings")
		if err != nil {
			t.Fatal(err)
		}
		return at
	}
	want := state()
	api.failOn, api.queries = "1", nil
	if _, err := runCLI(t, "sync", "--full"); err == nil {
		t.Fatal("sync --full must fail when the API does")
	}
	if api.queries[0].Has("updatedAt") {
		t.Fatal("sync --full must not filter by date")
	}
	if got := state(); !got.Equal(want) {
		t.Fatalf("failed --full moved last sync from %s to %s", want, got)
	}
}

// A run that skips part of the gap since the last sync must not move the point
// the next plain sync starts from.
func TestPartialSyncsKeepTheCheckpoint(t *testing.T) {
	for _, partial := range [][]string{{"--since", "1h"}, {"--latest-only"}} {
		api := &fakeAPI{pages: map[string][]string{"1": {"VIN1"}}}
		startFakeAPI(t, api)
		plainSyncFilter := func() string {
			api.queries = nil
			if _, err := runCLI(t, "sync"); err != nil {
				t.Fatal(err)
			}
			return api.queries[0].Get("updatedAt")
		}

		// Before any complete sync, the next plain sync still fetches everything.
		if _, err := runCLI(t, append([]string{"sync"}, partial...)...); err != nil {
			t.Fatal(err)
		}
		if got := plainSyncFilter(); got != "" {
			t.Errorf("%v on a new cache: next sync filtered from %q, want no filter", partial, got)
		}

		db, err := store.Open(defaultDBPath())
		if err != nil {
			t.Fatal(err)
		}
		lastWeek := time.Now().Add(-7 * 24 * time.Hour)
		if err := db.SaveSyncState("listings", "", 1, lastWeek); err != nil {
			t.Fatal(err)
		}
		_ = db.Close()
		if _, err := runCLI(t, append([]string{"sync"}, partial...)...); err != nil {
			t.Fatal(err)
		}
		if got, want := plainSyncFilter(), lastWeek.UTC().Format("2006-01-02T15:04:05")+"-"; got != want {
			t.Errorf("%v: next sync filtered from %q, want %q", partial, got, want)
		}

		// An interrupted sync still resumes at its page afterwards.
		api.pages["2"] = []string{"VIN2"}
		api.failOn = "2"
		if _, err := runCLI(t, "sync", "--full"); err == nil {
			t.Fatal("sync with a failing page must fail")
		}
		api.failOn = ""
		if _, err := runCLI(t, append([]string{"sync"}, partial...)...); err != nil {
			t.Fatal(err)
		}
		plainSyncFilter()
		if got := api.queries[0].Get("page"); got != "2" {
			t.Errorf("%v: interrupted sync resumed at page %q, want 2", partial, got)
		}
	}
}

func TestSyncStillRejectsResponsesThatAreNotLists(t *testing.T) {
	for _, body := range []string{`{"error":"x"}`, `{"data":null}`, `{"dry_run":true}`, `null`} {
		if isEmptyList(json.RawMessage(body)) {
			t.Errorf("isEmptyList(%s) = true", body)
		}
	}
}

func TestOfflineSearchAppliesFilters(t *testing.T) {
	startFakeAPI(t, &fakeAPI{})
	t.Setenv("AUTODEV_INVENTORY_BASE_URL", "http://127.0.0.1:1") // nothing listens here
	seedListings(t, defaultDBPath(),
		json.RawMessage(`{"vin":"H1","updatedAt":"2026-01-01","vehicle":{"make":"Honda","model":"Civic","year":2022},"retailListing":{"price":21000,"miles":100,"used":true,"state":"NJ"}}`),
		json.RawMessage(`{"vin":"H2","updatedAt":"2026-01-03","vehicle":{"make":"Honda","model":"Accord","year":2024},"retailListing":{"price":32000,"miles":5,"used":false,"state":"NY"}}`),
		json.RawMessage(`{"vin":"X1","updatedAt":"2026-01-01","vehicle":{"make":"Mazda"},"retailListing":{"price":40000}}`),
		json.RawMessage(`{"vin":"X2","updatedAt":"2026-01-01","vehicle":{"make":"Fiat"},"retailListing":{"price":0,"used":true}}`),
		json.RawMessage(`{"vin":"T1","updatedAt":"2026-01-02","vehicle":{"make":"Toyota","model":"Camry","year":2023},"retailListing":{"price":27000,"miles":50,"used":true,"state":"NJ"}}`),
	)
	tests := []struct {
		args []string
		want []string
	}{
		{[]string{"--vehicle-make", "honda"}, []string{"H2", "H1"}},
		{[]string{"--vehicle-make", "Honda,Toyota", "--sort", "price.asc"}, []string{"H1", "T1", "H2"}},
		{[]string{"--vehicle-year", "2023-2024"}, []string{"H2", "T1"}},
		{[]string{"--retail-listing-price", "-27000", "--sort", "miles.desc"}, []string{"H1", "T1"}},
		{[]string{"--retail-listing-used=false"}, []string{"H2"}},
		{[]string{"--retail-listing-state", "NJ", "--limit", "1"}, []string{"T1"}},
		{[]string{"--limit", "1", "--page", "2"}, []string{"T1"}},
		{[]string{"--vehicle-make", "Honda,Toyota", "--limit", "1", "--all"}, []string{"H2", "T1", "H1"}},
		{[]string{"--vehicle-make", "Honda,Toyota", "--limit", "1", "--all", "--page", "2"}, []string{"T1", "H1"}},
		{[]string{"--vehicle-make", "Mazda", "--retail-listing-used=false"}, []string{}},
		{[]string{"--vehicle-make", "Fiat"}, []string{}},
		{[]string{"--vehicle-make", "Fiat", "--include-unpriced"}, []string{"X2"}},
		{[]string{"--vehicle-make", "Kia"}, []string{}},
	}
	for _, tt := range tests {
		out, err := runCLI(t, append([]string{"listings", "search-vehicle", "--json", "--no-cache"}, tt.args...)...)
		if err != nil {
			t.Fatalf("%v: %v", tt.args, err)
		}
		var got struct {
			Results []struct {
				VIN string `json:"vin"`
			} `json:"results"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("%v: %v in %q", tt.args, err, out)
		}
		vins := []string{}
		for _, r := range got.Results {
			vins = append(vins, r.VIN)
		}
		if !reflect.DeepEqual(vins, tt.want) || strings.Contains(out, `"results": null`) {
			t.Errorf("%v returned %v, want %v", tt.args, vins, tt.want)
		}
	}

	// A filter that cannot be applied must fail, not widen the search.
	for _, args := range [][]string{{"--zip", "07030"}, {"--vehicle-year", "new"}} {
		out, err := runCLI(t, append([]string{"listings", "search-vehicle", "--json", "--no-cache"}, args...)...)
		if err == nil || out != "" {
			t.Errorf("%v: err %v, output %q; want an error and no cars", args, err, out)
		}
	}
	if _, err := runCLI(t, "watch", "add", "--make", "Honda", "--model", "Civic"); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, "watch", "run", "1")
	if err != nil || !strings.Contains(out, "H1") || strings.Contains(out, "T1") || strings.Contains(out, "H2") {
		t.Errorf("offline watch run: err %v, output %s", err, out)
	}
}

func TestCSVAndQuietApplyWhenPiped(t *testing.T) {
	startFakeAPI(t, &fakeAPI{pages: map[string][]string{"1": {"VIN1", "VIN2"}}})
	for _, args := range [][]string{{"--csv"}, {"--csv", "--agent"}} {
		out, err := runCLI(t, append([]string{"listings", "search-vehicle"}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := csv.NewReader(strings.NewReader(out)).ReadAll()
		if err != nil || len(rows) != 3 {
			t.Fatalf("%v: %d CSV rows, err %v:\n%s", args, len(rows), err, out)
		}
	}
	out, err := runCLI(t, "listings", "search-vehicle", "--quiet")
	if err != nil || out != "" {
		t.Fatalf("--quiet printed %q, err %v", out, err)
	}
}

func TestPrintCSVFlattensNestedFields(t *testing.T) {
	var out bytes.Buffer
	data := `[{"vin":"A","vehicle":{"make":"Ford","trim":"X, \"Y\""},"history":null,"price":1234567,"tags":["a"],"note":null},{"vin":"B","history":{"owners":2}}]`
	if err := printCSV(&out, json.RawMessage(data)); err != nil {
		t.Fatal(err)
	}
	want := "history.owners,note,price,tags,vehicle.make,vehicle.trim,vin\n" +
		",,1234567,\"[\"\"a\"\"]\",Ford,\"X, \"\"Y\"\"\",A\n" +
		"2,,,,,,B\n"
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestDeliverCapturesEveryCommand(t *testing.T) {
	startFakeAPI(t, &fakeAPI{})
	seedListings(t, defaultDBPath(), json.RawMessage(`{"vin":"VIN1","vehicle":{"make":"Ford"}}`))
	for _, args := range [][]string{
		{"analytics"}, {"analytics", "--type", "listings"}, {"analytics", "--type", "listings", "--group-by", "vehicle.make", "--json"},
		{"version"}, {"agent-context"},
	} {
		path := filepath.Join(t.TempDir(), "out")
		var flags rootFlags
		root := newRootCmd(&flags)
		root.SetArgs(append(args, "--deliver", "file:"+path))
		if err := root.Execute(); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if flags.deliverBuf.Len() == 0 {
			t.Errorf("%v delivered nothing", args)
		}
		if _, err := os.Stat(path); err == nil {
			t.Errorf("%v wrote the file before Execute finished", args)
		}
	}
}
