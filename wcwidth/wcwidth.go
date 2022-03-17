package wcwidth

import "unicode"

// Rune return the number of columns required when printing the rune to a
// terminal.
func Rune(r rune) int {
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

// Strings return the number of columns required when printing the string to a
// terminal.
func String(s string) int {
	width := 0

	for _, r := range s {
		width += Rune(r)
	}

	return width
}
