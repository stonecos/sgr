package sgr

// Color is one of the original basic colors provided by the original ANSI
// standard.
type Color uint8

const (
	Black Color = iota
	Red
	Green
	Yellow
	Blue
	Magenta
	Cyan
	White
	Default Color = 9
)
