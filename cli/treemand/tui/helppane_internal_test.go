package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/aallbrig/treemand/cli/treemand/models"
)

// TestHelpPaneNodeLines pins the help pane lines for a node that reaches every
// branch of the node view: a description, flags whose short name has or lacks
// its dash, bool and typed values, flags with and without a description,
// required and optional positionals, children with and without a description,
// and raw help.
func TestHelpPaneNodeLines(t *testing.T) {
	node := &models.Node{
		Name:        "deploy",
		Description: "Deploy the app",
		Flags: []models.Flag{
			{Name: "--verbose", ShortName: "v", Description: "print more"},
			{Name: "--force", ShortName: "-f", ValueType: "bool"},
			{Name: "--name", ShortName: "n", ValueType: "string", Description: "the name"},
			{Name: "--count", ValueType: "int"},
		},
		Positionals: []models.Positional{
			{Name: "target", Required: true},
			{Name: "extra"},
		},
		Children: []*models.Node{
			{Name: "status", Description: "Show status"},
			{Name: "logs"},
		},
		HelpText: "Usage: deploy [flags] <target>\n\nraw body\n",
	}
	want := []string{
		"Deploy the app",
		"",
		"Flags:",
		"  --verbose, -v",
		"      print more",
		"  --force, -f",
		"  --name, -n <string>",
		"      the name",
		"  --count <int>",
		"",
		"Positionals:",
		"  <target>",
		"  [extra]",
		"",
		"Subcommands:",
		"  status  Show status",
		"  logs",
		"",
		"Raw help (m hides it):",
		"Usage: deploy [flags] <target>",
		"",
		"raw body",
	}
	h := NewHelpPaneModel(nil)
	h.SetSize(100, 40) // wide enough for the raw help
	h.SetNode(node)
	if got := strings.Join(h.lines, "\n"); got != strings.Join(want, "\n") {
		t.Fatalf("help pane lines:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
	}
}

// TestHelpPaneNodeLinesSparse pins the node view when every section is empty
// except one, and when there is no node at all.
func TestHelpPaneNodeLinesSparse(t *testing.T) {
	h := NewHelpPaneModel(nil)
	h.SetNode(&models.Node{Name: "bare", HelpText: "only raw"})
	if got := strings.Join(h.lines, "|"); got != "Raw help:|only raw" {
		t.Fatalf("raw-only node lines = %q", got)
	}
	h.SetNode(&models.Node{Name: "empty"})
	if got := strings.Join(h.lines, "|"); got != "" {
		t.Fatalf("empty node lines = %q, want one empty line", got)
	}
	h.SetNode(nil)
	if h.lines != nil {
		t.Fatalf("nil node lines = %q, want nil", h.lines)
	}
}

func TestStripManChrome(t *testing.T) {
	const body = "NAME\n       x - does x\n\nSEE ALSO\n       git-log(1), git-show(1)"
	for name, tc := range map[string]struct{ in, want string }{
		"git":            {"GIT-X(1)\t\t  Git Manual\t\t GIT-X(1)\n\n" + body + "\n\nGit 2.56.1\t 2026-10-17\t GIT-X(1)\n", body},
		"BSD":            {"LS(1)            General Commands Manual            LS(1)\n\n" + body + "\n\nmacOS 27.2        August 31, 2026        macOS 27.2\n", body},
		"no middle":      {"FOO(1ssl)                    FOO(1ssl)\n\n" + body + "\n", body},
		"tight header":   {"GIT-FOR-EACH-REF(1) Git Manual GIT-FOR-EACH-REF(1)\n" + body, body},
		"pages joined":   {"A(1)   M   A(1)\n" + body + "\nv1   2026   A(1)\nB(1)   M   B(1)\n" + body + "\nv1   2026   B(1)\n", body + "\n" + body},
		"no footer":      {"A(1)   M   A(1)\n" + body + "\n       run a, then run a\n", body + "\n       run a, then run a"},
		"not a man page": {"Usage: x\n\nsee   also   x(1)\nyes   or   yes\n", "Usage: x\n\nsee   also   x(1)\nyes   or   yes"},
		"empty":          {"", ""},
	} {
		if got := stripManChrome(tc.in); got != tc.want {
			t.Errorf("%s: got\n%q\nwant\n%q", name, got, tc.want)
		}
	}
}

// Raw help shows by default only where its 80-column text fits or nothing
// else does; ToggleRaw overrides that, for every command and width.
func TestHelpPaneRawHelpDefaultAndToggle(t *testing.T) {
	flagged := &models.Node{Name: "a", Flags: []models.Flag{{Name: "--all"}}, HelpText: "raw a"}
	bare := &models.Node{Name: "b", HelpText: "raw b"}
	h := NewHelpPaneModel(nil)
	shows := func(text string) bool { return strings.Contains(h.View(h.width, 20), text) }

	h.SetSize(36, 20)
	h.SetNode(flagged)
	if shows("raw a") || !shows("Raw help hidden (m shows it)") {
		t.Errorf("narrow pane:\n%s", h.View(36, 20))
	}
	h.SetSize(90, 20)
	if !shows("raw a") {
		t.Error("a wide pane should show the raw help")
	}
	h.SetSize(36, 20)
	if shows("raw a") {
		t.Error("the raw help should hide when the pane narrows")
	}
	h.SetNode(bare)
	if !shows("raw b") {
		t.Error("raw help that is all there is should show")
	}

	h.SetNode(flagged)
	h.ToggleRaw()
	if !shows("raw a") {
		t.Error("ToggleRaw should show the raw help")
	}
	h.SetNode(bare)
	h.SetNode(flagged)
	if !shows("raw a") {
		t.Error("the choice should hold across commands")
	}
	h.ToggleRaw()
	h.SetSize(90, 20)
	if shows("raw a") {
		t.Error("the choice should hold across widths")
	}
}

// Showing the raw help scrolls to it: it is below the parsed sections.
func TestHelpPaneToggleRawScrollsToIt(t *testing.T) {
	node := &models.Node{Name: "a", HelpText: strings.Repeat("raw line\n", 50)}
	for range 40 {
		node.Flags = append(node.Flags, models.Flag{Name: "--all"})
	}
	h := NewHelpPaneModel(nil)
	h.SetSize(36, 20)
	h.SetNode(node)
	h.ToggleRaw()
	if got := strings.Split(h.View(36, 20), "\n")[2]; !strings.Contains(got, "Raw help (m hides it):") {
		t.Errorf("first content line = %q, want the raw help's heading", got)
	}
}

// The title says which lines show, on one line however long the name is.
func TestHelpPaneTitleNamesTheLines(t *testing.T) {
	h := NewHelpPaneModel(nil)
	h.SetSize(36, 20)
	h.SetNode(&models.Node{Name: strings.Repeat("long-name-", 5), HelpText: strings.Repeat("x\n", 119)})
	view := h.View(36, 20)
	if title := strings.Split(view, "\n")[1]; !strings.Contains(title, "… · lines 1-17/120") {
		t.Errorf("title = %q", title)
	}
	if got := lipgloss.Height(view); got != 20 {
		t.Errorf("pane is %d lines tall, want 20", got)
	}
}

func TestToggleRawHelpKey(t *testing.T) {
	m, root := newModalModel(t)
	root.HelpText = "the raw text"
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	selectNode(t, m, root)
	press(m, "H", "m")
	if !m.showHelpPane || !strings.Contains(m.View(), "the raw text") {
		t.Errorf("m should open a hidden help pane on the raw help:\n%s", m.View())
	}
	press(m, "m")
	if strings.Contains(m.View(), "the raw text") {
		t.Errorf("a second m should hide the raw help:\n%s", m.View())
	}
	m.Update(tea.WindowSizeMsg{Width: 60, Height: 24})
	press(m, "m")
	if !strings.Contains(m.View(), "80 columns") {
		t.Errorf("m on a terminal with no help pane should say why:\n%s", m.View())
	}
}
