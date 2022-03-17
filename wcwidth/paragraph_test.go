package wcwidth_test

import (
	"fmt"
	"testing"

	"git.sr.ht/~rj/sgr/wcwidth"
)

const (
	lorem = `Lorem ipsum dolor sit amet, consectetur adipiscing elit. Integer feugiat scelerisque est non feugiat. Donec at ligula tristique neque dignissim pellentesque sit amet dictum magna. Phasellus dictum cursus quam, sit amet iaculis magna mollis vitae. Sed libero justo, tempus vitae ullamcorper et, aliquam sit amet augue. Vivamus erat libero, tincidunt tincidunt est et, pellentesque semper lacus. Donec elementum non odio.` //nolint:lll
)

func ExampleParagraphLineBreak() {
	const width = 60 /* columns */

	line, _, rest := wcwidth.ParagraphLineBreak(width, lorem)
	fmt.Println(line)
	for rest != "" {
		line, _, rest = wcwidth.ParagraphLineBreak(width, rest)
		fmt.Println(line)
	}

	// Output:
	// Lorem ipsum dolor sit amet, consectetur adipiscing elit.
	// Integer feugiat scelerisque est non feugiat. Donec at ligula
	// tristique neque dignissim pellentesque sit amet dictum
	// magna. Phasellus dictum cursus quam, sit amet iaculis magna
	// mollis vitae. Sed libero justo, tempus vitae ullamcorper et,
	// aliquam sit amet augue. Vivamus erat libero, tincidunt
	// tincidunt est et, pellentesque semper lacus. Donec elementum
	// non odio.
}

func TestParagraphLineBreak(t *testing.T) {
	cases := []struct {
		text  string
		width int
		line  string
		rest  string
	}{
		{"This is a test!", 80, "This is a test!", ""},
		{"This is a test!", 10, "This is a", "test!"},
		{"This is a test!", 9, "This is a", "test!"},
		{"This is a test!", 8, "This is", "a test!"},
		{"This is a test!", 7, "This is", "a test!"},
		{"This is a test!", 6, "This", "is a test!"},
		{"This is a test!", 5, "This", "is a test!"},
		{"Hello, 世界!", 80, "Hello, 世界!", ""},
		{"Hello, 世界!", 8, "Hello,", "世界!"},
		{"Hello, 世界!", 7, "Hello,", "世界!"},
		{"Hello, 世界!", 6, "Hello,", "世界!"},
		{"世 界", 6, "世 界", ""},
		{"世 界", 5, "世 界", ""},
		{"世 界", 4, "世", "界"},
		{"supercalifragilisticexpialidocious", 10, "supercalifragilisticexpialidocious", ""},
	}

	for i, v := range cases {
		line, width, rest := wcwidth.ParagraphLineBreak(v.width, v.text)
		if line != v.line {
			t.Errorf("Case %d: want %#v, got %#v", i, v.line, line)
			t.Logf("\twidth = %d", width)
		}
		if rest != v.rest {
			t.Errorf("Case %d: want %#v, got %#v", i, v.rest, rest)
		}
	}
}
