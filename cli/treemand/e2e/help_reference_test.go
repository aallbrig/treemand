package e2e

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// referencePage is the site's Reference page.
var referencePage = filepath.Join(siteDir, "content", "reference.md")

// TestRootHelp_exitCodesAndEnvironment checks `treemand --help` documents
// its exit codes and the environment variables it reads, and that the site's
// Reference page lists the same ones (#393).
func TestRootHelp_exitCodesAndEnvironment(t *testing.T) {
	help := treemandHelp(t)
	if err := inOrder(help, "Config Flags:", "Exit codes:", "Environment:"); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(referencePage)
	if err != nil {
		t.Fatal(err)
	}
	for _, sec := range []struct {
		help, page string
		want       []string
	}{
		{"Exit codes:", "## Exit codes", []string{"0", "1", "2"}},
		{"Environment:", "## Environment", []string{"NO_COLOR", "TREEMAND_<KEY>", "TREEMAND_CACHE_DIR", "EDITOR"}},
	} {
		inHelp := firstWords(helpSection(help, sec.help))
		for _, w := range sec.want {
			if !slices.Contains(inHelp, w) {
				t.Errorf("%s in --help lacks %s: %v", sec.help, w, inHelp)
			}
		}
		if onPage := tableFirstCells(string(page), sec.page); !slices.Equal(onPage, inHelp) {
			t.Errorf("%s: --help lists %v, the Reference page %v", sec.help, inHelp, onPage)
		}
	}
}

// TestConfigHelp_precedence checks `treemand config --help` says which
// source wins: flags, then environment, then the config file, then defaults.
func TestConfigHelp_precedence(t *testing.T) {
	help := treemandHelp(t, "config")
	if !strings.Contains(help, "flags > environment (TREEMAND_<KEY>) > config file > built-in defaults") {
		t.Errorf("config --help does not give the precedence:\n%s", help)
	}
}

// firstWords is the first word of each line.
func firstWords(lines []string) []string {
	words := make([]string, len(lines))
	for i, l := range lines {
		words[i], _, _ = strings.Cut(l, " ")
	}
	return words
}

// tableFirstCells is the first cell, unquoted, of each body row of the first
// table under the Markdown heading.
func tableFirstCells(md, heading string) []string {
	_, rest, _ := strings.Cut(md, "\n"+heading+"\n")
	var cells []string
	rows := 0
	for _, line := range strings.Split(rest, "\n") {
		if !strings.HasPrefix(line, "|") {
			if rows > 0 {
				break
			}
			continue
		}
		if rows++; rows <= 2 { // header and separator
			continue
		}
		cell := strings.TrimSpace(strings.Split(line, "|")[1])
		cells = append(cells, strings.Trim(cell, "`"))
	}
	return cells
}
