package switcher

import (
	"errors"
	"testing"
	"time"

	"d-switcher/internal/layout"
)

type fakeClipboard struct {
	text     string
	writes   []string
	readErr  error
	writeErr error
}

func (f *fakeClipboard) Read() (string, error) {
	if f.readErr != nil {
		return "", f.readErr
	}
	return f.text, nil
}

func (f *fakeClipboard) Write(text string) error {
	if f.writeErr != nil {
		return f.writeErr
	}
	f.text = text
	f.writes = append(f.writes, text)
	return nil
}

type fakeKeyboard struct {
	clip     *fakeClipboard
	selected string
	copies   int
	pastes   int
	pasted   []string
	released bool
}

func (f *fakeKeyboard) Copy() error {
	f.copies++
	// A real application only replaces the clipboard when something is selected.
	if f.selected != "" {
		f.clip.text = f.selected
	}
	return nil
}

func (f *fakeKeyboard) Paste() error {
	f.pastes++
	f.pasted = append(f.pasted, f.clip.text)
	return nil
}

func (f *fakeKeyboard) WaitModifiersReleased(time.Duration) bool { return f.released }

func newSwitcher(clip *fakeClipboard, kb *fakeKeyboard) *Switcher {
	return &Switcher{
		Clipboard:        clip,
		Keyboard:         kb,
		Convert:          layout.Convert,
		RestoreClipboard: true,
		CopyDelay:        time.Millisecond,
		PasteDelay:       time.Millisecond,
		ModifierTimeout:  time.Millisecond,
	}
}

func TestConvertSelectionPastesConvertedText(t *testing.T) {
	clip := &fakeClipboard{text: "previous clipboard"}
	kb := &fakeKeyboard{clip: clip, selected: "ghbdtn", released: true}

	res, err := newSwitcher(clip, kb).ConvertSelection()
	if err != nil {
		t.Fatalf("ConvertSelection() returned error: %v", err)
	}
	if !res.Changed {
		t.Fatal("ConvertSelection() reported no change")
	}
	if res.Selection != "ghbdtn" || res.Converted != "привет" {
		t.Fatalf("ConvertSelection() = %+v, want %q converted to %q", res, "ghbdtn", "привет")
	}
	if len(kb.pasted) != 1 || kb.pasted[0] != "привет" {
		t.Fatalf("pasted %q, want %q", kb.pasted, "привет")
	}
	if kb.copies != 1 {
		t.Fatalf("copy sent %d times, want 1", kb.copies)
	}
	if clip.text != "previous clipboard" {
		t.Fatalf("clipboard = %q, want it restored to %q", clip.text, "previous clipboard")
	}
}

func TestConvertSelectionRussianToEnglish(t *testing.T) {
	clip := &fakeClipboard{text: "old"}
	kb := &fakeKeyboard{clip: clip, selected: "руддщ", released: true}

	res, err := newSwitcher(clip, kb).ConvertSelection()
	if err != nil {
		t.Fatalf("ConvertSelection() returned error: %v", err)
	}
	if res.Converted != "hello" {
		t.Fatalf("converted = %q, want %q", res.Converted, "hello")
	}
	if len(kb.pasted) != 1 || kb.pasted[0] != "hello" {
		t.Fatalf("pasted %q, want %q", kb.pasted, "hello")
	}
}

func TestConvertSelectionNothingSelected(t *testing.T) {
	clip := &fakeClipboard{text: "previous clipboard"}
	kb := &fakeKeyboard{clip: clip, selected: "", released: true}

	_, err := newSwitcher(clip, kb).ConvertSelection()
	if !errors.Is(err, ErrNothingSelected) {
		t.Fatalf("ConvertSelection() error = %v, want %v", err, ErrNothingSelected)
	}
	if kb.pastes != 0 {
		t.Fatalf("paste sent %d times, want 0", kb.pastes)
	}
	if clip.text != "previous clipboard" {
		t.Fatalf("clipboard = %q, want it restored to %q", clip.text, "previous clipboard")
	}
}

func TestConvertSelectionSkipsTextWithoutLayout(t *testing.T) {
	clip := &fakeClipboard{text: "previous clipboard"}
	kb := &fakeKeyboard{clip: clip, selected: "123 456", released: true}

	res, err := newSwitcher(clip, kb).ConvertSelection()
	if err != nil {
		t.Fatalf("ConvertSelection() returned error: %v", err)
	}
	if res.Changed {
		t.Fatal("ConvertSelection() reported a change for text without letters")
	}
	if kb.pastes != 0 {
		t.Fatalf("paste sent %d times, want 0", kb.pastes)
	}
	if clip.text != "previous clipboard" {
		t.Fatalf("clipboard = %q, want it restored to %q", clip.text, "previous clipboard")
	}
}
