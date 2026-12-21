//go:build !windows

package e2e

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestInteractive_emptyDiscoverySaysWhy is issue #399: a CLI whose help fails
// opens with the reason discovery found nothing and the next step, not a bare
// root row whose error text reads like documentation. Refreshing reports what
// it found.
func TestInteractive_emptyDiscoverySaysWhy(t *testing.T) {
	fixed := filepath.Join(t.TempDir(), "fixed")
	s := startWithEnv(t, []string{"FAKE_FIXED=" + fixed}, "-i", "--no-cache", "fakebroken")
	s.waitFor("found nothing in fakebroken", 15*time.Second)
	s.waitFor("--help exited 2", 5*time.Second)
	s.waitFor("Discovery found nothing", 5*time.Second)
	s.waitFor("--strategy completions", 5*time.Second)

	if err := os.WriteFile(fixed, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s.send("r")
	s.waitFor("refreshed fakebroken: 1 command", 10*time.Second)
	s.waitFor("mend", 5*time.Second)

	s.send("q")
	if code := s.exitCode(10 * time.Second); code != 0 {
		t.Errorf("exit code %d after q, want 0", code)
	}
}
