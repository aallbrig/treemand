package e2e

import (
	"strings"
	"testing"
)

// TestInteractive_withoutATerminalIsAUsageError runs -i with stdin and stdout
// piped, as in `treemand -i docker </dev/null | cat`: the TUI cannot draw, so
// treemand says so before it runs the CLI, instead of a low-level TTY error.
func TestInteractive_withoutATerminalIsAUsageError(t *testing.T) {
	r, ran := runStdin(t, "", "-i", "docker")
	if r.exit != 2 || ran {
		t.Fatalf("exit %d ran=%v, want 2 and nothing run; stderr: %s", r.exit, ran, r.stderr)
	}
	mustContain(t, "stderr", r.stderr, "-i needs an interactive terminal; drop -i to print the tree")
	if strings.Contains(r.stderr, "/dev/tty") {
		t.Errorf("stderr leaks the TTY error: %s", r.stderr)
	}
	if r.stdout != "" {
		t.Errorf("stdout = %q, want empty on failure", r.stdout)
	}
}
