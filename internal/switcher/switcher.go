// Package switcher converts the text selected in the frontmost application
// between the Russian and the English keyboard layouts.
//
// macOS does not expose the selection of an arbitrary application, so the
// selection is obtained the same way a user would: the switcher sends ⌘C,
// reads the clipboard, converts the text and sends ⌘V to replace the
// selection. The clipboard is protected with a marker, so a conversion is
// aborted when nothing is selected, and the previous clipboard text is put
// back after the paste.
package switcher

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"time"
)

// ErrNothingSelected is returned when ⌘C did not bring any new text, which
// means that no text was selected in the active application.
var ErrNothingSelected = errors.New("nothing is selected")

// Duration defaults, they can be overridden for tests.
const (
	defaultCopyDelay       = 120 * time.Millisecond
	defaultPasteDelay      = 350 * time.Millisecond
	defaultModifierTimeout = 700 * time.Millisecond
)

// Clipboard is the pasteboard used to carry the selection.
type Clipboard interface {
	Read() (string, error)
	Write(text string) error
}

// Keyboard sends the copy and paste shortcuts and reports modifier state.
type Keyboard interface {
	Copy() error
	Paste() error
	WaitModifiersReleased(timeout time.Duration) bool
}

// Result describes a single conversion of the selection.
type Result struct {
	// Selection is the text that was selected in the application.
	Selection string
	// Converted is the text after the layout conversion.
	Converted string
	// Changed is false when the selection needed no conversion (the
	// application was left untouched in that case).
	Changed bool
}

// Switcher performs the layout conversion of the current selection.
type Switcher struct {
	Clipboard Clipboard
	Keyboard  Keyboard
	// Convert is called with the selected text, normally layout.Convert.
	Convert func(string) string
	// RestoreClipboard puts the previous clipboard text back after the paste.
	RestoreClipboard bool
	// CopyDelay is the time the application gets to put the selection into the
	// clipboard after ⌘C.
	CopyDelay time.Duration
	// PasteDelay is the time the application gets to paste before the
	// clipboard is restored.
	PasteDelay time.Duration
	// ModifierTimeout is how long to wait for the user to release the hotkey
	// modifiers; pressing ⌘C while Ctrl+Option are still down would send a
	// different shortcut.
	ModifierTimeout time.Duration
	// Logger receives diagnostic messages, it may be nil.
	Logger *log.Logger
}

// ConvertSelection converts the selected text of the frontmost application and
// pastes the converted text over the selection.
func (s *Switcher) ConvertSelection() (Result, error) {
	var res Result
	if s.Clipboard == nil || s.Keyboard == nil {
		return res, errors.New("switcher: clipboard and keyboard must be set")
	}
	if s.Convert == nil {
		return res, errors.New("switcher: Convert must be set")
	}

	copyDelay := s.CopyDelay
	if copyDelay <= 0 {
		copyDelay = defaultCopyDelay
	}
	pasteDelay := s.PasteDelay
	if pasteDelay <= 0 {
		pasteDelay = defaultPasteDelay
	}
	modifierTimeout := s.ModifierTimeout
	if modifierTimeout <= 0 {
		modifierTimeout = defaultModifierTimeout
	}

	if !s.Keyboard.WaitModifiersReleased(modifierTimeout) {
		s.logf("hotkey modifiers are still held after %s, continuing anyway", modifierTimeout)
	}

	previous, err := s.Clipboard.Read()
	if err != nil {
		// A pasteboard without plain text is fine, we just cannot restore it.
		s.logf("cannot read clipboard: %v", err)
		previous = ""
	}

	marker := newMarker()
	if err := s.Clipboard.Write(marker); err != nil {
		return res, fmt.Errorf("prepare clipboard: %w", err)
	}
	restored := false
	restore := func() {
		if restored || !s.RestoreClipboard || previous == "" {
			return
		}
		restored = true
		if err := s.Clipboard.Write(previous); err != nil {
			s.logf("cannot restore clipboard: %v", err)
		}
	}

	if err := s.Keyboard.Copy(); err != nil {
		restore()
		return res, fmt.Errorf("send copy shortcut: %w", err)
	}
	time.Sleep(copyDelay)

	selection, err := s.Clipboard.Read()
	if err != nil {
		restore()
		return res, fmt.Errorf("read clipboard: %w", err)
	}
	res.Selection = selection
	if selection == "" || selection == marker {
		restore()
		return res, ErrNothingSelected
	}

	converted := s.Convert(selection)
	res.Converted = converted
	if converted == selection {
		restore()
		return res, nil
	}
	res.Changed = true

	if err := s.Clipboard.Write(converted); err != nil {
		restore()
		return res, fmt.Errorf("write clipboard: %w", err)
	}
	if err := s.Keyboard.Paste(); err != nil {
		restore()
		return res, fmt.Errorf("send paste shortcut: %w", err)
	}

	time.Sleep(pasteDelay)
	restore()
	return res, nil
}

func (s *Switcher) logf(format string, args ...any) {
	if s.Logger != nil {
		s.Logger.Printf(format, args...)
	}
}

// newMarker returns a value that is very unlikely to be produced by ⌘C, so a
// selection can be told apart from "the clipboard did not change".
func newMarker() string {
	var buf [12]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("d-switcher-marker-%d", time.Now().UnixNano())
	}
	return "d-switcher-marker-" + hex.EncodeToString(buf[:])
}
