package app

import (
	"log"
	"sync"

	"d-switcher/internal/switcher"
)

// command is one item of the daemon queue: a conversion (restore == nil) or a
// change of the clipboard setting.
type command struct {
	restore *bool
}

// Daemon runs the conversions one at a time.
//
// The event tap and the menu bar callbacks may fire at any time, so they only
// put a command into a buffered channel; a single goroutine performs the
// conversion, which keeps the clipboard and the ⌘C/⌘V sequence intact.
type Daemon struct {
	// Switcher performs the conversion, it must not be nil.
	Switcher *switcher.Switcher
	// Logger receives one line per conversion, it may be nil.
	Logger *log.Logger
	// OnResult is called with the outcome of every conversion. It runs on the
	// worker goroutine and must return quickly; set it before the first
	// conversion.
	OnResult func(summary string)

	commands chan command
	done     chan struct{}
	stopOnce sync.Once
}

// NewDaemon starts the worker goroutine of an already configured switcher.
func NewDaemon(sw *switcher.Switcher, logger *log.Logger) *Daemon {
	d := &Daemon{
		Switcher: sw,
		Logger:   logger,
		commands: make(chan command, 8),
		done:     make(chan struct{}),
	}
	go d.loop()
	return d
}

// Convert queues a conversion of the current selection. It never blocks, so it
// is safe to call it from the event tap thread and from menu bar callbacks.
func (d *Daemon) Convert() {
	select {
	case d.commands <- command{}:
	case <-d.done:
	default:
		// A conversion is already queued, ignore the repeated request.
	}
}

// SetRestoreClipboard switches the clipboard restoring on or off for the
// running process. The value is applied by the worker goroutine, which keeps
// it free of data races with the conversion itself.
func (d *Daemon) SetRestoreClipboard(enabled bool) {
	value := enabled
	select {
	case d.commands <- command{restore: &value}:
	case <-d.done:
	}
}

// Stop ends the worker goroutine, a conversion in progress is not interrupted.
func (d *Daemon) Stop() {
	d.stopOnce.Do(func() { close(d.done) })
}

func (d *Daemon) loop() {
	for {
		select {
		case <-d.done:
			return
		case cmd := <-d.commands:
			if cmd.restore != nil {
				d.Switcher.RestoreClipboard = *cmd.restore
				continue
			}
			d.convert()
		}
	}
}

func (d *Daemon) convert() {
	res, err := d.Switcher.ConvertSelection()
	summary := Describe(res, err)
	if d.Logger != nil {
		d.Logger.Print(summary)
	}
	if d.OnResult != nil {
		d.OnResult(summary)
	}
}
