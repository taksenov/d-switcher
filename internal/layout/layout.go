// Package layout converts text that was typed with the wrong keyboard layout
// between the English (QWERTY) and the Russian (ЙЦУКЕН) layouts.
//
// The conversion is based on the physical keys of a standard keyboard: every
// rune is replaced with the rune printed on the same key in the other layout.
// Text without any letters (digits, spaces, punctuation only) is left as is.
//
// A selection may contain both Russian and English fragments. Such a text is
// split into sections: a section is a run of letters of one script together
// with the punctuation, digits and spaces that follow it. Each section is
// converted into its own direction, so "ghbdtn руддщ" becomes "привет hello".
package layout

import (
	"strings"
	"unicode"
)

// keyPair describes one physical key: what it produces in the English layout
// (with and without Shift) and in the Russian layout (with and without Shift).
type keyPair struct {
	en, enShift rune
	ru, ruShift rune
}

// keyPairs is the standard ЙЦУКЕН <-> QWERTY key table. Keys that produce the
// same rune in both layouts (digits, '-', '=', '(', ...) are omitted because
// they never need a conversion.
var keyPairs = []keyPair{
	{'`', '~', 'ё', 'Ё'},
	{'2', '@', '2', '"'},
	{'3', '#', '3', '№'},
	{'4', '$', '4', ';'},
	{'6', '^', '6', ':'},
	{'7', '&', '7', '?'},
	{'q', 'Q', 'й', 'Й'},
	{'w', 'W', 'ц', 'Ц'},
	{'e', 'E', 'у', 'У'},
	{'r', 'R', 'к', 'К'},
	{'t', 'T', 'е', 'Е'},
	{'y', 'Y', 'н', 'Н'},
	{'u', 'U', 'г', 'Г'},
	{'i', 'I', 'ш', 'Ш'},
	{'o', 'O', 'щ', 'Щ'},
	{'p', 'P', 'з', 'З'},
	{'[', '{', 'х', 'Х'},
	{']', '}', 'ъ', 'Ъ'},
	{'a', 'A', 'ф', 'Ф'},
	{'s', 'S', 'ы', 'Ы'},
	{'d', 'D', 'в', 'В'},
	{'f', 'F', 'а', 'А'},
	{'g', 'G', 'п', 'П'},
	{'h', 'H', 'р', 'Р'},
	{'j', 'J', 'о', 'О'},
	{'k', 'K', 'л', 'Л'},
	{'l', 'L', 'д', 'Д'},
	{';', ':', 'ж', 'Ж'},
	{'\'', '"', 'э', 'Э'},
	{'z', 'Z', 'я', 'Я'},
	{'x', 'X', 'ч', 'Ч'},
	{'c', 'C', 'с', 'С'},
	{'v', 'V', 'м', 'М'},
	{'b', 'B', 'и', 'И'},
	{'n', 'N', 'т', 'Т'},
	{'m', 'M', 'ь', 'Ь'},
	{',', '<', 'б', 'Б'},
	{'.', '>', 'ю', 'Ю'},
	{'/', '?', '.', ','},
}

var (
	// enToRu maps a character produced in the English layout to the character
	// the same key produces in the Russian layout.
	enToRu = make(map[rune]rune, len(keyPairs)*2)
	// ruToEn is the opposite direction.
	ruToEn = make(map[rune]rune, len(keyPairs)*2)
)

func init() {
	for _, p := range keyPairs {
		addPair(p.en, p.ru)
		addPair(p.enShift, p.ruShift)
	}
}

func addPair(en, ru rune) {
	if en == 0 || ru == 0 || en == ru {
		return
	}
	enToRu[en] = ru
	ruToEn[ru] = en
}

// direction of a text section.
const (
	dirNone int8 = iota
	dirToRussian
	dirToEnglish
)

// Convert replaces every rune of text with the rune of the same physical key
// in the other layout. Cyrillic fragments are converted to English and Latin
// fragments to Russian, so mixed texts are handled in a single pass.
func Convert(text string) string {
	if text == "" {
		return text
	}

	runes := []rune(text)
	dirs := make([]int8, len(runes))

	// Walk the text left to right: letters define the direction of a section,
	// everything else (digits, punctuation, spaces) inherits it.
	current := dirNone
	for i, r := range runes {
		switch {
		case isCyrillic(r):
			current = dirToEnglish
		case isLatin(r):
			current = dirToRussian
		}
		dirs[i] = current
	}

	// Leading punctuation belongs to the first section of the text.
	first := dirNone
	for _, d := range dirs {
		if d != dirNone {
			first = d
			break
		}
	}
	for i := range dirs {
		if dirs[i] != dirNone {
			break
		}
		dirs[i] = first
	}

	var b strings.Builder
	b.Grow(len(text))
	for i, r := range runes {
		switch dirs[i] {
		case dirToRussian:
			if v, ok := enToRu[r]; ok {
				b.WriteRune(v)
				continue
			}
		case dirToEnglish:
			if v, ok := ruToEn[r]; ok {
				b.WriteRune(v)
				continue
			}
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isCyrillic(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }

func isLatin(r rune) bool {
	return unicode.Is(unicode.Latin, r)
}
