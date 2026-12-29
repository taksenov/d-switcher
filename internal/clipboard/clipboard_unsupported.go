//go:build !darwin

// Package clipboard reads and writes the desktop pasteboard.
package clipboard

import "errors"

// ErrUnsupported is returned on platforms other than macOS.
var ErrUnsupported = errors.New("clipboard is only supported on macOS")

// ReadAll is not implemented outside macOS.
func ReadAll() (string, error) { return "", ErrUnsupported }

// WriteAll is not implemented outside macOS.
func WriteAll(string) error { return ErrUnsupported }
