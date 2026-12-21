package e2e

import (
	"strings"
	"testing"
)

// TestEveryCommandHasExamples walks the command tree from `treemand --help`
// and checks each command's help shows an Examples: section after Usage:,
// once: cobra's Example field, not examples tucked into the description
// (#394).
func TestEveryCommandHasExamples(t *testing.T) {
	queue := [][]string{nil}
	seen := 0
	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		help := treemandHelp(t, path...)
		seen++
		name := strings.TrimSpace("treemand " + strings.Join(path, " "))
		if err := inOrder(help, "Usage:", "Examples:"); err != nil {
			t.Errorf("%s --help has no Examples: section after Usage:", name)
		} else if n := strings.Count(help, "\nExamples:\n"); n != 1 {
			t.Errorf("%s --help has %d Examples: headers, want 1", name, n)
		}
		for _, sub := range firstWords(helpSection(help, "Available Commands:")) {
			if sub != "help" {
				queue = append(queue, append(append([]string{}, path...), sub))
			}
		}
	}
	if seen < 15 {
		t.Errorf("walked %d commands, want the whole tree (15 or more)", seen)
	}
}
