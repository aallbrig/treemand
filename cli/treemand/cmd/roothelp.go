package cmd

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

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

// installRootHelp gives root its own help layout: usage and examples first,
// then the description, commands and flags in groups. Subcommands keep
// cobra's layout.
func installRootHelp(root *cobra.Command) {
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
	fmt.Fprintf(&b, "%s\n\nUsage:\n  %s\n  %s [command]\n", headline, c.UseLine(), c.CommandPath())
	fmt.Fprintf(&b, "\nExamples:\n%s\n\n%s\n\nAvailable Commands:\n", c.Example, strings.TrimRight(body, "\n"))
	for _, sub := range c.Commands() {
		if sub.IsAvailableCommand() || sub.Name() == "help" {
			fmt.Fprintf(&b, "  %-*s %s\n", sub.NamePadding(), sub.Name(), sub.Short)
		}
	}
	for _, g := range groupFlags(c.LocalFlags()) {
		fmt.Fprintf(&b, "\n%s Flags:\n%s", g.name, g.set.FlagUsages())
	}
	fmt.Fprintf(&b, "\nUse \"%s [command] --help\" for more information about a command.\n", c.CommandPath())
	_, _ = io.WriteString(w, b.String())
}

type flagGroup struct {
	name string
	set  *pflag.FlagSet
}

// groupFlags splits flags into rootFlagGroups, in their order.
func groupFlags(flags *pflag.FlagSet) []flagGroup {
	groups := make([]flagGroup, len(rootFlagGroups))
	for i, g := range rootFlagGroups {
		groups[i] = flagGroup{g.name, pflag.NewFlagSet(g.name, pflag.ContinueOnError)}
	}
	flags.VisitAll(func(f *pflag.Flag) {
		groups[rootFlagGroup(f.Name)].set.AddFlag(f)
	})
	return groups
}

// rootFlagGroup is the index in rootFlagGroups of the group listing the
// flag name; the last group takes any flag no group names.
func rootFlagGroup(name string) int {
	for i, g := range rootFlagGroups {
		if slices.Contains(g.flags, name) {
			return i
		}
	}
	return len(rootFlagGroups) - 1
}
