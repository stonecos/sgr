package sgr_test

import (
	"fmt"

	"git.sr.ht/~rj/sgr"
)

func ExamplePaletteColor_RGBA() {
	const color = sgr.PaletteColor(21 /* bright blue*/)

	// PaletteColor implements the color.Color interface.
	r, g, b, a := color.RGBA()
	fmt.Printf("%04x %04x %04x %04x\n", r, g, b, a)

	// Output:
	// 0000 0000 ffff ffff
}
