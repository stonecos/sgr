package sgr_test

import (
	"fmt"
	"strings"
	"testing"
	"testing/quick"

	"git.sr.ht/~rj/sgr"
	"gitlab.com/stone.code/catch"
)

func BenchmarkNewStyle_Bold(b *testing.B) {
	f := sgr.NewFormatterWithANSI()

	for i := 0; i < b.N; i++ {
		_ = f.NewStyle(sgr.Bold)
	}
}

func BenchmarkNewStyle_FG(b *testing.B) {
	f := sgr.NewFormatterWithANSI()

	for i := 0; i < b.N; i++ {
		_ = f.NewStyle(sgr.FG(sgr.Yellow))
	}
}

func BenchmarkNewStyle(b *testing.B) {
	f := sgr.NewFormatterWithANSI()

	for i := 0; i < b.N; i++ {
		_ = f.NewStyle(sgr.Bold, sgr.Italic, sgr.FG(sgr.Red), sgr.BG(sgr.Green))
	}
}

func TestNewStyle(t *testing.T) {
	ops := func(ops ...sgr.StyleOption) []sgr.StyleOption {
		return ops
	}

	cases := []struct {
		options  []sgr.StyleOption
		outMono  string
		out4bit  string
		out8bit  string
		out24bit string
	}{
		{ops(sgr.FG(sgr.Black)), "", "\x1b[30m", "", ""},
		{ops(sgr.BG(sgr.Black)), "", "\x1b[40m", "", ""},
		{ops(sgr.FG(sgr.Gray)), "", "\x1b[90m", "", ""},
		{ops(sgr.BG(sgr.Gray)), "", "\x1b[100m", "", ""},
		{ops(sgr.FG(sgr.Black), sgr.BG(sgr.Black)), "", "\x1b[30;40m", "", ""},
		{ops(sgr.Dim), "\x1b[2m", "\x1b[2m", "", ""},
		{ops(sgr.Italic), "\x1b[3m", "\x1b[3m", "", ""},
		{ops(sgr.FG(sgr.Red), sgr.Underline), "\x1b[4m", "\x1b[31;4m", "", ""},
		{ops(sgr.Reverse), "\x1b[7m", "\x1b[7m", "", ""},
		{ops(sgr.CrossedOut), "\x1b[9m", "\x1b[9m", "", ""},
		{ops(sgr.FG8(15)), "", "\x1b[97m", "\x1b[38;5;15m", ""},
		{ops(sgr.FG8(255)), "", "\x1b[97m", "\x1b[38;5;255m", ""},
		{ops(sgr.BG8(15)), "", "\x1b[107m", "\x1b[48;5;15m", ""},
		{ops(sgr.BG8(255)), "", "\x1b[107m", "\x1b[48;5;255m", ""},
		{ops(sgr.FG8(15), sgr.BG8(14)), "", "\x1b[97;106m", "\x1b[38;5;15;48;5;14m", ""},
		{ops(sgr.FG24(192, 193, 194)), "", "\x1b[37m", "\x1b[38;5;250m", "\x1b[38;2;192;193;194m"},
		{ops(sgr.BG24(128, 127, 129)), "", "\x1b[100m", "\x1b[48;5;244m", "\x1b[48;2;128;127;129m"},
		{ops(sgr.FG24(1, 9, 10)), "", "\x1b[30m", "\x1b[38;5;232m", "\x1b[38;2;1;9;10m"},
		{nil, "\x1b[0m", "\x1b[0m", "", ""},
	}

	// Fill in defaults.
	for i := range cases {
		if cases[i].out8bit == "" {
			cases[i].out8bit = cases[i].out4bit
		}
		if cases[i].out24bit == "" {
			cases[i].out24bit = cases[i].out8bit
		}
	}

	t.Run("mono", func(t *testing.T) {
		f := sgr.NewFormatterForTerm("test-m")
		catch.RequireEqual(t, f.ColorDepth(), 1)
		for _, v := range cases {
			t.Run(fmt.Sprintf("%v", v.options), func(t *testing.T) {
				style := f.NewStyle(cloneStyleOptions(v.options)...)
				catch.CheckEqual(t, string(style), v.outMono)
			})
		}

		// Property testing skipped for mono formatter.  If all of the options are
		// to set colors, then the formatter may return empty slice.
	})

	t.Run("4bit", func(t *testing.T) {
		f := sgr.NewFormatterForTerm("test")
		catch.RequireEqual(t, f.ColorDepth(), 4)
		for _, v := range cases {
			t.Run(fmt.Sprintf("%v", v.options), func(t *testing.T) {
				style := f.NewStyle(cloneStyleOptions(v.options)...)
				catch.CheckEqual(t, string(style), v.out4bit)
			})
		}
		t.Run("Property", func(t *testing.T) {
			testNewStyleProperty(t, f)
		})
	})

	t.Run("8bit", func(t *testing.T) {
		f := sgr.NewFormatterForTerm("test-256color")
		catch.RequireEqual(t, f.ColorDepth(), 8)
		for _, v := range cases {
			t.Run(fmt.Sprintf("%v-8bit", v.options), func(t *testing.T) {
				style := f.NewStyle(cloneStyleOptions(v.options)...)
				catch.CheckEqual(t, string(style), v.out8bit)
			})
		}
		t.Run("Property", func(t *testing.T) {
			testNewStyleProperty(t, f)
		})
	})

	t.Run("24bit", func(t *testing.T) {
		f := sgr.NewFormatterForTerm("test-truecolor")
		catch.RequireEqual(t, f.ColorDepth(), 24)
		for _, v := range cases {
			t.Run(fmt.Sprintf("%v", v.options), func(t *testing.T) {
				style := f.NewStyle(cloneStyleOptions(v.options)...)
				catch.CheckEqual(t, string(style), v.out24bit)
			})
		}
		t.Run("Property", func(t *testing.T) {
			testNewStyleProperty(t, f)
		})
	})

	t.Run("<nil>", func(t *testing.T) {
		f := (*sgr.Formatter)(nil)
		catch.RequireEqual(t, f.ColorDepth(), 0)
		for _, v := range cases {
			t.Run(fmt.Sprintf("%v", v.options), func(t *testing.T) {
				style := f.NewStyle(cloneStyleOptions(v.options)...)
				catch.CheckEqual(t, string(style), "")
			})
		}
	})
}

func cloneStyleOptions(ops []sgr.StyleOption) []sgr.StyleOption {
	return append([]sgr.StyleOption(nil), ops...)
}

func testNewStyleProperty(t *testing.T, formatter *sgr.Formatter) {
	f := func(x []sgr.StyleOption) bool {
		y := formatter.NewStyle(cloneStyleOptions(x)...)
		pass := len(y) > 0 && strings.HasPrefix(string(y), "\x1b[") &&
			strings.HasSuffix(string(y), "m")
		if !pass {
			t.Logf("%v -> %#v", x, string(y))
		}
		return pass
	}
	if err := quick.Check(f, nil); err != nil {
		t.Error(err)
	}
}
