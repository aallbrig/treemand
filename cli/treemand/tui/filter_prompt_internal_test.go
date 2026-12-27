package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/aallbrig/treemand/cli/treemand/config"
)

// The frame right after / shows the filter prompt and its hints, whatever
// message the status line was showing or receives meanwhile (#403).
func TestFilterPrompt_showsOverStatusMessages(t *testing.T) {
	for _, width := range []int{80, 120} {
		m := NewModel(streamedTree(), config.DefaultConfig())
		m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
		m.setTimedMsg("discovered 24 commands in 1.9s")
		if line := statusLine(m); !strings.Contains(line, "discovered 24") {
			t.Fatalf("width %d: the message is not showing before /: %q", width, line)
		}

		pressKeys(m, "/")
		assertFilterPrompt(t, m, "right after /")

		m.statusMsg = "expand failed: exit 1" // a discovery result lands while typing
		assertFilterPrompt(t, m, "after a message arrived")

		pressKeys(m, "al")
		assertFilterPrompt(t, m, "while typing")

		pressKeys(m, "enter")
		if line := statusLine(m); !strings.Contains(line, "expand failed: exit 1") {
			t.Errorf("width %d: the message that arrived while filtering was lost: %q", width, line)
		}
	}
}

func assertFilterPrompt(t *testing.T, m *Model, when string) {
	t.Helper()
	line := statusLine(m)
	if !strings.Contains(line, "> ") || !strings.Contains(line, Footer(ModeFilter)) {
		t.Errorf("width %d, %s: no filter prompt with its hints: %q", m.width, when, line)
	}
}

// statusLine is the bottom line of the next frame, without its styling.
func statusLine(m *Model) string {
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	return lines[len(lines)-1]
}
