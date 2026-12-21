package e2e

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

const shortFlagsHelp = "Usage: foo [command]\n\nCommands:\n  bar    The bar subcommand\n  baz    The baz subcommand\n"

// TestShortFlags_outputAndDepth checks -o and -d do what --output and --depth
// do (#392).
func TestShortFlags_outputAndDepth(t *testing.T) {
	res := runIn(t, 10*time.Second, nil, shortFlagsHelp, "--stdin", "-o", "json", "foo")
	var tree struct {
		Name string `json:"name"`
	}
	if res.exit != 0 || json.Unmarshal([]byte(res.stdout), &tree) != nil || tree.Name != "foo" {
		t.Errorf("-o json: exit %d, stdout not the JSON tree:\n%s%s", res.exit, res.stdout, res.stderr)
	}

	res = runIn(t, 10*time.Second, nil, shortFlagsHelp, "--stdin", "--no-color", "-d", "0", "foo")
	if res.exit != 0 || strings.Contains(res.stdout, "bar") {
		t.Errorf("-d 0 should show only the root (exit %d):\n%s%s", res.exit, res.stdout, res.stderr)
	}
}

// TestShortFlags_quietSilencesHintsNotErrors checks -q drops the stub note
// a text tree prints on stderr, keeps stdout, and still reports errors.
func TestShortFlags_quietSilencesHintsNotErrors(t *testing.T) {
	loud := runIn(t, 10*time.Second, nil, shortFlagsHelp, "--stdin", "--no-color", "foo")
	if !strings.Contains(loud.stderr, "(…)") {
		t.Fatalf("without -q the stub note should be on stderr, got %q", loud.stderr)
	}
	quiet := runIn(t, 10*time.Second, nil, shortFlagsHelp, "--stdin", "--no-color", "-q", "foo")
	if quiet.exit != 0 || quiet.stderr != "" || quiet.stdout != loud.stdout {
		t.Errorf("-q: exit %d, stderr %q, stdout changed:\n%s", quiet.exit, quiet.stderr, quiet.stdout)
	}

	res := run(t, 10*time.Second, nil, "-q", "-o", "nope", "foo")
	if res.exit == 0 || !strings.Contains(res.stderr, "nope") {
		t.Errorf("-q must not hide errors: exit %d, stderr %q", res.exit, res.stderr)
	}
}

// TestShortFlags_inHelpAndCompletion checks the root help and shell
// completion offer the short flags.
func TestShortFlags_inHelpAndCompletion(t *testing.T) {
	help := treemandHelp(t)
	for _, want := range []string{"-o, --output", "-d, --depth", "-q, --quiet"} {
		if !strings.Contains(help, want) {
			t.Errorf("help lacks %q:\n%s", want, help)
		}
	}
	res := run(t, 10*time.Second, nil, "__complete", "-")
	for _, want := range []string{"\n-o\t", "\n-d\t", "\n-q\t"} {
		if !strings.Contains("\n"+res.stdout, want) {
			t.Errorf("completion lacks %q:\n%s", strings.TrimSpace(want), res.stdout)
		}
	}
}
