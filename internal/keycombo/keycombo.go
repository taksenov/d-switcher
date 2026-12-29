// Package keycombo parses human readable key combinations such as
// "ctrl+alt+backslash" into a macOS virtual key code plus modifier flags.
package keycombo

import (
	"fmt"
	"strings"
)

// Modifier kinds.
const (
	modControl = iota
	modOption
	modCommand
	modShift
)

// modifiers maps the accepted modifier names to their kind.
var modifiers = map[string]int{
	"ctrl":    modControl,
	"control": modControl,
	"alt":     modOption,
	"opt":     modOption,
	"option":  modOption,
	"cmd":     modCommand,
	"command": modCommand,
	"meta":    modCommand,
	"super":   modCommand,
	"win":     modCommand,
	"shift":   modShift,
}

// keyDefs lists the accepted key names together with their macOS virtual key
// codes. Names of the same key are grouped, the first name of a group is the
// canonical one used by Combo.String.
var keyDefs = []struct {
	name string
	code uint16
}{
	{"a", 0}, {"s", 1}, {"d", 2}, {"f", 3}, {"h", 4}, {"g", 5},
	{"z", 6}, {"x", 7}, {"c", 8}, {"v", 9}, {"b", 11},
	{"q", 12}, {"w", 13}, {"e", 14}, {"r", 15}, {"y", 16}, {"t", 17},
	{"1", 18}, {"2", 19}, {"3", 20}, {"4", 21}, {"6", 22}, {"5", 23},
	{"equal", 24}, {"=", 24}, {"9", 25}, {"7", 26}, {"minus", 27}, {"-", 27},
	{"8", 28}, {"0", 29},
	{"rightbracket", 30}, {"rbracket", 30}, {"]", 30},
	{"o", 31}, {"u", 32},
	{"leftbracket", 33}, {"lbracket", 33}, {"[", 33},
	{"i", 34}, {"p", 35},
	{"return", 36}, {"enter", 36},
	{"l", 37}, {"j", 38},
	{"quote", 39}, {"apostrophe", 39}, {"'", 39},
	{"k", 40},
	{"semicolon", 41}, {";", 41},
	{"backslash", 42}, {"\\", 42},
	{"comma", 43}, {",", 43},
	{"slash", 44}, {"/", 44},
	{"n", 45}, {"m", 46},
	{"period", 47}, {"dot", 47}, {".", 47},
	{"tab", 48}, {"space", 49},
	{"backtick", 50}, {"grave", 50}, {"`", 50},
	{"delete", 51}, {"backspace", 51},
	{"escape", 53}, {"esc", 53},
	{"f17", 64}, {"f18", 79}, {"f19", 80}, {"f20", 90},
	{"f5", 96}, {"f6", 97}, {"f7", 98}, {"f3", 99}, {"f8", 100},
	{"f9", 101}, {"f11", 103}, {"f13", 105}, {"f16", 106}, {"f14", 107},
	{"f10", 109}, {"f12", 111}, {"f15", 113},
	{"home", 115}, {"pageup", 116}, {"forwarddelete", 117}, {"end", 119},
	{"pagedown", 121}, {"left", 123}, {"right", 124}, {"down", 125}, {"up", 126},
	{"f1", 122}, {"f2", 120}, {"f4", 118},
}

var (
	keyCodes = make(map[string]uint16, len(keyDefs))
	keyNames = make(map[uint16]string, len(keyDefs))
)

func init() {
	for _, d := range keyDefs {
		keyCodes[d.name] = d.code
		if _, ok := keyNames[d.code]; !ok {
			keyNames[d.code] = d.name
		}
	}
}

// Combo is a parsed key combination.
type Combo struct {
	// Key is a macOS virtual key code (see Carbon's kVK_* constants).
	Key     uint16
	Control bool
	Option  bool
	Command bool
	Shift   bool

	hasKey bool
}

// Valid reports whether the combo was produced by Parse.
func (c Combo) Valid() bool { return c.hasKey }

// String returns the combination in the canonical "ctrl+alt+backslash" form.
func (c Combo) String() string {
	var b strings.Builder
	if c.Control {
		b.WriteString("ctrl+")
	}
	if c.Option {
		b.WriteString("option+")
	}
	if c.Command {
		b.WriteString("cmd+")
	}
	if c.Shift {
		b.WriteString("shift+")
	}
	name, ok := keyNames[c.Key]
	if !ok {
		name = fmt.Sprintf("key%d", c.Key)
	}
	b.WriteString(name)
	return b.String()
}

// normalize rewrites the "plus" spellings of a combination so that it can be
// split on '+': "ctrl++" becomes "ctrl+plus".
func normalize(spec string) string {
	if strings.HasSuffix(spec, "++") {
		spec = strings.TrimSuffix(spec, "++") + "+plus"
	}
	return strings.ReplaceAll(spec, "++", "+plus+")
}

// Parse converts a combination like "ctrl+alt+backslash" or "control+option+\\"
// into a Combo. Modifier and key names are case insensitive; an empty string
// is rejected.
func Parse(spec string) (Combo, error) {
	var c Combo
	trimmed := strings.TrimSpace(spec)
	if trimmed == "" {
		return c, fmt.Errorf("empty hotkey")
	}
	// "ctrl++" means Ctrl and the plus key.
	normalized := normalize(trimmed)
	// "plus" is not a physical key name on its own, so map it here: it is the
	// shifted '=' key, which the event tap reports as '=' plus Shift.
	for _, raw := range strings.Split(normalized, "+") {
		token := strings.ToLower(strings.TrimSpace(raw))
		if token == "" {
			return c, fmt.Errorf("invalid hotkey %q: empty element", spec)
		}
		if mod, ok := modifiers[token]; ok {
			switch mod {
			case modControl:
				c.Control = true
			case modOption:
				c.Option = true
			case modCommand:
				c.Command = true
			case modShift:
				c.Shift = true
			}
			continue
		}
		if c.hasKey {
			return c, fmt.Errorf("invalid hotkey %q: only one non-modifier key is supported", spec)
		}
		if token == "plus" {
			// The plus sign is Shift+'=', the event tap reports '=' + Shift.
			c.Key, c.Shift, c.hasKey = keyCodes["="], true, true
			continue
		}
		code, ok := keyCodes[token]
		if !ok {
			return c, fmt.Errorf("unknown key %q in hotkey %q", raw, spec)
		}
		c.Key, c.hasKey = code, true
	}
	if !c.hasKey {
		return c, fmt.Errorf("invalid hotkey %q: no key, only modifiers", spec)
	}
	return c, nil
}
