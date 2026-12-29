package layout

import (
	"testing"
	"unicode"
)

func TestConvert(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"english to russian", "ghbdtn", "привет"},
		{"english to russian caps", "Ghbdtn", "Привет"},
		{"russian to english", "руддщ", "hello"},
		{"russian to english caps", "РУДДЩ", "HELLO"},
		{"mixed", "ghbdtn руддщ", "привет hello"},
		{"sentence", "ntcnbhjdfybt", "тестирование"},
		{"russian with comma", "привет, мир", "ghbdtn? vbh"},
		{"english with comma", "hello, world", "руддщб цщкдв"},
		{"shifted question mark", "ghbdtn? rfr ltkf", "привет, как дела"},
		{"yo to backtick", "ё", "`"},
		{"digits unchanged", "42", "42"},
		{"digits keep direction", "rj 42", "ко 42"},
		{"no letters", "( ) - = + 5", "( ) - = + 5"},
		{"leading spaces inherit direction", "  ghbdtn", "  привет"},
		{"newlines and tabs", "ghbdtn\n\tмир", "привет\n\tvbh"},
		{"empty", "", ""},
		{"cyrillic other keyboard char", "№", "№"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Convert(tt.in); got != tt.want {
				t.Fatalf("Convert(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestLettersRoundTrip checks that every letter of the key table converts to
// the letter printed on the same key of the other layout and back.
func TestLettersRoundTrip(t *testing.T) {
	for _, p := range keyPairs {
		if !unicode.IsLetter(p.en) || !unicode.IsLetter(p.ru) {
			continue
		}
		if got := Convert(string(p.en)); got != string(p.ru) {
			t.Errorf("Convert(%q) = %q, want %q", string(p.en), got, string(p.ru))
		}
		if got := Convert(string(p.ru)); got != string(p.en) {
			t.Errorf("Convert(%q) = %q, want %q", string(p.ru), got, string(p.en))
		}
		if got := Convert(string(p.enShift)); got != string(p.ruShift) {
			t.Errorf("Convert(%q) = %q, want %q", string(p.enShift), got, string(p.ruShift))
		}
		if got := Convert(string(p.ruShift)); got != string(p.enShift) {
			t.Errorf("Convert(%q) = %q, want %q", string(p.ruShift), got, string(p.enShift))
		}
	}
}

// TestConvertRoundTrip checks that a second conversion restores the original
// text, which is what users get when they press the shortcut twice.
func TestConvertRoundTrip(t *testing.T) {
	for _, in := range []string{"hello world", "привет мир", "Hello, World!", "ghbdtn? rfr ltkf", "РУДДЩ"} {
		once := Convert(in)
		if once == in {
			t.Fatalf("Convert(%q) did not change the text", in)
		}
		if twice := Convert(once); twice != in {
			t.Errorf("Convert(Convert(%q)) = %q, want %q", in, twice, in)
		}
	}
}

// TestConvertWithoutLettersIsNoop documents that direction is taken from the
// letters of the text, so a selection made of punctuation only stays intact.
func TestConvertWithoutLettersIsNoop(t *testing.T) {
	for _, in := range []string{"123 456", "~:", "( ) - = + 5", "`", ""} {
		if got := Convert(in); got != in {
			t.Errorf("Convert(%q) = %q, want it unchanged", in, got)
		}
	}
}
