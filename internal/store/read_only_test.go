package store

import (
	"context"
	"testing"
)

func TestOpenReadOnlyRejectsWrites(t *testing.T) {
	path := t.TempDir() + "/data.db"
	writable, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if err := writable.Upsert("listings", "VIN1", []byte(`{"vin":"VIN1"}`)); err != nil {
		t.Fatalf("Upsert() error = %v", err)
	}
	if err := writable.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	readOnly, err := OpenReadOnlyContext(context.Background(), path)
	if err != nil {
		t.Fatalf("OpenReadOnlyContext() error = %v", err)
	}
	defer readOnly.Close()

	if _, err := readOnly.DB().Exec(`DELETE FROM resources`); err == nil {
		t.Fatal("read-only store allowed DELETE")
	}
	if _, err := readOnly.DB().Exec(`PRAGMA user_version=999`); err == nil {
		t.Fatal("read-only store allowed PRAGMA user_version write")
	}
	var count int
	if err := readOnly.DB().QueryRow(`SELECT COUNT(*) FROM resources`).Scan(&count); err != nil {
		t.Fatalf("read-only SELECT error = %v", err)
	}
	if count != 1 {
		t.Fatalf("read-only SELECT count = %d, want 1", count)
	}
}
