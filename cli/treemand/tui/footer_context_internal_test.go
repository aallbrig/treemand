package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/aallbrig/treemand/cli/treemand/discovery"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

func footerRoot(first string) *models.Node {
	return &models.Node{Name: "git", FullPath: []string{"git"}, Children: []*models.Node{
		{Name: first, FullPath: []string{"git", first}, Flags: []models.Flag{{Name: "--all", ValueType: "bool"}}},
		{Name: "log", FullPath: []string{"git", "log"}},
	}}
}

// selectRowKind moves the cursor down to the next row of kind.
func selectRowKind(t *testing.T, m *Model, kind rowKind) {
	t.Helper()
	for i, r := range m.tree.rows {
		if r.kind == kind && i > m.tree.cursor {
			m.tree.cursor = i
			return
		}
	}
	t.Fatalf("no row of kind %v below the cursor", kind)
}

// At 80 columns the footer shows the keys of the current context (#405), in
// every scheme.
func TestFooterShowsTheKeysOfTheContext(t *testing.T) {
	expand := map[NavScheme]string{SchemeArrows: "←→:expand", SchemeVim: "h/l:expand", SchemeWASD: "a/d:expand"}
	nav := map[NavScheme]string{SchemeArrows: "↑↓:nav", SchemeVim: "j/k:nav", SchemeWASD: "w/s:nav"}
	for scheme := range expand {
		for _, tc := range []struct {
			name  string
			setup func(m *Model)
			want  []string
		}{
			{"command row", func(*Model) {}, []string{"Enter:pick", expand[scheme], "f:flags"}},
			{"built command", func(m *Model) { press(m, "enter") },
				[]string{"Ctrl+E:exec", "f:flags", expand[scheme], "Enter:pick"}},
			{"section row", func(m *Model) {
				press(m, "shift+right")
				selectRowKind(t, m, rowKindSection)
			}, []string{expand[scheme], nav[scheme]}},
			{"flag row", func(m *Model) {
				press(m, "shift+right")
				selectRowKind(t, m, rowKindFlag)
			}, []string{"Enter:pick", "Ctrl+E:exec", nav[scheme]}},
		} {
			t.Run(schemeName(scheme)+" "+tc.name, func(t *testing.T) {
				m := openAt(footerRoot("restore"), 80, 24)
				m.SetScheme(scheme)
				tc.setup(m)
				m.statusMsg, m.timedMsg = "", ""
				bar := m.renderStatusBar()
				if w := lipgloss.Width(bar); w > 80 {
					t.Errorf("footer is %d columns wide: %q", w, bar)
				}
				for _, hint := range append(tc.want, "?:keys", "q:quit") {
					if !strings.Contains(bar, hint) {
						t.Errorf("footer lacks %s: %q", hint, bar)
					}
				}
			})
		}
	}
}

// The discovery progress takes its room from the least important hints, never
// from half a token (#405).
func TestFooterFitsBesideDiscoveryProgress(t *testing.T) {
	for _, width := range []int{80, 120, 200} {
		m := openAt(footerRoot("commit"), width, 24)
		m.crawl = &crawler{queued: 233}
		progress := "discovering… 122/233"
		if width > 80 {
			progress += " ⚠12"
		}
		for i := range 122 {
			e := discovery.NodeDiscovered{}
			if i < 12 && width > 80 { // at 80 the unread count costs one more hint
				e.Unread = "timed out"
			}
			m.crawl.tally.Note(e)
		}
		bar := m.renderStatusBar()
		if w := lipgloss.Width(bar); w > width {
			t.Errorf("at %d: footer is %d columns wide: %q", width, w, bar)
		}
		for _, want := range []string{progress, "Enter:pick", "←→:expand", "f:flags", "?:keys", "q:quit"} {
			if !strings.Contains(bar, want) {
				t.Errorf("at %d: footer lacks %s: %q", width, want, bar)
			}
		}
	}
}
