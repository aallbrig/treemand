package tui

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aallbrig/treemand/cli/treemand/discovery"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

// Loaded is a finished tree load.
type Loaded struct {
	Tree *models.Node
	// Save, when set, receives the tree on exit if the session discovered
	// anything the load had not.
	Save func(*models.Node) error
}

// openGrace is how long the TUI waits for the tree before it opens without
// it: a cached tree or a fast CLI then shows whole, with no flash of a tree
// that is still growing.
const openGrace = 100 * time.Millisecond

// stopGrace bounds the wait, on exit, for a load that was cancelled to stop
// the processes it started.
const stopGrace = 2 * time.Second

// treeLoad is a tree load running while the TUI is open. The load's goroutines
// only publish events into it; the tree they describe belongs to the UI
// goroutine, which grows it from those events (see growth).
type treeLoad struct {
	crawl   *CrawlOptions // the background discovery that follows, if any
	cancel  context.CancelFunc
	started time.Time

	mu     sync.Mutex
	events []discovery.Event
	signal chan struct{} // holds one token while events wait

	done   chan struct{} // closed once result and err are set
	result Loaded
	err    error

	// UI-goroutine state.
	growth  growth
	touched bool // a key or the mouse was used, so the selection is the user's
}

// loadMsg delivers the events that were waiting, and the end of the load.
type loadMsg struct {
	events []discovery.Event
	done   bool
}

// startLoad opens m, a model of a root known only by name, on a load of its
// tree that runs in the background.
func (m *Model) startLoad(load func(context.Context) (Loaded, error), crawl *CrawlOptions) {
	ctx, cancel := context.WithCancel(context.Background())
	l := &treeLoad{
		crawl: crawl, cancel: cancel, started: time.Now(),
		signal: make(chan struct{}, 1), done: make(chan struct{}),
		growth: newGrowth(m.root),
	}
	m.load = l
	m.helpPane.SetNotice(m.root, "Discovering "+m.root.Name+"…\n\nIts commands appear here as they are read.")
	go func() {
		defer close(l.done)
		l.result, l.err = load(discovery.WithListener(ctx, l.note))
	}()
}

// note is the load's event listener.
func (l *treeLoad) note(e discovery.Event) {
	l.mu.Lock()
	l.events = append(l.events, e)
	l.mu.Unlock()
	select {
	case l.signal <- struct{}{}:
	default:
	}
}

// wait returns the command that delivers whatever happens next.
func (l *treeLoad) wait() tea.Cmd {
	return func() tea.Msg {
		var msg loadMsg
		select {
		case <-l.signal:
		case <-l.done:
			msg.done = true
		}
		l.mu.Lock()
		msg.events, l.events = l.events, nil
		l.mu.Unlock()
		return msg
	}
}

// finishedWithin reports whether the load ends within d.
func (l *treeLoad) finishedWithin(d time.Duration) bool {
	select {
	case <-l.done:
		return true
	case <-time.After(d):
		return false
	}
}

// noteInput records that the user has taken over the selection. Moving the
// mouse over the screen does not count.
func (l *treeLoad) noteInput(msg tea.Msg) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		l.touched = true
	case tea.MouseMsg:
		l.touched = l.touched || msg.Action == tea.MouseActionPress
	}
}

// Loading reports whether the tree is still being loaded.
func (m *Model) Loading() bool { return m.load != nil }

// handleLoad grows the tree by the events that arrived, and takes over the
// loaded tree once there is one.
func (m *Model) handleLoad(msg loadMsg) tea.Cmd {
	l := m.load
	if l == nil {
		return nil
	}
	if !msg.done {
		if l.growth.apply(msg.events) {
			m.treeGrew()
		}
		return l.wait()
	}
	if l.err != nil {
		// There is no tree to stay open for; RunWithOptions returns why.
		m.loadErr = l.err
		m.quitting = true
		return tea.Quit
	}
	hadMsg := m.timedMsg != ""
	m.adoptLoaded()
	next := m.begin()
	if m.timedMsg != "" && !hadMsg {
		return tea.Batch(next, m.timedMsgCmd())
	}
	return next
}

// treeGrew shows what discovery events or the loaded tree added.
func (m *Model) treeGrew() {
	if m.root.Discovered {
		m.helpPane.SetNotice(nil, "")
	}
	if m.override != nil {
		m.override(m.root)
	}
	if !m.load.touched && m.tree.Selected() == m.root {
		m.tree.OpenFirstLevel()
		m.tree.scrollIntoView()
	} else {
		m.rebuildKeepingSelection()
	}
	m.syncSelected()
	if sel := m.tree.Selected(); sel != nil {
		m.helpPane.NodeChanged(sel)
	}
}

// adoptLoaded ends a load that found a tree: the loaded tree becomes the one
// shown, and background discovery of what it lacks starts.
func (m *Model) adoptLoaded() {
	l := m.load
	adoptTree(m.root, l.result.Tree)
	m.save = l.result.Save
	m.root.Discovered = true
	m.treeGrew()
	m.refreshSearch()
	m.load = nil
	l.cancel()
	if l.crawl != nil {
		m.EnableCrawl(*l.crawl)
	}
	if l.growth.done > 1 && !m.Crawling() && m.timedMsg == "" {
		m.setTimedMsg(discoveredSummary(l.growth.done, l.started))
	}
}

// stopLoad ends a load the user did not wait for.
func (m *Model) stopLoad() {
	if m.load != nil {
		m.load.cancel()
		m.load.finishedWithin(stopGrace)
	}
}

// adoptTree makes shown, a node on screen, what loaded is, matching children
// by name. Nodes keep their identity, so the selection and what is expanded
// stay.
func adoptTree(shown, loaded *models.Node) {
	known := make(map[string]*models.Node, len(shown.Children))
	for _, c := range shown.Children {
		known[c.Name] = c
	}
	*shown = *loaded
	shown.Children = make([]*models.Node, len(loaded.Children))
	for i, c := range loaded.Children {
		shown.Children[i] = c
		if old := known[c.Name]; old != nil {
			delete(known, c.Name) // a second child of that name is its own node
			adoptTree(old, c)
			shown.Children[i] = old
		}
	}
}

// growth is the tree as discovery events describe it: names first, then
// whether each command was read, is a stub, or could not be read.
type growth struct {
	nodes map[string]*models.Node // by full command
	// How many of nodes discovery is done with, could not read, and only
	// listed. A command two strategies report counts once.
	done, unread, stubs int
}

func newGrowth(root *models.Node) growth {
	return growth{nodes: map[string]*models.Node{pathKey(root.FullPath): root}}
}

func pathKey(path []string) string { return strings.Join(path, " ") }

// apply changes the tree by events and reports whether any of them did.
func (g *growth) apply(events []discovery.Event) bool {
	changed := false
	for _, e := range events {
		switch e := e.(type) {
		case discovery.NodeDiscovered:
			changed = g.discovered(e) || changed
		case discovery.NodeStubbed:
			if n := g.nodes[pathKey(e.Path)]; n != nil && !n.Discovered && !n.Stub {
				n.Stub = true
				g.stubs++
				changed = true
			}
		}
	}
	return changed
}

// discovered records what e says of its command and lists its children.
func (g *growth) discovered(e discovery.NodeDiscovered) bool {
	n := g.nodes[pathKey(e.Path)]
	if n == nil {
		return false
	}
	if !n.Discovered {
		g.done++
	}
	if n.Stub {
		g.stubs--
	}
	n.Discovered, n.Stub = true, false
	if e.Description != "" {
		n.Description = e.Description
	}
	if e.Unread != "" {
		if n.DiscoveryErr == "" {
			g.unread++
		}
		n.DiscoveryErr = e.Unread
	}
	for _, name := range e.Children {
		path := append(append([]string(nil), e.Path...), name)
		key := pathKey(path)
		if g.nodes[key] != nil {
			continue
		}
		c := n.Find(name) // the override may have added it already
		if c == nil {
			c = &models.Node{Name: name, FullPath: path}
			n.Children = append(n.Children, c)
		}
		g.nodes[key] = c
	}
	return true
}

// discoveryStatus is the status bar's account of discovery: how far it is
// while it runs, and afterwards that the tree is partial, if it is.
func (m *Model) discoveryStatus() string {
	switch {
	case m.Loading():
		g := &m.load.growth
		return progressText(g.done, len(g.nodes)-g.stubs, g.unread)
	case m.Crawling():
		return m.crawlProgress()
	case m.unread > 0:
		return fmt.Sprintf("partial tree ⚠%d", m.unread)
	}
	return ""
}

// noteOutcome updates the partial-tree label from the tree itself, so cached
// and fresh trees agree.
func (m *Model) noteOutcome() {
	m.unread = 0
	if o := models.OutcomeOf(m.root); o.Status == models.StatusPartial {
		m.unread = len(o.Unread)
	}
}
