//go:build !go1.10
// +build !go1.10

package plot

func mulRound(width int, fraction float64) int {
	return int(float64(width)*fraction + 0.5)
}
