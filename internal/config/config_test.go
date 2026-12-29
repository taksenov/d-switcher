package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		file string
		want Config
	}{
		{
			name: "empty file keeps defaults",
			file: "",
			want: Default(),
		},
		{
			name: "comments and blank lines",
			file: "# d-switcher\n\n; another comment\nhotkey = ctrl+alt+`\n",
			want: Config{Hotkey: "ctrl+alt+`", RestoreClipboard: true},
		},
		{
			name: "quoted values",
			file: `hotkey = "cmd+shift+d"` + "\n",
			want: Config{Hotkey: "cmd+shift+d", RestoreClipboard: true},
		},
		{
			name: "restore clipboard off",
			file: "restore_clipboard = no\n",
			want: Config{Hotkey: DefaultHotkey, RestoreClipboard: false},
		},
		{
			name: "unknown option is rejected",
			file: "hotkey = ctrl+alt+\\\nfoo = bar\n",
			want: Config{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(strings.NewReader(tt.file))
			if tt.name == "unknown option is rejected" {
				if err == nil {
					t.Fatalf("Parse() returned no error for %q", tt.file)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() returned error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("Parse() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseInvalidBoolean(t *testing.T) {
	if _, err := Parse(strings.NewReader("restore_clipboard = maybe\n")); err == nil {
		t.Fatal("Parse() accepted an invalid boolean")
	}
}

func TestLoadMissingFileUsesDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope", "config")
	t.Setenv(PathEnv, "")
	t.Setenv(HotkeyEnv, "")
	t.Setenv(RestoreClipboardEnv, "")

	cfg, used, err := Load(path)
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if used != "" {
		t.Fatalf("Load() reported used path %q, want empty", used)
	}
	if cfg != Default() {
		t.Fatalf("Load() = %+v, want %+v", cfg, Default())
	}
}

func TestLoadFileAndEnvPrecedence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte("hotkey = cmd+shift+d\nrestore_clipboard = false\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv(PathEnv, "")
	t.Setenv(HotkeyEnv, "")
	t.Setenv(RestoreClipboardEnv, "")

	cfg, used, err := Load(path)
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if used != path {
		t.Fatalf("Load() used %q, want %q", used, path)
	}
	want := Config{Hotkey: "cmd+shift+d", RestoreClipboard: false}
	if cfg != want {
		t.Fatalf("Load() = %+v, want %+v", cfg, want)
	}

	t.Setenv(HotkeyEnv, "ctrl+alt+backtick")
	t.Setenv(RestoreClipboardEnv, "yes")
	cfg, _, err = Load(path)
	if err != nil {
		t.Fatalf("Load() with env returned error: %v", err)
	}
	want = Config{Hotkey: "ctrl+alt+backtick", RestoreClipboard: true}
	if cfg != want {
		t.Fatalf("Load() with env = %+v, want %+v", cfg, want)
	}
}

func TestLoadConfigPathFromEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), "from-env")
	if err := os.WriteFile(path, []byte("hotkey = alt+backtick\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv(PathEnv, path)
	t.Setenv(HotkeyEnv, "")
	t.Setenv(RestoreClipboardEnv, "")

	cfg, used, err := Load("")
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if used != path {
		t.Fatalf("Load() used %q, want %q", used, path)
	}
	if cfg.Hotkey != "alt+backtick" {
		t.Fatalf("Load() hotkey = %q, want %q", cfg.Hotkey, "alt+backtick")
	}
}

func TestExpandHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("no home directory: %v", err)
	}
	got, err := expandHome("~/config")
	if err != nil {
		t.Fatalf("expandHome() returned error: %v", err)
	}
	want := filepath.Join(home, "config")
	if got != want {
		t.Fatalf("expandHome() = %q, want %q", got, want)
	}
}
