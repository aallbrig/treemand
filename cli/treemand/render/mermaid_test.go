package render_test

import (
	"flag"
	"os"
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
			got := renderMermaid(t, c)
			path := filepath.Join("testdata", "mermaid", c.name+".md")
			if *updateMermaidGolden {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read golden (run with -update-mermaid-golden to create it): %v", err)
			}
			if got != string(want) {
				t.Errorf("mermaid differs from %s; rerun with -update-mermaid-golden and review the diff\n%s", path, got)
			}
		})
	}
}

var (
	mermaidNode = regexp.MustCompile(`^    (n\d+)(?:\["(.*)"\]|\("(.*)"\))$`)
	mermaidEdge = regexp.MustCompile(`^    (n\d+) --> (n\d+)$`)
	mermaidCls  = regexp.MustCompile(`^    (?:classDef \w+ [\w:,\- ]+|class (n\d+(?:,n\d+)*) \w+)$`)
	labelUnsafe = regexp.MustCompile("[\"<>&`\n]|#(?:[^0-9]|[0-9]+[^0-9;])")
)

// TestMermaidStructure checks every line of every case is one Mermaid
// statement treemand means to write: the fence, the header, a node with a
// quoted label holding no raw syntax characters, an edge between declared
// nodes, or a class. Each visible command is one node with one edge in, so
// the diagram is a tree.
func TestMermaidStructure(t *testing.T) {
	for _, c := range mermaidCases(t) {
		t.Run(c.name, func(t *testing.T) {
			src := renderMermaid(t, c)
			lines := strings.Split(strings.TrimSuffix(src, "\n"), "\n")
			if len(lines) < 3 || lines[0] != "```mermaid" || lines[1] != "flowchart LR" || lines[len(lines)-1] != "```" {
				t.Fatalf("not a fenced flowchart:\n%s", src)
			}
			nodes, parents := map[string]bool{}, map[string]int{}
			for _, line := range lines[2 : len(lines)-1] {
				if m := mermaidNode.FindStringSubmatch(line); m != nil {
					if labelUnsafe.MatchString(m[2] + m[3]) {
						t.Errorf("label carries raw syntax: %q", line)
					}
					nodes[m[1]] = true
					continue
				}
				if m := mermaidEdge.FindStringSubmatch(line); m != nil {
					if !nodes[m[1]] || !nodes[m[2]] {
						t.Errorf("edge before its nodes: %q", line)
					}
					parents[m[2]]++
					continue
				}
				if !mermaidCls.MatchString(line) {
					t.Errorf("unexpected line %q", line)
				}
			}
			if want := visibleCommands(c); len(nodes) != want {
				t.Errorf("nodes = %d, want %d\n%s", len(nodes), want, src)
			}
			if len(parents) != len(nodes)-1 {
				t.Errorf("%d nodes have a parent, want %d", len(parents), len(nodes)-1)
			}
			for n, k := range parents {
				if k != 1 {
					t.Errorf("%s has %d parents", n, k)
				}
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
