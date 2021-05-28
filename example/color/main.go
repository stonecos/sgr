// Package color shows all of the foreground and background color options.
package main

import (
	"fmt"

	"git.sr.ht/~rj/sgr"
)

func main() {
	f := sgr.NewFormatter()

	for i := sgr.Black; i <= sgr.White; i++ {
		printRow(f, i)
	}
	for i := sgr.Gray; i <= sgr.BrightWhite; i++ {
		printRow(f, i)
	}
}

func printRow(f *sgr.Formatter, bg sgr.Color) {
	for i := sgr.Black; i <= sgr.White; i++ {
		style := sgr.NewStyle(sgr.FG(i), sgr.BG(bg))

		fmt.Printf("%s", f.Style(style, "XX"))
	}
	for i := sgr.Gray; i <= sgr.BrightWhite; i++ {
		style := sgr.NewStyle(sgr.FG(i), sgr.BG(bg))

		fmt.Printf("%s", f.Style(style, "XX"))
	}
	fmt.Printf("\n")
}
