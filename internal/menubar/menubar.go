// Package menubar shows d-switcher as an application with an icon in the macOS
// menu bar, so that it can be started like any other background application.
//
// The status item and its menu are built with AppKit through cgo. The package
// only reports the state; what the menu items do is decided by the caller
// through Actions, which keeps this package free of any d-switcher logic.
package menubar

// Options describe the initial state of the status item.
type Options struct {
	// Title is the first, disabled menu item, e.g. "d-switcher 0.1.0".
	Title string
	// Hotkey is shown as the "Hotkey: ..." line of the menu.
	Hotkey string
	// Restore is the initial state of the "Restore clipboard" checkbox.
	Restore bool
	// ConfigPath is the file "Open config file" opens, "" disables the item.
	ConfigPath string
	// Tooltip is the initial tooltip of the status item.
	Tooltip string
}

// Actions are the callbacks of the menu. They are called on the AppKit main
// thread, so they must return quickly; nil callbacks are skipped.
type Actions struct {
	// Convert asks for a conversion of the current selection.
	Convert func()
	// Reload re-reads the configuration file.
	Reload func()
	// OpenConfig opens the configuration file in an editor.
	OpenConfig func()
	// RestoreChanged reports a click on the "Restore clipboard" checkbox.
	RestoreChanged func(enabled bool)
	// Quit is called right before the event loop stops; Run returns after it.
	Quit func()
}
