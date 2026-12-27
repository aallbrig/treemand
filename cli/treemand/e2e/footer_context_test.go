//go:build !windows

package e2e

import (
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"
)

// On an 80x24 terminal the footer names the keys of the current context
// (#405): pick, expand and flags on a command row, and copy/run once a
// command is assembled.
func TestInteractive_footerFollowsTheContext(t *testing.T) {
	s := startSized(t, &pty.Winsize{Rows: 24, Cols: 80}, darkBackground, nil, "-i", "--no-cache", "fakesibling")
	s.waitFor("Enter:pick  f:flags", 15*time.Second)
	s.waitFor("←→:expand", 5*time.Second)
	if strings.Contains(s.screen(), "Ctrl+E:exec") {
		t.Errorf("the footer offers to run a command before one is assembled:\n%s", s.screen())
	}

	s.send("\r") // assembles `fakesibling commit`
	s.waitFor("set: fakesibling commit", 5*time.Second)
	s.send("\x1b[B") // the one-shot message goes with the next key
	s.waitFor("f:flags  Ctrl+E:exec", 5*time.Second)
	s.waitFor("?:keys  q:quit", 5*time.Second)

	s.send("q")
	if code := s.exitCode(10 * time.Second); code != 0 {
		t.Errorf("exit code %d after q, want 0", code)
	}
}
