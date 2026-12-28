package discovery

import (
	"context"
	"errors"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// recorded runs fn under a listener and returns the events it published,
// each without its duration, which no test can predict.
func recorded(fn func(ctx context.Context)) []Event {
	var events []Event
	fn(WithListener(context.Background(), func(e Event) {
		if a, ok := e.(HelpAttempted); ok {
			a.Duration = 0
			e = a
		}
		events = append(events, e)
	}))
	return events
}

// about returns the events of one command, in order.
func about(events []Event, path ...string) []Event {
	var out []Event
	for _, e := range events {
		var p []string
		switch e := e.(type) {
		case HelpAttempted:
			p = e.Path
		case NodeDiscovered:
			p = e.Path
		case NodeStubbed:
			p = e.Path
		case StubExpanded:
			p = e.Path
		}
		if slices.Equal(p, path) {
			out = append(out, e)
		}
	}
	return out
}

func wantEvents(t *testing.T, what string, got []Event, want ...Event) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got %+v\nwant %+v", what, got, want)
	}
}

func TestEvents_aNodeIsAttemptedThenDiscoveredAndParentsComeFirst(t *testing.T) {
	cli := &fakeCLI{answer: shortOnly}
	events := recorded(func(ctx context.Context) {
		if _, err := Run(ctx, []Discoverer{cli.discoverer(2)}, "formcli"); err != nil {
			t.Fatal(err)
		}
	})
	root := []string{"formcli"}
	wantEvents(t, "the root", about(events, root...),
		HelpAttempted{Path: root, Form: "--help", Outcome: AttemptRejected},
		HelpAttempted{Path: root, Form: "-h", Outcome: AttemptRead},
		NodeDiscovered{Path: root, Children: []string{"alpha", "beta", "gamma"}, Description: "alpha first"},
	)
	alpha := []string{"formcli", "alpha"}
	wantEvents(t, "alpha", about(events, alpha...),
		HelpAttempted{Path: alpha, Form: "-h", Outcome: AttemptRead},
		NodeDiscovered{Path: alpha, Flags: 1},
	)
	if !reflect.DeepEqual(events[:3], about(events, root...)) {
		t.Errorf("the root's events are not first: %+v", events)
	}
	wantEvents(t, "the last event", events[len(events)-1:], StrategiesMerged{Strategies: []string{"help"}})
}

func TestEvents_anUnreadNodeSaysWhy(t *testing.T) {
	cli := &fakeCLI{answer: func(args []string) reply {
		if firstArg(args) == "alpha" {
			return reply{delay: time.Minute}
		}
		return flagOnly(args)
	}}
	events := recorded(func(ctx context.Context) {
		d := cli.discoverer(2)
		d.Timeout = 300 * time.Millisecond
		if _, err := d.Discover(ctx, "formcli", nil); err != nil {
			t.Fatal(err)
		}
	})
	alpha := []string{"formcli", "alpha"}
	wantEvents(t, "alpha", about(events, alpha...),
		HelpAttempted{Path: alpha, Form: "--help", Outcome: AttemptTimedOut},
		NodeDiscovered{Path: alpha, Unread: "could not get help: timed out"},
	)
}

func TestEvents_stubsCarryTheThresholdTheyCrossed(t *testing.T) {
	cli := &fakeCLI{answer: flagOnly}
	events := recorded(func(ctx context.Context) {
		d := cli.discoverer(2)
		d.StubThreshold = 1
		if _, err := d.Discover(ctx, "formcli", nil); err != nil {
			t.Fatal(err)
		}
	})
	alpha := []string{"formcli", "alpha"}
	wantEvents(t, "alpha", about(events, alpha...), NodeStubbed{Path: alpha, Threshold: 1})
}

func TestEvents_expandingAStubIsPublished(t *testing.T) {
	cli := &fakeCLI{answer: flagOnly}
	alpha := []string{"formcli", "alpha"}
	events := recorded(func(ctx context.Context) {
		if _, err := NewNodeExpander("formcli", ExpandOptions{MaxDepth: -1, Launcher: cli}).Discover(ctx, alpha[1:]); err != nil {
			t.Fatal(err)
		}
	})
	wantEvents(t, "alpha", about(events, alpha...),
		HelpAttempted{Path: alpha, Form: "--help", Outcome: AttemptRead},
		NodeDiscovered{Path: alpha, Flags: 1},
		StubExpanded{Path: alpha},
	)
}

func TestAttemptOutcome(t *testing.T) {
	flag := Probe{Path: []string{"a"}, Args: []string{"a", "--help"}}
	launched := func(r Result) Result { r.Launched = true; return r }
	for name, c := range map[string]struct {
		p    Probe
		r    Result
		text string
		want AttemptOutcome
	}{
		"help":                     {flag, launched(Result{}), "Usage: x a [flags]", AttemptRead},
		"help with a failing exit": {flag, launched(Result{Err: errors.New("exit status 1")}), "Does a.\n\nFlags:\n  -f  force", AttemptRead},
		"nothing printed":          {flag, launched(Result{}), "", AttemptRejected},
		"an error":                 {flag, launched(Result{}), "error: unknown flag", AttemptRejected},
		"a refusal with the usage": {flag, launched(Result{}), "x: illegal option -- -\nusage: x [-pv] dir", AttemptRead},
		"its own time ran out":     {flag, launched(Result{TimedOut: true, Err: context.DeadlineExceeded}), "", AttemptTimedOut},
		"the run's time ran out":   {flag, launched(Result{Cancelled: true, Err: context.DeadlineExceeded}), "", AttemptTimedOut},
		"lost a race":              {flag, launched(Result{Cancelled: true, Err: context.Canceled}), "", ""},
		"never launched":           {flag, Result{Err: ErrUndocumentedWord}, "", ""},
		"could not start":          {flag, launched(Result{Err: &exec.Error{Name: "x", Err: exec.ErrNotFound}}), "", AttemptFailed},
	} {
		t.Run(name, func(t *testing.T) {
			if got := attemptOutcome(c.p, c.r, c.text); got != c.want {
				t.Errorf("attemptOutcome = %q, want %q", got, c.want)
			}
		})
	}
}

func TestFormOf(t *testing.T) {
	for want, p := range map[string]Probe{
		"--help":      {Path: []string{"a", "b"}, Args: []string{"a", "b", "--help"}},
		"--help all":  {Args: []string{"--help", "all"}},
		"help":        {Path: []string{"a"}, Args: []string{"a", "help"}},
		"help <path>": {Path: []string{"a"}, Args: []string{"help", "a"}},
		"list":        {Args: []string{"list"}},
	} {
		if got := formOf(p); got != want {
			t.Errorf("formOf(%v) = %q, want %q", p.Args, got, want)
		}
	}
}

func TestWithListener_bothListenersHearEveryEvent(t *testing.T) {
	var outer, inner int
	ctx := WithListener(context.Background(), func(Event) { outer++ })
	ctx = WithListener(ctx, func(Event) { inner++ })
	Publish(ctx, CacheHit{})
	Publish(context.Background(), CacheHit{}) // nobody listens
	if outer != 1 || inner != 1 {
		t.Errorf("outer heard %d, inner %d; want 1 each", outer, inner)
	}
}

func TestExpandStubs_aStubTheTimeLimitCutOffIsMarkedUnread(t *testing.T) {
	cli := &fakeCLI{answer: flagOnly}
	d := cli.discoverer(1)
	d.ChildrenAsStubs = true
	root, err := d.Discover(context.Background(), "formcli", nil)
	if err != nil {
		t.Fatal(err)
	}
	late, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	ExpandStubs(late, root, "formcli", 1, 1, ExpandOptions{Launcher: cli}, nil)
	alpha := root.Children[0]
	if !alpha.Stub || !strings.Contains(alpha.DiscoveryErr, "time limit passed") {
		t.Errorf("alpha = stub %v, err %q; want a stub that says the time limit passed", alpha.Stub, alpha.DiscoveryErr)
	}
	ExpandStubs(context.Background(), root, "formcli", 1, 1, ExpandOptions{Launcher: cli}, nil)
	if alpha.Stub || alpha.DiscoveryErr != "" {
		t.Errorf("alpha = stub %v, err %q after a full expansion; want it filled and the mark gone", alpha.Stub, alpha.DiscoveryErr)
	}
}
