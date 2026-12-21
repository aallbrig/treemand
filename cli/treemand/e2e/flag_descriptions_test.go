package e2e

import (
	"regexp"
	"testing"
	"unicode"
)

// flagRow matches a flag line in cobra help ("  -h, --help   Help for x"),
// capturing the flag and its description.
var flagRow = regexp.MustCompile(`(?m)^\s+(?:-\w, )?(--[\w-]+)(?: \S+)?\s{2,}(\S.*)$`)

// TestEveryFlagDescriptionIsCapitalised checks every flag description in
// every command's help starts with a capital, cobra's own --help and
// --version included (#396).
func TestEveryFlagDescriptionIsCapitalised(t *testing.T) {
	flags := 0
	for _, c := range everyCommandHelp(t) {
		for _, m := range flagRow.FindAllStringSubmatch(c.help, -1) {
			flags++
			if unicode.IsLower([]rune(m[2])[0]) {
				t.Errorf("%s --help: %s description %q starts lower-case", c.name, m[1], m[2])
			}
		}
	}
	if flags < 50 {
		t.Errorf("checked %d flag rows, want the whole tree (50 or more)", flags)
	}
}
