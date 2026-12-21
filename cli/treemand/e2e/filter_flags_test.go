//go:build !windows

package e2e

import (
	"strings"
	"testing"
	"time"
)

// Filtering to a command, expanding it, clearing the filter and pressing f
// reaches the flag picker on that command (#397): an expanded match shows
// its flags, and clearing the filter keeps the cursor on it.
func TestInteractive_filterExpandClearThenFlags(t *testing.T) {
	s := startInteractive(t, "-i", "--no-cache", "fakecobra")
	s.waitFor("deploy", 15*time.Second)
	if strings.Contains(s.screen(), "Flags (1)") {
		t.Fatalf("deploy's flags show before it is expanded; screen:\n%s", s.screen())
	}

	s.send("/")
	s.waitFor("Esc:clear", 5*time.Second)
	s.send("deploy\r")
	s.stepDownUntil("fakecobra deploy", 3)

	s.send("\x1b[C") // Right expands the match: its Flags section shows
	s.waitFor("Flags (1)", 5*time.Second)

	s.send("/")
	time.Sleep(200 * time.Millisecond)
	s.send("\x1b") // Esc clears the filter
	time.Sleep(300 * time.Millisecond)

	mark := len(s.screen())
	s.send("f")
	s.waitFor("Add Flag", 5*time.Second)
	time.Sleep(200 * time.Millisecond)
	picker := s.screen()[mark:]
	if !strings.Contains(picker, "help for deploy") {
		t.Fatalf("f did not open deploy's flag picker; output after f:\n%s", picker)
	}
}
