package wcwidth_test

import (
	"fmt"
	"strings"
	"testing"

	"git.sr.ht/~rj/sgr/wcwidth"
	"gitlab.com/stone.code/catch"
)

func ExampleStringWidth() {
	const line = "Hello, 世界!"

	fmt.Println("01234567899876543210")

	width := wcwidth.StringWidth(line)
	fmt.Printf("%s%s\n", strings.Repeat(" ", (20-width)/2), line)

	// Output:
	// 01234567899876543210
	//     Hello, 世界!
}

func TestRune(t *testing.T) {
	cases := []struct {
		r rune
		w int
	}{
		{'コ', 2},
		{'ン', 2},
		{'ニ', 2},
		{'チ', 2},
		{'ハ', 2},
		{',', 1},
		{' ', 1},
		{'セ', 2},
		{'カ', 2},
		{'イ', 2},
		{'!', 1},
		{'a', 1},
		{'A', 1},
		{'z', 1},
		{'Z', 1},
		{'#', 1},
		{'\u05bf', 0}, // Combining
		{'\u0301', 0}, // Combining acute accent
		{'\u0410', 1}, // Cyrillic Capital Letter A
		{'\u0488', 0}, // Combining Cyrillic Hundred Thousands Sign
		{'\u00ad', 1}, // Soft hyphen
		{0, 0},        // Special case, width of null rune is zero
	}

	for _, v := range cases {
		t.Run(string(v.r), func(t *testing.T) {
			catch.CheckEqual(t, wcwidth.RuneWidth(v.r), v.w)
			t.Logf("codepoint = %x", uint(v.r))
		})
	}
}

func TestString(t *testing.T) {
	cases := []struct {
		s string
		w int
	}{
		{"Hello!", 6},
		{"Hello, 世界!", 12},
		{"ᬓᬨᬮ᭄", 4},
	}

	for _, v := range cases {
		catch.CheckEqual(t, wcwidth.StringWidth(v.s), v.w)
	}
}
