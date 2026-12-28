package e2e

import (
	"os"
	"strings"
	"testing"
)

// A Windows help text saved to a file, or PowerShell's Get-Help, becomes a
// tree on any host.
func TestStdin_readsWindowsHelpTexts(t *testing.T) {
	for _, c := range []struct {
		cli   string
		flags []string
		desc  string
	}{
		{"robocopy", []string{"/MIR", "/LEV"}, "Robust File Copy for Windows"},
		{"Get-ChildItem", []string{"-Path", "-Recurse"}, "Gets the items and child items in one or more specified locations."},
	} {
		text, err := os.ReadFile("../discovery/testdata/corpus/" + c.cli + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		// Windows pipes end their lines with CRLF.
		crlf := strings.ReplaceAll(string(text), "\n", "\r\n")
		r, _ := runStdin(t, crlf, "--stdin", "--output=json", c.cli)
		if r.exit != 0 {
			t.Errorf("%s: exit %d, stderr: %s", c.cli, r.exit, r.stderr)
			continue
		}
		root := parseJSON(t, r.stdout)
		if root.Description != c.desc {
			t.Errorf("%s: description = %q, want %q", c.cli, root.Description, c.desc)
		}
		if text, _ := runStdin(t, "  /LEV:n   Levels.\n  /?       Help.\n", "--stdin", "--no-color", c.cli); !strings.Contains(text.stdout, "/LEV:<n>") {
			t.Errorf("the tree spells /LEV:n another way:\n%s", text.stdout)
		}
		for _, f := range c.flags {
			if !root.hasFlag(f) {
				t.Errorf("%s: flag %s missing", c.cli, f)
			}
		}
	}
}
