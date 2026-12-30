package config

import (
	"path/filepath"
	"testing"
)

func TestLoadDistinguishesMissingConfigFromReadFailure(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.toml")
	if _, err := Load(missing); err != nil {
		t.Fatalf("Load(missing) error = %v", err)
	}

	if _, err := Load(t.TempDir()); err == nil {
		t.Fatal("Load(directory) succeeded; expected a config read error")
	}
}
