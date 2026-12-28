package tui

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/aallbrig/treemand/cli/treemand/config"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

var updateRowShapeGolden = flag.Bool("update-row-shape", false, "rewrite testdata/row_shape.golden")

// rowShapeFixture has a command for each thing that used to change a row's
// shape: few or many flags, one, none, long flag names, no description, not
// discovered yet, and a failed discovery.
func rowShapeFixture() *models.Node {
	flags := func(n int) []models.Flag {
		var out []models.Flag
		for i := range n {
			out = append(out, models.Flag{Name: fmt.Sprintf("--a-long-flag-name-%d", i), ValueType: "string"})
		}
		return out
	}
	cmd := func(name, desc string, n int) *models.Node {
		return &models.Node{Name: name, FullPath: []string{"app", name}, Description: desc, Flags: flags(n), Discovered: true}
	}
	stub := cmd("later", "", 0)
	stub.Stub, stub.Discovered = true, false
	unread := cmd("listed", "", 0) // named by a man page, not a stub
	unread.Discovered = false
	failed := cmd("broken", "", 0)
	failed.DiscoveryErr = "timed out"
	return &models.Node{Name: "app", FullPath: []string{"app"}, Description: "An app", Children: []*models.Node{
		cmd("clone", "Clone a repository into a new directory", 32),
		cmd("mv", "Move or rename a file, a directory, or a symlink", 4),
		cmd("bisect", "Use binary search to find a bug", 5),
		cmd("sync", "Sync things", 1),
		cmd("version", "Show the version", 0),
		cmd("quiet", "", 3),
		cmd("bare", "", 0),
		stub,
		unread,
		failed,
	}}
}

// TestRowShapeGolden draws every command row in one shape, name · description
// [n flags], whatever is known about the command (#409).
func TestRowShapeGolden(t *testing.T) {
	var b strings.Builder
	for _, style := range []config.DisplayStyle{config.StyleDefault, config.StyleColumns} {
		for _, w := range []int{44, 90} {
			tm := NewTreeModel(rowShapeFixture(), config.DefaultConfig())
			tm.SetDisplayStyle(style)
			tm.Right() // open the subcommands section
			fmt.Fprintf(&b, "== %s, %d columns\n%s\n", config.DisplayStyleNames[style], w, ansi.Strip(tm.ViewSized(w, 15)))
		}
	}
	got := b.String()
	path := filepath.Join("testdata", "row_shape.golden")
	if *updateRowShapeGolden {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden (run with -update-row-shape to create it): %v", err)
	}
	if got != string(want) {
		t.Errorf("rows differ from %s\n got:\n%s\nwant:\n%s", path, got, want)
	}
	for _, c := range rowShapeFixture().Children {
		if n := strings.Count(got, " "+c.Name+"  ·  "); n != 4 {
			t.Errorf("%d of 4 rows of %q have a description column", n, c.Name)
		}
	}
}

// A flag on the command line keeps its name in the row; the rest are counted.
func TestFlagSummary(t *testing.T) {
	r := &treeRenderer{cfg: config.DefaultConfig()}
	mark := r.cfg.Icons.Active
	node := func(names ...string) *models.Node {
		n := &models.Node{Name: "app", FullPath: []string{"app"}}
		for _, f := range names {
			n.Flags = append(n.Flags, models.Flag{Name: f})
		}
		return n
	}
	for _, tc := range []struct {
		name   string
		node   *models.Node
		tokens []string
		want   string
	}{
		{"none", node(), nil, ""},
		{"one", node("--a"), nil, " [1 flag]"},
		{"few are counted, not listed", node("--a", "--b"), nil, " [2 flags]"},
		{"the only one active", node("--a"), []string{"app", "--a"}, " [" + mark + "--a]"},
		{"one active, one left", node("--a", "--b"), []string{"app", "--a"}, " [" + mark + "--a,…+1 flag]"},
		{"one active, two left", node("--a", "--b", "--c"), []string{"app", "--b"}, " [" + mark + "--b,…+2 flags]"},
	} {
		r.cmdTokens = tc.tokens
		if got := ansi.Strip(r.flagSummary(tc.node)); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
