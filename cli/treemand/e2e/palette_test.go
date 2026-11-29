//go:build !windows

package e2e

import (
	"regexp"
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
			s.stepDownUntil("fakecobra build", 12) // off the root, so its own colour is drawn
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

// On a dark terminal de-emphasised text is an explicit grey that reads at
// 4.5:1, not faint (#316), and the selected row is drawn whole in the
// selection colours: no inner style may repaint part of it.
func TestInteractive_darkPaletteReads(t *testing.T) {
	const dimGrey = "38;2;136;136;136" // #888888
	s := startOn(t, darkBackground, []string{"COLORTERM=truecolor"}, "-i", "--no-cache", "fakecobra")
	s.waitFor("?:keys", 15*time.Second)
	s.send("e")
	s.waitFor("--verbose", 5*time.Second)
	s.stepDownUntil("fakecobra build", 12)
	raw := s.raw()
	if !strings.Contains(raw, dimGrey) {
		t.Errorf("dark terminal: de-emphasised text never drawn in %s", dimGrey)
	}
	// The selection's escape (black on #00BFFF) runs to the row's name with
	// no other escape in between.
	whole := regexp.MustCompile(`48;2;0;191;255m[^\x1b]*build`)
	if !whole.MatchString(raw) {
		t.Errorf("selected row is not drawn whole in the selection colours")
	}
	s.send("q")
	s.exitCode(10 * time.Second)
}
