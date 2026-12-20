package cmd

import (
	"os"
	"runtime"

	"github.com/mattn/go-isatty"
)

// errNoTerminal is returned when the TUI is asked for (-i, or --preset) but
// there is no terminal to draw it on.
var errNoTerminal = newUsageError("", "-i needs an interactive terminal; drop -i to print the tree")

// checkInteractiveTerminal rejects a TUI run that cannot draw: stdout must be
// a terminal, and keys must come from stdin or, as bubbletea falls back to
// when stdin is redirected, the controlling terminal.
func checkInteractiveTerminal() error {
	if !fileIsTerminal(os.Stdout) {
		return errNoTerminal
	}
	if fileIsTerminal(os.Stdin) || canOpenTerminal() {
		return nil
	}
	return errNoTerminal
}

// fileIsTerminal reports whether f is a terminal. /dev/null is a character
// device but not a terminal, so the mode bits are not enough.
func fileIsTerminal(f *os.File) bool {
	fd := f.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}

// canOpenTerminal reports whether the controlling terminal can be opened,
// the device bubbletea reads keys from when stdin is not a terminal.
func canOpenTerminal() bool {
	name := "/dev/tty"
	if runtime.GOOS == "windows" {
		name = "CONIN$"
	}
	f, err := os.OpenFile(name, os.O_RDWR, 0)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}
