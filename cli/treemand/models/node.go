// Package models defines the core data structures for CLI command hierarchies.
package models

import "strings"

// Flag represents a CLI flag/option with its metadata.
type Flag struct {
	Name      string `json:"name" yaml:"name"`
	ShortName string `json:"short_name,omitempty" yaml:"short_name,omitempty"`
	ValueType string `json:"value_type,omitempty" yaml:"value_type,omitempty"` // string, bool, int, etc.
	// ValueSeparator joins the flag to its value when that is not the usual
	// "=" or space: ":" (robocopy's /LEV:5) or only a space (tasklist's /FO CSV).
	ValueSeparator string `json:"value_separator,omitempty" yaml:"value_separator,omitempty"`
	Description    string `json:"description,omitempty" yaml:"description,omitempty"`
	Required       bool   `json:"required,omitempty" yaml:"required,omitempty"`
	// Inherited is set when this flag is also present on an ancestor node
	// (e.g. Cobra global flags propagated to every subcommand).
	Inherited bool `json:"inherited,omitempty" yaml:"inherited,omitempty"`
}

// Spelling is the flag as it is typed: its long form when it has one, with
// dashes unless the CLI writes it another way (Windows' "/MIR").
func (f Flag) Spelling() string {
	name := f.Name
	if name == "" {
		name = f.ShortName
	}
	switch {
	case strings.HasPrefix(name, "-"), strings.HasPrefix(name, "/"):
		return name
	case len(name) == 1:
		return "-" + name
	}
	return "--" + name
}

// Is reports whether name, typed with or without its dashes or slash, is this
// flag. Windows ignores the case of slash options; elsewhere case counts.
func (f Flag) Is(name string) bool {
	if long, ok := strings.CutPrefix(f.Name, "/"); ok {
		return strings.EqualFold(strings.TrimLeft(name, "-/"), long)
	}
	want := strings.TrimLeft(name, "-")
	return strings.TrimLeft(f.Name, "-") == want || (f.ShortName != "" && strings.TrimLeft(f.ShortName, "-") == want)
}

// WithValue is the flag with value v as one word of a command line.
func (f Flag) WithValue(v string) string {
	return f.Name + f.Separator() + v
}

// Separator is what joins the flag to its value: "=" unless the CLI differs.
func (f Flag) Separator() string {
	if f.ValueSeparator != "" {
		return f.ValueSeparator
	}
	return "="
}

// Positional represents a positional argument in a CLI command.
type Positional struct {
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	Required    bool   `json:"required" yaml:"required"`
	Variadic    bool   `json:"variadic,omitempty" yaml:"variadic,omitempty"`
}

// Node represents a command or subcommand in a CLI hierarchy.
type Node struct {
	// SchemaVersion is set on the root of rendered output only; see
	// SchemaVersion and schema/tree.v1.json.
	SchemaVersion int `json:"schema_version,omitempty" yaml:"schema_version,omitempty"`
	// Discovery is set on the root of rendered output only; see ForOutput.
	Discovery   *Outcome     `json:"discovery,omitempty" yaml:"discovery,omitempty"`
	Name        string       `json:"name" yaml:"name"`
	FullPath    []string     `json:"full_path" yaml:"full_path"`
	Description string       `json:"description,omitempty" yaml:"description,omitempty"`
	Flags       []Flag       `json:"flags,omitempty" yaml:"flags,omitempty"`
	Positionals []Positional `json:"positionals,omitempty" yaml:"positionals,omitempty"`
	Children    []*Node      `json:"children,omitempty" yaml:"children,omitempty"`
	HelpText    string       `json:"help_text,omitempty" yaml:"help_text,omitempty"`
	Discovered  bool         `json:"discovered" yaml:"discovered"`
	// DiscoveryErr holds a non-fatal error from the discovery process
	// (e.g. a subcommand whose --help timed out). It is intentionally
	// separate from Description so renderers can display it differently
	// (or suppress it entirely for cleaner output).
	DiscoveryErr string `json:"discovery_err,omitempty" yaml:"discovery_err,omitempty"`
	// Stub marks a node that was created without running discovery on it.
	// This happens when a parent has too many subcommands to eagerly expand
	// (e.g. aws with 200+ services). Stub nodes can be expanded on demand.
	Stub bool `json:"stub,omitempty" yaml:"stub,omitempty"`
	// Virtual marks a display-only group node (e.g. a Godot flag section like
	// "run-options"). Virtual nodes organise flags visually but do not
	// produce command tokens in the preview bar.
	Virtual bool `json:"virtual,omitempty" yaml:"virtual,omitempty"`
}

// FullCommand returns the full command string (e.g., "git remote add").
func (n *Node) FullCommand() string {
	if len(n.FullPath) == 0 {
		return n.Name
	}
	result := ""
	for i, p := range n.FullPath {
		if i > 0 {
			result += " "
		}
		result += p
	}
	return result
}

// IsLeaf returns true if this node has no children.
func (n *Node) IsLeaf() bool {
	return len(n.Children) == 0
}

// HasFlags returns true if this node has flags.
func (n *Node) HasFlags() bool {
	return len(n.Flags) > 0
}

// HasPositionals returns true if this node has positional args.
func (n *Node) HasPositionals() bool {
	return len(n.Positionals) > 0
}

// Find searches for a child node by name.
func (n *Node) Find(name string) *Node {
	for _, child := range n.Children {
		if child.Name == name {
			return child
		}
	}
	return nil
}

// Walk calls fn for each node in the tree (depth-first pre-order).
func (n *Node) Walk(fn func(*Node)) {
	fn(n)
	for _, child := range n.Children {
		child.Walk(fn)
	}
}

// Clone returns a deep copy of the node.
func (n *Node) Clone() *Node {
	c := &Node{
		Name:         n.Name,
		FullPath:     make([]string, len(n.FullPath)),
		Description:  n.Description,
		HelpText:     n.HelpText,
		Discovered:   n.Discovered,
		DiscoveryErr: n.DiscoveryErr,
		Stub:         n.Stub,
	}
	copy(c.FullPath, n.FullPath)
	c.Flags = make([]Flag, len(n.Flags))
	copy(c.Flags, n.Flags)
	c.Positionals = make([]Positional, len(n.Positionals))
	copy(c.Positionals, n.Positionals)
	for _, child := range n.Children {
		c.Children = append(c.Children, child.Clone())
	}
	return c
}

// MarkInheritedFlags walks the tree and marks flags on child nodes that are
// also present on a direct ancestor as Inherited=true. This handles CLIs like
// Cobra-based tools where global flags propagate to every subcommand.
func MarkInheritedFlags(root *Node) {
	markInherited(root, map[string]bool{})
}

// MarkInheritedFlagsBelow marks the subtree at n as MarkInheritedFlags would
// on the whole tree, given n's ancestors (root first). It costs the subtree,
// not the tree, so a node filled in by discovery can be marked on its own.
func MarkInheritedFlagsBelow(ancestors []*Node, n *Node) {
	names := map[string]bool{}
	for _, a := range ancestors {
		for _, f := range a.Flags {
			names[f.Name] = true
		}
	}
	markInherited(n, names)
}

func markInherited(n *Node, ancestorFlags map[string]bool) {
	// Build the set for this node's own flags before marking.
	// A flag is "inherited" if its name appears in any ancestor.
	for i := range n.Flags {
		if ancestorFlags[n.Flags[i].Name] {
			n.Flags[i].Inherited = true
		}
	}
	// Pass down the combined ancestor+own flag set to children.
	combined := make(map[string]bool, len(ancestorFlags)+len(n.Flags))
	for k := range ancestorFlags {
		combined[k] = true
	}
	for _, f := range n.Flags {
		combined[f.Name] = true
	}
	for _, child := range n.Children {
		markInherited(child, combined)
	}
}
