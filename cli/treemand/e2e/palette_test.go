//go:build !windows

package e2e

import (
	"strings"
	"testing"
	"time"
)

// The TUI asks the terminal for its background and draws in colours that
// read on it (#315): on a white terminal the root command is near-black, not
// the white it is on a dark one, and pale accents give way to darker ones.
func TestInteractive_paletteFollowsTerminalBackground(t *testing.T) {
	const (
		white     = "38;2;255;255;255" // the root name on a dark terminal
		nearBlack = "38;2;30;30;30"    // the root name on a light one
		paleGreen = "38;2;80;250;123"  // bool flags on a dark terminal
	)
	for _, tc := range []struct {
		name, background string
		want, wantNot    []string
	}{
		{"light", lightBackground, []string{nearBlack}, []string{white, paleGreen}},
		{"dark", darkBackground, []string{white}, []string{nearBlack}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := startOn(t, tc.background, []string{"COLORTERM=truecolor"}, "-i", "--no-cache", "fakecobra")
			s.waitFor("?:keys", 15*time.Second)
			s.send("e") // expand everything, so flag rows are drawn too
			s.waitFor("--verbose", 5*time.Second)
			raw := s.raw()
			for _, w := range tc.want {
				if !strings.Contains(raw, w) {
					t.Errorf("%s terminal: output never sets %q", tc.name, w)
				}
			}
			for _, w := range tc.wantNot {
				if strings.Contains(raw, w) {
					t.Errorf("%s terminal: output sets %q, a colour for the other background", tc.name, w)
				}
			}
			s.send("q")
			s.exitCode(10 * time.Second)
		})
	}
}
