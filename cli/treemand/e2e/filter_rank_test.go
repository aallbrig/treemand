//go:build !windows

package e2e

import (
	"strings"
	"testing"
	"time"
)

// Filtering "commit" where other commands only mention it in their
// descriptions shows how many match, lists commit first, and Enter lands on
// it (#404).
func TestInteractive_filterLandsOnBestMatch(t *testing.T) {
	s := startInteractive(t, "-i", "--no-cache", "fakerank")
	s.waitFor("discovered", 15*time.Second)

	s.send("/")
	s.waitFor("Esc:clear", 5*time.Second)
	s.send("commit")
	s.waitFor("4 of 5 match", 5*time.Second)

	mark := len(s.screen())
	s.send("\r")
	s.waitFor("fakerank commit", 5*time.Second) // the status line names the selection
	time.Sleep(200 * time.Millisecond)
	if after := s.screen()[mark:]; !strings.Contains(after, "4 of 5 match") {
		t.Errorf("the count is gone once the filter is kept; output after Enter:\n%s", after)
	}
}
