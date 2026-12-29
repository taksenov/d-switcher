//go:build !darwin || !cgo

// Package keyinput synthesises keyboard shortcuts with CoreGraphics.
package keyinput

import (
	"errors"
	"time"
)

// ErrUnsupported is returned when the platform cannot synthesise key events.
var ErrUnsupported = errors.New("keyboard simulation requires macOS with cgo enabled")

// Copy is not implemented on this platform.
func Copy() error { return ErrUnsupported }

// Paste is not implemented on this platform.
func Paste() error { return ErrUnsupported }

// WaitModifiersReleased reports success right away on this platform.
func WaitModifiersReleased(time.Duration) bool { return true }

// ModifiersReleased always reports true on this platform.
func ModifiersReleased() bool { return true }
