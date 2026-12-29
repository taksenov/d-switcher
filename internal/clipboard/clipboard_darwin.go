//go:build darwin

// Package clipboard reads and writes the macOS pasteboard.
//
// pbpaste and pbcopy are used instead of the C API: they handle every
// pasteboard type for us and keep the code free of unsafe pointers.
package clipboard

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// ReadAll returns the text of the pasteboard. A pasteboard that holds no plain
// text (for example an image) is reported as an empty string.
func ReadAll() (string, error) {
	var out bytes.Buffer
	cmd := exec.Command("pbpaste")
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("pbpaste: %w", err)
	}
	return out.String(), nil
}

// WriteAll replaces the pasteboard content with text.
func WriteAll(text string) error {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("pbcopy: %w", err)
	}
	return nil
}
