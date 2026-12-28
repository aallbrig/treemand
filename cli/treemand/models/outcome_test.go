package models_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/aallbrig/treemand/cli/treemand/models"
)

func TestOutcomeOf(t *testing.T) {
	unread := func(name string) *models.Node {
		return &models.Node{Name: name, FullPath: []string{"x", name}, Discovered: true, DiscoveryErr: models.UnreadPrefix + "timed out"}
	}
	good := &models.Node{Name: "good", FullPath: []string{"x", "good"}, Discovered: true}
	stub := &models.Node{Name: "lazy", FullPath: []string{"x", "lazy"}, Stub: true}
	root := func(err string, kids ...*models.Node) *models.Node {
		return &models.Node{Name: "x", FullPath: []string{"x"}, Discovered: true, DiscoveryErr: err, Children: kids}
	}
	for name, c := range map[string]struct {
		root    *models.Node
		want    models.Outcome
		summary string
	}{
		"stubs do not make a tree incomplete": {
			root: root("", good, stub), want: models.Outcome{Status: "complete"},
		},
		"one unread command": {
			root:    root("", good, unread("slow")),
			want:    models.Outcome{Status: "partial", Unread: []models.UnreadCommand{{Command: "x slow", Reason: "timed out"}}},
			summary: "partial tree: 1 command could not be read",
		},
		"two unread commands": {
			root: root("", unread("a"), unread("b")),
			want: models.Outcome{Status: "partial", Unread: []models.UnreadCommand{
				{Command: "x a", Reason: "timed out"}, {Command: "x b", Reason: "timed out"},
			}},
			summary: "partial tree: 2 commands could not be read",
		},
		"an unread root is a failure": {
			root:    root(models.UnreadPrefix + "no help output from x"),
			want:    models.Outcome{Status: "failed", Unread: []models.UnreadCommand{{Command: "x", Reason: "no help output from x"}}},
			summary: "discovery failed: no help output from x",
		},
		"an unread root another strategy filled is partial": {
			root:    root(models.UnreadPrefix+"timed out", good),
			want:    models.Outcome{Status: "partial", Unread: []models.UnreadCommand{{Command: "x", Reason: "timed out"}}},
			summary: "partial tree: 1 command could not be read",
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := models.OutcomeOf(c.root)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("OutcomeOf = %+v, want %+v", got, c.want)
			}
			if got.Summary() != c.summary {
				t.Errorf("Summary = %q, want %q", got.Summary(), c.summary)
			}
			if out := c.root.ForOutput(); out.Discovery == nil || c.root.Discovery != nil {
				t.Error("ForOutput must label the copy and leave the tree alone")
			}
		})
	}
}

func TestFailedOutcome(t *testing.T) {
	o := models.FailedOutcome("x", errors.New("help for x timed out"))
	if o.Status != models.StatusFailed || o.Unread[0].Command != "x" || o.Summary() != "discovery failed: help for x timed out" {
		t.Errorf("FailedOutcome = %+v (%q)", o, o.Summary())
	}
}
