package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d-switcher/internal/config"
	"d-switcher/internal/keycombo"
)

func TestWriteConfigFileIsParsable(t *testing.T) {
	// The environment must not override the freshly written file.
	t.Setenv(config.HotkeyEnv, "")
	t.Setenv(config.RestoreClipboardEnv, "")
	t.Setenv(config.PathEnv, "")

	combo, err := keycombo.Parse("ctrl+alt+k")
	if err != nil {
		t.Fatalf("Parse() returned error: %v", err)
	}

	// The config directory does not exist yet, like on a fresh account.
	path := filepath.Join(t.TempDir(), "nested", "d-switcher", "config")
	if err := writeConfigFile(path, combo, false); err != nil {
		t.Fatalf("writeConfigFile() returned error: %v", err)
	}

	cfg, usedPath, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if usedPath != path {
		t.Fatalf("usedPath = %q, want %q", usedPath, path)
	}
	if cfg.Hotkey != "ctrl+option+k" {
		t.Fatalf("hotkey = %q, want %q", cfg.Hotkey, "ctrl+option+k")
	}
	if cfg.RestoreClipboard {
		t.Fatal("restore_clipboard = true, want false")
	}
}

func TestWriteConfigFileHasComments(t *testing.T) {
	combo, err := keycombo.Parse("ctrl+alt+backslash")
	if err != nil {
		t.Fatalf("Parse() returned error: %v", err)
	}
	path := filepath.Join(t.TempDir(), "config")
	if err := writeConfigFile(path, combo, true); err != nil {
		t.Fatalf("writeConfigFile() returned error: %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read the config file: %v", err)
	}
	for _, want := range []string{"# d-switcher", "hotkey = ctrl+option+backslash", "restore_clipboard = true"} {
		if !strings.Contains(string(content), want) {
			t.Fatalf("config file %q does not contain %q", content, want)
		}
	}
}
