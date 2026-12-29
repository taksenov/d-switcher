//go:build !darwin || !cgo

package menubar

import "errors"

// ErrUnsupported is returned by Run on a platform without a menu bar.
var ErrUnsupported = errors.New("menubar: only available on macOS with cgo enabled")

// Run reports that a menu bar needs macOS. The other functions do nothing, so
// that the menu bar command still builds on other platforms.
func Run(Options, Actions) error { return ErrUnsupported }

// Stop does nothing without a menu bar.
func Stop() {}

// Visible always reports false without a menu bar.
func Visible() bool { return false }

// SelfTest does nothing without a menu bar.
func SelfTest() {}

// SetHotkey does nothing without a menu bar.
func SetHotkey(string) {}

// SetRestore does nothing without a menu bar.
func SetRestore(bool) {}

// SetConfigPath does nothing without a menu bar.
func SetConfigPath(string) {}

// SetTooltip does nothing without a menu bar.
func SetTooltip(string) {}

// Flash does nothing without a menu bar.
func Flash() {}
