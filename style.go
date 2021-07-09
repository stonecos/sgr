package sgr

import (
	"bytes"
)

// Style represents a set of display attributes to use when printing text.
// A style can combine attributes such as whether the text is bold or dimmed,
// as well as setting foreground and background colors.
type Style []byte

// NewStyle creates a new style by combining the specified display attributes.
func NewStyle(ops ...StyleOption) Style {
	// If no options are provided, return the escape sequence for a reset.
	if len(ops) == 0 {
		return sgrReset
	}

	sb := &bytes.Buffer{}

	// Prefix for the escape sequence
	sb.WriteString("\x1b[")

	// Apply first option
	ops[0](sb)

	// Apply rest of options
	for _, v := range ops[1:] {
		sb.WriteByte(';')
		v(sb)
	}

	// Suffix to terminate the escape sequence
	sb.WriteByte('m')

	return (Style)(sb.Bytes())
}

type StyleOption func(*bytes.Buffer)

// Bold will set the style to bold.
// See NewStyle.
func Bold() StyleOption {
	return func(sb *bytes.Buffer) {
		sb.WriteByte('1')
	}
}

// Dim will set the style to dim.
// See NewStyle.
func Dim() StyleOption {
	return func(sb *bytes.Buffer) {
		sb.WriteByte('2')
	}
}

// Italic will set the style to italic.
// See NewStyle.
func Italic() StyleOption {
	return func(sb *bytes.Buffer) {
		sb.WriteByte('3')
	}
}

// Underline will set the style to underline.
// See NewStyle.
func Underline() StyleOption {
	return func(sb *bytes.Buffer) {
		sb.WriteByte('4')
	}
}

// Blink will set the style to blink.
// See NewStyle.
func Blink() StyleOption {
	return func(sb *bytes.Buffer) {
		sb.WriteByte('5')
	}
}

// Reverse will set the style to reverse video, which swaps the foreground and
// background colors.
// See NewStyle.
func Reverse() StyleOption {
	return func(sb *bytes.Buffer) {
		sb.WriteByte('7')
	}
}

// CrossedOut will set the style to crossed-out.
// See NewStyle.
func CrossedOut() StyleOption {
	return func(sb *bytes.Buffer) {
		sb.WriteByte('9')
	}
}

// FG will set the style the foreground color.
// See NewStyle.
func FG(clr Color) StyleOption {
	if clr > Default {
		return func(sb *bytes.Buffer) {
			sb.WriteByte('9')
			sb.WriteByte(byte('0' + (clr % 10)))
		}
	}

	return func(sb *bytes.Buffer) {
		sb.WriteByte('3')
		sb.WriteByte(byte('0' + clr))
	}
}

// BG will set the style the background color.
// See NewStyle.
func BG(clr Color) StyleOption {
	if clr > Default {
		return func(sb *bytes.Buffer) {
			sb.WriteByte('1')
			sb.WriteByte('0')
			sb.WriteByte(byte('0' + (clr % 10)))
		}
	}

	return func(sb *bytes.Buffer) {
		sb.WriteByte('4')
		sb.WriteByte(byte('0' + clr))
	}
}
