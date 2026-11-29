package palette

import (
	"os"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestStripColour(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"plain", "plain"},
		{"\x1b[38;2;94;163;245mx\x1b[0m", "x\x1b[0m"},
		{"\x1b[1;38;2;94;163;245mx\x1b[m", "\x1b[1mx\x1b[m"},
		{"\x1b[1;7;48;2;0;191;255;38;5;16mrow", "\x1b[1;7mrow"},
		{"\x1b[2;31;42;91;103;39;49mx", "\x1b[2mx"},
		{"\x1b[38:2::1:2:3;4mx", "\x1b[4mx"},
		{"\x1b[38;5mx", "x"},
		{"\x1b[38;9;1mx", "\x1b[9;1mx"}, // unknown form: only 38 is dropped
		{"\x1b[2Kline", "\x1b[2Kline"},  // not SGR
	} {
		if got := StripColour(tc.in); got != tc.want {
			t.Errorf("StripColour(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// KeepAttributes leaves a colour profile alone and replaces Ascii with the
// terminal's own.
func TestKeepAttributes(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)
	KeepAttributes()
	if p := lipgloss.ColorProfile(); p != termenv.TrueColor {
		t.Errorf("KeepAttributes changed TrueColor to %v", p)
	}
	lipgloss.SetColorProfile(termenv.Ascii)
	KeepAttributes()
	if p, want := lipgloss.ColorProfile(), termenv.NewOutput(os.Stdout).ColorProfile(); p != want {
		t.Errorf("KeepAttributes on Ascii = %v, want the terminal's %v", p, want)
	}
}
