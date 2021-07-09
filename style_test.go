package sgr_test

import (
	"fmt"
	"testing"

	"git.sr.ht/~rj/sgr"
)

func BenchmarkNewStyle_Bold(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = sgr.NewStyle(sgr.Bold())
	}
}

func BenchmarkNewStyle_FG(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = sgr.NewStyle(sgr.FG(sgr.Yellow))
	}
}

func BenchmarkNewStyle(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = sgr.NewStyle(sgr.Bold(), sgr.Italic(), sgr.FG(sgr.Red), sgr.BG(sgr.Green))
	}
}

func TestNewStyle(t *testing.T) {
	ops := func(ops ...sgr.StyleOption) []sgr.StyleOption {
		return ops
	}

	cases := []struct {
		options []sgr.StyleOption
		out     string
	}{
		{ops(sgr.FG(sgr.Black)), "\x1b[30m"},
		{ops(sgr.BG(sgr.Black)), "\x1b[40m"},
		{ops(sgr.FG(sgr.Gray)), "\x1b[90m"},
		{ops(sgr.BG(sgr.Gray)), "\x1b[100m"},
		{ops(sgr.FG(sgr.Black), sgr.BG(sgr.Black)), "\x1b[30;40m"},
		{ops(sgr.Dim()), "\x1b[2m"},
		{ops(sgr.Italic()), "\x1b[3m"},
		{ops(sgr.FG(sgr.Red), sgr.Underline()), "\x1b[31;4m"},
		{ops(sgr.Reverse()), "\x1b[7m"},
		{ops(sgr.CrossedOut()), "\x1b[9m"},
	}

	for _, v := range cases {
		t.Run(fmt.Sprintf("%#v", v.out), func(t *testing.T) {
			style := sgr.NewStyle(v.options...)
			if string(style) != v.out {
				t.Errorf("want %#v, got %#v", v.out, string(style))
			}
		})
	}
}
