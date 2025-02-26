//go:build !windows

package sgr

import (
	"os"
)

func enableTerminalProcessing(file *os.File) bool {
	return true
}
