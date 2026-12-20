package cmd_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/aallbrig/treemand/cli/treemand/cmd"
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

// A hidden flag drops out of root help without shifting the others into
// the wrong group, and a group left empty prints no header.
func TestRootHelpHiddenFlagsKeepGroups(t *testing.T) {
	c := cmd.NewRootCmd()
	resetHelpFlags(c)
	for _, name := range []string{"refresh", "jobs", "timeout", "stub-threshold"} {
		_ = c.Flags().MarkHidden(name)
		_ = c.PersistentFlags().MarkHidden(name)
	}
	buf := &bytes.Buffer{}
	c.SetOut(buf)
	c.SetArgs([]string{"--help"})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	_, config, _ := strings.Cut(out, "\nConfig Flags:\n")
	if strings.Contains(out, "--refresh") || strings.Contains(out, "Tuning Flags:") || !strings.Contains(config, "--config") {
		t.Errorf("hidden flags shifted the groups:\n%s", out)
	}
}
