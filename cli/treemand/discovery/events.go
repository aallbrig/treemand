package discovery

import (
	"context"
	"sync"
	"time"

	"github.com/aallbrig/treemand/cli/treemand/models"
)

// An Event is something that happened during discovery (see Discovery event
// in GLOSSARY.md), as plain data. Paths are full: the CLI's name comes first.
//
// A tree load publishes Requested first and Finished last,
// around either a CacheHit or the discovery itself. A command's HelpAttempted
// events come before its NodeDiscovered, and a parent's NodeDiscovered before
// its children's. Events of sibling commands interleave.
//
// Events are internal: they are not part of any output format.
type Event interface {
	// EventName is the event's name in snake case.
	EventName() string
}

// Requested opens a tree load.
type Requested struct {
	CLI        string
	Strategies []string
	Depth      int // -1 is unlimited
}

// CacheHit reports that the tree came from the cache.
type CacheHit struct{ CLI string }

// CacheMissed reports that the cache was asked and had no usable tree. A
// load that skips the cache (--no-cache, --refresh) publishes neither.
type CacheMissed struct {
	CLI    string
	Reason string // "no entry", "expired" or "binary changed"
}

// AttemptOutcome is how a help attempt ended.
type AttemptOutcome string

// The outcomes of a help attempt.
const (
	AttemptRead     AttemptOutcome = "read"      // it printed help
	AttemptRejected AttemptOutcome = "rejected"  // it printed an error, or nothing
	AttemptTimedOut AttemptOutcome = "timed_out" // it ran out of its own time or the run's
	AttemptFailed   AttemptOutcome = "failed"    // the CLI could not be started
)

// HelpAttempted reports one finished help attempt. An attempt that lost a
// race to another form was stopped, not finished, and publishes nothing.
type HelpAttempted struct {
	Path     []string
	Form     string // "--help", "-h", "help", "help <path>", "--help all" or "list"
	Outcome  AttemptOutcome
	Duration time.Duration
}

// NodeDiscovered reports a command discovery is done asking about.
type NodeDiscovered struct {
	Path     []string
	Children []string // the subcommands the tree gets from it, by name
	Flags    int
	// Description is what the command's own help says it does.
	Description string
	// Unread says why the command's help could not be read; "" when it was.
	Unread string
}

// NodeStubbed reports a subcommand listed but not discovered.
type NodeStubbed struct {
	Path []string
	// Threshold is the stub threshold its parent's subcommands exceeded, or 0
	// when the caller asked for stubs to expand them itself.
	Threshold int
}

// StrategiesMerged reports that the results of the strategies that found
// something became one tree.
type StrategiesMerged struct{ Strategies []string }

// StubExpanded reports a command discovered on its own, below a tree that
// was already loaded.
type StubExpanded struct{ Path []string }

// TreeCached reports that the tree was written to the cache.
type TreeCached struct{ CLI string }

// Finished closes a tree load: a complete tree, a partial one with
// the commands it lacks, or a failed discovery with the reason.
type Finished struct {
	CLI     string
	Outcome models.Outcome
}

// EventName implements Event.
func (Requested) EventName() string { return "discovery_requested" }

// EventName implements Event.
func (CacheHit) EventName() string { return "cache_hit" }

// EventName implements Event.
func (CacheMissed) EventName() string { return "cache_missed" }

// EventName implements Event.
func (HelpAttempted) EventName() string { return "help_attempted" }

// EventName implements Event.
func (NodeDiscovered) EventName() string { return "node_discovered" }

// EventName implements Event.
func (NodeStubbed) EventName() string { return "node_stubbed" }

// EventName implements Event.
func (StrategiesMerged) EventName() string { return "strategies_merged" }

// EventName implements Event.
func (StubExpanded) EventName() string { return "stub_expanded" }

// EventName implements Event.
func (TreeCached) EventName() string { return "tree_cached" }

// EventName implements Event.
func (Finished) EventName() string { return "discovery_finished" }

type listenerKey struct{}

// WithListener returns a context under which every discovery event is passed
// to listen, one at a time, on the goroutine that caused it: listen must
// return quickly. A listener already on ctx keeps receiving events too.
func WithListener(ctx context.Context, listen func(Event)) context.Context {
	outer, _ := ctx.Value(listenerKey{}).(func(Event))
	var mu sync.Mutex
	return context.WithValue(ctx, listenerKey{}, func(e Event) {
		mu.Lock()
		defer mu.Unlock()
		listen(e)
		if outer != nil {
			outer(e)
		}
	})
}

// Publish passes e to the context's listener, if it has one.
func Publish(ctx context.Context, e Event) {
	if listen, ok := ctx.Value(listenerKey{}).(func(Event)); ok {
		listen(e)
	}
}

// publishNode publishes n, a node discovery is done with, as discovered.
func publishNode(ctx context.Context, n *models.Node) {
	e := NodeDiscovered{Path: n.FullPath, Flags: len(n.Flags), Description: n.Description, Unread: n.DiscoveryErr}
	for _, c := range n.Children {
		e.Children = append(e.Children, c.Name)
	}
	Publish(ctx, e)
}

// Tally counts events as they arrive. Its Note is a listener; the counts may
// be read from any goroutine while discovery runs.
type Tally struct {
	mu       sync.Mutex
	nodes    int
	unread   int
	attempts map[AttemptOutcome]int
}

// Note counts e.
func (t *Tally) Note(e Event) {
	t.mu.Lock()
	defer t.mu.Unlock()
	switch e := e.(type) {
	case HelpAttempted:
		if t.attempts == nil {
			t.attempts = map[AttemptOutcome]int{}
		}
		t.attempts[e.Outcome]++
	case NodeDiscovered:
		t.nodes++
		if e.Unread != "" {
			t.unread++
		}
	}
}

// Nodes is how many commands discovery is done asking about, and how many of
// those it could not read.
func (t *Tally) Nodes() (done, unread int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.nodes, t.unread
}

// Attempts is how many help attempts ended with o.
func (t *Tally) Attempts(o AttemptOutcome) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.attempts[o]
}
