package termimage

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"io"
	"os"

	"git.sr.ht/~rj/sgr"
	"golang.org/x/term"
)

var (
	ErrWidthTooSmall = errors.New("terminal width is too small for image")
)

func DrawImage(w io.Writer, f *sgr.Formatter, src image.Image) error {
	// Check width of image against width of the terminal
	width := getSize(w)

	if src.Bounds().Dx() > width {
		return ErrWidthTooSmall
	}

	// Fallback to ASCII art if the terminal support does not have any
	// color depth.
	if f == nil || f.ColorDepth() <= 1 {
		if gray, ok := src.(*image.Gray); ok {
			return drawASCII(w, gray.Pix, gray.Stride, gray.Rect)
		}
		if alpha, ok := src.(*image.Alpha); ok {
			return drawASCII(w, alpha.Pix, alpha.Stride, alpha.Rect)
		}

		gray := image.NewGray(src.Bounds())
		draw.Draw(gray, gray.Rect, src, gray.Rect.Min, draw.Src)
		return drawASCII(w, gray.Pix, gray.Stride, gray.Rect)
	}

	// No optimization on the image format.  Use the interface heavy (slow) API,
	// as the images are not likely to be very large.

	buf := &bytes.Buffer{}

	rect := src.Bounds()
	for y := rect.Min.Y; y < rect.Max.Y; y += 2 {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			r, g, b, _ := src.At(x, y).RGBA()

			if y < rect.Max.Y-1 {
				r2, g2, b2, _ := src.At(x, y+1).RGBA()
				buf.Write(f.NewStyle(
					sgr.FG24(uint8(r>>8), uint8(g>>8), uint8(b>>8)),
					sgr.BG24(uint8(r2>>8), uint8(g2>>8), uint8(b2>>8)),
				))
				buf.WriteString("\u2580")
			} else {
				buf.Write(f.NewStyle(
					sgr.FG24(uint8(r>>8), uint8(g>>8), uint8(b>>8)),
					sgr.BG(sgr.Default),
				))
				buf.WriteString("\u2580")
			}
		}

		// Reset formatting and terminate the line.
		buf.WriteString("\x1b[0m\n")
	}

	_, err := buf.WriteTo(w)

	return err
}

func drawASCII(w io.Writer, pix []byte, stride int, rect image.Rectangle) error {
	const asciiArt = ".++#"

	width, height := rect.Dx(), rect.Dy()
	buf := make([]byte, 0, height*(width+1))

	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			pixoffset := (y-rect.Min.Y)*stride + (x-rect.Min.X)*1
			a := pix[pixoffset]
			buf = append(buf, asciiArt[a>>6])
		}
		buf = append(buf, '\n')
	}

	_, err := w.Write(buf)

	return err
}

func drawImageGray(w io.Writer, src *image.Gray) error {
	const asciiArt = ".++#"

	width, height := src.Rect.Dx(), src.Rect.Dy()
	buf := make([]byte, 0, height*(width+1))

	for y := src.Rect.Min.Y; y < src.Rect.Max.Y; y++ {
		for x := src.Rect.Min.X; x < src.Rect.Max.X; x++ {
			a := src.GrayAt(x, y).Y
			buf = append(buf, asciiArt[a>>6])
		}
		buf = append(buf, '\n')
	}

	_, err := w.Write(buf)

	return err
}

func getSize(w io.Writer) int {
	const defaultWidth = 255

	if file, ok := w.(*os.File); ok {
		width, _, err := term.GetSize(int(file.Fd()))
		if err != nil {
			return defaultWidth
		}

		return width
	}

	return defaultWidth
}
