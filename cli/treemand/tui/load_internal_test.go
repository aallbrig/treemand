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

// TestLoad_aStubIsReadOnceTheLoadEnds: expanding a stub needs its parent's
// help and flags, which only the loaded tree has.
func TestLoad_aStubIsReadOnceTheLoadEnds(t *testing.T) {
	m, end := loadingModel(t)
	happen(m, listed("alpha"), discovery.NodeStubbed{Path: []string{"tool", "alpha"}})
	if cmd := m.lazyExpandIfStub(); cmd != nil || m.statusMsg == "" {
		t.Errorf("a stub was expanded during the load (%q)", m.statusMsg)
	}
	if cmd := m.indexAllStubs(); cmd != nil {
		t.Error("stubs were indexed during the load")
	}
	finish(m, end, Loaded{Tree: &models.Node{Name: "tool", FullPath: []string{"tool"}, Discovered: true, HelpText: "h",
		Children: []*models.Node{{Name: "alpha", FullPath: []string{"tool", "alpha"}, Stub: true}}}})
	if m.discoverOpening() == nil {
		t.Error("the selected stub is not discovered after the load")
	}
}

// TestLoad_anOverriddenCommandShowsOnce: the override adds "alpha sub" before
// discovery lists it.
func TestLoad_anOverriddenCommandShowsOnce(t *testing.T) {
	m, _ := loadingModel(t)
	m.override = func(root *models.Node) {
		if a := root.Find("alpha"); a != nil && a.Find("sub") == nil {
			a.Children = append(a.Children, &models.Node{Name: "sub", FullPath: []string{"tool", "alpha", "sub"}, Description: "mine"})
		}
	}
	happen(m, listed("alpha"))
	happen(m, discovery.NodeDiscovered{Path: []string{"tool", "alpha"}, Children: []string{"sub"}})
	if kids := m.root.Find("alpha").Children; len(kids) != 1 || kids[0].Description != "mine" {
		t.Errorf("want one overridden sub, got %d: %+v", len(kids), kids)
	}
}

// TestLoad_aClickKeepsTheSelection: a click on the root is as much a choice as
// a key press; moving the mouse is not.
func TestLoad_aClickKeepsTheSelection(t *testing.T) {
	for _, tc := range []struct {
		action tea.MouseAction
		want   string
	}{{tea.MouseActionPress, "tool"}, {tea.MouseActionMotion, "alpha"}} {
		m, _ := loadingModel(t)
		m.Update(tea.MouseMsg{Action: tc.action, Button: tea.MouseButtonLeft, X: 3, Y: 3})
		happen(m, listed("alpha"))
		if sel := m.tree.Selected(); sel == nil || sel.Name != tc.want {
			t.Errorf("mouse action %v: selected %v, want %s", tc.action, sel, tc.want)
		}
	}
}

// TestLoad_theSummaryGoesAway: the message a finished load leaves is cleared
// by a timer, so the key hints come back.
func TestLoad_theSummaryGoesAway(t *testing.T) {
	m, end := loadingModel(t)
	m.cfg.StatusMsgTimeout = 1
	happen(m, listed("alpha"), discovery.NodeDiscovered{Path: []string{"tool", "alpha"}})
	cmd := finish(m, end, Loaded{Tree: &models.Node{Name: "tool", FullPath: []string{"tool"}, Discovered: true, HelpText: "h",
		Children: []*models.Node{{Name: "alpha", FullPath: []string{"tool", "alpha"}, Discovered: true}}}})
	if !strings.HasPrefix(m.timedMsg, "discovered 2 commands") || cmd == nil {
		t.Fatalf("message %q, command %v", m.timedMsg, cmd)
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		msg = batch[len(batch)-1]()
	}
	m.Update(msg)
	if m.timedMsg != "" {
		t.Errorf("the message stayed: %q", m.timedMsg)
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
