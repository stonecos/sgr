package pad_test

import (
	"bytes"
	"testing"

	"git.sr.ht/~rj/sgr/internal/pad"
)

func TestWriteSpaces(t *testing.T) {
	for i := 0; i < 0x100; i++ {
		buf := bytes.NewBuffer(nil)

		pad.WriteSpaces(buf, i)

		if got := buf.Len(); got != i {
			t.Errorf("bad length:  want %d, got %d", i, got)
		}

		for _, v := range buf.Bytes() {
			if v != ' ' {
				t.Errorf("bad byte:  want spaces, got %#v", buf.Bytes())
			}
		}
	}
}
