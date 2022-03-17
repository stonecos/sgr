package wcwidth

import (
	"strings"
	"unicode"
)

// ParagraphLineBreak splits the text such that the first component will occupy
// no more than maxlen columns.  Leading spaces are trimmed from lines.
func ParagraphLineBreak(maxlen int, text string) (string, int, string) {
	text = strings.TrimSpace(text)
	width := 0

	for i, r := range text {
		if unicode.IsSpace(r) {
			return lineBreak(maxlen, text, i, width)
		}

		width += Rune(r)
	}

	return text, width, ""
}

func lineBreak(maxlen int, text string, offset, width int) (string, int, string) {
	lastOffset := offset
	lastWidth := width

	for i, r := range text[offset:] {
		// If this is a space, then we can advance so that the previous rune
		// in included in the cut.
		if unicode.IsSpace(r) {
			lastOffset = offset + i
			lastWidth = width
		}

		// Advance the width to include the current rune
		width += Rune(r)

		// Check if we are too wide.
		if width > maxlen {
			return strings.TrimSpace(text[:lastOffset]),
				lastWidth,
				strings.TrimSpace(text[lastOffset:])
		}
	}

	if width > maxlen {
		return strings.TrimSpace(text[:lastOffset]),
			lastWidth,
			strings.TrimSpace(text[lastOffset:])
	}

	return text, width, ""
}
