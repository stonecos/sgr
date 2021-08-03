package plot_test

import (
	"fmt"
	"strconv"
	"testing"

	"git.sr.ht/~rj/sgr"
	"git.sr.ht/~rj/sgr/plot"
	"gitlab.com/stone.code/catch"
)

func ExampleHorizontalBar() {
	// A SGR formatter that forces ANSI escape sequences.
	f := sgr.NewFormatterWithANSI()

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

func TestHorizontalBar(t *testing.T) {
	f := sgr.NewFormatterWithANSI()

	cases := []struct {
		format string
		bar    interface{}
		out    string
	}{
		{"%s", plot.HorizontalBar(f, .5, sgr.Green), "\x1b[32;42m     \x1b[0m     "},
		{"%20s", plot.HorizontalBar(f, .5, sgr.Green), "\x1b[32;42m          \x1b[0m          "},
		{"%s", plot.HorizontalBar(f, .5, sgr.Default), "\x1b[7m     \x1b[0m     "},
		{"%s", plot.HorizontalBar(f, 1.5, sgr.Green), "%!(BADVALUE)1.5"},
		{"%s", plot.HorizontalBar(f, -1, sgr.Green), "%!(BADVALUE)-1"},
	}

	for i, v := range cases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			out := fmt.Sprintf(v.format, v.bar)
			catch.CheckEqual(t, out, v.out)
		})
	}
}
