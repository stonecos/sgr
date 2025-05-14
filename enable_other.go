//go:build !windows

package sgr

import (
	"os"
)

func enableTerminalProcessing(*os.File) bool {
	return true
}
