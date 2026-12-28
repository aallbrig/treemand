package render

import (
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"

	"github.com/aallbrig/treemand/cli/treemand/models"
)

// --output=usage writes the tree as a usage spec (https://usage.jdx.dev), the
// KDL file the usage CLI turns into shell completions, docs and man pages.
// Each command is a cmd node holding its own flags, its args and its
// subcommands. Virtual groups are not words of the command line, so their
// commands are written into the group's parent. A flag its subcommands
// inherit is written once, on the command that defines it, as global. A
// flag spelling the spec cannot hold (a single-dash long flag such as
// -help, or a short flag of more than one letter) is left out and named in a
// comment, so the spec stays valid and says what it lacks.

func (r *Renderer) renderUsage(w io.Writer, root *models.Node) error {
	tree := r.mdTree(root, 0, "")
	if tree == nil {
		tree = &mdNode{node: &models.Node{Name: root.Name}}
	}
	name := oneLine(root.Name)
	var b strings.Builder
	fmt.Fprintf(&b, "// A usage spec (https://usage.jdx.dev) for %s, written by treemand from its help text.\n", name)
	if why := models.OutcomeOf(root).Summary(); why != "" {
		fmt.Fprintf(&b, "// %s\n", capitalized(oneLine(why)))
	}
	fmt.Fprintf(&b, "name %s\nbin %s\n", kdlString(name), kdlString(name))
	if d := oneLine(tree.node.Description); d != "" {
		fmt.Fprintf(&b, "about %s\n", kdlString(d))
	}
	u := usageSpec{commandsOnly: r.opts.CommandsOnly}
	b.WriteString(u.body(tree, ""))
	_, err := io.WriteString(w, b.String())
	return err
}

type usageSpec struct {
	commandsOnly bool
}

// body is everything inside one command: its flags, args and subcommands.
func (u usageSpec) body(n *mdNode, indent string) string {
	var b strings.Builder
	if !u.commandsOnly {
		usageFlags(&b, n, indent)
		for _, p := range n.node.Positionals {
			b.WriteString(indent + "arg " + kdlString(usageArg(p)) + usageHelp(p.Description) + "\n")
		}
	}
	seen := map[string]bool{}
	for _, c := range commandsOf(n) {
		name := oneLine(c.node.Name)
		if seen[name] {
			continue
		}
		seen[name] = true
		b.WriteString(indent + "cmd " + kdlString(name) + usageHelp(c.node.Description))
		if inner := u.body(c, indent+"    "); inner != "" {
			b.WriteString(" {\n" + inner + indent + "}")
		}
		b.WriteString(usageStatus(c.node) + "\n")
	}
	return b.String()
}

// commandsOf lists n's subcommands as the command line has them: a virtual
// group's commands stand in for the group.
func commandsOf(n *mdNode) []*mdNode {
	var out []*mdNode
	for _, c := range n.children {
		if c.node.Virtual {
			out = append(out, commandsOf(c)...)
			continue
		}
		out = append(out, c)
	}
	return out
}

// usageStatus marks a command whose own help treemand did not read.
func usageStatus(n *models.Node) string {
	switch {
	case n.DiscoveryErr != "":
		return " // discovery failed: " + oneLine(strings.TrimPrefix(n.DiscoveryErr, models.UnreadPrefix))
	case n.Stub:
		return " // not discovered"
	}
	return ""
}

// usageFlags writes n's own flags. A spelling the spec cannot hold, or one an
// earlier flag of the command already took, is named in a comment instead.
func usageFlags(b *strings.Builder, n *mdNode, indent string) {
	inherited := inheritedBelow(n)
	seen := map[string]bool{}
	for _, f := range n.node.Flags {
		if f.Inherited {
			continue
		}
		words, dropped := usageFlagWords(f, seen)
		for _, d := range dropped {
			fmt.Fprintf(b, "%s// left out %s\n", indent, d)
		}
		if len(words) == 0 {
			continue
		}
		spec := strings.Join(words, " ")
		if v := usageValue(f.ValueType); v != "" {
			spec += " <" + v + ">"
		}
		b.WriteString(indent + "flag " + kdlString(spec) + usageHelp(f.Description))
		if f.Required {
			b.WriteString(" required=#true")
		}
		if inherited[f.Name] {
			b.WriteString(" global=#true")
		}
		b.WriteString("\n")
	}
}

// inheritedBelow names the flags a command's subcommands inherit from it or
// an ancestor.
func inheritedBelow(n *mdNode) map[string]bool {
	out := map[string]bool{}
	n.walkBelow(func(c *mdNode) {
		for _, f := range c.node.Flags {
			if f.Inherited {
				out[f.Name] = true
			}
		}
	})
	return out
}

var (
	usageLong  = regexp.MustCompile(`^--[A-Za-z0-9][A-Za-z0-9_.:+-]*$`)
	usageShort = regexp.MustCompile(`^-[^\s\-=<>\[\]"\\]$`)
	usageWord  = regexp.MustCompile(`[^A-Za-z0-9_-]+`)
)

// usageFlagWords is a flag's spellings, short first, as the spec writes
// them, and a note on each spelling it cannot write. seen collects the command's
// spellings so far.
func usageFlagWords(f models.Flag, seen map[string]bool) (words, dropped []string) {
	spellings := []string{f.Name}
	if f.ShortName != "" && dashed(f.ShortName) != f.Name {
		spellings = []string{dashed(f.ShortName), f.Name}
	}
	for _, s := range spellings {
		switch {
		case s == "":
		case !usageLong.MatchString(s) && !usageShort.MatchString(s):
			dropped = append(dropped, oneLine(s)+": a usage spec has no flag spelled this way")
		case seen[s]:
			dropped = append(dropped, oneLine(s)+": an earlier flag of this command has it")
		default:
			seen[s] = true
			words = append(words, s)
		}
	}
	return words, dropped
}

// usageValue names a flag's value as a word the spec accepts; a boolean
// flag takes none.
func usageValue(valueType string) string {
	if valueType == "" || valueType == "bool" {
		return ""
	}
	if v := usageWord.ReplaceAllString(valueType, ""); v != "" {
		return v
	}
	return "VALUE"
}

// usageArg is a positional as the spec writes it: <required> or [optional],
// with ... when it repeats.
func usageArg(p models.Positional) string {
	variadic := p.Variadic || strings.Contains(p.Name, "...") || strings.Contains(p.Name, "…")
	name := usageWord.ReplaceAllString(p.Name, "")
	if name == "" {
		name = "arg"
	}
	out := "[" + name + "]"
	if p.Required {
		out = "<" + name + ">"
	}
	if variadic {
		out += "..."
	}
	return out
}

func usageHelp(desc string) string {
	if d := oneLine(desc); d != "" {
		return " help=" + kdlString(d)
	}
	return ""
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// kdlString quotes s as a KDL string. The quote and backslash are escaped,
// and so is every code point KDL forbids in a document or a renderer could
// read as layout: control characters, bidi controls and the BOM.
func kdlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range s {
		switch {
		case c == '"' || c == '\\':
			b.WriteRune('\\')
			b.WriteRune(c)
		case unicode.IsControl(c) || kdlForbidden(c):
			fmt.Fprintf(&b, `\u{%x}`, c)
		default:
			b.WriteRune(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func kdlForbidden(c rune) bool {
	return c == 0xFEFF || c >= 0x200E && c <= 0x200F || c >= 0x202A && c <= 0x202E || c >= 0x2066 && c <= 0x2069 || c == 0x2028 || c == 0x2029 || c == 0x85
}
