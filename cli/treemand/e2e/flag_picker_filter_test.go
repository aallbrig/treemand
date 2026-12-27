//go:build !windows

package e2e

import (
	"strings"
	"testing"
	"time"
)

// Typing in the flag picker narrows it to the flags that match, and Enter
// adds the best one (#406).
func TestInteractive_flagPickerNarrowsAsYouType(t *testing.T) {
	s := startInteractive(t, "-i", "--no-cache", "fakecobra")
	s.waitFor("output file", 15*time.Second) // build, the first row, has its flags
	s.send("f")                              // two flags of its own, three from the root
	s.waitFor("type to filter", 5*time.Second)

	s.send("qui")
	s.waitFor("[1/1 of 5]", 5*time.Second)
	mark := len(s.screen())
	s.send("\r")
	s.waitFor("✓ --quiet", 5*time.Second)

	s.send("\x1b") // Esc clears the filter first: every flag is back
	s.waitFor("type to filter", 5*time.Second)
	time.Sleep(300 * time.Millisecond)
	if after := s.screen()[mark:]; !strings.Contains(after, "disable cache") {
		t.Fatalf("Esc did not bring the whole list back; output after Enter:\n%s", after)
	}
}
