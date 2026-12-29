//go:build darwin && cgo

package tapcheck

import (
	"os"
	"testing"
	"time"

	"d-switcher/internal/hotkey"
	"d-switcher/internal/keycombo"
)

const (
	keyCodeK      = 40
	hotkeySpec    = "ctrl+alt+k"
	installPause  = 300 * time.Millisecond
	reactionPause = 3 * time.Second
)

// start installs the tap and reports when the hotkey fires.
func start(t *testing.T) <-chan struct{} {
	t.Helper()
	// The test types into the frontmost application, so it is opt-in.
	if os.Getenv("DSW_TAPCHECK") != "1" {
		t.Skip("set DSW_TAPCHECK=1 to post real key presses and check the event tap")
	}
	if !hotkey.AccessibilityTrusted() {
		t.Skip("Accessibility permission is missing, skipping the event tap test")
	}

	combo, err := keycombo.Parse(hotkeySpec)
	if err != nil {
		t.Fatalf("Parse() returned error: %v", err)
	}

	fired := make(chan struct{}, 1)
	failed := make(chan error, 1)
	go func() {
		failed <- hotkey.Run(combo, func() {
			select {
			case fired <- struct{}{}:
			default:
			}
		})
	}()
	t.Cleanup(hotkey.Stop)

	// Wait for the event tap to be installed: Run reports a permission problem
	// instead of starting the run loop.
	select {
	case err := <-failed:
		t.Skipf("the event tap is not available: %v", err)
	case <-time.After(installPause):
	}
	return fired
}

// TestHotkeyFires posts Ctrl+Option+K and expects the handler to run.
func TestHotkeyFires(t *testing.T) {
	fired := start(t)

	PostKey(keyCodeK, true, true, false)

	select {
	case <-fired:
	case <-time.After(reactionPause):
		t.Fatal("the hotkey was not detected")
	}
}

// TestHotkeyIgnoresOtherCombos checks that the same key with other modifiers
// does not trigger the handler: the modifier set must match exactly.
func TestHotkeyIgnoresOtherCombos(t *testing.T) {
	fired := start(t)

	// ⌘⌥K, ⌥K and Ctrl+K must not match Ctrl+Option+K.
	PostKey(keyCodeK, false, true, true)
	PostKey(keyCodeK, false, true, false)
	PostKey(keyCodeK, true, false, false)

	select {
	case <-fired:
		t.Fatal("the handler fired for a different key combination")
	case <-time.After(700 * time.Millisecond):
	}
}
