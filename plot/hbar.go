package plot

import (
	"fmt"
	"io"
	"math"

	"git.sr.ht/~rj/sgr"
)

const (
	fillSpaces = "            "
	fillSolid  = "############"
)

// HorizontalBar returns an object which will show a horizontal bar when
// printed using a function in package fmt.  The parameter value must be
// in the range 0 to 1 inclusive, and sets the percentage of the bar that
// will be filled.
//
// To set the total width of the bar, use the width specifier in the format
// string.
func HorizontalBar(f *sgr.Formatter, value float64, color sgr.Color) interface{} {
	// Select options that will work when there is no ANSI support.
	if f == nil {
		return &hbar{
			value: value,
			fill:  fillSolid,
		}
	}

	// We can use full block (U+2588) to print, but that also imposes a
	// requirement for unicode support.  Unicode support is very likely,
	// but still an additional req(uirement.  Handle printing entirely
	// by manipulating the foreground and background colors.

	if color == sgr.Default {
		return &hbar{
			value: value,
			fill:  fillSpaces,
			style: string(
				sgr.NewStyle(sgr.Reverse()),
			),
		}
	}

	return &hbar{
		value: value,
		fill:  fillSpaces,
		style: string(
			sgr.NewStyle(sgr.FG(color), sgr.BG(color)),
		),
	}
}

type hbar struct {
	value float64
	fill  string
	style string
}

func (hb *hbar) Format(f fmt.State, v rune) {
	// Get the width for the bar from the format state.
	// Apply a default if the user has not specified a width.
	width, ok := f.Width()
	if !ok {
		width = 10
	}

	// Determine how many characters to fill, and how many to pad.
	midpoint := int(math.Round(hb.value * float64(width)))

	// If the caller did not provide a value between 0 and 1, the midpoint
	// may not be a valid value.  Although the standard library often panics
	// on programming bugs, the package fmt takes a different approach.
	if midpoint < 0 || midpoint > width {
		fmt.Fprintf(f, "%%!(BADVALUE)%g", hb.value)
		return
	}

	// Note: All of the following write to the internal buffer that is part
	// of fmt.State.  No need to check for errors.
	if hb.style != "" {
		_, _ = io.WriteString(f, hb.style)
		pad(f, midpoint, hb.fill)
		_, _ = io.WriteString(f, "\x1b[0m" /* reset*/)
		pad(f, width-midpoint, fillSpaces)
	} else {
		pad(f, midpoint, hb.fill)
		pad(f, width-midpoint, fillSpaces)
	}
}

func pad(f io.Writer, cnt int, fill string) {
	fl := len(fill)
	for fl < cnt {
		_, _ = io.WriteString(f, fill)
		cnt -= fl
	}

	_, _ = io.WriteString(f, fill[:cnt])
}
