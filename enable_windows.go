package sgr

import (
	"os"

	"golang.org/x/sys/windows"
)

func enableTerminalProcessing(file *os.File) bool {
	// Check if the windows version is high enough that support is
	// available.
	if major, _, build := windows.RtlGetNtVersionNumbers(); major <= 9 || (major == 10 && build < 1511) {
		// errors.New("windows virtual terminal processing only available on Windows 10 TH2 (v1511) or later")
		return false
	}

	// Update the console mode with the necessary flags to support ANSI
	// escape sequences.
	var st uint32
	if err := windows.GetConsoleMode(windows.Handle(file.Fd()), &st); err != nil {
		return false
	}

	st = st | windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	if err := windows.SetConsoleMode(windows.Handle(file.Fd()), st); err != nil {
		return false
	}

	return true
}
