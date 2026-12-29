//go:build !darwin || !cgo

// Package hotkey listens for a global keyboard shortcut.
package hotkey

import (
	"errors"

	"d-switcher/internal/keycombo"
)

// ErrUnsupported is returned when global shortcuts are not available.
var ErrUnsupported = errors.New("global hotkey requires macOS with cgo enabled")

// Run reports that global shortcuts are not supported on this platform.
func Run(keycombo.Combo, func()) error { return ErrUnsupported }

// Stop is a no-op on this platform.
func Stop() {}

// AccessibilityTrusted always reports false on this platform.
func AccessibilityTrusted() bool { return false }
