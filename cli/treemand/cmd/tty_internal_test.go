package cmd

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

// pipeStdout points os.Stdout at a pipe for the test, as `| cat` does.
func pipeStdout(t *testing.T) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	saved := os.Stdout
	os.Stdout = w
	t.Cleanup(func() {
		os.Stdout = saved
		_ = w.Close()
		_ = r.Close()
	})
}

func TestInteractive_pipedStdoutIsAUsageErrorBeforeProbing(t *testing.T) {
	pipeStdout(t)
	c := NewRootCmd()
	c.SetArgs([]string{"-i", "nosuchtool-387"})
	err := c.Execute()
	if ExitCodeFor(err) != ExitUsage {
		t.Fatalf("err = %v (exit %d), want a usage error", err, ExitCodeFor(err))
	}
	// The terminal check comes before the CLI lookup: no "not found" error.
	if got := FormatError(err); !strings.Contains(got, "-i needs an interactive terminal; drop -i to print the tree") {
		t.Errorf("error = %q", got)
	}
}

func TestFileIsTerminal_devNullIsNot(t *testing.T) {
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if fileIsTerminal(f) {
		t.Errorf("%s reported as a terminal", os.DevNull)
	}
}

func TestCanOpenTerminal_matchesTheDevice(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the console device is CONIN$ on Windows")
	}
	name := "/dev/tty"
	if f, err := os.OpenFile(name, os.O_RDWR, 0); err == nil {
		_ = f.Close()
		if !canOpenTerminal() {
			t.Errorf("canOpenTerminal() = false, but %s opens", name)
		}
		return
	}
	if canOpenTerminal() {
		t.Errorf("canOpenTerminal() = true, but %s does not open", name)
	}
}
