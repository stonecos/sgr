package sgr_test

import (
	"fmt"

	"git.sr.ht/~rj/sgr"
)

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
