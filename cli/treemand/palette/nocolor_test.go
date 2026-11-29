package palette

import "testing"

func TestStripColour(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"plain", "plain"},
		{"\x1b[38;2;94;163;245mx\x1b[0m", "x\x1b[0m"},
		{"\x1b[1;38;2;94;163;245mx\x1b[m", "\x1b[1mx\x1b[m"},
		{"\x1b[1;7;48;2;0;191;255;38;5;16mrow", "\x1b[1;7mrow"},
		{"\x1b[2;31;42;91;103;39;49mx", "\x1b[2mx"},
		{"\x1b[38:2::1:2:3;4mx", "\x1b[4mx"},
		{"\x1b[38;5mx", "x"},
		{"\x1b[2Kline", "\x1b[2Kline"}, // not SGR
	} {
		if got := StripColour(tc.in); got != tc.want {
			t.Errorf("StripColour(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
