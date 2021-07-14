package palette_test

import (
	"image/color"
	"testing"
	"testing/quick"

	"git.sr.ht/~rj/sgr/internal/palette"
)

func TestRGB_RGBA(t *testing.T) {
	f := func(r, g, b uint8) bool {
		r1, g1, b1, a1 := palette.RGB{r, g, b}.RGBA()
		r2, g2, b2, a2 := color.RGBA{r, g, b, 0xff}.RGBA()

		return r1 == r2 && g1 == g2 && b1 == b2 && a1 == a2
	}
	if err := quick.Check(f, nil); err != nil {
		t.Error(err)
	}
}
