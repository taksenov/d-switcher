// Package instance makes sure that only one d-switcher process listens to the
// keyboard at a time.
//
// Two processes would install two event taps for the same shortcut; the tap
// that was inserted first swallows the key press, so the second process would
// never see it and the user would wonder why nothing happens.
package instance

import "errors"

// ErrAlreadyRunning is returned by Lock when another d-switcher process holds
// the lock.
var ErrAlreadyRunning = errors.New("another d-switcher instance is already running")

// Lock takes an exclusive per-user lock and returns a function that releases
// it. The operating system drops the lock when the process exits, so a crash
// does not leave a stale lock behind.
func Lock() (func(), error) {
	return acquire()
}
