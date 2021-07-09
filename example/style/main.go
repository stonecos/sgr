// Package style shows the types of text formatting that are possible.
package main

import (
	"fmt"

	"git.sr.ht/~rj/sgr"
)

func main() {
	f := sgr.NewFormatter()

	fmt.Printf("--> %20s <--\n", f.Style(
		f.NewStyle(sgr.Bold(), sgr.FG(sgr.Red)),
		"Hello, world!"))
	fmt.Printf("--> %20s <--\n", f.Style(
		f.NewStyle(sgr.Dim(), sgr.FG(sgr.Red)),
		"Hello, world!"))
	fmt.Printf("--> %20s <--\n", f.Style(
		f.NewStyle(sgr.Italic()),
		"Hello, world!"))
	fmt.Printf("--> %20s <--\n", f.Style(
		f.NewStyle(sgr.Underline()),
		"Hello, world!"))
	fmt.Printf("--> %20s <--\n", f.Style(
		f.NewStyle(sgr.Blink()),
		"Hello, world!"))
	fmt.Printf("--> %20s <--\n", f.Style(
		f.NewStyle(sgr.CrossedOut()),
		"Hello, world!"))
	fmt.Printf("--> %20s <--\n", f.Style(
		f.NewStyle(sgr.Reverse()),
		"Hello, world!"))

	fmt.Printf("I'm %s.\nI'm %s.\nI'm %s.\n",
		f.Style(f.NewStyle(sgr.FG(sgr.Red)), "red"),
		f.Style(f.NewStyle(sgr.FG(sgr.Green)), "green"),
		f.Style(f.NewStyle(sgr.FG(sgr.Red), sgr.BG(sgr.Green)), "both"),
	)
}
