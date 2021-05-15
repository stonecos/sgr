package sgr_test

import (
	"fmt"

	"git.sr.ht/~rj/sgr"
)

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
	// Found %!d(bold string=42) items.
}

func ExampleStyle() {
	s := sgr.NewStyle(sgr.Bold(), sgr.FG(sgr.Green), sgr.BG(sgr.Yellow))

	// In this case, stdout does not support ANSI escape sequences
	f := sgr.NewFormatter()
	fmt.Printf("%#v\n",
		fmt.Sprintf("Hello, %s!\n", f.Style(s, "world")))

	// Force the use of ANSI escape sequences
	f = sgr.NewFormatterWithANSI()
	fmt.Printf("%#v\n",
		fmt.Sprintf("Hello, %s!\n", f.Style(s, "world")))

	// Output:
	// "Hello, world!\n"
	// "Hello, \x1b[1;32;43mworld\x1b[0m!\n"
}
