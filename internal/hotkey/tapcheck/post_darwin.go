//go:build darwin && cgo

package tapcheck

/*
#cgo LDFLAGS: -framework ApplicationServices -framework CoreFoundation

#include <ApplicationServices/ApplicationServices.h>
#include <stdint.h>

// dsw_test_post_key posts a single press of a key with the given modifiers.
static void dsw_test_post_key(uint16_t keycode, bool control, bool option, bool command) {
	CGEventFlags flags = 0;
	if (control) {
		flags |= kCGEventFlagMaskControl;
	}
	if (option) {
		flags |= kCGEventFlagMaskAlternate;
	}
	if (command) {
		flags |= kCGEventFlagMaskCommand;
	}

	CGEventSourceRef source = CGEventSourceCreate(kCGEventSourceStateHIDSystemState);
	CGEventRef down = CGEventCreateKeyboardEvent(source, (CGKeyCode)keycode, true);
	CGEventSetFlags(down, flags);
	CGEventPost(kCGHIDEventTap, down);
	CFRelease(down);

	CGEventRef up = CGEventCreateKeyboardEvent(source, (CGKeyCode)keycode, false);
	CGEventSetFlags(up, flags);
	CGEventPost(kCGHIDEventTap, up);
	CFRelease(up);

	if (source != NULL) {
		CFRelease(source);
	}
}
*/
import "C"

// PostKey synthesises a key press with the given modifiers.
func PostKey(keycode uint16, control, option, command bool) {
	C.dsw_test_post_key(C.uint16_t(keycode), C.bool(control), C.bool(option), C.bool(command))
}
