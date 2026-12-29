// Package config loads d-switcher settings.
//
// Settings are read from a "key = value" file and from environment variables.
// Precedence (lowest to highest): built-in defaults, config file, environment.
// Command line flags are applied by the caller on top of the result.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Environment variables understood by d-switcher.
const (
	// HotkeyEnv overrides the hotkey from the config file.
	HotkeyEnv = "D_SWITCHER_HOTKEY"
	// RestoreClipboardEnv overrides restore_clipboard from the config file.
	RestoreClipboardEnv = "D_SWITCHER_RESTORE_CLIPBOARD"
	// PathEnv points to an alternative config file.
	PathEnv = "D_SWITCHER_CONFIG"
)

// DefaultHotkey is used when neither the config file nor the environment
// specify a hotkey.
const DefaultHotkey = "ctrl+alt+backslash"

// Config holds all settings of d-switcher.
type Config struct {
	// Hotkey is a key combination in the "ctrl+alt+backslash" notation.
	Hotkey string
	// RestoreClipboard puts the previous clipboard text back after conversion.
	RestoreClipboard bool
}

// Default returns the built-in configuration.
func Default() Config {
	return Config{
		Hotkey:           DefaultHotkey,
		RestoreClipboard: true,
	}
}

// DefaultPath resolves the config file location: $XDG_CONFIG_HOME/d-switcher/config
// or ~/.config/d-switcher/config. It returns an empty string when the home
// directory is unknown.
func DefaultPath() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "d-switcher", "config")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "d-switcher", "config")
}

// Parse reads the "key = value" config format from r on top of the defaults.
// Empty lines and lines starting with '#' or ';' are ignored, an unknown
// option is reported as an error so that typos do not fail silently.
func Parse(r io.Reader) (Config, error) {
	cfg := Default()
	scanner := bufio.NewScanner(r)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") || strings.HasPrefix(text, ";") {
			continue
		}
		key, value, ok := strings.Cut(text, "=")
		if !ok {
			return cfg, fmt.Errorf("line %d: expected \"key = value\", got %q", line, text)
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		switch key {
		case "hotkey":
			if value == "" {
				return cfg, fmt.Errorf("line %d: hotkey is empty", line)
			}
			cfg.Hotkey = value
		case "restore_clipboard":
			b, err := parseBool(value)
			if err != nil {
				return cfg, fmt.Errorf("line %d: %w", line, err)
			}
			cfg.RestoreClipboard = b
		default:
			return cfg, fmt.Errorf("line %d: unknown option %q", line, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// Load returns the effective configuration and the path of the file that was
// used ("" when no file was read). A missing file is not an error.
func Load(path string) (Config, string, error) {
	cfg := Default()

	if path == "" {
		path = os.Getenv(PathEnv)
	}
	if path == "" {
		path = DefaultPath()
	}

	usedPath := ""
	if path != "" {
		expanded, err := expandHome(path)
		if err != nil {
			return cfg, path, err
		}
		fromFile, found, err := loadFile(expanded)
		if err != nil {
			return cfg, expanded, err
		}
		if found {
			cfg = fromFile
			usedPath = expanded
		}
	}

	if v := os.Getenv(HotkeyEnv); v != "" {
		cfg.Hotkey = v
	}
	if v := os.Getenv(RestoreClipboardEnv); v != "" {
		b, err := parseBool(v)
		if err != nil {
			return cfg, usedPath, fmt.Errorf("%s: %w", RestoreClipboardEnv, err)
		}
		cfg.RestoreClipboard = b
	}
	return cfg, usedPath, nil
}

// loadFile reads one config file. A missing file is reported as found=false.
func loadFile(path string) (Config, bool, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, false, nil
	}
	if err != nil {
		return Config{}, false, err
	}
	defer f.Close()

	cfg, err := Parse(f)
	if err != nil {
		return Config{}, false, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, true, nil
}

// expandHome replaces a leading "~" with the home directory.
func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path, err
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~")), nil
}

func parseBool(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on", "y":
		return true, nil
	case "0", "false", "no", "off", "n":
		return false, nil
	default:
		return false, fmt.Errorf("expected a boolean value, got %q", value)
	}
}
