// Command shim is the Windows launcher for a fake CLI: name.exe runs the
// shell script name.sh beside it. See package fakecli.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// sh is the shell's path, set when the shim is built.
var sh = "sh"

func main() {
	code, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "fakecli shim:", err)
	}
	os.Exit(code)
}

func run() (int, error) {
	if err := dieTogether(); err != nil {
		return 125, err
	}
	exe, err := os.Executable()
	if err != nil {
		return 125, err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return 125, err
	}
	script := strings.TrimSuffix(exe, filepath.Ext(exe)) + ".sh"
	cmd := exec.Command(sh, append([]string{script}, os.Args[1:]...)...) //nolint:gosec // a test's own script
	// The script's cat, printf and sleep live beside sh, whatever PATH the
	// test set.
	cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(sh)+string(os.PathListSeparator)+os.Getenv("PATH"))
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err = cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), nil
	}
	if err != nil {
		return 125, err
	}
	return 0, nil
}
