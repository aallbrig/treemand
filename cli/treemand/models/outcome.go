package models

import (
	"fmt"
	"strings"
)

// How a discovery ended, as Outcome.Status reports it (see GLOSSARY.md).
const (
	// StatusComplete: every command discovery tried was read. Stubs and a
	// depth limit do not make a tree incomplete.
	StatusComplete = "complete"
	// StatusPartial: at least one command discovery tried was not read.
	StatusPartial = "partial"
	// StatusFailed: the root itself was not read, so there is no tree.
	StatusFailed = "failed"
)

// Outcome says how complete a tree is and which commands it lacks.
type Outcome struct {
	Status string `json:"status" yaml:"status"`
	// Unread are the commands whose help was asked for and not read.
	Unread []UnreadCommand `json:"unread,omitempty" yaml:"unread,omitempty"`
}

// UnreadCommand is a command discovery could not read, and why.
type UnreadCommand struct {
	Command string `json:"command" yaml:"command"`
	Reason  string `json:"reason" yaml:"reason"`
}

// UnreadPrefix starts the DiscoveryErr of a node whose help was not read; the
// reason follows it.
const UnreadPrefix = "could not get help: "

// OutcomeOf reads a tree's outcome from its nodes' DiscoveryErr, so a cached
// tree reports the same one as the discovery that built it.
func OutcomeOf(root *Node) Outcome {
	o := Outcome{Status: StatusComplete}
	root.Walk(func(n *Node) {
		if n.DiscoveryErr != "" {
			o.Unread = append(o.Unread, UnreadCommand{
				Command: n.FullCommand(), Reason: strings.TrimPrefix(n.DiscoveryErr, UnreadPrefix),
			})
		}
	})
	switch {
	case len(o.Unread) == 0:
	case root.DiscoveryErr != "" && root.HelpText == "" &&
		len(root.Children) == 0 && len(root.Flags) == 0 && len(root.Positionals) == 0:
		o.Status = StatusFailed
	default:
		o.Status = StatusPartial
	}
	return o
}

// FailedOutcome is the outcome of a discovery that returned no tree at all.
func FailedOutcome(cli string, err error) Outcome {
	return Outcome{Status: StatusFailed, Unread: []UnreadCommand{{Command: cli, Reason: err.Error()}}}
}

// Summary is the outcome as a phrase, or "" for a complete tree.
func (o Outcome) Summary() string {
	switch o.Status {
	case StatusFailed:
		if len(o.Unread) > 0 {
			return "discovery failed: " + o.Unread[0].Reason
		}
		return "discovery failed"
	case StatusPartial:
		if len(o.Unread) == 1 {
			return "partial tree: 1 command could not be read"
		}
		return fmt.Sprintf("partial tree: %d commands could not be read", len(o.Unread))
	}
	return ""
}

// ForOutput is a shallow copy of root carrying what only a rendered root
// has: the schema version and the outcome.
func (n *Node) ForOutput() *Node {
	out := *n
	o := OutcomeOf(n)
	out.SchemaVersion, out.Discovery = SchemaVersion, &o
	return &out
}
