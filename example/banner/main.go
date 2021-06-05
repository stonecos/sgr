// Package banner creates the banner image shown in the README.
package main

import (
	"bytes"
	"fmt"
	"os"

	"git.sr.ht/~rj/sgr"
)

func main() {
	f := sgr.NewFormatter()

	italic := sgr.NewStyle(sgr.Italic())
	fmt.Println(f.Bold("sgr:"), "formatters to write ANSI escape sequences")
	fmt.Println("that can", f.Style(italic, "format"), "and",
		colorize(f, "colorize", sgr.Red, sgr.White), "text.")
	fmt.Println()

	printRow(f, "Red", sgr.Red)
	printRow(f, "Green", sgr.Green)
	printRow(f, "Yellow", sgr.Yellow)
	printRow(f, "Blue", sgr.Blue)
	printRow(f, "Magenta", sgr.Magenta)
	printRow(f, "Cyan", sgr.Cyan)
	printRow(f, "White", sgr.White)

	// The conversion with termtosvg requires that everything is flushed
	// before the program ends.
	os.Stdout.Sync()
}

func colorize(f *sgr.Formatter, text string, clr1, clr2 sgr.Color) string {
	out := bytes.NewBuffer(nil)

	c := clr1
	for _, v := range text {
		fmt.Fprintf(out, "%s", f.Style(sgr.NewStyle(sgr.FG(c)), string(v)))
		c++
		if c > clr2 {
			c = clr1
		}
	}

	return out.String()
}

func printRow(f *sgr.Formatter, name string, color sgr.Color) {
	const spaces = "        "

	fg := sgr.NewStyle(sgr.FG(color))
	bg := sgr.NewStyle(sgr.BG(color))
	bold := sgr.NewStyle(sgr.Bold(), sgr.FG(color))

	fmt.Printf("%-8s%s %s\n", f.Style(fg, name), f.Style(bg, spaces), f.Style(bold, name))
}
