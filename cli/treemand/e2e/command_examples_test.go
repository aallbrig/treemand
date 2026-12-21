package e2e

import (
	"strings"
	"testing"
)

// commandHelp is one command's name ("treemand cache list") and its --help.
type commandHelp struct {
	name, help string
}

// everyCommandHelp walks the command tree from `treemand --help`, through
// each help's Available Commands:, and returns every command's help.
func everyCommandHelp(t *testing.T) []commandHelp {
	t.Helper()
	var out []commandHelp
	queue := [][]string{nil}
	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		help := treemandHelp(t, path...)
		out = append(out, commandHelp{strings.TrimSpace("treemand " + strings.Join(path, " ")), help})
		for _, sub := range firstWords(helpSection(help, "Available Commands:")) {
			queue = append(queue, append(append([]string{}, path...), sub))
		}
	}
	if len(out) < 15 {
		t.Errorf("walked %d commands, want the whole tree (15 or more)", len(out))
	}
	return out
}

// TestEveryCommandHasExamples checks each command's help shows an Examples:
// section after Usage:, once: cobra's Example field, not examples tucked into
// the description (#394). Cobra's own help command is exempt.
func TestEveryCommandHasExamples(t *testing.T) {
	for _, c := range everyCommandHelp(t) {
		if c.name == "treemand help" {
			continue
		}
		if err := inOrder(c.help, "Usage:", "Examples:"); err != nil {
			t.Errorf("%s --help has no Examples: section after Usage:", c.name)
		} else if n := strings.Count(c.help, "\nExamples:\n"); n != 1 {
			t.Errorf("%s --help has %d Examples: headers, want 1", c.name, n)
		}
	}
}
