package sgr_test

import (
	"fmt"
	"io"
	"testing"

	"git.sr.ht/~rj/sgr"
	"gitlab.com/stone.code/catch"
)

func BenchmarkNewFormatter(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = sgr.NewFormatter()
	}
}

func BenchmarkFormatter_Boldf_ansi(b *testing.B) {
	w := io.Discard
	f := sgr.NewFormatterWithANSI()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = fmt.Fprint(w, f.Boldf("Hello, %s!", "world"))
	}
}

func BenchmarkFormatter_Boldf_dumb(b *testing.B) {
	w := io.Discard
	f := (*sgr.Formatter)(nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = fmt.Fprint(w, f.Boldf("Hello, %s!", "world"))
	}
}

func BenchmarkFormatter_Boldf_none(b *testing.B) {
	w := io.Discard

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = fmt.Fprintf(w, "Hello, %s!", "world")
	}
}

func BenchmarkFormatter_Style_ansi(b *testing.B) {
	w := io.Discard
	f := sgr.NewFormatterWithANSI()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		myStyle := f.NewStyle(sgr.Bold, sgr.Blink, sgr.FG(sgr.Blue))
		_, _ = fmt.Fprintf(w, "Hello, %s\n", f.Style(myStyle, "world!"))
	}
}

func BenchmarkFormatter_Style_dumb(b *testing.B) {
	w := io.Discard
	f := (*sgr.Formatter)(nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		myStyle := f.NewStyle(sgr.Bold, sgr.Blink, sgr.FG(sgr.Blue))
		_, _ = fmt.Fprintf(w, "Hello, %s\n", f.Style(myStyle, "world!"))
	}
}

func BenchmarkFormatter_Style_none(b *testing.B) {
	w := io.Discard

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = fmt.Fprintf(w, "Hello, %s\n", "world!")
	}
}

func ExampleFormatter_Boldf() {
	// In this case, stdout does not support ANSI escape sequences
	f := sgr.NewFormatter()
	fmt.Printf("%#v\n",
		fmt.Sprintf("Found %s items.\n", f.Boldf("%d", 42)))

	// Force the use of ANSI escape sequences
	f = sgr.NewFormatterWithANSI()
	fmt.Printf("%#v\n",
		fmt.Sprintf("Found %s items.\n", f.Boldf("%d", 42)))

	// Output:
	// "Found 42 items.\n"
	// "Found \x1b[1m42\x1b[0m items.\n"
}

func ExampleFormatter_Boldf_badverb() {
	// Force the use of ANSI escape sequences
	f := sgr.NewFormatterWithANSI()
	// Oops.  Wrong verb used.
	fmt.Printf("Found %d items.\n", f.Boldf("%d", 42))

	// Output:
	// Found %!d(format string=%d) items.
}

func ExampleFormatter_Boldf_badwidth() {
	// Force the use of ANSI escape sequences
	f := sgr.NewFormatterWithANSI()
	// Oops.  Width isn't supported.
	fmt.Printf("%#v\n",
		fmt.Sprintf("Found %20s items.", f.Boldf("%d", 42)))

	// Output:
	// "Found \x1b[1m%!(BADWIDTH)42\x1b[0m items."
}

func ExampleFormatter_ColorDepth_nil() {
	// It is safe to call the method ColorDepth on a nil Formatter.
	f := (*sgr.Formatter)(nil)
	fmt.Printf("Color depth: %d", f.ColorDepth())

	// Output:
	// Color depth: 0
}

func ExampleFormatter_Style() {
	// Force the use of ANSI escape sequences
	f := sgr.NewFormatterWithANSI()

	// Create our fancy, fancy style.
	myStyle := f.NewStyle(sgr.Bold, sgr.Blink, sgr.FG(sgr.Blue))
	// And print something.
	fmt.Printf("%#v\n",
		fmt.Sprintf("Hello, %s\n", f.Style(myStyle, "world!")))

	// Output:
	// "Hello, \x1b[1;5;34mworld!\x1b[0m\n"
}

func ExampleFormatter_Stylef() {
	// Force the use of ANSI escape sequences
	f := sgr.NewFormatterWithANSI()

	// Create our fancy, fancy style.
	myStyle := f.NewStyle(sgr.Bold, sgr.Blink, sgr.FG(sgr.Blue))
	// And print something.
	fmt.Printf("%#v\n",
		fmt.Sprintf("Hello, %s\n", f.Stylef(myStyle, "%s", "world!")))

	// Output:
	// "Hello, \x1b[1;5;34mworld!\x1b[0m\n"
}

func TestNewFormatterForWriter(t *testing.T) {
	cases := []struct {
		name  string
		w     io.Writer
		isNil bool
	}{
		{"nil", nil, true},
		{"io.Discard", io.Discard, true},
	}

	for _, v := range cases {
		t.Run(v.name, func(t *testing.T) {
			f := sgr.NewFormatterForWriter(v.w)
			catch.CheckEqual(t, f == nil, v.isNil)
		})
	}
}

func TestNewFormatterWithANSI(t *testing.T) {
	cases := []struct {
		name       string
		colorDepth int
	}{
		{"test-m", 1},
		{"test-256color", 8},
		{"test-truecolor", 24},
		{"test", 4},
	}

	for _, v := range cases {
		t.Run(v.name, func(t *testing.T) {
			f := sgr.NewFormatterForTerm(v.name)
			if depth := f.ColorDepth(); depth != v.colorDepth {
				t.Errorf("wrong color depth: got %d, want %d", depth, v.colorDepth)
			}
		})
	}
}

func TestFormatter_Italicf(t *testing.T) {
	f := sgr.NewFormatterWithANSI()
	catch.CheckEqual(t, fmt.Sprintf("a%sd", f.Italicf("b%c", 'c')), "a\x1b[3mbc\x1b[0md")

	f = nil
	catch.CheckEqual(t, fmt.Sprintf("a%sd", f.Italicf("b%c", 'c')), "abcd")
}

func TestFormatter_Dimf(t *testing.T) {
	f := sgr.NewFormatterWithANSI()
	catch.CheckEqual(t, fmt.Sprintf("a%sd", f.Dimf("b%c", 'c')), "a\x1b[2mbc\x1b[0md")

	f = nil
	catch.CheckEqual(t, fmt.Sprintf("a%sd", f.Dimf("b%c", 'c')), "abcd")
}

func TestFormatter_Redf(t *testing.T) {
	f := sgr.NewFormatterWithANSI()
	catch.CheckEqual(t, fmt.Sprintf("a%sd", f.Redf("b%c", 'c')), "a\x1b[31mbc\x1b[0md")

	f = nil
	catch.CheckEqual(t, fmt.Sprintf("a%sd", f.Redf("b%c", 'c')), "abcd")
}

func TestFormatter_Greenf(t *testing.T) {
	f := sgr.NewFormatterWithANSI()
	catch.CheckEqual(t, fmt.Sprintf("a%sd", f.Greenf("b%c", 'c')), "a\x1b[32mbc\x1b[0md")

	f = nil
	catch.CheckEqual(t, fmt.Sprintf("a%sd", f.Greenf("b%c", 'c')), "abcd")
}

func TestFormatter_Style(t *testing.T) {
	f := sgr.NewFormatterWithANSI()

	ops := func(ops ...sgr.StyleOption) []sgr.StyleOption {
		return ops
	}

	cases := []struct {
		options []sgr.StyleOption
		out     string
	}{
		{ops(), "\x1b[0mabcd\x1b[0m"},
		{ops(sgr.Bold), "\x1b[1mabcd\x1b[0m"},
		{ops(sgr.Dim), "\x1b[2mabcd\x1b[0m"},
		{ops(sgr.FG(sgr.Red), sgr.CrossedOut), "\x1b[31;9mabcd\x1b[0m"},
	}

	for _, v := range cases {
		t.Run(fmt.Sprintf("%v", v.options), func(t *testing.T) {
			style := f.NewStyle(v.options...)
			catch.CheckEqual(t, fmt.Sprint(f.Style(style, "abcd")), v.out)
		})
	}
}

func TestFormatter_Stylef(t *testing.T) {
	f := sgr.NewFormatterWithANSI()

	ops := func(ops ...sgr.StyleOption) []sgr.StyleOption {
		return ops
	}

	cases := []struct {
		options []sgr.StyleOption
		format  string
		out1    string
		out2    string
	}{
		{ops(), "%s", "\x1b[0mabcd\x1b[0m", "\x1b[0mabcd\x1b[0m"},
		{ops(sgr.Bold), "%10s", "\x1b[1m%!(BADWIDTH)abcd\x1b[0m", "\x1b[1m      abcd\x1b[0m"},
		{ops(sgr.Dim), "%.10s", "\x1b[2m%!(BADPREC)abcd\x1b[0m", "\x1b[2mabcd\x1b[0m"},
		{ops(sgr.Dim), "%.2s", "\x1b[2m%!(BADPREC)abcd\x1b[0m", "\x1b[2mab\x1b[0m"},
		{ops(sgr.FG(sgr.Red), sgr.CrossedOut), "%.10s", "\x1b[31;9m%!(BADPREC)abcd\x1b[0m", "\x1b[31;9mabcd\x1b[0m"},
	}

	for _, v := range cases {
		t.Run(fmt.Sprintf("%v-%v", v.options, v.format), func(t *testing.T) {
			style := f.NewStyle(v.options...)
			catch.CheckEqual(t, fmt.Sprintf(v.format, f.Stylef(style, "%s", "abcd")), v.out1)
			catch.CheckEqual(t, fmt.Sprintf("%s", f.Stylef(style, v.format, "abcd")), v.out2)
		})
	}
}
