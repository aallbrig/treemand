package tui

import (
	"regexp"
	"strings"
)

var (
	// manTitle is a page's name and section, as man prints it: GIT-LOG(1).
	manTitle = regexp.MustCompile(`^[^\s()]+\([0-9][0-9A-Za-z]*\)$`)
	// manGap parts the left, middle and right of a header or footer line.
	manGap = regexp.MustCompile(`\s*\t\s*|\s{2,}`)
)

// stripManChrome drops the page header and footer lines of a man page, such as
// "GIT-LOG(1)   Git Manual   GIT-LOG(1)" and "Git 2.56.1   2026-10-17
// GIT-LOG(1)", and the blank lines they leave at the ends. Text that has no
// header is not a man page, and keeps every line.
func stripManChrome(text string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	kept := make([]string, 0, len(lines))
	title := ""
	for i, line := range lines {
		if t := manHeader(line); t != "" {
			title = t
			continue
		}
		if title != "" && isManFooter(line, title, i == len(lines)-1) {
			continue
		}
		kept = append(kept, line)
	}
	out := strings.Join(kept, "\n")
	if title != "" {
		out = strings.Trim(out, "\n")
	}
	return out
}

// manHeader returns the page title when line is a man page header, which
// starts and ends with it, or "".
func manHeader(line string) string {
	words := strings.Fields(line)
	if len(words) < 2 || words[0] != words[len(words)-1] || !manTitle.MatchString(words[0]) {
		return ""
	}
	return words[0]
}

// isManFooter reports whether line is a footer of the page title: unindented
// columns that end with the title or, on the last line in BSD's style, start
// and end with the system's name.
func isManFooter(line, title string, last bool) bool {
	cols := manGap.Split(strings.TrimRight(line, " \t"), -1)
	if len(cols) < 2 || cols[0] == "" {
		return false
	}
	right := cols[len(cols)-1]
	return right == title || last && len(cols) == 3 && right == cols[0]
}
