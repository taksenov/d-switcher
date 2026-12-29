package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"d-switcher/internal/keycombo"
)

// openConfigFile opens the config file in the default text editor, creating it
// with the settings that are in use when it does not exist yet.
func openConfigFile(path string, combo keycombo.Combo, restore bool) error {
	if path == "" {
		return errors.New("the config file location is unknown")
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if err := writeConfigFile(path, combo, restore); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	// -t opens the file with the default text editor instead of an application
	// the extension may be bound to.
	if err := exec.Command("open", "-t", path).Run(); err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	return nil
}

// writeConfigFile creates a config file with the settings that are in use.
func writeConfigFile(path string, combo keycombo.Combo, restore bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("config directory: %w", err)
	}
	content := fmt.Sprintf(`# d-switcher configuration, re-read from the menu bar ("Reload config").
# Hotkey in the "modifier+key" notation.
hotkey = %s

# Put the previous clipboard text back after the conversion.
restore_clipboard = %t
`, combo, restore)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("config file: %w", err)
	}
	return nil
}
