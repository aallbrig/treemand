//go:build !windows

package e2e

import (
	"testing"
	"time"

	"github.com/creack/pty"
)

// The TUI opens with the first-level commands listed and the first one
// selected, before any key, on an 80x24 terminal (#402).
func TestInteractive_opensOnFirstLevel(t *testing.T) {
	s := startSized(t, &pty.Winsize{Rows: 24, Cols: 80}, darkBackground, nil, "-i", "--no-cache", "fakewide")

	s.waitFor("▼ fakewide", 15*time.Second)
	s.waitFor("Subcommands (30)", 5*time.Second)
	s.waitFor("fakewide c01", 5*time.Second) // the status bar names the selection
	for _, name := range []string{"c02", "c07", "c16"} {
		s.waitFor(name+" ", 5*time.Second)
	}

	// Its help fills in without a key once background discovery reaches it.
	s.waitFor("help for c01", 10*time.Second)
	s.send("q")
	if code := s.exitCode(10 * time.Second); code != 0 {
		t.Errorf("exit code %d after q, want 0", code)
	}
}
