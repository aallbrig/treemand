package cmd_test

import (
	"strings"
	"testing"
)

// Root help leads with usage and examples and groups its flags (#390);
// a subcommand's help keeps cobra's layout.
func TestRootHelpGroupsFlags(t *testing.T) {
	out, err := runCmd("--help")
	if err != nil {
		t.Fatal(err)
	}
	usage, groups := strings.Index(out, "\nUsage:\n"), strings.Index(out, "\nOutput Flags:\n")
	if usage < 0 || groups < usage || !strings.Contains(out[groups:], "Config Flags:\n      --config") {
		t.Errorf("want Usage:, then Output Flags: ... Config Flags:, got:\n%s", out)
	}

	sub, err := runCmd("cache", "--help")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sub, "\nGlobal Flags:\n") || strings.Contains(sub, "Output Flags:") {
		t.Errorf("cache --help lost cobra's layout:\n%s", sub)
	}
}
