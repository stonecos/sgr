package wcwidth

import "unicode"

// RuneWidth return the number of columns required when printing the rune to a
// terminal.
//
// If the rune is the null character, this functionos returns zero.
//
// If the rune is a control character, this functions a non-specified value.
func RuneWidth(r rune) int {
	// Null character is a special case.
	if r == 0 {
		return 0
	}

	// Control characters (class Cc) have width -1.  Why?
	if unicode.Is(unicode.Cc, r) {
		return -1
	}

	// No width for categories Me (Mark, enclosing), Mn (Mark, non-spacing), and
	// Cf (Other, format).
	if unicode.In(r, unicode.Me, unicode.Mn, unicode.Cf) {
		if r == 0xAD /* soft hyphen */ {
			return 1
		}

		return 0
	}

	if unicode.In(r, unicode.Han, unicode.Hangul, unicode.Katakana) {
		return 2
	}

	return 1
}

// StringWidth returns the number of columns required when printing the string
// to a terminal.  The string should not contain the null character, or any
// control character.
func StringWidth(s string) int {
	width := 0

	for _, r := range s {
		width += RuneWidth(r)
	}

	return width
}
