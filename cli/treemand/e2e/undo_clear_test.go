//go:build !windows

package e2e

import (
	"strings"
	"testing"
	"time"
)

// Backspace says what it removed, and a second Ctrl+K brings back what the
// first one cleared (#407).
func TestInteractive_undoNamesTheTokenAndClearIsRecoverable(t *testing.T) {
	s := startInteractive(t, "-i", "--no-cache", "fakecobra")
	s.waitFor("output file", 15*time.Second) // build, the first row, has its flags
	s.send("\r")
	s.waitFor("Backspace:undo  Ctrl+K:clear", 5*time.Second)

	s.send("\x0b")
	s.waitFor("Ctrl+K restores it", 5*time.Second)
	s.waitFor("Ctrl+K:restore", 5*time.Second)
	mark := len(s.screen())
	s.send("\x0b")
	s.waitFor("restored command", 5*time.Second)
	if after := s.screen()[mark:]; !strings.Contains(after, "fakecobra build") {
		t.Fatalf("the command did not come back; output after the second Ctrl+K:\n%s", after)
	}

	s.send("\x7f")
	s.waitFor("removed build", 5*time.Second)
}
