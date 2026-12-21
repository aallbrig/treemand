//go:build !windows

package e2e

import (
	"strings"
	"testing"
	"time"
)

// Expand all (e) and collapse all (E) keep the selection on the command the
// user was on (#398): the flag picker f opens afterwards is that command's.
func TestInteractive_expandCollapseAllKeepSelection(t *testing.T) {
	for _, key := range []string{"e", "E"} {
		t.Run(key, func(t *testing.T) {
			s := startInteractive(t, "-i", "--no-cache", "fakecobra")
			s.waitFor("deploy", 15*time.Second)
			s.stepDownUntil("fakecobra deploy", 12)

			mark := len(s.screen())
			s.send(key)
			s.waitFor("all", 5*time.Second) // "expanded all" / "collapsed all"
			after := s.screen()[mark:]
			if !strings.Contains(after, "fakecobra deploy") {
				t.Fatalf("after %s the status bar no longer names deploy; output after %s:\n%s", key, key, after)
			}

			mark = len(s.screen())
			s.send("f")
			s.waitFor("Add Flag", 5*time.Second)
			time.Sleep(200 * time.Millisecond)
			picker := s.screen()[mark:]
			if !strings.Contains(picker, "help for deploy") {
				t.Fatalf("after %s, f did not open deploy's flag picker; output after f:\n%s", key, picker)
			}
		})
	}
}
