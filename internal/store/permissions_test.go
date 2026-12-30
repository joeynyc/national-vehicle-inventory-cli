package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenKeepsDatabaseOwnerOnly(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "share")
	path := filepath.Join(dir, "data.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if err := s.Upsert("listings", "VIN1", []byte(`{"vin":"VIN1"}`)); err != nil {
		t.Fatalf("Upsert() error = %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	for _, p := range []string{dir, path} {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm()&0o077 != 0 {
			t.Fatalf("%s mode = %04o, want owner-only", p, fi.Mode().Perm())
		}
	}

	// A database left world-readable by an older build is tightened on open.
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	fi, _ := os.Stat(path)
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("reopened db mode = %04o, want 0600", fi.Mode().Perm())
	}
}
