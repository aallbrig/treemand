package e2e

import (
	"regexp"
	"strings"
	"testing"
	"unicode"
)

// flagRow matches a flag line in cobra help ("  -h, --help   Help for x"),
// capturing the flag and its description.
var flagRow = regexp.MustCompile(`^\s+(?:-\w, )?(--[\w-]+)(?: \S+)?\s{2,}(\S.*)$`)

// TestEveryFlagDescriptionIsCapitalised walks the command tree from
// `treemand --help` and checks every flag description in each command's help
// starts with a capital, cobra's own --help and --version included (#396).
func TestEveryFlagDescriptionIsCapitalised(t *testing.T) {
	queue := [][]string{nil}
	flags := 0
	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		help := treemandHelp(t, path...)
		name := strings.TrimSpace("treemand " + strings.Join(path, " "))
		for _, line := range strings.Split(help, "\n") {
			m := flagRow.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			flags++
			if r := []rune(m[2])[0]; unicode.IsLower(r) {
				t.Errorf("%s --help: %s description %q starts lower-case", name, m[1], m[2])
			}
		}
		if len(path) > 0 && path[len(path)-1] == "help" {
			continue // `help help` shows help's own help again
		}
		for _, sub := range firstWords(helpSection(help, "Available Commands:")) {
			queue = append(queue, append(append([]string{}, path...), sub))
		}
	}
	if flags < 50 {
		t.Errorf("checked %d flag rows, want the whole tree (50 or more)", flags)
	}
}
