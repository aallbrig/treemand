package e2e

import (
	"strings"
	"testing"
)

func TestUsage_writesTheSpec(t *testing.T) {
	r := run(t, limit, nil, "--no-cache", "--output=usage", "fakecobra")
	if r.exit != 0 || r.stderr != "" {
		t.Fatalf("exit %d, stderr: %q", r.exit, r.stderr)
	}
	mustContain(t, "usage", r.stdout,
		"name \"fakecobra\"\nbin \"fakecobra\"\n", `about "fakecobra does cobra-style things"`,
		`flag "-v --verbose" help="verbose output"`, `flag "-h --help" help="help for fakecobra" global=#true`,
		`cmd "build" help="Build things" {`, `    flag "-o --output <string>" help="output file"`,
		`cmd "deploy" help="Deploy things" {`, `    flag "--dry-run" help="do not apply"`)
	if strings.Count(r.stdout, `"-h --help"`) != 1 || strings.Contains(r.stdout, "\x1b[") {
		t.Errorf("an inherited flag is written once, and no ANSI escapes:\n%s", r.stdout)
	}
}

func TestUsage_honoursFilterAndCommandsOnly(t *testing.T) {
	r := run(t, limit, nil, "--no-cache", "--output=usage", "--filter=build", "--commands-only", "fakecobra")
	if r.exit != 0 {
		t.Fatalf("exit %d, stderr: %s", r.exit, r.stderr)
	}
	if !strings.Contains(r.stdout, `cmd "build"`) || strings.Contains(r.stdout, "deploy") || strings.Contains(r.stdout, "flag ") {
		t.Errorf("--filter=build --commands-only should keep only the build command:\n%s", r.stdout)
	}
}
