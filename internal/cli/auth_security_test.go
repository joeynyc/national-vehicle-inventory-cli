package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"autodev-inventory-pp-cli/internal/config"
)

// TestMain keeps the developer's own key, settings and saved cars out of every
// test: a real key would change results and could be printed on failure.
func TestMain(m *testing.M) {
	for _, name := range []string{"AUTO_DEV_VEHICLE_TOKEN", "AUTODEV_INVENTORY_CONFIG", "AUTODEV_INVENTORY_BASE_URL"} {
		_ = os.Unsetenv(name)
	}
	home, err := os.MkdirTemp("", "autodev-test-home")
	if err != nil {
		panic(err)
	}
	_ = os.Setenv("HOME", home)
	_ = os.Setenv("USERPROFILE", home) // the home directory on Windows
	code := m.Run()
	_ = os.RemoveAll(home)
	os.Exit(code)
}

func TestSetTokenReadsFromStdinAndWritesOwnerOnly(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.toml")
	cmd := newAuthSetTokenCmd(&rootFlags{configPath: cfgPath})
	cmd.SilenceUsage = true
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetIn(strings.NewReader("sk_test_from_stdin\n"))
	cmd.SetArgs([]string{"-"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("set-token -: %v", err)
	}
	if strings.Contains(stdout.String(), "sk_test_from_stdin") {
		t.Fatalf("set-token echoed the token: %q", stdout.String())
	}
	fi, err := os.Stat(cfgPath)
	if err != nil {
		t.Fatalf("stat config: %v", err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("config mode = %04o, want 0600", fi.Mode().Perm())
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.AuthHeader() != "Bearer sk_test_from_stdin" {
		t.Fatal("the stored token is not the one read from stdin")
	}
}

func TestSetTokenRejectsEmptyAndMultilineStdin(t *testing.T) {
	for _, in := range []string{"", "  \n", "a\nb\n"} {
		cmd := newAuthSetTokenCmd(&rootFlags{configPath: filepath.Join(t.TempDir(), "config.toml")})
		cmd.SilenceUsage = true
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetIn(strings.NewReader(in))
		cmd.SetArgs([]string{"-"})
		err := cmd.Execute()
		if err == nil || ExitCode(err) != 2 {
			t.Fatalf("stdin %q: want usage error (exit 2), got %v", in, err)
		}
	}
}

func TestSetTokenDoesNotPersistEnvToken(t *testing.T) {
	t.Setenv("AUTO_DEV_VEHICLE_TOKEN", "env-secret")
	cfgPath := filepath.Join(t.TempDir(), "config.toml")
	cmd := newAuthSetTokenCmd(&rootFlags{configPath: cfgPath})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"file-secret"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("set-token: %v", err)
	}
	raw, _ := os.ReadFile(cfgPath)
	if strings.Contains(string(raw), "env-secret") {
		t.Fatalf("env token leaked into config file:\n%s", raw)
	}
}

func TestSaveRepairsLoosePermissions(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(cfgPath, []byte("base_url = \"https://api.auto.dev\"\naccess_token = \"x\"\n"), 0o644); err != nil {
		t.Fatalf("seed: %v", err)
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if issue := cfg.FilePermissionIssue(); !strings.Contains(issue, "0644") {
		t.Fatalf("expected permission issue for 0644, got %q", issue)
	}
	if err := cfg.SaveToken("y"); err != nil {
		t.Fatalf("save: %v", err)
	}
	fi, _ := os.Stat(cfgPath)
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("save left mode %04o, want 0600", fi.Mode().Perm())
	}
	if issue := cfg.FilePermissionIssue(); issue != "" {
		t.Fatalf("issue should clear after save, got %q", issue)
	}
}
