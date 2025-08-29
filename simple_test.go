package sgr_test

import (
	"fmt"
	"io"
	"testing"

	"git.sr.ht/~rj/sgr"
)

func BenchmarkFormatter_Bold_ansi(b *testing.B) {
	w := io.Discard
	f := sgr.NewFormatterWithANSI()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = fmt.Fprint(w, f.Bold("Hello, world!"))
	}
}

func BenchmarkFormatter_Bold_width(b *testing.B) {
	w := io.Discard
	f := sgr.NewFormatterWithANSI()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = fmt.Fprintf(w, "%20s", f.Bold("Hello, world!"))
	}
}

func BenchmarkFormatter_Bold_dumb(b *testing.B) {
	w := io.Discard
	f := (*sgr.Formatter)(nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = fmt.Fprint(w, f.Bold("Hello, world!"))
	}
}

func BenchmarkFormatter_Bold_none(b *testing.B) {
	w := io.Discard

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = fmt.Fprint(w, "Hello, world!")
	}
}

func ExampleFormatter_Bold() {
	// In this case, stdout does not support ANSI escape sequences
	f := sgr.NewFormatter()
	fmt.Printf("%#v\n",
		fmt.Sprintf("Hello, %s!\n", f.Bold("world")))

	// Force the use of ANSI escape sequences
	f = sgr.NewFormatterWithANSI()
	fmt.Printf("%#v\n",
		fmt.Sprintf("Hello, %s!\n", f.Bold("world")))

	// Output:
	// "Hello, world!\n"
	// "Hello, \x1b[1mworld\x1b[0m!\n"
}

func ExampleFormatter_Bold_flags() {
	// Force the use of ANSI escape sequences
	f := sgr.NewFormatterWithANSI()
	fmt.Printf("%#v\n%#v\n%#v\n%#v\n",
		fmt.Sprintf(">%s<", f.Bold("Hello, world")),
		fmt.Sprintf(">%20s<", f.Bold("Hello, world")),
		fmt.Sprintf(">%-20s<", f.Bold("Hello, world")),
		fmt.Sprintf(">%.5s<", f.Bold("Hello, world")),
	)

	// Output:
	// ">\x1b[1mHello, world\x1b[0m<"
	// ">\x1b[1m        Hello, world\x1b[0m<"
	// ">\x1b[1mHello, world        \x1b[0m<"
	// ">\x1b[1mHello\x1b[0m<"
}

func ExampleFormatter_Bold_badverb() {
	// Force the use of ANSI escape sequences
	f := sgr.NewFormatterWithANSI()
	// Oops.  Wrong verb used.
	fmt.Printf("Found %d items.\n", f.Bold("42"))

	// Output:
	// Found %!d(sgr.formatter=42) items.
}

func ExampleStyle() {
	// In this case, stdout does not support ANSI escape sequences
	f := sgr.NewFormatter()
	s := f.NewStyle(sgr.Bold, sgr.FG(sgr.Green), sgr.BG(sgr.Yellow))
	fmt.Printf("%#v\n",
		fmt.Sprintf("Hello, %s!\n", f.Style(s, "world")))

	// Force the use of ANSI escape sequences
	f = sgr.NewFormatterWithANSI()
	s = f.NewStyle(sgr.Bold, sgr.FG(sgr.Green), sgr.BG(sgr.Yellow))
	fmt.Printf("%#v\n",
		fmt.Sprintf("Hello, %s!\n", f.Style(s, "world")))

	// Output:
	// "Hello, world!\n"
	// "Hello, \x1b[1;32;43mworld\x1b[0m!\n"
}

func TestSimple(t *testing.T) {
	dumb := (*sgr.Formatter)(nil)
	ansi := sgr.NewFormatterWithANSI()

	cases := []struct {
		in     interface{}
		format string
		out    string
	}{
		{dumb.Bold("abcd"), "%s", "abcd"},
		{dumb.Bold("abcd"), "%8s", "    abcd"},
		{dumb.Bold("abcd"), "%-8s", "abcd    "},
		{ansi.Bold("abcd"), "%s", "\x1b[1mabcd\x1b[0m"},
		{ansi.Bold("abcd"), "%7s", "\x1b[1m   abcd\x1b[0m"},
		{ansi.Bold("abcd"), "%-7s", "\x1b[1mabcd   \x1b[0m"},
		{dumb.Dim("abcd"), "%s", "abcd"},
		{dumb.Dim("abcd"), "%9s", "     abcd"},
		{dumb.Dim("abcd"), "%-9s", "abcd     "},
		{ansi.Dim("abcd"), "%s", "\x1b[2mabcd\x1b[0m"},
		{ansi.Dim("abcd"), "%8s", "\x1b[2m    abcd\x1b[0m"},
		{ansi.Dim("abcd"), "%-8s", "\x1b[2mabcd    \x1b[0m"},
		{dumb.Italic("abcd"), "%s", "abcd"},
		{dumb.Italic("abcd"), "%8s", "    abcd"},
		{dumb.Italic("abcd"), "%-8s", "abcd    "},
		{ansi.Italic("abcd"), "%s", "\x1b[3mabcd\x1b[0m"},
		{ansi.Italic("abcd"), "%7s", "\x1b[3m   abcd\x1b[0m"},
		{ansi.Italic("abcd"), "%-7s", "\x1b[3mabcd   \x1b[0m"},
		{dumb.Red("abcd"), "%s", "abcd"},
		{dumb.Red("abcd"), "%8s", "    abcd"},
		{dumb.Red("abcd"), "%-8s", "abcd    "},
		{ansi.Red("abcd"), "%s", "\x1b[31mabcd\x1b[0m"},
		{ansi.Red("abcd"), "%8s", "\x1b[31m    abcd\x1b[0m"},
		{ansi.Red("abcd"), "%-8s", "\x1b[31mabcd    \x1b[0m"},
		{dumb.Green("abcd"), "%s", "abcd"},
		{dumb.Green("abcd"), "%8s", "    abcd"},
		{dumb.Green("abcd"), "%-8s", "abcd    "},
		{ansi.Green("abcd"), "%s", "\x1b[32mabcd\x1b[0m"},
		{ansi.Green("abcd"), "%8s", "\x1b[32m    abcd\x1b[0m"},
		{ansi.Green("abcd"), "%-8s", "\x1b[32mabcd    \x1b[0m"},
	}

	for _, v := range cases {
		t.Run(v.out, func(t *testing.T) {
			out := fmt.Sprintf(v.format, v.in)
			if out != v.out {
				t.Errorf("want %#v, got %#v", v.out, out)
			}
		})
	}
}
