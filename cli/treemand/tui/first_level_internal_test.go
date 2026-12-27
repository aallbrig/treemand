package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/aallbrig/treemand/cli/treemand/config"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

// wideRoot is a CLI with n flags and n commands under the root.
func wideRoot(flags, commands int) *models.Node {
	root := &models.Node{Name: "wide", FullPath: []string{"wide"}}
	for i := 0; i < flags; i++ {
		root.Flags = append(root.Flags, models.Flag{Name: fmt.Sprintf("--opt%02d", i)})
	}
	for i := 0; i < commands; i++ {
		name := fmt.Sprintf("c%02d", i)
		root.Children = append(root.Children, &models.Node{Name: name, FullPath: []string{"wide", name}})
	}
	return root
}

func openAt(root *models.Node, w, h int) *Model {
	m := NewModel(root, config.DefaultConfig())
	m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return m
}

// The first frame lists the first-level commands with the cursor, and the help
// pane, on the first; the assembled command is still the bare CLI (#402).
func TestOpensOnFirstLevel(t *testing.T) {
	root := wideRoot(8, 12)
	m := openAt(root, 80, 24)

	if got := m.tree.SelectedItem(); got == nil || got.Kind != SelCommand || got.Node != root.Children[0] {
		t.Fatalf("cursor is not on the first command: %+v", got)
	}
	assertHelpDescribesSelection(t, m, "open")
	frame := m.View()
	if !strings.Contains(frame, "▼ wide") {
		t.Errorf("the root is scrolled off the first frame:\n%s", frame)
	}
	for _, c := range root.Children {
		if !strings.Contains(frame, c.Name) {
			t.Errorf("first frame does not show %s:\n%s", c.Name, frame)
		}
	}
	if got := strings.Join(m.preview.Tokens(), " "); got != "wide" {
		t.Errorf("assembled command = %q, want the bare CLI", got)
	}
}

// With nothing below the root the cursor stays on it.
func TestOpensOnRootWithoutCommands(t *testing.T) {
	for _, flags := range []int{0, 3} {
		root := wideRoot(flags, 0)
		m := openAt(root, 80, 24)
		if got := m.tree.SelectedItem(); got == nil || got.Node != root {
			t.Errorf("%d flags: cursor is not on the root: %+v", flags, got)
		}
		assertHelpDescribesSelection(t, m, "open")
	}
}

// The first command is on screen even when the root's open Flags section
// pushes it past a short pane.
func TestOpensWithTheSelectionInView(t *testing.T) {
	root := wideRoot(5, 12)
	m := openAt(root, 80, 9)
	if frame := m.tree.View(); !strings.Contains(frame, "c00") {
		t.Errorf("the selected command is off screen:\n%s", frame)
	}
}

// Results that arrive before the terminal's size do not scroll the root away,
// and neither does a pane that starts short and grows.
func TestOpenKeepsTheRootInView(t *testing.T) {
	t.Run("results before the size", func(t *testing.T) {
		root := wideRoot(8, 40)
		m := NewModel(root, config.DefaultConfig())
		m.View()                    // Bubble Tea draws once before it reports the size
		m.rebuildKeepingSelection() // what a crawl batch does
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		if frame := m.View(); !strings.Contains(frame, "▼ wide") {
			t.Errorf("the root is scrolled off:\n%s", frame)
		}
	})
	t.Run("the pane grows", func(t *testing.T) {
		m := openAt(wideRoot(5, 12), 80, 9)
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
		if frame := m.View(); !strings.Contains(frame, "▼ wide") {
			t.Errorf("rows are hidden above while lines below are blank:\n%s", frame)
		}
	})
}

// The TUI opens on a stub the background crawl fills in a moment later: its
// help appears in the pane, and the assembled command stays the bare CLI, as
// the user has picked nothing yet.
func TestOpenSelectionFilledByDiscovery(t *testing.T) {
	for _, tc := range []struct {
		name string
		fill func(m *Model, stub, found *models.Node)
	}{
		{"crawl", func(m *Model, stub, found *models.Node) {
			m.Update(crawlBatchMsg{{job: crawlJob{stub: stub}, discovered: found}})
		}},
		{"expand", func(m *Model, stub, found *models.Node) {
			m.Update(LazyExpandMsg{Stub: stub, Discovered: found})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := wideRoot(1, 3)
			for _, c := range root.Children {
				c.Stub = true
			}
			m := NewModel(root, config.DefaultConfig())
			m.EnableCrawl(CrawlOptions{MaxDepth: 1, StubThreshold: 50, Workers: 1})
			m.crawl.stop()
			m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
			m.View()

			found := &models.Node{Name: "c00", FullPath: []string{"wide", "c00"}, HelpText: "the help of c00"}
			tc.fill(m, root.Children[0], found)

			if frame := m.View(); !strings.Contains(frame, "the help of c00") {
				t.Errorf("the selected command's help did not appear:\n%s", frame)
			}
			if got := strings.Join(m.preview.Tokens(), " "); got != "wide" {
				t.Errorf("assembled command = %q, want the bare CLI", got)
			}
		})
	}
}

// A CLI with more commands than the crawl discovers by itself still gets the
// help of the command it opens on, as landing there with a key would, but
// without expanding it over the first level.
func TestOpenSelectionIsDiscoveredPastTheStubThreshold(t *testing.T) {
	open := func(threshold int) *Model {
		root := wideRoot(0, 5)
		for _, c := range root.Children {
			c.Stub = true
		}
		m := NewModel(root, config.DefaultConfig())
		m.EnableCrawl(CrawlOptions{MaxDepth: 1, StubThreshold: threshold, Workers: 1})
		m.crawl.stop()
		return m
	}
	if open(50).discoverOpening() != nil {
		t.Error("the crawl already discovers the first command; it was asked for twice")
	}

	m := open(2)
	if m.discoverOpening() == nil {
		t.Fatal("the first command is left undiscovered")
	}
	first := m.root.Children[0]
	m.Update(LazyExpandMsg{Stub: first, Opening: true, Discovered: &models.Node{Name: "c00",
		FullPath: first.FullPath, Children: []*models.Node{{Name: "deep", FullPath: []string{"wide", "c00", "deep"}}}}})
	if first.Stub || len(first.Children) != 1 {
		t.Errorf("not filled with its commands: %+v", first)
	}
	if m.tree.nodeExpanded[nodeKey(first, 1)] {
		t.Error("the first command expanded over the first level")
	}
}

// Results that fill or fail the selected command from other paths show too.
func TestSelectedCommandReportsBackgroundResults(t *testing.T) {
	open := func() (*Model, *models.Node) {
		root := wideRoot(0, 3)
		for _, c := range root.Children {
			c.Stub = true
		}
		m := NewModel(root, config.DefaultConfig())
		m.EnableCrawl(CrawlOptions{MaxDepth: 1, StubThreshold: 50, Workers: 1})
		m.crawl.stop()
		m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
		m.View()
		return m, root.Children[0]
	}
	t.Run("index all", func(t *testing.T) {
		m, first := open()
		found := &models.Node{Name: "c00", FullPath: first.FullPath, HelpText: "the help of c00"}
		m.Update(indexMsg{msg: LazyExpandMsg{Stub: first, Discovered: found}, total: 3})
		if frame := m.View(); !strings.Contains(frame, "the help of c00") {
			t.Errorf("help did not appear:\n%s", frame)
		}
	})
	t.Run("crawl failure", func(t *testing.T) {
		m, first := open()
		m.Update(crawlBatchMsg{{job: crawlJob{stub: first}, err: errors.New("timed out")}})
		if !strings.Contains(m.View(), "expand failed: timed out") {
			t.Errorf("the failure is not reported:\n%s", m.View())
		}
	})
}

// A terminal that reports no size still gets a frame.
func TestZeroSizeTerminalStillDraws(t *testing.T) {
	m := openAt(wideRoot(0, 3), 0, 0)
	if m.View() == "" {
		t.Error("nothing is drawn on a terminal that reports 0x0")
	}
}

// Rows that appear or go above the cursor do not move the selection.
func TestSectionTogglesKeepTheSelection(t *testing.T) {
	root := wideRoot(8, 3)
	for name, toggle := range map[string]func(m *Model){
		"S":       func(m *Model) { pressKeys(m, "S") },
		"S twice": func(m *Model) { pressKeys(m, "S", "S") },
		"click on Flags": func(m *Model) {
			m.Update(tea.MouseMsg{X: 4, Y: 4, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := openAt(root, 120, 40)
			before := m.tree.RowCount()
			toggle(m)
			if name != "S twice" && m.tree.RowCount() == before {
				t.Fatal("nothing toggled")
			}
			if got := m.tree.SelectedItem(); got == nil || got.Node != root.Children[0] {
				t.Errorf("selection moved off the first command: %+v", got)
			}
			assertHelpDescribesSelection(t, m, name)
		})
	}
}

// Collapsing a section by mouse with the cursor inside it leaves the cursor
// on the section's header.
func TestClickCollapsingTheCursorsSection(t *testing.T) {
	m := openAt(wideRoot(0, 3), 120, 40)
	m.tree.ToggleSectionAtY(1)
	if r := m.tree.rows[m.tree.cursor]; r.kind != rowKindSection || r.sectionName != "Subcommands" {
		t.Errorf("cursor is on %+v, want the Subcommands header", r)
	}
}

// The footer fits beside the selected command's name, however long, on a
// phone-sized or 80-column terminal, and always names ? and q.
func TestFooterFitsBesideTheOpeningSelection(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width int
	}{{"clone", 43}, {"clone", 60}, {"accessanalyzer", 80}, {"a-rather-long-command-name", 80}} {
		root := &models.Node{Name: "git", FullPath: []string{"git"},
			Children: []*models.Node{{Name: tc.name, FullPath: []string{"git", tc.name}}}}
		m := openAt(root, tc.width, 24)
		bar := m.renderStatusBar()
		if w := lipgloss.Width(bar); w > tc.width {
			t.Errorf("%s at %d: footer is %d columns wide: %q", tc.name, tc.width, w, bar)
		}
		for _, hint := range []string{"?:keys", "q:quit"} {
			if !strings.Contains(bar, hint) {
				t.Errorf("%s at %d: footer lacks %s: %q", tc.name, tc.width, hint, bar)
			}
		}
	}
}
