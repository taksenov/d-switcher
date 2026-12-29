//go:build darwin && cgo

package menubar

/*
#cgo LDFLAGS: -framework Cocoa

#include <pthread.h>
#include <stddef.h>
#include <stdlib.h>

// dsw_menubar_run installs the status item and blocks in the AppKit event loop
// until dsw_menubar_stop is called. It must run on the process main thread and
// returns 0 on success, or -1 with a reason in errbuf.
int dsw_menubar_run(const char *title, const char *hotkey, int restore, const char *config_path,
                    const char *tooltip, char *errbuf, size_t errlen);
void dsw_menubar_stop(void);
int dsw_menubar_visible(void);
void dsw_menubar_selftest(void);
void dsw_menubar_set_hotkey(const char *text);
void dsw_menubar_set_restore(int enabled);
void dsw_menubar_set_config_path(const char *path);
void dsw_menubar_set_tooltip(const char *text);
void dsw_menubar_flash(void);
*/
import "C"

import (
	"errors"
	"runtime"
	"sync"
	"unsafe"
)

var (
	actionsMu sync.RWMutex
	actions   Actions
)

func current() Actions {
	actionsMu.RLock()
	defer actionsMu.RUnlock()
	return actions
}

// Run installs the status item and blocks in the AppKit event loop until the
// Quit menu item is pressed or Stop is called. It must be called from the main
// goroutine, because the loop has to run on the process main thread.
func Run(opts Options, acts Actions) error {
	if C.pthread_main_np() != 1 {
		return errors.New("menubar: Run must be called from the main goroutine")
	}
	// The AppKit event loop never returns to the Go scheduler, so the main
	// goroutine must stay on the thread it started on.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	actionsMu.Lock()
	actions = acts
	actionsMu.Unlock()
	defer func() {
		actionsMu.Lock()
		actions = Actions{}
		actionsMu.Unlock()
	}()

	title := opts.Title
	if title == "" {
		title = "d-switcher"
	}
	tooltip := opts.Tooltip
	if tooltip == "" {
		tooltip = "d-switcher"
	}
	restore := 0
	if opts.Restore {
		restore = 1
	}

	cTitle := C.CString(title)
	cHotkey := C.CString(opts.Hotkey)
	cConfigPath := C.CString(opts.ConfigPath)
	cTooltip := C.CString(tooltip)
	defer func() {
		C.free(unsafe.Pointer(cTitle))
		C.free(unsafe.Pointer(cHotkey))
		C.free(unsafe.Pointer(cConfigPath))
		C.free(unsafe.Pointer(cTooltip))
	}()

	errBuf := make([]byte, 512)
	rc := C.dsw_menubar_run(cTitle, cHotkey, C.int(restore), cConfigPath, cTooltip,
		(*C.char)(unsafe.Pointer(&errBuf[0])), C.size_t(len(errBuf)))
	if rc != 0 {
		reason := C.GoString((*C.char)(unsafe.Pointer(&errBuf[0])))
		if reason == "" {
			reason = "cannot create a menu bar item"
		}
		return errors.New("menubar: " + reason)
	}
	return nil
}

// Stop ends the event loop started by Run. It may be called from any goroutine.
func Stop() {
	C.dsw_menubar_stop()
}

// Visible reports whether the status item is currently shown in the menu bar.
// It is meant for self checks: a hidden item means the icon never appeared.
func Visible() bool {
	return C.dsw_menubar_visible() != 0
}

// SelfTest invokes the "Reload config" menu action from inside AppKit, which
// checks that the Objective-C to Go callback path works.
func SelfTest() {
	C.dsw_menubar_selftest()
}

// SetHotkey updates the "Hotkey: ..." line of the menu.
func SetHotkey(text string) {
	withCString(text, func(p *C.char) { C.dsw_menubar_set_hotkey(p) })
}

// SetRestore updates the state of the "Restore clipboard" checkbox.
func SetRestore(enabled bool) {
	value := 0
	if enabled {
		value = 1
	}
	C.dsw_menubar_set_restore(C.int(value))
}

// SetConfigPath sets the file "Open config file" opens; an empty path disables
// the menu item.
func SetConfigPath(path string) {
	withCString(path, func(p *C.char) { C.dsw_menubar_set_config_path(p) })
}

// SetTooltip replaces the tooltip of the status item, which is where the
// outcome of the last conversion is shown.
func SetTooltip(text string) {
	withCString(text, func(p *C.char) { C.dsw_menubar_set_tooltip(p) })
}

// Flash briefly highlights the icon, a visual confirmation of a conversion.
func Flash() {
	C.dsw_menubar_flash()
}

func withCString(text string, fn func(*C.char)) {
	c := C.CString(text)
	defer C.free(unsafe.Pointer(c))
	fn(c)
}

//export dswGoConvert
func dswGoConvert() {
	if fn := current().Convert; fn != nil {
		fn()
	}
}

//export dswGoReload
func dswGoReload() {
	if fn := current().Reload; fn != nil {
		fn()
	}
}

//export dswGoOpenConfig
func dswGoOpenConfig() {
	if fn := current().OpenConfig; fn != nil {
		fn()
	}
}

//export dswGoRestoreChanged
func dswGoRestoreChanged(enabled C.int) {
	if fn := current().RestoreChanged; fn != nil {
		fn(enabled != 0)
	}
}

//export dswGoQuit
func dswGoQuit() {
	if fn := current().Quit; fn != nil {
		fn()
	}
	Stop()
}
