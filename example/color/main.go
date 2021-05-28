package main

import (
	"fmt"

	"git.sr.ht/~rj/sgr"
)

func main() {
	f := sgr.NewFormatter()

	fmt.Printf("--> %20s <--\n", f.Style(
		sgr.NewStyle(sgr.Bold(), sgr.FG(sgr.Red)),
		"Hello, world!"))
	fmt.Printf("--> %20s <--\n", f.Style(
		sgr.NewStyle(sgr.Dim(), sgr.FG(sgr.Red)),
		"Hello, world!"))
	fmt.Printf("--> %20s <--\n", f.Style(
		sgr.NewStyle(sgr.FG(sgr.Red), sgr.BG(sgr.White)),
		"Hello, world!"))

	fmt.Printf("--> %20s <--\n", f.Style(
		sgr.NewStyle(sgr.Italic()),
		"Hello, world!"))
	fmt.Printf("--> %20s <--\n", f.Style(
		sgr.NewStyle(sgr.Underline()),
		"Hello, world!"))
	fmt.Printf("--> %20s <--\n", f.Style(
		sgr.NewStyle(sgr.Blink()),
		"Hello, world!"))
	fmt.Printf("--> %20s <--\n", f.Style(
		sgr.NewStyle(sgr.CrossedOut()),
		"Hello, world!"))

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
