package tui

import (
	"strings"
	"testing"

	"github.com/aallbrig/treemand/cli/treemand/config"
	"github.com/aallbrig/treemand/cli/treemand/discovery"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

// helpPaneText is the help pane's content, one string.
func helpPaneText(m *Model) string { return strings.Join(m.helpPane.lines, "\n") }

// An empty root says why in the help pane, labels the CLI's text as output,
// and the notice goes once a refresh finds commands (#399).
func TestEmptyRootNotice_explainsThenClearsOnRefresh(t *testing.T) {
	root := &models.Node{Name: "broken", FullPath: []string{"broken"}, Discovered: true,
		HelpText: "broken: cannot load plugin registry"}
	m := NewModel(root, config.DefaultConfig())
	if m.explainEmptyRoot() == nil {
		t.Fatal("an empty root should be re-asked to explain it")
	}

	failed := &models.Node{Name: "broken", FullPath: []string{"broken"}, Discovered: true,
		HelpText: "broken: cannot load plugin registry"}
	m.Update(LazyExpandMsg{Stub: root, Discovered: failed, Refresh: true, Probes: []discovery.ProbeRecord{
		{Name: "broken", Args: []string{"--help"}, Outcome: discovery.ProbeNonZero, ExitCode: 2},
	}})
	got := helpPaneText(m)
	for _, want := range []string{"Discovery found nothing", "broken --help exited 2: broken: cannot load", "Next: try --strategy completions", "Output:\nbroken: cannot load"} {
		if !strings.Contains(got, want) {
			t.Errorf("help pane lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Raw help:") {
		t.Errorf("the CLI's error is labelled as help:\n%s", got)
	}
	if !strings.HasPrefix(m.timedMsg, "found nothing in broken: broken --help exited 2") {
		t.Errorf("status = %q", m.timedMsg)
	}

	fixed := &models.Node{Name: "broken", FullPath: []string{"broken"}, Discovered: true,
		HelpText: "broken works\n\nCommands:\n  mend  Mend things\n",
		Children: []*models.Node{{Name: "mend", FullPath: []string{"broken", "mend"}, Stub: true}}}
	m.Update(LazyExpandMsg{Stub: root, Discovered: fixed, Refresh: true})
	if got := helpPaneText(m); strings.Contains(got, "Discovery found nothing") {
		t.Errorf("notice kept after the refresh found commands:\n%s", got)
	}
	if m.statusMsg != "refreshed broken: 1 command, 0 flags" {
		t.Errorf("status = %q", m.statusMsg)
	}
	if m.explainEmptyRoot() != nil {
		t.Error("a root with commands needs no explaining")
	}
}
