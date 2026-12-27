//go:build !windows

package e2e

import (
	"testing"
	"time"
)

// Pressing / while the status line still says "discovered N commands" shows
// the filter prompt and its hints at once, before anything is typed (#403).
func TestInteractive_filterPromptShowsRightAfterSlash(t *testing.T) {
	envs, _, _ := cacheEnv(t)
	s := startWithEnv(t, envs, "-i", "fakeslow")
	s.waitFor("discovered", 15*time.Second)

	s.send("/")
	// The message lasts 3s: a longer wait would pass once it expires.
	s.waitFor("Esc:clear", 2*time.Second)
}
