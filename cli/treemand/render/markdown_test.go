package render_test

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"github.com/aallbrig/treemand/cli/treemand/discovery"
	"github.com/aallbrig/treemand/cli/treemand/models"
	"github.com/aallbrig/treemand/cli/treemand/render"
)

var updateMarkdownGolden = flag.Bool("update-markdown-golden", false, "rewrite testdata/markdown/*.md")

// markdownCorpus are help texts from the parser corpus whose trees cover a
// subcommand list, global flags with value types, and descriptions full of
// characters Markdown would otherwise read as syntax (<file>, |, *, `).
var markdownCorpus = []string{"docker", "git", "kubectl", "curl", "grep"}

type markdownCase struct {
	name string
	root *models.Node
	edit func(*render.Options)
}

func markdownCases(t *testing.T) []markdownCase {
	t.Helper()
	cases := []markdownCase{
		{"synthetic", goldenTree(), func(*render.Options) {}},
		{"synthetic-depth-1", goldenTree(), func(o *render.Options) { o.MaxDepth = 1 }},
		{"synthetic-commands-only", goldenTree(), func(o *render.Options) { o.CommandsOnly = true }},
		{"synthetic-filter-image", goldenTree(), func(o *render.Options) { o.Filter = "image" }},
		{"escaping", escapingTree(), func(*render.Options) {}},
	}
	for _, cli := range markdownCorpus {
		text, err := os.ReadFile(filepath.Join("..", "discovery", "testdata", "corpus", cli+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		cases = append(cases, markdownCase{"corpus-" + cli, discovery.FromHelpText(cli, string(text)), func(*render.Options) {}})
	}
	return cases
}

// escapingTree carries text that is Markdown syntax when copied verbatim.
func escapingTree() *models.Node {
	return &models.Node{
		Name:        "tool",
		Description: "# not a heading\nspans *two* lines | with <html> & `code`",
		Flags: []models.Flag{
			{Name: "--sep", ShortName: "s", ValueType: "string", Description: "split on a|b, default '|'"},
			{Name: "--tick`", ValueType: "bool", Description: "1. not a list _or_ [link](x)"},
			{Name: "--path", ValueType: "string", Description: "search $GOPATH/$GOBIN"},
		},
		Children: []*models.Node{
			{Name: "run", Description: "- not a list item", Positionals: []models.Positional{{Name: "file", Required: true, Variadic: true}}},
			{Name: "broken", DiscoveryErr: "exit status 1: <nope>"},
		},
	}
}

func renderMarkdown(t *testing.T, c markdownCase) string {
	t.Helper()
	opts := render.DefaultOptions()
	opts.Output = "markdown"
	c.edit(&opts)
	out, err := render.ToString(c.root, opts)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestRenderMarkdownGolden(t *testing.T) {
	for _, c := range markdownCases(t) {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join("testdata", "markdown", c.name+".md")
			checkGolden(t, path, renderMarkdown(t, c), *updateMarkdownGolden, "-update-markdown-golden")
		})
	}
}

// checkGolden compares got with the golden file at path, rewriting it first
// when update is set (by the flag named in the failure message).
func checkGolden(t *testing.T, path, got string, update bool, flag string) {
	t.Helper()
	if update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden (run with %s to create it): %v", flag, err)
	}
	if got != string(want) {
		t.Errorf("output differs from %s; rerun with %s and review the diff\n%s", path, flag, got)
	}
}

var (
	tableOpen  = regexp.MustCompile(`<table>`)
	headingTag = regexp.MustCompile(`<h[1-6][ >]`)
)

// TestMarkdownIsValidGFM renders each case with a CommonMark + GFM parser and
// checks the structure GitHub would show: one table per command with flags,
// one heading per command (plus the Commands outline), no raw HTML passed
// through, and no help text turned into emphasis, links or lists.
func TestMarkdownIsValidGFM(t *testing.T) {
	md := goldmark.New(goldmark.WithExtensions(extension.GFM))
	for _, c := range markdownCases(t) {
		t.Run(c.name, func(t *testing.T) {
			src := renderMarkdown(t, c)
			var html bytes.Buffer
			if err := md.Convert([]byte(src), &html); err != nil {
				t.Fatal(err)
			}
			out := html.String()
			wantTables, wantHeadings := expectedBlocks(c)
			if got := len(tableOpen.FindAllString(out, -1)); got != wantTables {
				t.Errorf("tables = %d, want %d (one per command with flags)\n%s", got, wantTables, src)
			}
			if got := len(headingTag.FindAllString(out, -1)); got != wantHeadings {
				t.Errorf("headings = %d, want %d\n%s", got, wantHeadings, src)
			}
			if strings.Contains(out, "raw HTML omitted") {
				t.Errorf("help text reached the page as raw HTML:\n%s", src)
			}
			if c.name == "escaping" {
				checkLiteral(t, out)
				// GitHub reads $…$ as math; escaped, it stays the words.
				if !strings.Contains(src, `search \$GOPATH/\$GOBIN`) {
					t.Errorf("dollar signs are not escaped:\n%s", src)
				}
			}
			checkTableRows(t, src)
		})
	}
}

// expectedBlocks counts the tables and headings a case should produce by
// walking the tree with the same visibility rules.
func expectedBlocks(c markdownCase) (tables, headings int) {
	opts := render.DefaultOptions()
	c.edit(&opts)
	var walk func(n *models.Node, depth int) bool
	commands, bare := 0, 0
	walk = func(n *models.Node, depth int) bool {
		if opts.MaxDepth >= 0 && depth > opts.MaxDepth {
			return false
		}
		kept := opts.Filter == "" || strings.Contains(n.Name, opts.Filter)
		for _, ch := range n.Children {
			if walk(ch, depth+1) {
				kept = true
			}
		}
		if !kept {
			return false
		}
		commands++
		if depth > 0 && n.Virtual || depth > 0 && n.Stub && n.DiscoveryErr == "" && len(n.Flags) == 0 && len(n.Positionals) == 0 {
			bare++
		}
		if !opts.CommandsOnly && ownFlags(n) > 0 {
			tables++
		}
		return true
	}
	walk(c.root, 0)
	switch {
	case commands == 1:
		return tables, 1
	case opts.CommandsOnly:
		return tables, 2 // the root and the Commands outline
	}
	return tables, commands + 1 - bare // stubs with nothing to add get no section
}

func ownFlags(n *models.Node) int {
	k := 0
	for _, f := range n.Flags {
		if !f.Inherited {
			k++
		}
	}
	return k
}

// checkTableRows asserts every row of a table has as many cells as its
// header, counting only unescaped pipes, as GFM does.
func checkTableRows(t *testing.T, src string) {
	t.Helper()
	header := -1
	for i, line := range strings.Split(src, "\n") {
		if !strings.HasPrefix(line, "|") {
			header = -1
			continue
		}
		cells := strings.Count(strings.ReplaceAll(line, `\|`, ""), "|")
		if header < 0 {
			header = cells
			continue
		}
		if cells != header {
			t.Errorf("line %d has %d pipes, header has %d: %s", i+1, cells, header, line)
		}
	}
}

// checkLiteral asserts the escaping tree's help text reaches the page as
// the words it is, not as emphasis, links, lists or HTML.
func checkLiteral(t *testing.T, html string) {
	t.Helper()
	for _, want := range []string{
		"# not a heading spans *two* lines | with &lt;html&gt; &amp; `code`",
		"split on a|b, default '|'",
		"1. not a list _or_ [link](x)",
		"- not a list item",
		"exit status 1: &lt;nope&gt;",
		"search $GOPATH/$GOBIN",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page lacks the literal text %q:\n%s", want, html)
		}
	}
	for _, bad := range []string{"<em>two", "<em>or", "<strong>", "<a href", "<ol>"} {
		if strings.Contains(html, bad) {
			t.Errorf("help text was read as Markdown syntax (%s):\n%s", bad, html)
		}
	}
}
