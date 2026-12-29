//go:build darwin && cgo

// Package keyinput synthesises keyboard shortcuts with CoreGraphics and reports
// the state of the modifier keys.
package keyinput

/*
#cgo LDFLAGS: -framework ApplicationServices -framework CoreFoundation

#include <stdint.h>

// dsw_post_command_key posts "⌘<key>" as a HID event.
void dsw_post_command_key(uint16_t keycode);
// dsw_wait_modifiers_released returns 1 when every modifier is released before
// the timeout, 0 otherwise.
int dsw_wait_modifiers_released(uint64_t timeout_us);
// dsw_modifiers_down returns 1 while a modifier key is held.
int dsw_modifiers_down(void);
*/
import "C"

import (
	"time"
)

// Virtual key codes of the Carbon kVK_* constants we need here.
const (
	keyCodeC uint16 = 8
	keyCodeV uint16 = 9
)

// Copy sends ⌘C to the frontmost application.
func Copy() error {
	C.dsw_post_command_key(C.uint16_t(keyCodeC))
	return nil
}

// Paste sends ⌘V to the frontmost application.
func Paste() error {
	C.dsw_post_command_key(C.uint16_t(keyCodeV))
	return nil
}

// WaitModifiersReleased blocks until no modifier key is held or timeout
// expires. It reports whether the modifiers were released in time.
func WaitModifiersReleased(timeout time.Duration) bool {
	if timeout <= 0 {
		return ModifiersReleased()
	}
	return C.dsw_wait_modifiers_released(C.uint64_t(timeout.Microseconds())) != 0
}

// ModifiersReleased reports whether no modifier key is held right now.
func ModifiersReleased() bool { return C.dsw_modifiers_down() == 0 }
