package e2e

import (
	"encoding/json"
	"strings"
	"testing"
)

type outcomeDoc struct {
	Discovery struct {
		Status string `json:"status"`
		Unread []struct {
			Command string `json:"command"`
			Reason  string `json:"reason"`
		} `json:"unread"`
	} `json:"discovery"`
}

func outcomeJSON(t *testing.T, cli string) outcomeDoc {
	t.Helper()
	r := run(t, limit, nil, "--no-cache", "--output=json", cli)
	if r.exit != 0 {
		t.Fatalf("exit %d, stderr: %s", r.exit, r.stderr)
	}
	var doc outcomeDoc
	if err := json.Unmarshal([]byte(r.stdout), &doc); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, r.stdout)
	}
	return doc
}

// JSON says how complete the tree is and names each unread command (#419).
func TestOutcome_JSONLabelsCompletePartialAndFailed(t *testing.T) {
	t.Parallel()
	t.Run("complete", func(t *testing.T) {
		t.Parallel()
		if d := outcomeJSON(t, "fakecobra").Discovery; d.Status != "complete" || len(d.Unread) != 0 {
			t.Errorf("discovery = %+v, want complete", d)
		}
	})
	t.Run("partial", func(t *testing.T) {
		t.Parallel()
		d := outcomeJSON(t, "fakedoctor").Discovery
		if d.Status != "partial" || len(d.Unread) != 2 {
			t.Fatalf("discovery = %+v, want partial with slow and broken", d)
		}
		if u := d.Unread[0]; u.Command != "fakedoctor slow" || u.Reason != "timed out" {
			t.Errorf("unread[0] = %+v, want fakedoctor slow: timed out", u)
		}
		if u := d.Unread[1]; u.Command != "fakedoctor broken" || !strings.Contains(u.Reason, "no help output") {
			t.Errorf("unread[1] = %+v, want fakedoctor broken: no help output", u)
		}
	})
	t.Run("failed", func(t *testing.T) {
		t.Parallel()
		d := outcomeJSON(t, "fakenohelp").Discovery
		if d.Status != "failed" || len(d.Unread) != 1 || d.Unread[0].Reason == "" {
			t.Errorf("discovery = %+v, want failed with a reason", d)
		}
	})
}

// Text output says it on stderr, so stdout stays the tree; --quiet keeps it,
// since it is a warning. A complete tree adds nothing.
func TestOutcome_textWarnsOnStderr(t *testing.T) {
	t.Parallel()
	partial := run(t, limit, nil, "--no-cache", "--quiet", "fakedoctor")
	mustContain(t, "stderr", partial.stderr, "partial tree: 2 commands could not be read", "fakedoctor slow: timed out", "--refresh")
	if strings.Contains(partial.stdout, "partial tree") {
		t.Errorf("the warning is on stdout:\n%s", partial.stdout)
	}
	failed := run(t, limit, nil, "--no-cache", "fakenohelp")
	mustContain(t, "stderr", failed.stderr, "discovery failed: no help output from fakenohelp")
	if r := run(t, limit, nil, "--no-cache", "fakecobra"); strings.Contains(r.stderr, "Warning") {
		t.Errorf("a complete tree warns: %s", r.stderr)
	}
}

// The document formats carry the label themselves.
func TestOutcome_documentsSayTheTreeIsPartial(t *testing.T) {
	t.Parallel()
	for format, wants := range map[string][]string{
		"markdown": {"*Partial tree: 2 commands could not be read.*", "timed out"},
		"html":     {"Partial tree: 2 commands could not be read", "help could not be read: timed out"},
		"mermaid":  {"%% partial tree: 2 commands could not be read", "%% fakedoctor slow: timed out"},
		"usage":    {"// Partial tree: 2 commands could not be read", "// discovery failed: timed out"},
	} {
		t.Run(format, func(t *testing.T) {
			t.Parallel()
			r := run(t, limit, nil, "--no-cache", "--output="+format, "fakedoctor")
			mustContain(t, format, r.stdout, wants...)
		})
	}
}

// --debug logs the discovery events, in order around the help attempts.
func TestOutcome_debugLogsTheEvents(t *testing.T) {
	t.Parallel()
	r := run(t, limit, nil, "--no-cache", "--debug", "fakecobra")
	mustContain(t, "stderr", r.stderr, "discovery_requested", "help_attempted", "node_discovered", "strategies_merged", "discovery_finished")
	if strings.Index(r.stderr, "discovery_requested") > strings.Index(r.stderr, "help_attempted") {
		t.Errorf("discovery_requested is not first:\n%s", r.stderr)
	}
}
