package sgr

import "fmt"

var (
	sgrReset   = []byte{'\x1b', '[', '0', 'm'}
	sgrBold    = []byte{'\x1b', '[', '1', 'm'}
	sgrDim     = []byte{'\x1b', '[', '2', 'm'}
	sgrRedFG   = []byte{'\x1b', '[', '3', '1', 'm'}
	sgrGreenFG = []byte{'\x1b', '[', '3', '2', 'm'}
)

// Bold returns an object which will show the text in bold when printed using
// a function in package fmt.
func (f *Formatter) Bold(text string) interface{} {
	if f == nil {
		return text
	}

	return boldFormatter(text)
}

type boldFormatter string

func (s boldFormatter) Format(f fmt.State, v rune) {
	format(
		f, v,
		"bold",
		sgrBold,
		string(s),
	)
}

// Dim returns an object which will show the text dimmed when printed using
// a function in package fmt.
func (f *Formatter) Dim(text string) interface{} {
	if f == nil {
		return text
	}

	return dimFormatter(text)
}

type dimFormatter string

func (s dimFormatter) Format(f fmt.State, v rune) {
	format(
		f, v,
		"dim",
		sgrDim,
		string(s),
	)
}

// Red returns an object which will show the text in red when printed using
// a function in package fmt.
func (f *Formatter) Red(text string) interface{} {
	if f == nil {
		return text
	}

	return redFormatter(text)
}

type redFormatter string

func (s redFormatter) Format(f fmt.State, v rune) {
	format(
		f, v,
		"red",
		sgrRedFG,
		string(s),
	)
}

// Green returns an object which will show the text in green when printed using
// a function in package fmt.
func (f *Formatter) Green(text string) interface{} {
	if f == nil {
		return text
	}

	return greenFormatter(text)
}

type greenFormatter string

func (s greenFormatter) Format(f fmt.State, v rune) {
	format(
		f, v,
		"green",
		sgrGreenFG,
		string(s),
	)
}

func format(f fmt.State, v rune, name string, sgr []byte, s string) {
	if v != 's' && v != 'v' {
		// Match the error reporting from the fmt package
		fmt.Fprintf(f, "%%!%c(%s string=%v)", v, name, s)
		return
	}

	if prec, ok := f.Precision(); ok && len(s) > prec {
		s = s[:prec]
	}

	f.Write(sgr)
	if width, ok := f.Width(); ok && len(s) < width {
		if f.Flag('-') {
			fmt.Fprintf(f, "%-*s", width, s)
		} else {
			fmt.Fprintf(f, "%*s", width, s)
		}
	} else {
		fmt.Fprintf(f, s)
	}
	f.Write(sgrReset)
}
