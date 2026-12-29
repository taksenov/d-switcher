package app

import (
	"log"
	"sync"

	"d-switcher/internal/hotkey"
	"d-switcher/internal/keycombo"
)

// HotkeyOptions describe the callbacks of the global shortcut.
type HotkeyOptions struct {
	// OnFire is called for every key press. It runs on the event tap thread
	// and must return quickly.
	OnFire func()
	// OnError receives the reason a tap could not be installed, it may be nil.
	OnError func(error)
	// Logger receives diagnostic messages, it may be nil.
	Logger *log.Logger
}

// Hotkey is a running event tap that can be moved to another combination.
//
// hotkey.Run blocks until the tap stops, so every combination gets its own
// goroutine. Stop waits for that goroutine to finish before the next one
// starts, because only one event tap can be installed at a time.
type Hotkey struct {
	opts HotkeyOptions

	// opMu serialises Stop and Restart, so that a shutdown from a signal
	// handler cannot interleave with a restart from the menu.
	opMu  sync.Mutex
	mu    sync.Mutex
	combo keycombo.Combo
	done  chan struct{}
	err   error
}

// StartHotkey installs the tap for combo and returns immediately.
func StartHotkey(combo keycombo.Combo, opts HotkeyOptions) *Hotkey {
	h := &Hotkey{opts: opts}
	h.start(combo)
	return h
}

// Combo returns the combination the tap listens to.
func (h *Hotkey) Combo() keycombo.Combo {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.combo
}

// Wait blocks until the tap stops and returns the reason. It returns nil when
// the tap was stopped with Stop.
func (h *Hotkey) Wait() error {
	h.mu.Lock()
	done := h.done
	h.mu.Unlock()
	<-done
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.err
}

// Stop removes the tap and waits until its event tap thread is gone.
func (h *Hotkey) Stop() {
	h.opMu.Lock()
	defer h.opMu.Unlock()
	h.stop()
}

// Restart switches the tap to another combination, a no-op when the
// combination did not change.
func (h *Hotkey) Restart(combo keycombo.Combo) {
	h.opMu.Lock()
	defer h.opMu.Unlock()

	previous := h.Combo()
	if previous == combo {
		return
	}
	if h.opts.Logger != nil {
		h.opts.Logger.Printf("hotkey: switching from %s to %s", previous, combo)
	}
	h.stop()
	h.start(combo)
}

// stop ends the current session; the caller must hold opMu.
func (h *Hotkey) stop() {
	h.mu.Lock()
	done := h.done
	h.mu.Unlock()
	hotkey.Stop()
	<-done
}

func (h *Hotkey) start(combo keycombo.Combo) {
	done := make(chan struct{})
	h.mu.Lock()
	h.combo = combo
	h.done = done
	h.err = nil
	h.mu.Unlock()

	go func() {
		err := hotkey.Run(combo, h.opts.OnFire)
		h.mu.Lock()
		if h.done == done {
			h.err = err
		}
		h.mu.Unlock()
		if err != nil && h.opts.OnError != nil {
			h.opts.OnError(err)
		}
		close(done)
	}()
}
