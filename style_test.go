package sgr_test

import (
	"fmt"
	"testing"

	"git.sr.ht/~rj/sgr"
)

func BenchmarkNewStyle_Bold(b *testing.B) {
	f := sgr.NewFormatterWithANSI("")

	for i := 0; i < b.N; i++ {
		_ = f.NewStyle(sgr.Bold)
	}
}

func BenchmarkNewStyle_FG(b *testing.B) {
	f := sgr.NewFormatterWithANSI("")

	for i := 0; i < b.N; i++ {
		_ = f.NewStyle(sgr.FG(sgr.Yellow))
	}
}

func BenchmarkNewStyle(b *testing.B) {
	f := sgr.NewFormatterWithANSI("")

	for i := 0; i < b.N; i++ {
		_ = f.NewStyle(sgr.Bold, sgr.Italic, sgr.FG(sgr.Red), sgr.BG(sgr.Green))
	}
}

func TestNewStyle(t *testing.T) {
	ops := func(ops ...sgr.StyleOption) []sgr.StyleOption {
		return ops
	}

	cases := []struct {
		options []sgr.StyleOption
		out     string
		outMono string
	}{
		{ops(sgr.FG(sgr.Black)), "\x1b[30m", ""},
		{ops(sgr.BG(sgr.Black)), "\x1b[40m", ""},
		{ops(sgr.FG(sgr.Gray)), "\x1b[90m", ""},
		{ops(sgr.BG(sgr.Gray)), "\x1b[100m", ""},
		{ops(sgr.FG(sgr.Black), sgr.BG(sgr.Black)), "\x1b[30;40m", ""},
		{ops(sgr.Dim), "\x1b[2m", "\x1b[2m"},
		{ops(sgr.Italic), "\x1b[3m", "\x1b[3m"},
		{ops(sgr.FG(sgr.Red), sgr.Underline), "\x1b[31;4m", "\x1b[4m"},
		{ops(sgr.Reverse), "\x1b[7m", "\x1b[7m"},
		{ops(sgr.CrossedOut), "\x1b[9m", "\x1b[9m"},
		{ops(sgr.FG8(15)), "\x1b[38;5;15m", ""},
		{ops(sgr.BG8(15)), "\x1b[48;5;15m", ""},
		{ops(sgr.FG8(15), sgr.BG8(16)), "\x1b[38;5;15;48;5;16m", ""},
		{ops(sgr.FG24(192, 193, 194)), "\x1b[38;2;192;193;194m", ""},
		{ops(sgr.BG24(128, 127, 129)), "\x1b[48;2;128;127;129m", ""},
		{ops(sgr.FG8(15), sgr.BG8(16)), "\x1b[38;5;15;48;5;16m", ""},
		{nil, "\x1b[0m", "\x1b[0m"},
	}

	f := sgr.NewFormatterWithANSI("")
	for _, v := range cases {
		t.Run(fmt.Sprintf("%#v", v.options), func(t *testing.T) {
			style := f.NewStyle(v.options...)
			if string(style) != v.out {
				t.Errorf("want %#v, got %#v", v.out, string(style))
			}
		})
	}

	f = sgr.NewFormatterWithANSI("test-m")
	for _, v := range cases {
		t.Run(fmt.Sprintf("%#v-mono", v.options), func(t *testing.T) {
			style := f.NewStyle(v.options...)
			if string(style) != v.outMono {
				t.Errorf("want %#v, got %#v", v.outMono, string(style))
			}
		})
	}

	f = nil
	for _, v := range cases {
		t.Run(fmt.Sprintf("%#v-nil", v.options), func(t *testing.T) {
			style := f.NewStyle(v.options...)
			if string(style) != "" {
				t.Errorf("got %#v", string(style))
			}
		})
	}
}
