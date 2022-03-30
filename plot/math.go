//go:build go1.10
// +build go1.10

package plot

import "math"

func mulRound(width int, fraction float64) int {
	// math.Round introduced in Go v1.10
	return int(math.Round(float64(width) * fraction))
}
