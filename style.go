package sgr

import (
	"strings"
)

// Style represents a set of display attributes to use when printing text.
// A style can combine attributes such as whether the text is bold or dimmed,
// as well as setting foreground and background colors.
type Style string

// NewStyle creates a new style by combining the specified display attributes.
func NewStyle(op StyleOption, ops ...StyleOption) Style {
	sb := &strings.Builder{}

	// Prefix for the escape sequence
	sb.WriteString("\x1b[")

	// Apply first option
	op(sb)

	// Apply rest of options
	for _, v := range ops {
		sb.WriteByte(';')
		v(sb)
	}

	// Suffix to terminate the escape sequence
	sb.WriteByte('m')

	return (Style)(sb.String())
}

type StyleOption func(*strings.Builder)

func Bold() StyleOption {
	return func(sb *strings.Builder) {
		sb.WriteByte('1')
	}
}

func Dim() StyleOption {
	return func(sb *strings.Builder) {
		sb.WriteByte('2')
	}
}

func Italic() StyleOption {
	return func(sb *strings.Builder) {
		sb.WriteByte('3')
	}
}

func Underline() StyleOption {
	return func(sb *strings.Builder) {
		sb.WriteByte('4')
	}
}

func Blink() StyleOption {
	return func(sb *strings.Builder) {
		sb.WriteByte('5')
	}
}

func CrossedOut() StyleOption {
	return func(sb *strings.Builder) {
		sb.WriteByte('9')
	}
}

func FG(clr Color) StyleOption {
	return func(sb *strings.Builder) {
		sb.WriteByte('3')
		sb.WriteByte(byte('0' + clr))
	}
}

func BG(clr Color) StyleOption {
	return func(sb *strings.Builder) {
		sb.WriteByte('4')
		sb.WriteByte(byte('0' + clr))
	}
}
