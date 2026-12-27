package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aallbrig/treemand/cli/treemand/config"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

// rankNode builds a command under parent's path.
func rankNode(parent *models.Node, name, desc string) *models.Node {
	path := append(append([]string{}, parent.FullPath...), name)
	n := &models.Node{Name: name, FullPath: path, Description: desc, Discovered: true}
	parent.Children = append(parent.Children, n)
	return n
}

func rankFixture() *models.Node {
	root := &models.Node{Name: "git", FullPath: []string{"git"}, Description: "commit things", Discovered: true}
	rankNode(root, "bisect", "find the bad commit")
	rankNode(root, "log", "show commit logs")
	notes := rankNode(root, "notes", "annotate objects")
	rankNode(notes, "commit", "nested")
	rankNode(root, "recommit", "")
	rankNode(root, "commit-tree", "")
	rankNode(root, "commit", "record changes")
	rankNode(root, "push", "")
	return root
}

func filteredRows(m *Model) string {
	var names []string
	for _, r := range m.tree.rows {
		names = append(names, strings.Join(r.node.FullPath[1:], "/"))
	}
	return strings.Join(names, " ")
}

func typeFilter(text string) []string {
	return append([]string{"/"}, strings.Split(text, "")...)
}

func rankModel(root *models.Node) *Model {
	m := NewModel(root, config.DefaultConfig())
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 24})
	return m
}

// Siblings show in the order of the best match at or below them: exact name,
// prefix, inside the name, then description, a shallower command first.
func TestFilterRank_order(t *testing.T) {
	m := rankModel(rankFixture())
	pressKeys(m, typeFilter("commit")...)
	want := " commit notes notes/commit commit-tree recommit bisect log"
	if got := filteredRows(m); got != want {
		t.Errorf("rows = %q, want %q", got, want)
	}
	if line := statusLine(m); !strings.Contains(line, "6 of 8 match") {
		t.Errorf("no match count while typing: %q", line)
	}
}

func TestFilterRank_enterLandsOnBestMatch(t *testing.T) {
	for _, tc := range []struct{ filter, want string }{
		{"commit", "git commit"},
		{"COMMIT", "git commit"},
		{"comm", "git commit-tree"}, // both are prefixes: tree order decides
		{"notes", "git notes"},
		{"bad commit", "git bisect"},
		{"nested", "git notes commit"},
	} {
		m := rankModel(rankFixture())
		pressKeys(m, typeFilter(tc.filter)...)
		pressKeys(m, "enter")
		if got := m.tree.Selected(); got == nil || got.FullCommand() != tc.want {
			t.Errorf("%q: Enter selected %+v, want %s", tc.filter, got, tc.want)
			continue
		}
		assertHelpDescribesSelection(t, m, tc.filter)
	}
}

// A better match inside an expanded weaker match, whose Subcommands section
// may be closed, is still reached.
func TestFilterRank_enterReachesMatchInsideExpandedMatch(t *testing.T) {
	root := &models.Node{Name: "app", FullPath: []string{"app"}, Discovered: true}
	group := rankNode(root, "group", "manage a target")
	target := rankNode(group, "target", "")
	m := rankModel(root)
	m.tree.nodeExpanded[nodeKey(group, 1)] = true
	m.tree.sectionExpanded[nodeKey(group, 1)+"/subcommands"] = false

	pressKeys(m, typeFilter("target")...)
	pressKeys(m, "enter")
	if got := m.tree.Selected(); got != target {
		t.Errorf("Enter selected %+v, want target", got)
	}
}

func TestFilterRank_noMatch(t *testing.T) {
	m := rankModel(rankFixture())
	pressKeys(m, typeFilter("zzz")...)
	if line := statusLine(m); !strings.Contains(line, "0 of 8 match") {
		t.Errorf("status = %q, want 0 of 8 match", line)
	}
	pressKeys(m, "enter") // must not panic or select anything
	if got := m.tree.Selected(); got != nil {
		t.Errorf("selected %+v with no match", got)
	}
}

// The count stays while a kept filter narrows the tree and goes with it.
func TestFilterRank_countFollowsKeptFilter(t *testing.T) {
	m := rankModel(rankFixture())
	pressKeys(m, typeFilter("push")...)
	pressKeys(m, "enter")
	for _, k := range []string{"", "up"} {
		if k != "" {
			pressKeys(m, k)
		}
		if line := statusLine(m); !strings.Contains(line, "1 of 8 match") {
			t.Errorf("after %q: status = %q, want 1 of 8 match", k, line)
		}
	}
	pressKeys(m, "/", "esc")
	if line := statusLine(m); strings.Contains(line, "match") {
		t.Errorf("count still shown without a filter: %q", line)
	}
}

// The prompt and the count fit an 80-column terminal even with a long filter
// and discovery running; the key hints give way first.
func TestFilterRank_statusFits(t *testing.T) {
	m := NewModel(rankFixture(), config.DefaultConfig())
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	pressKeys(m, typeFilter(strings.Repeat("x", 50))...)
	line := statusLine(m)
	if len([]rune(line)) > 80 || !strings.Contains(line, "0 of 8 match") {
		t.Errorf("status is %d columns: %q", len([]rune(line)), line)
	}
}

// Discovery can turn a weak match into the parent of the best one and move it
// up the list. The cursor stays on its command, not on its row number.
func TestFilterRank_discoveryKeepsSelection(t *testing.T) {
	for name, rebuild := range map[string]func(*Model, *models.Node){
		"node expanded": func(m *Model, n *models.Node) { m.tree.NodeChanged(n) },
		"index done":    func(m *Model, _ *models.Node) { m.handleIndexMsg(indexMsg{done: true}) },
	} {
		root := &models.Node{Name: "app", FullPath: []string{"app"}, Discovered: true}
		rankNode(root, "alist", "")
		zoo := rankNode(root, "zoo", "list the animals")
		m := rankModel(root)
		pressKeys(m, typeFilter("list")...)
		pressKeys(m, "enter")
		m.tree.moveToCommandRow(zoo, 1)

		rankNode(zoo, "list", "")
		rebuild(m, zoo)
		if got := m.tree.Selected(); got != zoo {
			t.Errorf("%s: the cursor moved from zoo to %+v", name, got)
		}
	}
}
