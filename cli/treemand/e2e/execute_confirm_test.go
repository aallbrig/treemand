//go:build !windows

package e2e

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Enter is the pick key at every step before the Execute modal, so a
// habitual Enter there must not run the command: Run asks first and the
// question defaults to No. Nothing runs, so nothing reaches the history.
func TestExecuteModal_enterAloneNeverRuns(t *testing.T) {
	cacheEnv := []string{"TREEMAND_CACHE_DIR=" + filepath.Join(t.TempDir(), "cache")}

	s := startWithEnv(t, cacheEnv, "-i", "--no-cache", "fakecobra")
	s.waitFor("deploy", 15*time.Second)
	s.stepDownUntil("fakecobra build", 12)
	s.send("\r")
	s.waitFor("set: fakecobra build", 5*time.Second)
	s.send("\x05") // Ctrl+E
	s.waitFor("Execute Command", 5*time.Second)
	s.send("\r")
	s.waitFor("Run fakecobra build?", 5*time.Second)
	s.send("\r") // the default answer is No: back to the Execute modal
	waitForCount(t, s, "[Enter/R] Run  [C] Copy", 2, 5*time.Second)
	s.send("r") // R asks too
	waitForCount(t, s, "Run fakecobra build?", 2, 5*time.Second)
	s.send("\x1b") // Esc at the question cancels
	s.waitFor("cancelled", 5*time.Second)
	s.send("\x03")
	s.exitCode(10 * time.Second)

	res := run(t, 10*time.Second, cacheEnv, "history", "fakecobra")
	if strings.TrimSpace(res.stdout) != "" {
		t.Fatalf("a command ran without a yes: history %q", res.stdout)
	}
}

// waitForCount waits until text has been drawn at least n times.
func waitForCount(t *testing.T, s *session, text string, n int, within time.Duration) {
	t.Helper()
	deadline := time.Now().Add(within)
	for time.Now().Before(deadline) {
		if strings.Count(s.screen(), text) >= n {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("screen showed %q fewer than %d times within %v; screen so far:\n%s", text, n, within, s.screen())
}
