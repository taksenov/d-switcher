// Package app wires the configuration, the layout converter, the clipboard and
// the keyboard into a running d-switcher.
//
// It is shared by the command line daemon and the menu bar application, so both
// behave the same way.
package app

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"d-switcher/internal/clipboard"
	"d-switcher/internal/config"
	"d-switcher/internal/keycombo"
	"d-switcher/internal/keyinput"
	"d-switcher/internal/layout"
	"d-switcher/internal/switcher"
)

// Settings are the command line overrides applied on top of the configuration
// file and the environment.
type Settings struct {
	// ConfigPath points to an alternative config file, "" uses the default.
	ConfigPath string
	// Hotkey overrides the configured combination when it is not empty.
	Hotkey string
	// NoRestore keeps the converted text in the clipboard.
	NoRestore bool
}

// Load returns the effective configuration, the path of the config file that
// was used ("" when there was none) and the parsed hotkey.
func Load(s Settings) (config.Config, string, keycombo.Combo, error) {
	cfg, configFile, err := config.Load(s.ConfigPath)
	if err != nil {
		return config.Config{}, "", keycombo.Combo{}, err
	}
	if s.Hotkey != "" {
		cfg.Hotkey = s.Hotkey
	}
	if s.NoRestore {
		cfg.RestoreClipboard = false
	}
	combo, err := keycombo.Parse(cfg.Hotkey)
	if err != nil {
		return cfg, configFile, keycombo.Combo{}, fmt.Errorf("hotkey %q: %w", cfg.Hotkey, err)
	}
	return cfg, configFile, combo, nil
}

// NewSwitcher builds a switcher that works with the real clipboard and sends
// real ⌘C/⌘V key presses.
func NewSwitcher(cfg config.Config, logger *log.Logger) *switcher.Switcher {
	return &switcher.Switcher{
		Clipboard:        clipboardAdapter{},
		Keyboard:         keyboardAdapter{},
		Convert:          layout.Convert,
		RestoreClipboard: cfg.RestoreClipboard,
		Logger:           logger,
	}
}

// Describe turns the outcome of a conversion into a one line message suitable
// for the log and for the menu bar tooltip.
func Describe(res switcher.Result, err error) string {
	switch {
	case errors.Is(err, switcher.ErrNothingSelected):
		return "nothing is selected"
	case err != nil:
		return "conversion failed: " + err.Error()
	case !res.Changed:
		return "the selection needs no conversion"
	default:
		return "converted " + quote(res.Selection) + " -> " + quote(res.Converted)
	}
}

// quote shortens text and quotes it, so that spaces and newlines of the
// converted selection stay visible.
func quote(text string) string {
	const limit = 60
	runes := []rune(text)
	if len(runes) > limit {
		text = string(runes[:limit]) + "…"
	}
	return strconv.Quote(text)
}

// clipboardAdapter binds the pasteboard package to switcher.Clipboard.
type clipboardAdapter struct{}

func (clipboardAdapter) Read() (string, error)   { return clipboard.ReadAll() }
func (clipboardAdapter) Write(text string) error { return clipboard.WriteAll(text) }

// keyboardAdapter binds keyinput to switcher.Keyboard.
type keyboardAdapter struct{}

func (keyboardAdapter) Copy() error  { return keyinput.Copy() }
func (keyboardAdapter) Paste() error { return keyinput.Paste() }

func (keyboardAdapter) WaitModifiersReleased(timeout time.Duration) bool {
	return keyinput.WaitModifiersReleased(timeout)
}
