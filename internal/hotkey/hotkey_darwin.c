#include <ApplicationServices/ApplicationServices.h>
#include <Carbon/Carbon.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>

#include "_cgo_export.h"

// The combination we are waiting for. Set by dsw_tap_run before the tap starts.
static uint16_t g_keycode = 0;
static bool g_control = false;
static bool g_option = false;
static bool g_command = false;
static bool g_shift = false;

static CFMachPortRef g_tap = NULL;
static CFRunLoopRef g_loop = NULL;
// g_stop_generation counts dsw_tap_stop calls. dsw_tap_run remembers the value
// it started with and bails out when it changed, so a stop that arrives before
// the run loop is entered (a hotkey restart, for example) is not lost.
static unsigned g_stop_generation = 0;

static void dsw_tap_teardown(CFRunLoopSourceRef source, CFMachPortRef tap) {
	if (g_loop != NULL) {
		CFRunLoopRemoveSource(g_loop, source, kCFRunLoopCommonModes);
	}
	CFRelease(source);
	CFMachPortInvalidate(tap);
	CFRelease(tap);
	g_tap = NULL;
	g_loop = NULL;
}

static CGEventRef dsw_tap_callback(CGEventTapProxy proxy, CGEventType type, CGEventRef event, void *refcon) {
	// macOS disables a tap that was too slow; a long conversion can cause that,
	// so the tap is switched back on instead of silently dying.
	if (type == kCGEventTapDisabledByTimeout || type == kCGEventTapDisabledByUserInput) {
		if (g_tap != NULL) {
			CGEventTapEnable(g_tap, true);
		}
		return event;
	}
	if (type != kCGEventKeyDown) {
		return event;
	}
	if (CGEventGetIntegerValueField(event, kCGKeyboardEventAutorepeat) != 0) {
		return event;
	}
	if ((uint16_t)CGEventGetIntegerValueField(event, kCGKeyboardEventKeycode) != g_keycode) {
		return event;
	}

	CGEventFlags flags = CGEventGetFlags(event);
	bool control = (flags & kCGEventFlagMaskControl) != 0;
	bool option = (flags & kCGEventFlagMaskAlternate) != 0;
	bool command = (flags & kCGEventFlagMaskCommand) != 0;
	bool shift = (flags & kCGEventFlagMaskShift) != 0;
	if (control != g_control || option != g_option || command != g_command || shift != g_shift) {
		return event;
	}

	dswHotkeyFired();
	// Swallow the event: the focused application must not receive it.
	return NULL;
}

int dsw_tap_run(uint16_t keycode, bool control, bool option, bool command, bool shift, char *errbuf, size_t errlen) {
	unsigned generation = __atomic_load_n(&g_stop_generation, __ATOMIC_SEQ_CST);

	g_keycode = keycode;
	g_control = control;
	g_option = option;
	g_command = command;
	g_shift = shift;

	CFMachPortRef tap = CGEventTapCreate(kCGSessionEventTap, kCGHeadInsertEventTap,
	                                    kCGEventTapOptionDefault,
	                                    CGEventMaskBit(kCGEventKeyDown),
	                                    dsw_tap_callback, NULL);
	if (tap == NULL) {
		if (errbuf != NULL && errlen > 0) {
			snprintf(errbuf, errlen,
			         "cannot create a keyboard event tap: grant Accessibility permission "
			         "to this binary in System Settings > Privacy & Security > Accessibility");
		}
		return -1;
	}

	CFRunLoopSourceRef source = CFMachPortCreateRunLoopSource(kCFAllocatorDefault, tap, 0);
	if (source == NULL) {
		CFMachPortInvalidate(tap);
		CFRelease(tap);
		if (errbuf != NULL && errlen > 0) {
			snprintf(errbuf, errlen, "cannot create a run loop source for the event tap");
		}
		return -1;
	}

	g_tap = tap;
	g_loop = CFRunLoopGetCurrent();
	CFRunLoopAddSource(g_loop, source, kCFRunLoopCommonModes);
	CGEventTapEnable(tap, true);

	if (__atomic_load_n(&g_stop_generation, __ATOMIC_SEQ_CST) != generation) {
		dsw_tap_teardown(source, tap);
		return 0;
	}

	CFRunLoopRun();

	dsw_tap_teardown(source, tap);
	return 0;
}

void dsw_tap_stop(void) {
	__atomic_fetch_add(&g_stop_generation, 1, __ATOMIC_SEQ_CST);
	CFRunLoopRef loop = g_loop;
	if (loop != NULL) {
		CFRunLoopStop(loop);
	}
}

int dsw_accessibility_trusted(void) {
	return AXIsProcessTrusted() ? 1 : 0;
}
