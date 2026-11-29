//go:build !windows

package e2e

import (
	"regexp"
	"testing"
	"time"
)

// --no-color and NO_COLOR draw the TUI without colour on a truecolour
// terminal (#317), and the selected row is still marked, in reverse video.
func TestInteractive_noColorDrawsNoColour(t *testing.T) {
	colour := regexp.MustCompile(`\x1b\[[0-9;]*(?:38|48);[0-9;]*m`)
	reverseRow := regexp.MustCompile(`\x1b\[(?:[0-9;]*;)?7(?:;[0-9;]*)?m[^\x1b]*build`)
	for _, tc := range []struct {
		name string
		env  []string
		args []string
	}{
		{"flag", []string{"COLORTERM=truecolor"}, []string{"--no-color"}},
		{"env", []string{"COLORTERM=truecolor", "NO_COLOR=1"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append(append([]string{}, tc.args...), "-i", "--no-cache", "fakecobra")
			s := startOn(t, darkBackground, tc.env, args...)
			s.waitFor("?:keys", 15*time.Second)
			s.send("e")
			s.waitFor("--verbose", 5*time.Second)
			s.stepDownUntil("fakecobra build", 12)
			raw := s.raw()
			if c := colour.FindString(raw); c != "" {
				t.Errorf("output sets a colour: %q", c)
			}
			if !reverseRow.MatchString(raw) {
				t.Errorf("selected row is not drawn in reverse video")
			}
			s.send("q")
			s.exitCode(10 * time.Second)
		})
	}
}
