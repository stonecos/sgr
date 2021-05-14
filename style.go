package sgr

import (
	"strings"
)

type Style []byte

func NewStyle(op StyleOption, ops ...StyleOption) Style {
	sb := &strings.Builder{}
	sb.WriteString("\x1b[")

	// Apply first option
	op(sb)

	// Apply rest of options
	for _, v := range ops {
		sb.WriteByte(';')
		v(sb)
	}
	sb.WriteByte('m')

	return (Style)([]byte(sb.String()))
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
