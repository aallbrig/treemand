package render

import (
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/aallbrig/treemand/cli/treemand/models"
)

// --output=markdown writes the tree as a document for a README or wiki: the
// root as a level-1 heading, a "Commands" outline as a nested list, then one
// section per command whose heading level follows its depth (capped at 6),
// with its description, usage and own flags as a table. Every piece of help
// text is escaped, so it reads as the words it is on any CommonMark + GFM
// renderer: never as emphasis, link syntax, lists, headings, math or raw
// HTML. A bare URL may still autolink, which is what a reader wants.

// mdNode is one visible command with the path that runs it.
type mdNode struct {
	node     *models.Node
	path     string
	depth    int
	children []*mdNode
}

func (r *Renderer) renderMarkdown(w io.Writer, root *models.Node) error {
	tree := r.mdTree(root, 0, "")
	if tree == nil {
		tree = &mdNode{node: &models.Node{Name: root.Name}, path: root.Name}
	}
	var b strings.Builder
	r.mdSection(&b, tree)
	if o := models.OutcomeOf(root); o.Status == models.StatusPartial {
		b.WriteString("*" + capitalized(o.Summary()) + ".*\n\n")
	}
	if len(tree.children) > 0 {
		b.WriteString("## Commands\n\n")
		mdOutline(&b, tree.children)
		b.WriteString("\n")
		if !r.opts.CommandsOnly {
			tree.walkBelow(func(n *mdNode) {
				if !n.bare() {
					r.mdSection(&b, n)
				}
			})
		}
	}
	_, err := io.WriteString(w, strings.TrimRight(b.String(), "\n")+"\n")
	return err
}

// mdTree keeps node and its visible descendants. Virtual grouping nodes are
// not words of the command line, so they stay out of the path.
func (r *Renderer) mdTree(node *models.Node, depth int, parent string) *mdNode {
	if !r.visible(node, depth) {
		return nil
	}
	path := parent
	if !node.Virtual || depth == 0 {
		path = strings.TrimSpace(parent + " " + node.Name)
	}
	out := &mdNode{node: node, path: path, depth: depth}
	for _, child := range node.Children {
		if c := r.mdTree(child, depth+1, path); c != nil {
			out.children = append(out.children, c)
		}
	}
	return out
}

// bare reports a node the outline already says everything about: a virtual
// group (not a command), or a stub with no flags or positionals.
func (n *mdNode) bare() bool {
	return n.node.Virtual || n.node.Stub && n.node.DiscoveryErr == "" && len(n.node.Flags) == 0 && len(n.node.Positionals) == 0
}

// walkBelow visits every descendant of n in document order.
func (n *mdNode) walkBelow(visit func(*mdNode)) {
	for _, c := range n.children {
		visit(c)
		c.walkBelow(visit)
	}
}

func mdOutline(b *strings.Builder, nodes []*mdNode) {
	for _, n := range nodes {
		b.WriteString(strings.Repeat("  ", n.depth-1) + "- " + mdCode(n.node.Name, false))
		if d := mdInline(n.node.Description); d != "" {
			b.WriteString(" — " + d)
		}
		b.WriteString(mdStatus(n.node) + "\n")
		mdOutline(b, n.children)
	}
}

// mdStatus marks a command whose own help treemand did not read.
func mdStatus(n *models.Node) string {
	switch {
	case n.DiscoveryErr != "":
		return " *(discovery failed)*"
	case n.Stub:
		return " *(not discovered)*"
	}
	return ""
}

func (r *Renderer) mdSection(b *strings.Builder, n *mdNode) {
	fmt.Fprintf(b, "%s %s\n\n", strings.Repeat("#", min(n.depth+1, 6)), mdInline(n.path))
	if d := mdInline(n.node.Description); d != "" {
		b.WriteString(mdParagraph(d) + "\n\n")
	}
	switch {
	case n.node.DiscoveryErr != "":
		b.WriteString("*Discovery failed:* " + mdInline(n.node.DiscoveryErr) + "\n\n")
	case n.node.Stub:
		b.WriteString("*Not discovered: treemand did not read this command's own help, so it may have more.*\n\n")
	}
	if r.opts.CommandsOnly {
		return
	}
	if ps := positionalNames(n.node.Positionals); len(ps) > 0 {
		b.WriteString("Usage: " + mdCode(n.path+" "+strings.Join(ps, " "), false) + "\n\n")
	}
	mdFlagTable(b, n.node.Flags)
}

// mdFlagTable writes a command's own flags; inherited ones are documented
// on the command that defines them.
func mdFlagTable(b *strings.Builder, flags []models.Flag) {
	header := false
	for _, f := range flags {
		if f.Inherited {
			continue
		}
		if !header {
			b.WriteString("| Flag | Value | Description |\n| --- | --- | --- |\n")
			header = true
		}
		name := mdCode(f.Name, true)
		if f.ShortName != "" {
			name = mdCode(dashed(f.ShortName), true) + ", " + name
		}
		value := ""
		if f.ValueType != "" && f.ValueType != "bool" {
			value = mdCode("<"+f.ValueType+">", true)
		}
		fmt.Fprintf(b, "| %s | %s | %s |\n", name, value, mdInline(f.Description))
	}
	if header {
		b.WriteString("\n")
	}
}

// mdCode wraps s in a code span whose fence is longer than any backtick run
// inside it. In a table cell a pipe still ends the cell, so it is escaped.
func mdCode(s string, inTable bool) string {
	longest, run := 0, 0
	for _, c := range s {
		if c == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", longest+1)
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		s = " " + s + " "
	}
	if inTable {
		s = strings.ReplaceAll(s, "|", `\|`)
	}
	return fence + s + fence
}

// mdSpecial are the characters that start Markdown or GFM inline syntax,
// and the dollar sign GitHub reads as the start of math.
const mdSpecial = "\\`*[]<>|&~$"

// mdInline joins s onto one line and escapes its inline syntax. An
// underscore is escaped only where it could open or close emphasis, so
// snake_case words stay readable in the source.
func mdInline(s string) string {
	rs := []rune(strings.Join(strings.Fields(s), " "))
	var b strings.Builder
	for i, c := range rs {
		if strings.ContainsRune(mdSpecial, c) || c == '_' && !intraword(rs, i) {
			b.WriteByte('\\')
		}
		b.WriteRune(c)
	}
	return b.String()
}

func intraword(rs []rune, i int) bool {
	alnum := func(j int) bool {
		return j >= 0 && j < len(rs) && (unicode.IsLetter(rs[j]) || unicode.IsDigit(rs[j]))
	}
	return alnum(i-1) && alnum(i+1)
}

// mdParagraph escapes a line start that would open a block (a heading, a
// list item, a block quote or a setext underline) instead of a paragraph.
func mdParagraph(s string) string {
	if s == "" {
		return s
	}
	if strings.ContainsRune("#-+=", rune(s[0])) {
		return `\` + s
	}
	digits := strings.TrimLeft(s, "0123456789")
	if len(digits) < len(s) && digits != "" && (digits[0] == '.' || digits[0] == ')') {
		n := len(s) - len(digits)
		return s[:n] + `\` + s[n:]
	}
	return s
}
