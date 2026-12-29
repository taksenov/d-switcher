//go:build darwin && cgo

package app

import (
	"os"
	"testing"
	"time"

	"d-switcher/internal/hotkey"
	"d-switcher/internal/hotkey/tapcheck"
	"d-switcher/internal/keycombo"
)

const (
	liveKeyCodeJ = 38
	liveKeyCodeK = 40
	// liveInstallPause is how long the tap needs before a key press can reach
	// it.
	liveInstallPause = 300 * time.Millisecond
	liveReactionTime = time.Second
)

// TestHotkeyRestartLive moves a running event tap to another combination and
// checks which presses reach the handler. It posts real key presses, so it is
// opt-in.
func TestHotkeyRestartLive(t *testing.T) {
	if os.Getenv("DSW_TAPCHECK") != "1" {
		t.Skip("set DSW_TAPCHECK=1 to post real key presses and restart the event tap")
	}
	if !hotkey.AccessibilityTrusted() {
		t.Skip("Accessibility permission is missing, skipping the event tap test")
	}

	first, err := keycombo.Parse("ctrl+alt+k")
	if err != nil {
		t.Fatalf("Parse() returned error: %v", err)
	}
	second, err := keycombo.Parse("ctrl+alt+j")
	if err != nil {
		t.Fatalf("Parse() returned error: %v", err)
	}

	fired := make(chan struct{}, 4)
	tap := StartHotkey(first, HotkeyOptions{
		OnFire: func() {
			select {
			case fired <- struct{}{}:
			default:
			}
		},
		OnError: func(err error) { t.Logf("hotkey error: %v", err) },
	})
	t.Cleanup(tap.Stop)

	time.Sleep(liveInstallPause)
	expectPress(t, fired, liveKeyCodeK, "Ctrl+Option+K before the restart")

	// The tap has to move to Ctrl+Option+J: the old combination must go quiet
	// and the new one must fire.
	tap.Restart(second)
	time.Sleep(liveInstallPause)

	tapcheck.PostKey(liveKeyCodeK, true, true, false)
	select {
	case <-fired:
		t.Fatal("the old combination still fired after the restart")
	case <-time.After(700 * time.Millisecond):
	}

	expectPress(t, fired, liveKeyCodeJ, "Ctrl+Option+J after the restart")
}

// expectPress posts a key press and waits until the handler fires. A freshly
// installed event tap occasionally misses the first press, so the press is
// repeated instead of failing the test right away.
func expectPress(t *testing.T, fired <-chan struct{}, keycode uint16, what string) {
	t.Helper()
	for attempt := 1; attempt <= 3; attempt++ {
		tapcheck.PostKey(keycode, true, true, false)
		select {
		case <-fired:
			return
		case <-time.After(liveReactionTime):
		}
	}
	t.Fatalf("%s was not detected in three attempts", what)
}
