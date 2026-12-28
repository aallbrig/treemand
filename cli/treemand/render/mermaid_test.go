package render_test

import (
	"flag"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/aallbrig/treemand/cli/treemand/models"
	"github.com/aallbrig/treemand/cli/treemand/render"
)

var updateMermaidGolden = flag.Bool("update-mermaid-golden", false, "rewrite testdata/mermaid/*.md")

func mermaidCases(t *testing.T) []markdownCase {
	t.Helper()
	cases := []markdownCase{
		{"synthetic", goldenTree(), func(*render.Options) {}},
		{"synthetic-depth-1", goldenTree(), func(o *render.Options) { o.MaxDepth = 1 }},
		{"synthetic-filter-image", goldenTree(), func(o *render.Options) { o.Filter = "image" }},
		{"synthetic-exclude-plugins", goldenTree(), func(o *render.Options) { o.Exclude = "plugins" }},
		{"escaping", mermaidEscapingTree(), func(*render.Options) {}},
	}
	for _, c := range markdownCases(t) {
		if strings.HasPrefix(c.name, "corpus-") {
			cases = append(cases, c)
		}
	}
	return cases
}

// mermaidEscapingTree carries names that are Mermaid, HTML or Markdown
// syntax when copied into a label verbatim.
func mermaidEscapingTree() *models.Node {
	return &models.Node{
		Name: "tool",
		Children: []*models.Node{
			{Name: `say"hi"`},
			{Name: "<script>&amp;"},
			{Name: "#35;hash"},
			{Name: "`tick`"},
			{Name: "end"},
			{Name: "a-->b"},
			{Name: "two  words\n"},
			{Name: "x[y]{z}(w)|v;"},
			{Name: " "},
		},
	}
}

func renderMermaid(t *testing.T, c markdownCase) string {
	t.Helper()
	opts := render.DefaultOptions()
	opts.Output = "mermaid"
	c.edit(&opts)
	out, err := render.ToString(c.root, opts)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestRenderMermaidGolden(t *testing.T) {
	for _, c := range mermaidCases(t) {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join("testdata", "mermaid", c.name+".md")
			checkGolden(t, path, renderMermaid(t, c), *updateMermaidGolden, "-update-mermaid-golden")
		})
	}
}

var (
	mermaidNode = regexp.MustCompile(`^    (n\d+)(?:\["(.*)"\]|\("(.*)"\))$`)
	mermaidEdge = regexp.MustCompile(`^    (n\d+) --> (n\d+)$`)
	mermaidCls  = regexp.MustCompile(`^    (?:classDef \w+ [\w:,\- ]+|class (n\d+(?:,n\d+)*) \w+)$`)
	labelUnsafe = regexp.MustCompile("[\"<>&`\n]|#(?:[^0-9]|[0-9]+[^0-9;])")
)

// flowchart is what parseFlowchart read from a diagram: its nodes, how many
// edges point at each, and every line that is not a statement treemand
// means to write.
type flowchart struct {
	nodes    map[string]bool
	parents  map[string]int
	problems []string
}

// parseFlowchart reads the fence, the header, then one statement per line:
// a node with a quoted label holding no raw syntax characters, an edge
// between declared nodes, or a class.
func parseFlowchart(src string) flowchart {
	f := flowchart{nodes: map[string]bool{}, parents: map[string]int{}}
	lines := strings.Split(strings.TrimSuffix(src, "\n"), "\n")
	if len(lines) < 3 || lines[0] != "```mermaid" || lines[1] != "flowchart LR" || lines[len(lines)-1] != "```" {
		f.problems = append(f.problems, "not a fenced flowchart")
		return f
	}
	for _, line := range lines[2 : len(lines)-1] {
		if p := f.read(line); p != "" {
			f.problems = append(f.problems, fmt.Sprintf("%s: %q", p, line))
		}
	}
	// A tree: the root n0 has no parent, every other node exactly one.
	for n := range f.nodes {
		want := 1
		if n == "n0" {
			want = 0
		}
		if f.parents[n] != want {
			f.problems = append(f.problems, fmt.Sprintf("%s has %d parents, want %d", n, f.parents[n], want))
		}
	}
	return f
}

func (f *flowchart) read(line string) string {
	if comment, ok := strings.CutPrefix(line, "    %% "); ok {
		if labelUnsafe.MatchString(comment) {
			return "comment carries raw syntax"
		}
		return ""
	}
	if m := mermaidNode.FindStringSubmatch(line); m != nil {
		f.nodes[m[1]] = true
		if labelUnsafe.MatchString(m[2] + m[3]) {
			return "label carries raw syntax"
		}
		return ""
	}
	if m := mermaidEdge.FindStringSubmatch(line); m != nil {
		f.parents[m[2]]++
		if !f.nodes[m[1]] || !f.nodes[m[2]] {
			return "edge before its nodes"
		}
		return ""
	}
	if !mermaidCls.MatchString(line) {
		return "unexpected line"
	}
	return ""
}

// TestMermaidStructure checks every line of every case is a statement
// treemand means to write, and that each visible command is one node with
// one edge in, so the diagram is a tree.
func TestMermaidStructure(t *testing.T) {
	for _, c := range mermaidCases(t) {
		t.Run(c.name, func(t *testing.T) {
			src := renderMermaid(t, c)
			f := parseFlowchart(src)
			for _, p := range f.problems {
				t.Error(p)
			}
			if want := visibleCommands(c); len(f.nodes) != want {
				t.Errorf("nodes = %d, want %d\n%s", len(f.nodes), want, src)
			}
		})
	}
}

func visibleCommands(c markdownCase) int {
	opts := render.DefaultOptions()
	c.edit(&opts)
	var walk func(n *models.Node, depth int) int
	walk = func(n *models.Node, depth int) int {
		if opts.MaxDepth >= 0 && depth > opts.MaxDepth || opts.Exclude != "" && strings.Contains(n.Name, opts.Exclude) {
			return 0
		}
		k := 0
		for _, ch := range n.Children {
			k += walk(ch, depth+1)
		}
		if k == 0 && opts.Filter != "" && !strings.Contains(n.Name, opts.Filter) {
			return 0
		}
		return k + 1
	}
	return walk(c.root, 0)
}

func TestMermaidEscapesLabels(t *testing.T) {
	src := renderMermaid(t, markdownCase{"escaping", mermaidEscapingTree(), func(*render.Options) {}})
	for _, want := range []string{
		`["say#34;hi#34;"]`,
		`["#60;script#62;#38;amp;"]`,
		`["#35;35;hash"]`,
		`["#96;tick#96;"]`,
		`["end"]`,
		`["a--#62;b"]`,
		`["two words"]`,
		`["x[y]{z}(w)|v;"]`,
		`["#32;"]`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("missing label %s:\n%s", want, src)
		}
	}
}

func TestMermaidWarning(t *testing.T) {
	small := renderMermaid(t, markdownCase{"synthetic", goldenTree(), func(*render.Options) {}})
	if w := render.MermaidWarning(small); w != "" {
		t.Errorf("small diagram warned: %q", w)
	}
	wide := &models.Node{Name: "big"}
	for range 501 {
		wide.Children = append(wide.Children, &models.Node{Name: "c"})
	}
	big := renderMermaid(t, markdownCase{"wide", wide, func(*render.Options) {}})
	w := render.MermaidWarning(big)
	if !strings.Contains(w, "501 links") || !strings.Contains(w, "--depth") {
		t.Errorf("warning = %q, want the link count and a --depth hint", w)
	}
}
