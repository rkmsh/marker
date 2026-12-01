package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAndSave(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "marker", "config.json")

	// Loading a non-existent file returns defaults.
	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load non-existent failed: %v", err)
	}
	if cfg.Lang != "sh" || cfg.Prompt != "$ " || !cfg.Tee || !cfg.StripANSI {
		t.Fatalf("unexpected default config: %+v", cfg)
	}

	// Save updated config and reload.
	cfg.OutputFile = "/tmp/box.md"
	cfg.Prompt = "# "
	if err := Save(cfgPath, cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	reloaded, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load reloaded failed: %v", err)
	}
	if reloaded.OutputFile != "/tmp/box.md" || reloaded.Prompt != "# " {
		t.Fatalf("reloaded config mismatch: %+v", reloaded)
	}
}

func TestExpandPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("UserHomeDir: %v", err)
	}

	got, err := ExpandPath("~/htb/reports/box.md")
	if err != nil {
		t.Fatalf("ExpandPath failed: %v", err)
	}
	want := filepath.Join(home, "htb", "reports", "box.md")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
