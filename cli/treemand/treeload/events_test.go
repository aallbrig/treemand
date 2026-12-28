package treeload_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/aallbrig/treemand/cli/treemand/discovery"
	"github.com/aallbrig/treemand/cli/treemand/models"
	"github.com/aallbrig/treemand/cli/treemand/treeload"
)

// loadEvents loads req and returns the names of the events published, and
// the outcome the last of them reports.
func (h *harness) loadEvents(t *testing.T, req treeload.Request) (names []string, outcome models.Outcome) {
	t.Helper()
	var last discovery.Event
	ctx := discovery.WithListener(context.Background(), func(e discovery.Event) {
		name := e.EventName()
		if m, ok := e.(discovery.CacheMissed); ok {
			name += ": " + m.Reason
		}
		names = append(names, name)
		last = e
	})
	_, _ = h.loader.Load(ctx, req) // a failure is what Finished reports
	done, ok := last.(discovery.Finished)
	if !ok {
		t.Fatalf("the last event is %T, want Finished; events: %v", last, names)
	}
	return names, done.Outcome
}

func wantNames(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("events = %v, want %v", got, want)
	}
}

func TestLoadEvents_aCompleteTreeIsDiscoveredCachedThenHit(t *testing.T) {
	h := newHarness(smallTree)
	req := request(t)
	names, outcome := h.loadEvents(t, req)
	wantNames(t, names, "discovery_requested", "cache_missed: no entry", "node_discovered", "node_discovered",
		"strategies_merged", "tree_cached", "discovery_finished")
	if outcome.Status != models.StatusComplete {
		t.Errorf("outcome = %+v, want complete", outcome)
	}
	names, _ = h.loadEvents(t, req)
	wantNames(t, names, "discovery_requested", "cache_hit", "discovery_finished")

	req.Cache = treeload.Bypass
	names, _ = h.loadEvents(t, req)
	wantNames(t, names, "discovery_requested", "node_discovered", "node_discovered", "strategies_merged", "discovery_finished")
}

func TestLoadEvents_aPartialTreeKeepsItsOutcomeInTheCache(t *testing.T) {
	h := newHarness(func() *models.Node {
		tree := smallTree()
		tree.Children[0].DiscoveryErr = models.UnreadPrefix + "timed out"
		return tree
	})
	req := request(t)
	want := models.Outcome{Status: models.StatusPartial, Unread: []models.UnreadCommand{{Command: cli + " alpha", Reason: "timed out"}}}
	for _, from := range []string{"discovery", "the cache"} {
		if _, got := h.loadEvents(t, req); !reflect.DeepEqual(got, want) {
			t.Errorf("outcome from %s = %+v, want %+v", from, got, want)
		}
	}
}

func TestLoadEvents_aFailedDiscoveryFinishesWithTheReason(t *testing.T) {
	h := newHarness(smallTree)
	h.fake.err = errors.New("help for it timed out")
	names, outcome := h.loadEvents(t, request(t))
	wantNames(t, names, "discovery_requested", "cache_missed: no entry", "discovery_finished")
	if outcome.Status != models.StatusFailed || len(outcome.Unread) != 1 || outcome.Unread[0].Command != cli {
		t.Errorf("outcome = %+v, want failed with the root's reason", outcome)
	}
}

func TestLoadEvents_aMissSaysTheBinaryChanged(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake CLI is a shell script")
	}
	bin := filepath.Join(t.TempDir(), "changing")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	h := newHarness(smallTree)
	req := request(t)
	req.CLI = bin
	write("echo 1\n")
	h.loadEvents(t, req)
	write("echo a longer second build\n")
	names, _ := h.loadEvents(t, req)
	if len(names) < 2 || names[1] != "cache_missed: binary changed" {
		t.Errorf("events = %v, want the miss to say the binary changed", names)
	}
}

// launcher is a CLI with one command, alpha. A call answers does not accept
// hangs until it is stopped.
type launcher struct{ answers func(args []string) bool }

func (l launcher) Launch(ctx context.Context, _ string, args, _ []string) ([]byte, error) {
	if !l.answers(args) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if args[0] == "alpha" {
		return []byte("Usage:\n  x alpha [flags]\n\nFlags:\n  -f, --force  force it\n"), nil
	}
	return []byte("x does things\n\nUsage:\n  x [command]\n\nAvailable Commands:\n  alpha  first\n\nFlags:\n  -v, --verbose  verbose\n"), nil
}

// The whole sequence of a load, over a fake CLI: what #419 asks for.
func TestLoadEvents_theSequenceOverAFakeCLI(t *testing.T) {
	attempt := func(outcome discovery.AttemptOutcome, path ...string) discovery.Event {
		return discovery.HelpAttempted{Path: append([]string{cli}, path...), Form: "--help", Outcome: outcome}
	}
	requested := discovery.Requested{CLI: cli, Strategies: []string{"help"}, Depth: 2}
	missed := discovery.CacheMissed{CLI: cli, Reason: "no entry"}
	root := discovery.NodeDiscovered{Path: []string{cli}, Children: []string{"alpha"}, Flags: 1, Description: "x does things"}
	merged := discovery.StrategiesMerged{Strategies: []string{"help"}}
	finished := func(status string, unread ...models.UnreadCommand) discovery.Event {
		return discovery.Finished{CLI: cli, Outcome: models.Outcome{Status: status, Unread: unread}}
	}
	for name, c := range map[string]struct {
		answers func(args []string) bool
		want    []discovery.Event
	}{
		"a complete tree": {
			answers: func([]string) bool { return true },
			want: []discovery.Event{
				requested, missed,
				attempt(discovery.AttemptRead), root,
				attempt(discovery.AttemptRead, "alpha"), discovery.NodeDiscovered{Path: []string{cli, "alpha"}, Flags: 1},
				merged, discovery.TreeCached{CLI: cli}, finished(models.StatusComplete),
			},
		},
		"a partial tree": {
			answers: func(args []string) bool { return args[0] != "alpha" },
			want: []discovery.Event{
				requested, missed,
				attempt(discovery.AttemptRead), root,
				attempt(discovery.AttemptTimedOut, "alpha"),
				discovery.NodeDiscovered{Path: []string{cli, "alpha"}, Unread: models.UnreadPrefix + "timed out"},
				merged, discovery.TreeCached{CLI: cli},
				finished(models.StatusPartial, models.UnreadCommand{Command: cli + " alpha", Reason: "timed out"}),
			},
		},
		"a failed root": {
			answers: func([]string) bool { return false },
			want: []discovery.Event{
				requested, missed,
				finished(models.StatusFailed, models.UnreadCommand{
					Command: cli, Reason: "help for " + cli + " timed out",
				}),
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			loader := treeload.Loader{NewDiscoverers: func(treeload.Request, bool) []discovery.Discoverer {
				d := discovery.NewHelpDiscoverer(2)
				d.Launcher, d.Timeout = launcher{c.answers}, 200*time.Millisecond
				return []discovery.Discoverer{d}
			}}
			var got []discovery.Event
			timedOut := 0
			ctx := discovery.WithListener(context.Background(), func(e discovery.Event) {
				if a, ok := e.(discovery.HelpAttempted); ok {
					a.Duration = 0
					e = a
					// A hanging root races both flag forms and is retried: count
					// those attempts, whose order is not fixed.
					if len(a.Path) == 1 && a.Outcome == discovery.AttemptTimedOut {
						timedOut++
						return
					}
				}
				got = append(got, e)
			})
			_, err := loader.Load(ctx, request(t))
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("events:\n got %+v\nwant %+v", got, c.want)
			}
			if failed := name == "a failed root"; failed != (err != nil) || failed != (timedOut >= 2) {
				t.Errorf("err = %v with %d timed-out root attempts", err, timedOut)
			}
		})
	}
}
