//go:build darwin || linux

package instance

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func lockPath() string {
	return filepath.Join(os.TempDir(), fmt.Sprintf("d-switcher-%d.lock", os.Getuid()))
}

func acquire() (func(), error) {
	path := lockPath()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("lock file %s: %w", path, err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrAlreadyRunning
		}
		return nil, fmt.Errorf("lock file %s: %w", path, err)
	}
	return func() { f.Close() }, nil
}
