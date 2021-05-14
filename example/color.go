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

	for i := sgr.Black; i <= sgr.White; i++ {
		for j := sgr.Black; j <= sgr.White; j++ {
			style := sgr.NewStyle(sgr.FG(i), sgr.BG(j))

			fmt.Printf("%s", f.Style(style, "XX"))
		}
		fmt.Printf("\n")
	}
}
