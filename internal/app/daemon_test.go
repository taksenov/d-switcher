package app

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	"d-switcher/internal/layout"
	"d-switcher/internal/switcher"
)

type fakeClipboard struct {
	text string
}

func (f *fakeClipboard) Read() (string, error) { return f.text, nil }

func (f *fakeClipboard) Write(text string) error {
	f.text = text
	return nil
}

type fakeKeyboard struct {
	clip     *fakeClipboard
	selected string
	copies   int
	pastes   int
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
	return nil
}

func (f *fakeKeyboard) WaitModifiersReleased(time.Duration) bool { return true }

// testSwitcher returns a switcher that does not sleep between the key presses.
func testSwitcher(clip *fakeClipboard, kb *fakeKeyboard) *switcher.Switcher {
	return &switcher.Switcher{
		Clipboard:        clip,
		Keyboard:         kb,
		Convert:          layout.Convert,
		RestoreClipboard: true,
		CopyDelay:        time.Millisecond,
		PasteDelay:       time.Millisecond,
		ModifierTimeout:  time.Millisecond,
	}
}

// waitForResult collects the summary the daemon reports for a conversion.
func waitForResult(t *testing.T, results <-chan string) string {
	t.Helper()
	select {
	case summary := <-results:
		return summary
	case <-time.After(2 * time.Second):
		t.Fatal("the daemon did not report a conversion")
		return ""
	}
}

func TestDaemonConvertsSelection(t *testing.T) {
	clip := &fakeClipboard{text: "previous clipboard"}
	kb := &fakeKeyboard{clip: clip, selected: "ghbdtn"}

	var logs bytes.Buffer
	daemon := NewDaemon(testSwitcher(clip, kb), log.New(&logs, "", 0))
	results := make(chan string, 1)
	daemon.OnResult = func(summary string) { results <- summary }
	t.Cleanup(daemon.Stop)

	daemon.Convert()

	want := `converted "ghbdtn" -> "привет"`
	if got := waitForResult(t, results); got != want {
		t.Fatalf("summary = %q, want %q", got, want)
	}
	if got := logs.String(); got != want+"\n" {
		t.Fatalf("log = %q, want %q", got, want+"\n")
	}
	if kb.copies != 1 || kb.pastes != 1 {
		t.Fatalf("copy/paste sent %d/%d times, want 1/1", kb.copies, kb.pastes)
	}
	if clip.text != "previous clipboard" {
		t.Fatalf("clipboard = %q, want the previous text back", clip.text)
	}
}

func TestDaemonReportsNothingSelected(t *testing.T) {
	clip := &fakeClipboard{text: "previous clipboard"}
	kb := &fakeKeyboard{clip: clip}

	daemon := NewDaemon(testSwitcher(clip, kb), nil)
	results := make(chan string, 1)
	daemon.OnResult = func(summary string) { results <- summary }
	t.Cleanup(daemon.Stop)

	daemon.Convert()

	if got := waitForResult(t, results); got != "nothing is selected" {
		t.Fatalf("summary = %q, want %q", got, "nothing is selected")
	}
	if kb.pastes != 0 {
		t.Fatalf("paste sent %d times, want 0", kb.pastes)
	}
}

func TestDaemonSetRestoreClipboard(t *testing.T) {
	clip := &fakeClipboard{text: "previous clipboard"}
	kb := &fakeKeyboard{clip: clip, selected: "ghbdtn"}

	daemon := NewDaemon(testSwitcher(clip, kb), nil)
	results := make(chan string, 1)
	daemon.OnResult = func(summary string) { results <- summary }
	t.Cleanup(daemon.Stop)

	// The command queue is ordered, so the conversion below runs with the
	// clipboard restoring already switched off.
	daemon.SetRestoreClipboard(false)
	daemon.Convert()
	waitForResult(t, results)

	if clip.text != "привет" {
		t.Fatalf("clipboard = %q, want the converted text", clip.text)
	}
}

func TestDaemonConvertAfterStop(t *testing.T) {
	clip := &fakeClipboard{text: "previous clipboard"}
	kb := &fakeKeyboard{clip: clip, selected: "ghbdtn"}

	daemon := NewDaemon(testSwitcher(clip, kb), nil)
	daemon.Stop()
	daemon.Stop()

	// Convert must not block or panic once the worker is gone.
	daemon.Convert()
	daemon.SetRestoreClipboard(true)
}

func TestDescribe(t *testing.T) {
	tests := []struct {
		name string
		res  switcher.Result
		err  error
		want string
	}{
		{
			name: "nothing selected",
			err:  switcher.ErrNothingSelected,
			want: "nothing is selected",
		},
		{
			name: "wrapped nothing selected",
			err:  fmt.Errorf("copy: %w", switcher.ErrNothingSelected),
			want: "nothing is selected",
		},
		{
			name: "failure",
			err:  errors.New("boom"),
			want: "conversion failed: boom",
		},
		{
			name: "no change",
			res:  switcher.Result{Selection: "hello", Converted: "hello"},
			want: "the selection needs no conversion",
		},
		{
			name: "converted",
			res:  switcher.Result{Selection: "ghbdtn", Converted: "привет", Changed: true},
			want: `converted "ghbdtn" -> "привет"`,
		},
		{
			name: "long text is shortened",
			res: switcher.Result{
				Selection: strings.Repeat("ghbdtn", 11),
				Converted: "привет",
				Changed:   true,
			},
			// quote keeps the first 60 characters and adds an ellipsis.
			want: `converted "` + strings.Repeat("ghbdtn", 10) + `…" -> "привет"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Describe(tt.res, tt.err); got != tt.want {
				t.Fatalf("Describe() = %q, want %q", got, tt.want)
			}
		})
	}
}
