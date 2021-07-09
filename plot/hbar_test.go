package plot_test

import (
	"fmt"

	"git.sr.ht/~rj/sgr"
	"git.sr.ht/~rj/sgr/plot"
)

func ExampleHorizontalBar() {
	// A SGR formatter that forces ANSI escape sequences.
	f := sgr.NewFormatterWithANSI("")

	for i := 0; i <= 5; i++ {
		v := float64(i) * 0.2
		fmt.Printf("%#v\n",
			fmt.Sprintf("[%20f] %3.0f%%\n",
				plot.HorizontalBar(f, v, sgr.Green),
				v*100),
		)
	}

	// Output:
	// "[\x1b[32;42m\x1b[0m                    ]   0%\n"
	// "[\x1b[32;42m    \x1b[0m                ]  20%\n"
	// "[\x1b[32;42m        \x1b[0m            ]  40%\n"
	// "[\x1b[32;42m            \x1b[0m        ]  60%\n"
	// "[\x1b[32;42m                \x1b[0m    ]  80%\n"
	// "[\x1b[32;42m                    \x1b[0m] 100%\n"
}

func ExampleHorizontalBar_no_ansi() {
	// A SGR formatter that disables ANSI escape sequences.
	f := (*sgr.Formatter)(nil)

	for i := 0; i <= 5; i++ {
		v := float64(i) * 0.2
		fmt.Printf("[%20f] %3.0f%%\n",
			plot.HorizontalBar(f, v, sgr.Green),
			v*100)
	}

	// Output:
	// [                    ]   0%
	// [####                ]  20%
	// [########            ]  40%
	// [############        ]  60%
	// [################    ]  80%
	// [####################] 100%
}

func ExampleHorizontalBar_bad_value() {
	// A SGR formatter that disables ANSI escape sequences.
	f := (*sgr.Formatter)(nil)

	// Use a value that is not 0 to 1 inclusive.
	// Precondition violation.
	value := 1.5

	fmt.Printf("[%20f] %3.0f%%\n",
		plot.HorizontalBar(f, value, sgr.Green),
		value*100)

	// Output:
	// [%!(BADVALUE)1.5] 150%
}
