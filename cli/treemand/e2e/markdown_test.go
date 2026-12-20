package e2e

import (
	"strings"
	"testing"
)

func TestMarkdown_documentsTheTree(t *testing.T) {
	r := run(t, limit, nil, "--no-cache", "--output=markdown", "fakecobra")
	if r.exit != 0 || r.stderr != "" {
		t.Fatalf("exit %d, stderr: %q", r.exit, r.stderr)
	}
	mustContain(t, "markdown", r.stdout,
		"# fakecobra\n", "## Commands\n", "- `build` — Build things",
		"## fakecobra build\n", "| Flag | Value | Description |\n| --- | --- | --- |\n",
		"`--output`", "`--dry-run`")
	if strings.Contains(r.stdout, "\x1b[") {
		t.Errorf("markdown output carries ANSI escapes:\n%q", r.stdout)
	}
}

func TestMarkdown_honoursDepthFilterAndCommandsOnly(t *testing.T) {
	r := run(t, limit, nil, "--no-cache", "--output=markdown", "--commands-only", "--filter=build", "fakecobra")
	if r.exit != 0 {
		t.Fatalf("exit %d, stderr: %s", r.exit, r.stderr)
	}
	if !strings.Contains(r.stdout, "- `build`") || strings.Contains(r.stdout, "`deploy`") {
		t.Errorf("--filter=build should keep build and drop deploy:\n%s", r.stdout)
	}
	if strings.Contains(r.stdout, "| Flag |") || strings.Contains(r.stdout, "## fakecobra build") {
		t.Errorf("--commands-only should keep only the outline:\n%s", r.stdout)
	}
	root := run(t, limit, nil, "--no-cache", "--output=markdown", "--depth=0", "fakecobra")
	if strings.Contains(root.stdout, "## Commands") || strings.Contains(root.stdout, "`build`") {
		t.Errorf("--depth=0 should keep only the root:\n%s", root.stdout)
	}
}
