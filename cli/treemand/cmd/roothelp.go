package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// flagGroupKey is the flag annotation naming the group a root flag is listed
// under in `treemand --help`.
const flagGroupKey = "treemand_group"

// rootFlagGroups lists the root help's flag groups in display order, with
// the flags each holds. A flag in no group (cobra's own --help and
// --version) is listed under the last group.
var rootFlagGroups = []struct {
	name  string
	flags []string
}{
	{"Output", []string{"output", "interactive", "preset", "depth", "filter", "exclude", "commands-only", "full-path", "no-color", "icons", "tree-style", "line-length"}},
	{"Discovery", []string{"strategy", "stdin", "refresh", "no-cache", "expand-stubs"}},
	{"Tuning", []string{"jobs", "timeout", "stub-threshold"}},
	{"Config", []string{"config", "debug"}},
}

// groupRootFlags annotates c's root flags with their help group.
func groupRootFlags(c *cobra.Command) {
	for _, g := range rootFlagGroups {
		for _, name := range g.flags {
			set := c.PersistentFlags()
			if set.Lookup(name) == nil {
				set = c.Flags()
			}
			if err := set.SetAnnotation(name, flagGroupKey, []string{g.name}); err != nil {
				panic("root help groups an unknown flag: " + err.Error())
			}
		}
	}
}

// installRootHelp gives root its own help layout: usage and examples first,
// then the description, commands and flags in groups. Subcommands keep
// cobra's layout.
func installRootHelp(root *cobra.Command) {
	groupRootFlags(root)
	cobraHelp := root.HelpFunc()
	root.SetHelpFunc(func(c *cobra.Command, args []string) {
		if c != root {
			cobraHelp(c, args)
			return
		}
		writeRootHelp(c.OutOrStdout(), c)
	})
}

// writeRootHelp writes root's help: the headline (Long's first paragraph),
// usage, examples, the rest of Long, the commands and the flag groups.
func writeRootHelp(w io.Writer, c *cobra.Command) {
	headline, body, _ := strings.Cut(c.Long, "\n\n")
	var b strings.Builder
	b.WriteString(headline + "\n\nUsage:\n  " + c.UseLine() + "\n")
	if c.HasAvailableSubCommands() {
		b.WriteString("  " + c.CommandPath() + " [command]\n")
	}
	if c.Example != "" {
		b.WriteString("\nExamples:\n" + c.Example + "\n")
	}
	if body != "" {
		b.WriteString("\n" + strings.TrimRight(body, "\n") + "\n")
	}
	if c.HasAvailableSubCommands() {
		b.WriteString("\nAvailable Commands:\n")
		for _, sub := range c.Commands() {
			if sub.IsAvailableCommand() || sub.Name() == "help" {
				fmt.Fprintf(&b, "  %-*s %s\n", sub.NamePadding(), sub.Name(), sub.Short)
			}
		}
	}
	for _, g := range groupFlags(c.LocalFlags()) {
		b.WriteString("\n" + g.name + " Flags:\n" + g.set.FlagUsages())
	}
	if c.HasAvailableSubCommands() {
		fmt.Fprintf(&b, "\nUse \"%s [command] --help\" for more information about a command.\n", c.CommandPath())
	}
	_, _ = io.WriteString(w, b.String())
}

type flagGroup struct {
	name string
	set  *pflag.FlagSet
}

// groupFlags splits flags into rootFlagGroups' order, leaving out empty
// groups; an unannotated flag joins the last group.
func groupFlags(flags *pflag.FlagSet) []flagGroup {
	groups := make([]flagGroup, len(rootFlagGroups))
	index := map[string]int{}
	for i, g := range rootFlagGroups {
		groups[i] = flagGroup{g.name, pflag.NewFlagSet(g.name, pflag.ContinueOnError)}
		index[g.name] = i
	}
	flags.VisitAll(func(f *pflag.Flag) {
		i := len(groups) - 1
		if names := f.Annotations[flagGroupKey]; len(names) == 1 {
			i = index[names[0]]
		}
		groups[i].set.AddFlag(f)
	})
	var out []flagGroup
	for _, g := range groups {
		if g.set.HasFlags() {
			out = append(out, g)
		}
	}
	return out
}
