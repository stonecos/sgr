package plot_test

import (
	"fmt"
	"strconv"
	"testing"

	"git.sr.ht/~rj/sgr"
	"git.sr.ht/~rj/sgr/plot"
	"gitlab.com/stone.code/catch"
)

func ExampleProgressBar() {
	// A SGR formatter that forces ANSI escape sequences.
	f := sgr.NewFormatterWithANSI()

	// Restrict characters to ASCII for this test.
	plot.OverrideHaveUTF8(false)

	// Show progress bars of increasing length.
	for i := 0; i <= 5; i++ {
		v := float64(i) * 0.2
		fmt.Printf("%#v\n",
			fmt.Sprintf("[%20f] %3.0f%%",
				plot.ProgressBar(f, v, sgr.Green, sgr.Default),
				v*100),
		)
	}

	// Output:
	// "[\x1b[32;49m                    \x1b[0m]   0%"
	// "[\x1b[32;49m===>                \x1b[0m]  20%"
	// "[\x1b[32;49m=======>            \x1b[0m]  40%"
	// "[\x1b[32;49m===========>        \x1b[0m]  60%"
	// "[\x1b[32;49m===============>    \x1b[0m]  80%"
	// "[\x1b[32;49m===================>\x1b[0m] 100%"
}

func ExampleProgressBar_no_ansi() {
	// A SGR formatter that disables ANSI escape sequences.
	f := (*sgr.Formatter)(nil)

	// Show progress bars of increasing length.
	for i := 0; i <= 5; i++ {
		v := float64(i) * 0.2
		fmt.Printf("[%20f] %3.0f%%\n",
			plot.ProgressBar(f, v, sgr.Green, sgr.Default),
			v*100)
	}

	// Output:
	// [                    ]   0%
	// [===>                ]  20%
	// [=======>            ]  40%
	// [===========>        ]  60%
	// [===============>    ]  80%
	// [===================>] 100%
}

func TestProgressBar(t *testing.T) {
	f := sgr.NewFormatterWithANSI()

	cases := []struct {
		format   string
		haveUTF8 bool
		bar      interface{}
		out      string
	}{
		{"%s", false, plot.ProgressBar(f, .5, sgr.Green, sgr.Default), "\x1b[32;49m====>     \x1b[0m"},
		{"%20s", false, plot.ProgressBar(f, .5, sgr.Green, sgr.Default), "\x1b[32;49m=========>          \x1b[0m"},
		{"%s", false, plot.ProgressBar(f, 1.5, sgr.Green, sgr.Default), "%!(BADVALUE)1.5"},
		{"%s", false, plot.ProgressBar(f, -1, sgr.Green, sgr.Default), "%!(BADVALUE)-1"},
		{"%s", true, plot.ProgressBar(f, .5, sgr.Green, sgr.Default), "\x1b[32;49m≡≡≡≡▶     \x1b[0m"},
	}

	for i, v := range cases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			plot.OverrideHaveUTF8(v.haveUTF8)
			out := fmt.Sprintf(v.format, v.bar)
			catch.CheckEqual(t, out, v.out)
		})
	}
}
