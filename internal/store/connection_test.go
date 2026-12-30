package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestOpenAppliesConnectionSettings(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	for name, want := range map[string]string{"journal_mode": "wal", "busy_timeout": "5000", "foreign_keys": "1", "synchronous": "1"} {
		var got string
		if err := s.DB().QueryRow("PRAGMA " + name).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

// Two CLI processes are two Stores: the second must wait for the first one's
// write to finish instead of failing with "database is locked".
func TestWriteWaitsForAnotherConnection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = first.Close() }()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = second.Close() }()

	tx, err := first.DB().Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`INSERT INTO api_usage (month, calls) VALUES ('2000-01', 1)`); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := second.RecordAPICall(time.Now())
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("write finished while the database was locked: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatalf("waiting write failed: %v", err)
	}
}
