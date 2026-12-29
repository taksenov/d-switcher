package app

import (
	"os"
	"path/filepath"
	"testing"

	"d-switcher/internal/config"
)

// clearEnvironment removes the variables that would otherwise override the
// config file under test.
func clearEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv(config.HotkeyEnv, "")
	t.Setenv(config.RestoreClipboardEnv, "")
	t.Setenv(config.PathEnv, "")
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("cannot write the config file: %v", err)
	}
	return path
}

func TestLoadUsesDefaultsWithoutFile(t *testing.T) {
	clearEnvironment(t)

	cfg, configFile, combo, err := Load(Settings{ConfigPath: filepath.Join(t.TempDir(), "missing")})
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if configFile != "" {
		t.Fatalf("configFile = %q, want an empty path for a missing file", configFile)
	}
	if cfg.Hotkey != config.DefaultHotkey || !cfg.RestoreClipboard {
		t.Fatalf("config = %+v, want the built-in defaults", cfg)
	}
	if got := combo.String(); got != "ctrl+option+backslash" {
		// String() prints the canonical modifier names, "alt" becomes "option".
		t.Fatalf("combo = %q, want %q", got, "ctrl+option+backslash")
	}
}

func TestLoadAppliesFlagsOnTopOfFile(t *testing.T) {
	clearEnvironment(t)
	path := writeConfig(t, "hotkey = ctrl+shift+f9\nrestore_clipboard = false\n")

	cfg, configFile, combo, err := Load(Settings{ConfigPath: path, Hotkey: "ctrl+alt+k"})
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if configFile != path {
		t.Fatalf("configFile = %q, want %q", configFile, path)
	}
	if got := combo.String(); got != "ctrl+option+k" {
		t.Fatalf("combo = %q, want the flag value %q", got, "ctrl+option+k")
	}
	if cfg.RestoreClipboard {
		t.Fatal("restore_clipboard from the file was not applied")
	}
}

func TestLoadNoRestoreFlag(t *testing.T) {
	clearEnvironment(t)
	path := writeConfig(t, "restore_clipboard = true\n")

	cfg, _, _, err := Load(Settings{ConfigPath: path, NoRestore: true})
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if cfg.RestoreClipboard {
		t.Fatal("-no-restore-clipboard did not switch the clipboard restoring off")
	}
}

func TestLoadRejectsUnknownHotkey(t *testing.T) {
	clearEnvironment(t)

	_, _, _, err := Load(Settings{Hotkey: "hyper+nope"})
	if err == nil {
		t.Fatal("Load() accepted an unknown key combination")
	}
}

func TestLoadReportsBrokenConfigFile(t *testing.T) {
	clearEnvironment(t)
	path := writeConfig(t, "hotkey\n")

	if _, _, _, err := Load(Settings{ConfigPath: path}); err == nil {
		t.Fatal("Load() accepted a config file without a value")
	}
}
