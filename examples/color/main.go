// Package color shows all of the foreground and background color options.
package main

import (
	"fmt"

	"git.sr.ht/~rj/sgr"
)

func main() {
	f := sgr.NewFormatter()

	fmt.Printf("Terminal color depth: %d\n", f.ColorDepth())

	// Show-off 4-bit colors
	fmt.Printf("\n4-bit colors:\n")
	for i := sgr.Black; i <= sgr.White; i++ {
		style := f.NewStyle(sgr.FG(i), sgr.BG(i))
		fmt.Printf("%s", f.Style(style, "XXXX"))
	}
	for i := sgr.Gray; i <= sgr.BrightWhite; i++ {
		style := f.NewStyle(sgr.FG(i), sgr.BG(i))
		fmt.Printf("%s", f.Style(style, "XXXX"))
	}
	fmt.Println()

	if f.ColorDepth() >= 8 {
		fmt.Printf("\n8-bit colors:\n")
		for i := sgr.PaletteColor(0); i < 16; i++ {
			style := f.NewStyle(sgr.FG8(i), sgr.BG8(i))
			fmt.Printf("%s", f.Style(style, "XXXX"))
		}
		fmt.Println()
		for i := sgr.PaletteColor(16); i < 232; i = i + 36 {
			for j := i; j < i+36; j++ {
				style := f.NewStyle(sgr.FG8(j), sgr.BG8(j))
				fmt.Printf("%s", f.Style(style, "XX"))
			}
			fmt.Println()
		}
		for i := 232; i < 0x100; i++ {
			j := sgr.PaletteColor(i)
			style := f.NewStyle(sgr.FG8(j), sgr.BG8(j))
			fmt.Printf("%s", f.Style(style, "XX"))
		}
		fmt.Println()
	}

	if f.ColorDepth() >= 24 {
		fmt.Printf("\n24-bit colors:\n")
		for i := sgr.PaletteColor(0); i < 16; i++ {
			r, g, b, _ := i.RGBA()
			style := f.NewStyle(
				sgr.FG24(uint8(r>>8), uint8(g>>8), uint8(b>>8)),
				sgr.BG24(uint8(r>>8), uint8(g>>8), uint8(b>>8)),
			)
			fmt.Printf("%s", f.Style(style, "XXXX"))
		}
		fmt.Println()
		for i := sgr.PaletteColor(16); i < 232; i = i + 36 {
			for j := i; j < i+36; j++ {
				r, g, b, _ := j.RGBA()
				style := f.NewStyle(
					sgr.FG24(uint8(r>>8), uint8(g>>8), uint8(b>>8)),
					sgr.BG24(uint8(r>>8), uint8(g>>8), uint8(b>>8)),
				)
				fmt.Printf("%s", f.Style(style, "XX"))
			}
			fmt.Println()
		}
		for i := 232; i < 0x100; i++ {
			j := sgr.PaletteColor(i)
			r, g, b, _ := j.RGBA()
			style := f.NewStyle(
				sgr.FG24(uint8(r>>8), uint8(g>>8), uint8(b>>8)),
				sgr.BG24(uint8(r>>8), uint8(g>>8), uint8(b>>8)),
			)
			fmt.Printf("%s", f.Style(style, "XX"))
		}
		fmt.Println()
	}
}
