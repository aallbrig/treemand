package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aallbrig/treemand/cli/treemand/config"
	"github.com/aallbrig/treemand/cli/treemand/discovery"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

// loadingModel is a TUI open on a load of "tool" that ends, with what the test
// sends on the returned channel, when the test says so.
func loadingModel(t *testing.T) (*Model, chan Loaded) {
	t.Helper()
	m := NewModel(&models.Node{Name: "tool", FullPath: []string{"tool"}}, config.DefaultConfig())
	end := make(chan Loaded, 1)
	m.startLoad(func(ctx context.Context) (Loaded, error) {
		select {
		case l := <-end:
			if l.Tree == nil {
				return l, errTest
			}
			return l, nil
		case <-ctx.Done():
			return Loaded{}, ctx.Err()
		}
	}, nil)
	t.Cleanup(m.stopLoad)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return m, end
}

// happen publishes events as the load would and delivers them.
func happen(m *Model, events ...discovery.Event) {
	for _, e := range events {
		m.load.note(e)
	}
	m.Update(m.load.wait()())
}

// finish ends the load with tree and delivers the end.
func finish(m *Model, end chan Loaded, l Loaded) tea.Cmd {
	end <- l
	<-m.load.done
	_, cmd := m.Update(loadMsg{done: true})
	return cmd
}

func listed(names ...string) discovery.NodeDiscovered {
	return discovery.NodeDiscovered{Path: []string{"tool"}, Children: names, Description: "a tool"}
}

func TestLoad_eventsGrowAndLabelTheTree(t *testing.T) {
	m, end := loadingModel(t)
	if view := m.View(); !strings.Contains(view, "Discovering tool") {
		t.Errorf("the opening frame does not say what is happening:\n%s", view)
	}
	happen(m, listed("alpha", "beta", "gamma"))
	if sel := m.tree.Selected(); sel == nil || sel.Name != "alpha" {
		t.Fatalf("selected %v, want the first command", sel)
	}
	if got := m.discoveryStatus(); got != "discovering… 1/4" {
		t.Errorf("status = %q", got)
	}
	happen(m,
		discovery.NodeDiscovered{Path: []string{"tool", "alpha"}, Description: "does alpha"},
		discovery.NodeDiscovered{Path: []string{"tool", "beta"}, Unread: models.UnreadPrefix + "timed out"},
		discovery.NodeStubbed{Path: []string{"tool", "gamma"}, Threshold: 1},
		// A second strategy's report of a command counts once.
		discovery.NodeDiscovered{Path: []string{"tool", "alpha"}},
	)
	view := m.View()
	for _, want := range []string{"does alpha", helpFailed, notDiscovered, "discovering… 3/3 ⚠1"} {
		if !strings.Contains(view, want) {
			t.Errorf("no %q in\n%s", want, view)
		}
	}

	// The loaded tree takes over without moving the selection.
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	beta := m.tree.Selected()
	loaded := &models.Node{Name: "tool", FullPath: []string{"tool"}, Discovered: true, HelpText: "h", Children: []*models.Node{
		{Name: "new", FullPath: []string{"tool", "new"}, Discovered: true},
		{Name: "alpha", FullPath: []string{"tool", "alpha"}, Discovered: true, Flags: []models.Flag{{Name: "--force"}}},
		{Name: "beta", FullPath: []string{"tool", "beta"}, Discovered: true, DiscoveryErr: models.UnreadPrefix + "timed out"},
	}}
	finish(m, end, Loaded{Tree: loaded})
	if m.Loading() || m.tree.Selected() != beta || beta.Name != "beta" {
		t.Errorf("after the load: loading %v, selected %v", m.Loading(), m.tree.Selected())
	}
	if len(m.root.Children) != 3 || len(m.root.Children[1].Flags) != 1 {
		t.Errorf("the loaded tree was not adopted: %+v", m.root.Children)
	}
	if got := m.discoveryStatus(); got != "partial tree ⚠1" {
		t.Errorf("status after a partial load = %q", got)
	}
	if view := m.View(); !strings.Contains(view, "Its help could not be read: timed out") {
		t.Errorf("the help pane does not say why beta was not read:\n%s", view)
	}
}

// TestLoad_whatTheUserExpandedIsKept: a stub expanded during the load keeps
// its commands when the loaded tree still has it as a stub.
func TestLoad_whatTheUserExpandedIsKept(t *testing.T) {
	m, end := loadingModel(t)
	happen(m, listed("alpha"), discovery.NodeStubbed{Path: []string{"tool", "alpha"}})
	alpha := m.root.Find("alpha")
	m.Update(LazyExpandMsg{Stub: alpha, Discovered: &models.Node{Name: "alpha", FullPath: []string{"tool", "alpha"}, HelpText: "h",
		Children: []*models.Node{{Name: "deep", FullPath: []string{"tool", "alpha", "deep"}, Stub: true}}}})
	finish(m, end, Loaded{Tree: &models.Node{Name: "tool", FullPath: []string{"tool"}, Discovered: true, HelpText: "h",
		Children: []*models.Node{{Name: "alpha", FullPath: []string{"tool", "alpha"}, Stub: true}}}})
	if got := m.root.Find("alpha"); got != alpha || got.Find("deep") == nil || m.tree.Patches() == 0 {
		t.Errorf("the user's expansion was lost: %+v", got)
	}
}

func TestLoad_aFailureClosesTheTUIWithItsReason(t *testing.T) {
	m, end := loadingModel(t)
	cmd := finish(m, end, Loaded{})
	if cmd == nil || !errors.Is(m.loadErr, errTest) {
		t.Fatalf("loadErr = %v", m.loadErr)
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("the TUI stayed open without a tree")
	}
}

// TestLoad_aDialogDoesNotStopTheTree: events delivered while a dialog is open
// still reach the tree, and refreshing waits for the load.
func TestLoad_aDialogDoesNotStopTheTree(t *testing.T) {
	m, _ := loadingModel(t)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	happen(m, listed("alpha"))
	if m.root.Find("alpha") == nil {
		t.Error("an open dialog dropped discovery events")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if cmd := m.forceExpandSelected(); cmd != nil || !strings.Contains(m.statusMsg, "still discovering") {
		t.Errorf("a refresh ran during the load (%q)", m.statusMsg)
	}
}
