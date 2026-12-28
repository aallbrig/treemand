package render

import (
	"fmt"
	"io"
	"strings"

	"github.com/aallbrig/treemand/cli/treemand/models"
)

// --output=mermaid writes the command tree as a fenced Mermaid flowchart, so
// it renders where it is pasted into GitHub, GitLab or any Markdown page
// that draws Mermaid. Commands are nodes and flags stay out: a diagram of
// every flag is unreadable. Virtual groups are rounded, and commands whose
// own help treemand did not read are drawn dashed. Every label is quoted and
// every character Mermaid, HTML or Markdown reads as syntax is written as a
// #code; entity, so a name is always the words it is.

// Mermaid's default limits: renderers that keep them, GitHub's included,
// refuse a larger diagram.
const (
	mermaidMaxEdges = 500
	mermaidMaxText  = 50000
)

const mermaidEdgeArrow = " --> "

func (r *Renderer) renderMermaid(w io.Writer, root *models.Node) error {
	tree := r.mdTree(root, 0, "")
	if tree == nil {
		tree = &mdNode{node: &models.Node{Name: root.Name}}
	}
	d := flowchart{classes: map[string][]string{}}
	d.add(tree, "")
	var b strings.Builder
	b.WriteString("```mermaid\nflowchart LR\n")
	mermaidOutcome(&b, models.OutcomeOf(root))
	b.WriteString(d.nodes.String())
	b.WriteString(d.edges.String())
	for _, c := range []string{"undiscovered", "failed"} {
		if ids := d.classes[c]; len(ids) > 0 {
			fmt.Fprintf(&b, "    classDef %s %s\n    class %s %s\n", c, mermaidClassStyle[c], strings.Join(ids, ","), c)
		}
	}
	b.WriteString("```\n")
	_, err := io.WriteString(w, b.String())
	return err
}

// mermaidMaxUnread is how many unread commands the diagram's comments name:
// comments count towards mermaidMaxText.
const mermaidMaxUnread = 10

// mermaidOutcome writes what an incomplete tree lacks, as comments.
func mermaidOutcome(b *strings.Builder, o models.Outcome) {
	comment := func(s string) { b.WriteString("    %% " + mermaidLabel(s) + "\n") }
	if o.Status == models.StatusComplete {
		return
	}
	comment(o.Summary())
	if o.Status == models.StatusFailed {
		return
	}
	for _, u := range o.Unread[:min(len(o.Unread), mermaidMaxUnread)] {
		comment(u.Command + ": " + u.Reason)
	}
	if more := len(o.Unread) - mermaidMaxUnread; more > 0 {
		comment(fmt.Sprintf("and %d more", more))
	}
}

// flowchart collects a diagram's statements as the tree is walked: nodes
// numbered in document order, then the edges, then the classes.
type flowchart struct {
	nodes, edges strings.Builder
	classes      map[string][]string
	next         int
}

func (d *flowchart) add(n *mdNode, parent string) {
	id := fmt.Sprintf("n%d", d.next)
	d.next++
	shape := `["%s"]`
	if n.node.Virtual && n.depth > 0 {
		shape = `("%s")`
	}
	fmt.Fprintf(&d.nodes, "    %s"+shape+"\n", id, mermaidLabel(n.node.Name))
	if parent != "" {
		d.edges.WriteString("    " + parent + mermaidEdgeArrow + id + "\n")
		if c := mermaidClass(n.node); c != "" {
			d.classes[c] = append(d.classes[c], id)
		}
	}
	for _, c := range n.children {
		d.add(c, id)
	}
}

// Dash patterns, not colours, so the marks read on light and dark themes.
var mermaidClassStyle = map[string]string{
	"undiscovered": "stroke-dasharray: 4 3",
	"failed":       "stroke-dasharray: 1 3,stroke-width: 2px",
}

func mermaidClass(n *models.Node) string {
	switch {
	case n.DiscoveryErr != "":
		return "failed"
	case n.Stub:
		return "undiscovered"
	}
	return ""
}

// mermaidEntity are the characters a quoted label cannot hold as text: the
// quote ends it, # starts an entity, < > & are HTML, a backtick starts a
// Markdown string.
var mermaidEntity = map[rune]int{'"': 34, '#': 35, '&': 38, '<': 60, '>': 62, '`': 96}

func mermaidLabel(s string) string {
	if strings.TrimSpace(s) == "" {
		return "#32;" // Mermaid reads "" as no label at all
	}
	var b strings.Builder
	for _, c := range strings.Join(strings.Fields(s), " ") {
		if code, ok := mermaidEntity[c]; ok {
			fmt.Fprintf(&b, "#%d;", code)
			continue
		}
		b.WriteRune(c)
	}
	return b.String()
}

// MermaidWarning says when a diagram is past the size Mermaid renders by
// default, and how to shrink it; it is empty for a diagram that fits.
func MermaidWarning(diagram string) string {
	edges := strings.Count(diagram, mermaidEdgeArrow)
	if edges <= mermaidMaxEdges && len(diagram) <= mermaidMaxText {
		return ""
	}
	return fmt.Sprintf("This diagram has %d links and %d characters; Mermaid renders at most %d links and %d characters by default, so GitHub may refuse it. Use --depth or --filter to draw less.\n",
		edges, len(diagram), mermaidMaxEdges, mermaidMaxText)
}
