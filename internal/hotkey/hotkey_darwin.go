//go:build darwin && cgo

// Package hotkey listens for a global keyboard shortcut on macOS.
//
// The shortcut is detected with a CoreGraphics event tap, which requires the
// binary to have Accessibility permission (System Settings -> Privacy &
// Security -> Accessibility). The matching key press is swallowed, so the
// application never sees "Ctrl+Option+\".
package hotkey

/*
#cgo LDFLAGS: -framework ApplicationServices -framework CoreFoundation

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

// dsw_tap_run installs the event tap and blocks in CFRunLoopRun until
// dsw_tap_stop is called. It returns 0 on success, or -1 with a reason in
// errbuf when the tap could not be created (usually a permission problem).
int dsw_tap_run(uint16_t keycode, bool control, bool option, bool command, bool shift, char *errbuf, size_t errlen);
// dsw_tap_stop unblocks dsw_tap_run.
void dsw_tap_stop(void);
// dsw_accessibility_trusted returns 1 when the process may observe key events.
int dsw_accessibility_trusted(void);
*/
import "C"

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"d-switcher/internal/keycombo"
)

var (
	handlerMu sync.RWMutex
	handler   func()
)

//export dswHotkeyFired
func dswHotkeyFired() {
	handlerMu.RLock()
	h := handler
	handlerMu.RUnlock()
	if h != nil {
		h()
	}
}

// Run registers the global shortcut and calls onFire every time it is pressed.
// Run blocks the calling goroutine: it returns only after Stop is called or
// when the tap cannot be created.
//
// onFire is invoked from the event tap thread, so it must return quickly. It
// is called for every key press, including auto repeats are filtered out.
func Run(combo keycombo.Combo, onFire func()) error {
	if !combo.Valid() {
		return errors.New("hotkey: invalid key combination")
	}
	if onFire == nil {
		return errors.New("hotkey: nil handler")
	}

	handlerMu.Lock()
	handler = onFire
	handlerMu.Unlock()
	defer func() {
		handlerMu.Lock()
		handler = nil
		handlerMu.Unlock()
	}()

	// CFRunLoopRun keeps running on the thread it was started from, so the
	// goroutine must stay locked to it.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	errBuf := make([]byte, 512)
	rc := C.dsw_tap_run(
		C.uint16_t(combo.Key),
		C.bool(combo.Control),
		C.bool(combo.Option),
		C.bool(combo.Command),
		C.bool(combo.Shift),
		(*C.char)(unsafe.Pointer(&errBuf[0])),
		C.size_t(len(errBuf)),
	)
	if rc != 0 {
		reason := C.GoString((*C.char)(unsafe.Pointer(&errBuf[0])))
		if reason == "" {
			reason = "core graphics event tap could not be created"
		}
		return fmt.Errorf("hotkey: %s", reason)
	}
	return nil
}

// Stop unblocks a running Run call.
func Stop() {
	C.dsw_tap_stop()
}

// AccessibilityTrusted reports whether macOS allows this process to observe
// keyboard events. The user grants that permission in System Settings.
func AccessibilityTrusted() bool {
	return C.dsw_accessibility_trusted() != 0
}
