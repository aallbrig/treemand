package e2e

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateHelp = flag.Bool("update-help", false, "rewrite the root help golden file (e2e/testdata/root-help.txt) from the built binary")

// rootHelpGolden pins the layout of `treemand --help`.
var rootHelpGolden = filepath.Join("testdata", "root-help.txt")

// TestRootHelp_usageFirstAndFlagsGrouped checks `treemand --help` leads with
// usage and examples, within one 80x24 screen, and lists its flags in
// Output, Discovery, Tuning and Config groups (#390). The golden file pins
// the whole layout; -update-help rewrites it.
func TestRootHelp_usageFirstAndFlagsGrouped(t *testing.T) {
	help := treemandHelp(t)
	lines := strings.Split(help, "\n")

	if i := lineIndex(lines, "Usage:"); i < 0 || i > 3 {
		t.Errorf("Usage: is on line %d, want within the first 4 lines", i+1)
	}
	if i := lineIndex(lines, "Examples:"); i < 0 || i >= 24 {
		t.Errorf("Examples: is on line %d, want within the first screen", i+1)
	}
	if lineIndex(lines, "Flags:") >= 0 {
		t.Error("flags are one ungrouped list (Flags:), want groups")
	}
	last := -1
	for _, h := range []string{"Examples:", "Output Flags:", "Discovery Flags:", "Tuning Flags:", "Config Flags:"} {
		i := lineIndex(lines, h)
		if i <= last {
			t.Errorf("%q is on line %d, want it after line %d", h, i+1, last+1)
		}
		last = i
	}
	if keys, out := lineIndex(lines, "Interactive TUI controls (press ? inside TUI for full help):"), lineIndex(lines, "Output Flags:"); keys < 0 || keys < lineIndex(lines, "Output formats (--output):") {
		t.Errorf("TUI key table on line %d, want after the strategies and formats (flags start on line %d)", keys+1, out+1)
	}
	for _, f := range []string{"--output", "--strategy", "--jobs", "--config", "--help"} {
		if n := strings.Count(help, f+" "); n == 0 {
			t.Errorf("flag %s is missing from help", f)
		}
	}

	if *updateHelp {
		writeFile(t, rootHelpGolden, help)
		return
	}
	want, err := os.ReadFile(rootHelpGolden)
	if err != nil {
		t.Fatalf("%v (run go test ./e2e -run TestRootHelp -update-help)", err)
	}
	if string(want) != help {
		t.Errorf("root help changed; if intended, run go test ./e2e -run TestRootHelp -update-help\ngot:\n%s", help)
	}
}

// lineIndex is the index of the first line equal to s, or -1.
func lineIndex(lines []string, s string) int {
	for i, l := range lines {
		if l == s {
			return i
		}
	}
	return -1
}
