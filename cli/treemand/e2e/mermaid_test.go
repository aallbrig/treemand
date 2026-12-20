package e2e

import (
	"strings"
	"testing"
)

func TestMermaid_drawsTheCommandTree(t *testing.T) {
	r := run(t, limit, nil, "--no-cache", "--output=mermaid", "fakecobra")
	if r.exit != 0 || r.stderr != "" {
		t.Fatalf("exit %d, stderr: %q", r.exit, r.stderr)
	}
	mustContain(t, "mermaid", r.stdout,
		"```mermaid\nflowchart LR\n", `n0["fakecobra"]`, `["build"]`, `["deploy"]`, "    n0 --> n1\n")
	if !strings.HasSuffix(r.stdout, "```\n") {
		t.Errorf("mermaid block is not closed:\n%s", r.stdout)
	}
	if strings.Contains(r.stdout, "--dry-run") || strings.Contains(r.stdout, "\x1b[") {
		t.Errorf("mermaid output carries flags or ANSI escapes:\n%s", r.stdout)
	}
}

func TestMermaid_honoursDepthAndFilter(t *testing.T) {
	r := run(t, limit, nil, "--no-cache", "--output=mermaid", "--filter=build", "fakecobra")
	if r.exit != 0 {
		t.Fatalf("exit %d, stderr: %s", r.exit, r.stderr)
	}
	if !strings.Contains(r.stdout, `["build"]`) || strings.Contains(r.stdout, `["deploy"]`) {
		t.Errorf("--filter=build should keep build and drop deploy:\n%s", r.stdout)
	}
	root := run(t, limit, nil, "--no-cache", "--output=mermaid", "--depth=0", "fakecobra")
	if strings.Contains(root.stdout, "-->") || !strings.Contains(root.stdout, `n0["fakecobra"]`) {
		t.Errorf("--depth=0 should draw only the root:\n%s", root.stdout)
	}
}
