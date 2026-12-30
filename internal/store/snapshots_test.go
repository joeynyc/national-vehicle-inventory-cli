package store

import (
	"encoding/json"
	"testing"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir() + "/data.db")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestSnapshotsRecordOnlyPriceOrMileageChanges(t *testing.T) {
	s := openTestStore(t)

	sync := func(listing string) {
		t.Helper()
		if _, _, err := s.UpsertBatch("listings", []json.RawMessage{json.RawMessage(listing)}); err != nil {
			t.Fatalf("UpsertBatch() error = %v", err)
		}
	}
	sync(`{"vin":"V1","retailListing":{"price":45000,"miles":100,"dealer":"A"}}`)
	sync(`{"vin":"V1","retailListing":{"price":45000,"miles":100,"dealer":"A"}}`) // unchanged
	sync(`{"vin":"V1","retailListing":{"price":43000,"miles":100,"dealer":"A"}}`) // price drop
	sync(`{"vin":"V1","retailListing":{"price":43000,"miles":150,"dealer":"A"}}`) // miles change
	sync(`{"vin":"V1","retailListing":{"price":43000,"miles":150,"dealer":"A"}}`) // unchanged
	sync(`{"id":"x","vin":"V2","retailListing":{"price":43000,"miles":150}}`)     // other VIN

	history, err := s.ListingHistory("listings", "V1", 0)
	if err != nil {
		t.Fatalf("ListingHistory() error = %v", err)
	}
	if len(history) != 3 {
		t.Fatalf("V1 has %d snapshots, want 3 (initial, price drop, miles change)", len(history))
	}
	var newest struct {
		RetailListing struct{ Price, Miles int } `json:"retailListing"`
	}
	if err := json.Unmarshal(history[0], &newest); err != nil {
		t.Fatalf("unmarshal newest snapshot: %v", err)
	}
	if newest.RetailListing.Price != 43000 || newest.RetailListing.Miles != 150 {
		t.Fatalf("newest snapshot = %+v, want price 43000 miles 150", newest.RetailListing)
	}
	if h, _ := s.ListingHistory("listings", "V2", 0); len(h) != 1 {
		t.Fatalf("V2 has %d snapshots, want 1", len(h))
	}
}
