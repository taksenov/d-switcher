#include <ApplicationServices/ApplicationServices.h>
#include <stdint.h>
#include <unistd.h>

// Duration of a synthetic key press. Applications ignore zero length presses.
#define DSW_KEY_PRESS_USEC 15000

void dsw_post_command_key(uint16_t keycode) {
	CGEventSourceRef source = CGEventSourceCreate(kCGEventSourceStateHIDSystemState);

	CGEventRef down = CGEventCreateKeyboardEvent(source, (CGKeyCode)keycode, true);
	if (down != NULL) {
		// The user may still hold Ctrl/Option when the hotkey fires, so the
		// modifier flags of the synthetic event are set explicitly.
		CGEventSetFlags(down, kCGEventFlagMaskCommand);
		CGEventPost(kCGHIDEventTap, down);
		CFRelease(down);
	}

	usleep(DSW_KEY_PRESS_USEC);

	CGEventRef up = CGEventCreateKeyboardEvent(source, (CGKeyCode)keycode, false);
	if (up != NULL) {
		CGEventSetFlags(up, kCGEventFlagMaskCommand);
		CGEventPost(kCGHIDEventTap, up);
		CFRelease(up);
	}

	if (source != NULL) {
		CFRelease(source);
	}
}

int dsw_modifiers_down(void) {
	CGEventFlags flags = CGEventSourceFlagsState(kCGEventSourceStateCombinedSessionState);
	CGEventFlags mask = kCGEventFlagMaskControl | kCGEventFlagMaskAlternate |
	                    kCGEventFlagMaskCommand | kCGEventFlagMaskShift;
	return (flags & mask) != 0;
}

int dsw_wait_modifiers_released(uint64_t timeout_us) {
	uint64_t waited = 0;
	while (dsw_modifiers_down()) {
		if (waited >= timeout_us) {
			return 0;
		}
		usleep(5000);
		waited += 5000;
	}
	return 1;
}
