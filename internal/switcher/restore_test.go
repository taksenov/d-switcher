package switcher

import (
	"errors"
	"testing"
)

func TestConvertSelectionKeepsConvertedTextWhenRestoreDisabled(t *testing.T) {
	clip := &fakeClipboard{text: "previous clipboard"}
	kb := &fakeKeyboard{clip: clip, selected: "ghbdtn", released: true}

	s := newSwitcher(clip, kb)
	s.RestoreClipboard = false
	if _, err := s.ConvertSelection(); err != nil {
		t.Fatalf("ConvertSelection() returned error: %v", err)
	}
	if clip.text != "привет" {
		t.Fatalf("clipboard = %q, want %q", clip.text, "привет")
	}
}

func TestConvertSelectionWithoutPreviousText(t *testing.T) {
	clip := &fakeClipboard{text: ""}
	kb := &fakeKeyboard{clip: clip, selected: "ghbdtn", released: true}

	if _, err := newSwitcher(clip, kb).ConvertSelection(); err != nil {
		t.Fatalf("ConvertSelection() returned error: %v", err)
	}
	if clip.text != "привет" {
		t.Fatalf("clipboard = %q, want %q", clip.text, "привет")
	}
}

func TestConvertSelectionContinuesWhenModifiersAreHeld(t *testing.T) {
	clip := &fakeClipboard{text: "previous clipboard"}
	kb := &fakeKeyboard{clip: clip, selected: "ghbdtn", released: false}

	res, err := newSwitcher(clip, kb).ConvertSelection()
	if err != nil {
		t.Fatalf("ConvertSelection() returned error: %v", err)
	}
	if !res.Changed {
		t.Fatal("ConvertSelection() reported no change although modifiers were held")
	}
}

func TestConvertSelectionReportsClipboardFailure(t *testing.T) {
	clip := &fakeClipboard{text: "previous clipboard", writeErr: errors.New("pasteboard unavailable")}
	kb := &fakeKeyboard{clip: clip, selected: "ghbdtn", released: true}

	if _, err := newSwitcher(clip, kb).ConvertSelection(); err == nil {
		t.Fatal("ConvertSelection() returned no error although the clipboard failed")
	}
	if kb.copies != 0 || kb.pastes != 0 {
		t.Fatalf("shortcuts were sent although the clipboard failed (copies=%d, pastes=%d)", kb.copies, kb.pastes)
	}
}

func TestConvertSelectionRequiresDependencies(t *testing.T) {
	if _, err := (&Switcher{}).ConvertSelection(); err == nil {
		t.Fatal("ConvertSelection() accepted a switcher without clipboard and keyboard")
	}
	s := &Switcher{Clipboard: &fakeClipboard{}, Keyboard: &fakeKeyboard{clip: &fakeClipboard{}}}
	if _, err := s.ConvertSelection(); err == nil {
		t.Fatal("ConvertSelection() accepted a switcher without convert function")
	}
}
