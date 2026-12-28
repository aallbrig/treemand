package tui

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/aallbrig/treemand/cli/treemand/config"
)

var updateKeyOverlayGolden = flag.Bool("update-key-overlay", false, "rewrite testdata/key_overlay.golden")

// overlayFrame is the screen with the ? overlay open, after keys.
func overlayFrame(width, height int, keys ...string) string {
	m := NewModel(modalTree(), config.DefaultConfig())
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	press(m, append([]string{"?"}, keys...)...)
	return ansi.Strip(m.View())
}

// TestKeyOverlayGolden draws the ? overlay at 80x24: two aligned columns, and
// wrapped text under its own column (#410).
func TestKeyOverlayGolden(t *testing.T) {
	got := "== top\n" + overlayFrame(80, 24) + "\n== one page down\n" + overlayFrame(80, 24, "pgdown") + "\n"
	got = regexp.MustCompile(` +\n`).ReplaceAllString(got, "\n")
	path := filepath.Join("testdata", "key_overlay.golden")
	if *updateKeyOverlayGolden {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden (run with -update-key-overlay to create it): %v", err)
	}
	if got != string(want) {
		t.Errorf("overlay differs from %s\n got:\n%s\nwant:\n%s", path, got, want)
	}
}

// The frame is exactly the terminal's size, so no row is lost, and the last
// row can be reached.
func TestKeyOverlayFitsTheTerminal(t *testing.T) {
	for _, size := range [][2]int{{40, 15}, {50, 20}, {60, 20}, {79, 24}, {80, 24}, {100, 30}, {120, 40}} {
		for _, keys := range [][]string{nil, {"pgdown", "pgdown", "pgdown", "pgdown", "pgdown", "pgdown"}} {
			frame := overlayFrame(size[0], size[1], keys...)
			lines := strings.Split(frame, "\n")
			if len(lines) != size[1] {
				t.Errorf("%v: %d rows", size, len(lines))
			}
			for _, l := range lines {
				if lipgloss.Width(l) > size[0] {
					t.Errorf("%v: row is %d wide: %q", size, lipgloss.Width(l), l)
				}
			}
			if keys != nil && !strings.Contains(frame, "Ctrl+C") {
				t.Errorf("%v: the last entry is not reachable:\n%s", size, frame)
			}
		}
	}
	if two := overlayFrame(120, 40); strings.Contains(two, "[1/") {
		t.Errorf("every key should fit at 120x40 without scrolling:\n%s", two)
	}
}

// Every entry is drawn whole in one column and in two: no word of the key map
// is cut or lost.
func TestOverlayLinesDrawEveryEntry(t *testing.T) {
	words := func(s string) map[string]int {
		n := map[string]int{}
		for _, w := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(" \n/,", r) }) {
			n[w]++
		}
		return n
	}
	want := words(strings.ReplaceAll(KeyOverlay(), "  or  ", "  "))
	for _, tc := range []struct{ width, columns int }{{36, 1}, {52, 1}, {74, 2}, {98, 2}} {
		lines := overlayLines(tc.width, tc.columns)
		got := words(strings.Join(lines, "\n"))
		for w, n := range want {
			if got[w] != n {
				t.Errorf("%+v: %q is drawn %d times, want %d", tc, w, got[w], n)
			}
		}
		for _, l := range lines {
			if lipgloss.Width(l) > tc.width {
				t.Errorf("%+v: %d wide: %q", tc, lipgloss.Width(l), l)
			}
		}
	}
}
