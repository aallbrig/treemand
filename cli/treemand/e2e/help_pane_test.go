//go:build !windows

package e2e

import (
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"
)

// On an 80x24 terminal the help pane shows the parsed flags once, without the
// raw man page behind them; m shows the page, less its header and footer
// lines (#408).
func TestInteractive_helpPaneHidesRawHelpUntilAsked(t *testing.T) {
	s := startSized(t, &pty.Winsize{Rows: 24, Cols: 80}, darkBackground, nil, "-i", "--no-cache", "fakeman")
	s.waitFor("First parent only", 15*time.Second)
	s.waitFor("Raw help hidden (m shows it)", 5*time.Second)
	if got := s.screen(); strings.Contains(got, "prose of the manual") {
		t.Errorf("the raw man page shows by default:\n%s", got)
	}

	s.send("m")
	s.waitFor("Raw help (m hides it):", 5*time.Second)
	s.waitFor("lines ", 5*time.Second)
	s.send("\t")
	s.waitFor("m:raw", 5*time.Second)
	s.send("G")
	s.waitFor("The prose of the manual.", 5*time.Second)
	if got := s.screen(); strings.Contains(got, "FAKEMAN-BISECT(1)") {
		t.Errorf("a man page header or footer line is in the pane:\n%s", got)
	}

	s.send("q")
	if code := s.exitCode(10 * time.Second); code != 0 {
		t.Errorf("exit code %d after q, want 0", code)
	}
}
