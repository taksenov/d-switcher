package app

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// NewLogger returns a logger that writes to stderr, or to the given file when
// the path is not empty, together with a function that releases the file.
func NewLogger(path string) (*log.Logger, func(), error) {
	if path == "" {
		return log.New(os.Stderr, "d-switcher: ", log.LstdFlags), func() {}, nil
	}
	expanded, err := expandHome(path)
	if err != nil {
		return nil, nil, err
	}
	f, err := os.OpenFile(expanded, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, nil, fmt.Errorf("log file: %w", err)
	}
	return log.New(f, "", log.LstdFlags), func() { f.Close() }, nil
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
