package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// builtModel is a model of width columns with git commit --all assembled.
func builtModel(t *testing.T, width int) *Model {
	t.Helper()
	m := openAt(footerRoot("commit"), width, 24)
	press(m, "enter")
	m.preview.AppendToken("--all")
	if got := previewText(m); got != "git commit --all" {
		t.Fatalf("assembled %q", got)
	}
	return m
}

// previewLine is the text of the line that shows the built command.
func previewLine(m *Model) string {
	return strings.Split(m.preview.View(m.width), "\n")[0]
}

// Backspace names what it removed (#407).
func TestBackspaceNamesTheRemovedToken(t *testing.T) {
	m := builtModel(t, 80)
	for _, want := range []string{"removed --all", "removed commit", "removed git", "nothing to remove"} {
		press(m, "backspace")
		if m.statusMsg != want {
			t.Errorf("status = %q, want %q", m.statusMsg, want)
		}
	}
}

// A long token is cut, so that the message fits the footer.
func TestBackspaceCutsALongToken(t *testing.T) {
	m := builtModel(t, 80)
	m.preview.AppendToken("--message=" + strings.Repeat("界", 60))
	press(m, "backspace")
	if w := lipgloss.Width(m.statusMsg); w > 50 || !strings.HasPrefix(m.statusMsg, "removed --message=界") {
		t.Errorf("status is %d columns: %q", w, m.statusMsg)
	}
}

// A second Ctrl+K brings back the command the first one cleared (#407).
func TestCtrlKRestoresTheClearedCommand(t *testing.T) {
	m := builtModel(t, 80)
	press(m, "ctrl+k")
	if got := previewText(m); got != "" {
		t.Fatalf("after ctrl+k the command is %q", got)
	}
	if !strings.Contains(m.statusMsg, "Ctrl+K restores it") {
		t.Errorf("the message does not say how to recover: %q", m.statusMsg)
	}
	press(m, "down", "ctrl+k")
	if got := previewText(m); got != "git commit --all" {
		t.Errorf("restored %q", got)
	}
	if got := strings.Join(m.tree.render.cmdTokens, " "); got != "git commit --all" {
		t.Errorf("the tree marks %q", got)
	}
	if m.statusMsg != "restored command" {
		t.Errorf("status = %q", m.statusMsg)
	}
}

// Ctrl+K never replaces a command built since the clear: it clears that one,
// and that one is what comes back.
func TestCtrlKClearsACommandBuiltAfterAClear(t *testing.T) {
	m := builtModel(t, 80)
	press(m, "ctrl+k", "enter", "ctrl+k")
	if got := previewText(m); got != "" {
		t.Fatalf("the new command was not cleared: %q", got)
	}
	press(m, "ctrl+k")
	if got := previewText(m); got != "git commit" {
		t.Errorf("restored %q, want the newer command", got)
	}
}

func TestCtrlKWithNothingToClearOrRestore(t *testing.T) {
	m := openAt(footerRoot("commit"), 80, 24)
	press(m, "backspace", "ctrl+k")
	if m.statusMsg != "nothing to clear" {
		t.Errorf("status = %q", m.statusMsg)
	}
}

// The keys that take a command apart show beside it, when they fit (#407).
func TestPreviewLineShowsUndoKeys(t *testing.T) {
	const undo, restore = "Backspace:undo  Ctrl+K:clear", "Ctrl+K:restore"
	m := openAt(footerRoot("commit"), 80, 24)
	if l := previewLine(m); strings.Contains(l, "Ctrl+K") {
		t.Errorf("hints before a command is built: %q", l)
	}
	m = builtModel(t, 80)
	if l := previewLine(m); !strings.Contains(l, "git commit --all") || !strings.Contains(l, undo) {
		t.Errorf("built command: %q", l)
	}
	press(m, "ctrl+k")
	if l := previewLine(m); !strings.Contains(l, restore) || strings.Contains(l, undo) {
		t.Errorf("cleared command: %q", l)
	}
	press(m, "ctrl+k")
	m.setFocus(panePreview) // these keys edit the text here
	if l := previewLine(m); strings.Contains(l, "Ctrl+K") {
		t.Errorf("hints while the line is edited: %q", l)
	}
}

func TestPreviewLineKeepsItsHeightWithHints(t *testing.T) {
	for width := 20; width <= 120; width++ {
		m := builtModel(t, width)
		bar := m.preview.View(width)
		if h := lipgloss.Height(bar); h > previewBarHeight && strings.Contains(bar, "Ctrl+K") {
			t.Errorf("at %d the hints wrap the preview bar to %d lines", width, h)
		}
		if width >= 30 && !strings.Contains(bar, "git commit --all") {
			t.Errorf("at %d the command is cut: %q", width, bar)
		}
	}
}
