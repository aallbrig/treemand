package tui

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aallbrig/treemand/cli/treemand/discovery"
	"github.com/aallbrig/treemand/cli/treemand/models"
	"github.com/aallbrig/treemand/cli/treemand/presets"
)

// Offline disables live discovery (lazy stub expansion, re-discovery and
// background indexing). The in-browser demo sets it because it runs from a
// pre-built snapshot and cannot spawn the real CLI.
var Offline bool

const offlineMsg = "demo mode: live discovery needs the installed treemand"

// lazyExpandIfStub checks whether the currently selected node is a stub and,
// if so, returns a tea.Cmd that discovers its children asynchronously.
func (m *Model) lazyExpandIfStub() tea.Cmd {
	sel := m.tree.SelectedItem()
	if sel == nil || sel.Kind != SelCommand || !sel.Node.Stub {
		return nil
	}
	if Offline {
		m.statusMsg = offlineMsg
		return nil
	}
	if m.Loading() {
		// Expanding needs the parent's help and flags to compare with; the
		// selected stub is discovered when the load ends (discoverOpening).
		m.statusMsg = sel.Node.Name + " is read once " + m.root.Name + " is discovered"
		return nil
	}
	stub := sel.Node
	m.statusMsg = "discovering " + stub.Name + "…"
	return m.discoverNode(stub, false)
}

// forceExpandSelected re-discovers the currently selected command node
// regardless of whether it is a stub. It uses the same async LazyExpandMsg
// pattern as lazyExpandIfStub so the result patches the live tree.
func (m *Model) forceExpandSelected() tea.Cmd {
	sel := m.tree.SelectedItem()
	if sel == nil || sel.Kind != SelCommand {
		return nil
	}
	if Offline {
		m.statusMsg = offlineMsg
		return nil
	}
	if m.Loading() {
		m.statusMsg = "still discovering " + m.root.Name + "; refresh once it finishes"
		return nil
	}
	m.statusMsg = "discovering " + sel.Node.Name + "…"
	return m.discoverNode(sel.Node, true)
}

// discoverNode discovers node asynchronously and reports the result, with
// the probes it ran, as a LazyExpandMsg. refresh replaces what node knows
// instead of filling in what it lacks.
func (m *Model) discoverNode(node *models.Node, refresh bool) tea.Cmd {
	exp := m.nodeExpander(m.expandEagerBelow())
	return func() tea.Msg {
		var log discovery.ProbeLog
		ctx := discovery.WithProbeLog(context.Background(), &log)
		result, err := exp.Discover(ctx, node.FullPath[1:])
		return LazyExpandMsg{Stub: node, Discovered: result, Err: err, Refresh: refresh, Probes: log.Records()}
	}
}

// explainEmptyRoot re-asks a root that holds nothing (its help failed, or a
// cached tree of such a run) with a probe log, so the result can say why. It
// is nil when the root holds anything.
func (m *Model) explainEmptyRoot() tea.Cmd {
	if Offline || discovery.EmptyReason(m.root, nil) == "" {
		return nil
	}
	return m.discoverNode(m.root, true)
}

// discoverOpening discovers the command the TUI opens on when it is a stub
// the crawl leaves alone, as moving onto it would, so its help is not blank.
func (m *Model) discoverOpening() tea.Cmd {
	sel := m.tree.Selected()
	if Offline || sel == nil || sel == m.root || !sel.Stub {
		return nil
	}
	if chain := pathTo(m.root, sel); m.crawl != nil && len(chain) > 1 && m.crawl.covers(sel, chain[len(chain)-2]) {
		return nil
	}
	discover := m.discoverNode(sel, false)
	return func() tea.Msg {
		msg := discover()
		if found, ok := msg.(LazyExpandMsg); ok {
			found.Opening = true
			return found
		}
		return msg
	}
}

// reportExpansion merges an expand result and says what came of it: why a
// root holds nothing (in the status line and the help pane), what a refresh
// found, or that a node was expanded. The command clears a timed message.
func (m *Model) reportExpansion(msg LazyExpandMsg) tea.Cmd {
	m.applyExpansion(msg)
	m.noteOutcome()
	if msg.Opening {
		return nil
	}
	node := msg.Stub
	if node == m.root {
		if why := discovery.EmptyReason(node, msg.Probes); why != "" {
			m.helpPane.SetNotice(node, emptyNotice(node.Name, why))
			m.setTimedMsg("found nothing in " + node.Name + ": " + why)
			return m.timedMsgCmd()
		}
		m.helpPane.SetNotice(nil, "")
	}
	if msg.Refresh {
		m.statusMsg = fmt.Sprintf("refreshed %s: %s, %s", node.Name,
			plural(len(node.Children), "command"), plural(len(node.Flags), "flag"))
		return nil
	}
	m.statusMsg = "expanded: " + node.Name
	return nil
}

// emptyNotice is the help pane's account of a root discovery found nothing
// under: why, and what to try next.
func emptyNotice(cli, why string) string {
	return "Discovery found nothing\n" + why + "\n\nNext: try --strategy completions, or check that " +
		cli + " runs on its own. Press r to refresh."
}

// plural is "1 command" or "n commands".
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// nodeExpander returns the expander the TUI discovers single nodes with.
// eagerBelow > 0 discovers a node's subcommands too when it lists at most
// that many; 0 leaves them as stubs.
func (m *Model) nodeExpander(eagerBelow int) *discovery.NodeExpander {
	return discovery.NewNodeExpander(m.root.Name, discovery.ExpandOptions{
		EagerBelow: eagerBelow, MaxDepth: -1, Override: m.override,
		HelpSubcommand: presets.HelpSubcommand(m.root.Name),
	})
}

// expandEagerBelow is how many subcommands a node expanded on demand may list
// and still have them discovered with it: the configured stub threshold, as
// in a full discovery, where 0 or less means the default.
func (m *Model) expandEagerBelow() int {
	if m.cfg.StubThreshold <= 0 {
		return discovery.DefaultStubThreshold
	}
	return m.cfg.StubThreshold
}

// applyExpansion merges an expand result into the tree and shows it.
func (m *Model) applyExpansion(msg LazyExpandMsg) {
	exp := m.nodeExpander(0)
	if msg.Refresh {
		exp.Refresh(m.root, msg.Stub, msg.Discovered)
	} else {
		exp.Fill(m.root, msg.Stub, msg.Discovered)
	}
	if msg.Opening {
		m.tree.CountChange()
		m.rebuildKeepingSelection()
	} else {
		m.tree.NodeChanged(msg.Stub)
	}
	m.helpPane.NodeChanged(msg.Stub)
}

// openDocsURL attempts to open a documentation URL for the currently selected
// node. It looks for https:// URLs in the node's description and opens them
// with the system browser. Returns a status message command.
func (m *Model) openDocsURL() tea.Cmd {
	node := m.tree.Selected()
	if node == nil {
		m.statusMsg = "no node selected"
		return nil
	}
	url := extractURL(node.Description)
	if url == "" {
		m.statusMsg = "no docs URL found for " + node.Name
		return nil
	}
	var cmd *exec.Cmd
	switch {
	case isWSL():
		cmd = exec.Command("wslview", url)
	case isMacOS():
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		m.statusMsg = "failed to open browser: " + err.Error()
		return nil
	}
	m.statusMsg = "opened: " + url
	return nil
}

// extractURL returns the first https:// URL found in s, or "".
func extractURL(s string) string {
	const prefix = "https://"
	idx := strings.Index(s, prefix)
	if idx < 0 {
		return ""
	}
	rest := s[idx:]
	// trim at any whitespace or punctuation that terminates a URL
	end := strings.IndexAny(rest, " \t\n\r\"'<>)")
	if end < 0 {
		return rest
	}
	return rest[:end]
}

func isMacOS() bool {
	_, err := exec.LookPath("open")
	_, errX := exec.LookPath("xdg-open")
	return err == nil && errX != nil
}

func isWSL() bool {
	_, err := exec.LookPath("wslview")
	return err == nil
}

// indexMsg reports one finished node of a background "index all" run.
type indexMsg struct {
	ch    <-chan LazyExpandMsg
	msg   LazyExpandMsg
	total int
	done  bool
}

const indexWorkers = 16

// indexAllStubs discovers every undiscovered node one level deep (children
// are left as name-only stubs) so the fuzzy finder can see inside them.
func (m *Model) indexAllStubs() tea.Cmd {
	if Offline {
		m.statusMsg = offlineMsg
		return nil
	}
	if m.Loading() {
		m.statusMsg = "still discovering " + m.root.Name + "; index once it finishes"
		return nil
	}
	var stubs []*models.Node
	m.root.Walk(func(n *models.Node) {
		if n.Stub && len(n.FullPath) > 1 {
			stubs = append(stubs, n)
		}
	})
	if len(stubs) == 0 {
		return nil
	}
	exp := m.nodeExpander(discovery.OneLevel)
	ch := make(chan LazyExpandMsg)
	go func() {
		defer close(ch)
		sem := make(chan struct{}, indexWorkers)
		var wg sync.WaitGroup
		for _, stub := range stubs {
			wg.Add(1)
			sem <- struct{}{}
			go func(stub *models.Node) {
				defer wg.Done()
				defer func() { <-sem }()
				res, err := exp.Discover(context.Background(), stub.FullPath[1:])
				ch <- LazyExpandMsg{Stub: stub, Discovered: res, Err: err}
			}(stub)
		}
		wg.Wait()
	}()
	m.sm.indexTotal = len(stubs)
	m.sm.indexed = 0
	m.sm.indexing = true
	return waitIndex(ch, len(stubs))
}

func waitIndex(ch <-chan LazyExpandMsg, total int) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-ch
		return indexMsg{ch: ch, msg: msg, total: total, done: !ok}
	}
}

// handleIndexMsg applies one background result and schedules the next read.
func (m *Model) handleIndexMsg(im indexMsg) tea.Cmd {
	if im.done {
		m.sm.indexing = false
		m.noteOutcome()
		m.tree.Rebuild()
		m.refreshSearch()
		m.statusMsg = fmt.Sprintf("indexed %d commands", im.total)
		return nil
	}
	if im.msg.Err == nil && im.msg.Discovered != nil {
		m.nodeExpander(0).Fill(m.root, im.msg.Stub, im.msg.Discovered)
		m.tree.CountChange()
		m.helpPane.NodeChanged(im.msg.Stub)
	}
	m.sm.indexed++
	// Re-rank occasionally so results fill in while the user watches.
	if m.sm.active && m.sm.indexed%10 == 0 {
		m.refreshSearch()
	}
	return waitIndex(im.ch, im.total)
}
