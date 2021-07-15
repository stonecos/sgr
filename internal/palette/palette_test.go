package palette_test

import (
	"fmt"
	"testing"

	"git.sr.ht/~rj/sgr/internal/palette"
	"gitlab.com/stone.code/catch"
)

func TestFindPaletteColor(t *testing.T) {
	cases := []struct {
		r, g, b uint8
		out     int
	}{
		{0, 0, 0, 16},
		{255, 255, 255, 231},
		{0, 0, 255 / 5, 17},
		{255 / 5, 0, 0, 16 + 36},
		{0, 255 / 5, 0, 16 + 6},
		{11, 11, 11, 233},
	}

	for _, v := range cases {
		t.Run(fmt.Sprintf("%#v", v), func(t *testing.T) {
			ndx := palette.FindPaletteColor(v.r, v.g, v.b)
			catch.CheckEqual(t, ndx, v.out)
		})
	}
}
