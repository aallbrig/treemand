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
	{"Config", []string{"config", "debug", "quiet"}},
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
		if g.usages == "" {
			continue
		}
		fmt.Fprintf(&b, "\n%s Flags:\n%s", g.name, g.usages)
	}
	b.WriteString(rootHelpTrailer)
	fmt.Fprintf(&b, "\nUse \"%s [command] --help\" for more information about a command.\n", c.CommandPath())
	_, _ = io.WriteString(w, b.String())
}

// rootHelpTrailer closes the root help: the exit codes (exitcodes.go) and the
// environment variables treemand reads. The site's Reference page lists the
// same ones; an e2e test keeps the two in step.
const rootHelpTrailer = `
Exit codes:
  0                    success: the tree or report was printed
  1                    failure: CLI not found, discovery failed or timed out
  2                    usage error: bad arguments, unknown flag or bad value

Environment:
  NO_COLOR             turn off colour, as --no-color does
  TREEMAND_<KEY>       config key, as in TREEMAND_ICONS=ascii
  TREEMAND_CACHE_DIR   cache directory (default ~/.treemand)
  TREEMAND_BASE_URL    release mirror treemand update downloads from
  XDG_CONFIG_HOME      where the config directory lives (default ~/.config)
  EDITOR               editor treemand config edit opens (default vi)
`

type flagGroup struct {
	name, usages string
}

// groupFlags splits flags into rootFlagGroups, in their order, sorted by
// name within a group, leaving hidden flags out. All groups share one
// description column.
func groupFlags(flags *pflag.FlagSet) []flagGroup {
	sets := make([]*pflag.FlagSet, len(rootFlagGroups))
	for i, g := range rootFlagGroups {
		sets[i] = pflag.NewFlagSet(g.name, pflag.ContinueOnError)
	}
	flags.VisitAll(func(f *pflag.Flag) {
		if !f.Hidden { // FlagUsages leaves hidden and deprecated flags out
			sets[rootFlagGroup(f.Name)].AddFlag(f)
		}
	})
	all := pflag.NewFlagSet("all", pflag.ContinueOnError)
	all.SortFlags = false
	counts := make([]int, len(sets))
	for i, set := range sets {
		set.VisitAll(func(f *pflag.Flag) { all.AddFlag(f); counts[i]++ })
	}
	lines := strings.SplitAfter(all.FlagUsages(), "\n")
	groups := make([]flagGroup, len(sets))
	for i, n := range counts {
		groups[i] = flagGroup{rootFlagGroups[i].name, strings.Join(lines[:n], "")}
		lines = lines[n:]
	}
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

// describeBuiltinFlags defines cobra's --help (on every command, the help
// command included) and root's --version before cobra would, so their
// descriptions start with a capital like every other flag's. Call it once
// the command tree is built.
func describeBuiltinFlags(root *cobra.Command) {
	root.InitDefaultHelpCmd()
	if root.Version != "" && root.Flags().Lookup("version") == nil {
		short := "v"
		if root.Flags().ShorthandLookup(short) != nil {
			short = ""
		}
		root.Flags().BoolP("version", short, false, "Version for "+root.Name())
	}
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		if c.Flags().Lookup("help") == nil {
			c.Flags().BoolP("help", "h", false, "Help for "+c.Name())
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)
}
