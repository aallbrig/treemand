package e2e

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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
	if err := inOrder(help, "Usage:", "Examples:", "Output formats (--output):",
		"Interactive TUI controls (press ? inside TUI for full help):", "Available Commands:",
		"Output Flags:", "Discovery Flags:", "Tuning Flags:", "Config Flags:"); err != nil {
		t.Error(err)
	}
	if lines := strings.Split(help, "\n"); len(lines) < 24 || !slices.Contains(lines[:24], "Examples:") {
		t.Error("Examples: is not on the first 80x24 screen")
	}
	if strings.Contains(help, "\nFlags:\n") {
		t.Error("flags are one ungrouped list (Flags:), want groups")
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

// inOrder reports the first of headers that is not a line of text after the
// one before it.
func inOrder(text string, headers ...string) error {
	rest := text
	for _, h := range headers {
		_, after, found := strings.Cut(rest, "\n"+h+"\n")
		if !found {
			return fmt.Errorf("no line %q after the previous header in:\n%s", h, text)
		}
		rest = after
	}
	return nil
}
