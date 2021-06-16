package sgr

import (
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/mattn/go-isatty"
)

var (
	// Formatter used when ANSI escape sequences are supported.
	defaultFormatter Formatter

	// Memoization for NewFormatter
	newFormatterVal  *Formatter
	newFormatterOnce sync.Once
)

// A Formatter contains information about the capabilities of the output
// Writer, such as whether or not it supports ANSI escape sequences, and
// which sequences are available.
//
// Methods on this type all support being called with a nil pointer.  This
// state suppresses all escape sequences, and, in some cases, allows
// optimizations where strings are passed through directly.
type Formatter struct{}

// NewFormatter returns a formatter suitable for use with Stdout.
func NewFormatter() *Formatter {
	newFormatterOnce.Do(func() {
		newFormatterVal = NewFormatterForFile(os.Stdout)
	})

	return newFormatterVal
}

// NewFormatterForFile returns a formatter suitable for use with
// the file.
func NewFormatterForFile(file *os.File) *Formatter {
	// According to the man page term(7), if the value of TERM end with -m
	// we should suppress color support.  Is this option ever used?

	if os.Getenv("TERM") == "dumb" || !isatty.IsTerminal(file.Fd()) {
		return nil
	}

	return &defaultFormatter
}

// NewFormatterForWriter returns a formatter suitable for use with
// the writer.
func NewFormatterForWriter(w io.Writer) *Formatter {
	file, ok := w.(*os.File)
	if !ok {
		return nil
	}

	return NewFormatterForFile(file)
}

// NewFormatterWithANSI returns a formatter that will always use ANSI escape
// sequences.  This function exists for testing, and should not be used in
// normal code.
func NewFormatterWithANSI() *Formatter {
	return &defaultFormatter
}

// Boldf returns an object which will show the formatted text in bold when
// printed using a function in package fmt.
func (f *Formatter) Boldf(format string, a ...interface{}) interface{} {
	if f == nil {
		return fmt.Sprintf(format, a...)
	}

	return formatter{
		prefix: sgrBold,
		format: format,
		args:   a,
	}
}

// Dimf returns an object which will show the formatted text dimmed when
// printed using a function in package fmt.
func (f *Formatter) Dimf(format string, a ...interface{}) interface{} {
	if f == nil {
		return fmt.Sprintf(format, a...)
	}

	return formatter{
		prefix: sgrDim,
		format: format,
		args:   a,
	}
}

// Redf returns an object which will show the formatted text in red when
// printed using a function in package fmt.
func (f *Formatter) Redf(format string, a ...interface{}) interface{} {
	if f == nil {
		return fmt.Sprintf(format, a...)
	}

	return formatter{
		prefix: sgrRedFG,
		format: format,
		args:   a,
	}
}

// Greenf returns an object which will show the formatted text in green when
// printed using a function in package fmt.
func (f *Formatter) Greenf(format string, a ...interface{}) interface{} {
	if f == nil {
		return fmt.Sprintf(format, a...)
	}

	return formatter{
		prefix: sgrGreenFG,
		format: format,
		args:   a,
	}
}

// Style returns an object which will show the formatted text in requested
// style when printed using a function in package fmt.
func (f *Formatter) Style(style Style, format string, a ...interface{}) interface{} {
	if f == nil {
		return fmt.Sprintf(format, a...)
	}

	return formatter{
		prefix: []byte(style),
		format: format,
		args:   a,
	}
}

type formatter struct {
	prefix []byte
	format string
	args   []interface{}
}

func (s formatter) Format(f fmt.State, v rune) {
	if len(s.args) == 0 {
		format(
			f,
			v,
			s.prefix,
			s.format,
		)

		return
	}

	// Check that the verb is supported.  Otherwise, print error message.
	if v != 's' && v != 'v' {
		// Match the error reporting from the fmt package
		fmt.Fprintf(f, "%%!%c(format string=%v)", v, s.format)

		return
	}

	if _, ok := f.Width(); ok {
		panic("width specifier not supported")
	}

	if _, ok := f.Precision(); ok {
		panic("precision specifier not supported")
	}

	// Using Fprint to take advantage of internal optimizations that avoid
	// converting the string to a byte slice for printing.
	f.Write(s.prefix)
	fmt.Fprintf(f, s.format, s.args...)
	f.Write(sgrReset)
}
