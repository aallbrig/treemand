package cmd

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Exit codes. They are documented in the README; scripts may rely on them.
const (
	// ExitOK: the tree was produced.
	ExitOK = 0
	// ExitFailure: a runtime failure, for example the CLI was not found or
	// discovery could not run.
	ExitFailure = 1
	// ExitUsage: treemand was invoked wrongly (missing or extra argument,
	// unknown flag, bad flag value, unknown output format or shell).
	ExitUsage = 2
)

// usageError marks a mistake in how treemand was invoked. It carries a hint
// telling the user what to do instead.
type usageError struct {
	msg  string
	hint string
}

func (e *usageError) Error() string { return e.msg }

func newUsageError(hint, format string, args ...any) error {
	return &usageError{msg: fmt.Sprintf(format, args...), hint: hint}
}

// ExitCodeFor maps an error returned by a command to the process exit code.
func ExitCodeFor(err error) int {
	if err == nil {
		return ExitOK
	}
	var ue *usageError
	if errors.As(err, &ue) {
		return ExitUsage
	}
	return ExitFailure
}

// FormatError renders an error for stderr: the message, then any hint.
func FormatError(err error) string {
	var ue *usageError
	if errors.As(err, &ue) && ue.hint != "" {
		return "Error: " + ue.msg + "\n" + ue.hint
	}
	return "Error: " + err.Error()
}

const rootUsageHint = "Usage: treemand [flags] <cli>\n" +
	"  e.g. treemand git        print git's command tree\n" +
	"       treemand -i kubectl explore kubectl interactively\n" +
	"Run 'treemand --help' for all flags."

// rootArgs requires exactly one CLI name and explains what to do otherwise.
func rootArgs(_ *cobra.Command, args []string) error {
	switch len(args) {
	case 1:
		return nil
	case 0:
		return newUsageError(rootUsageHint, "missing CLI name")
	default:
		return newUsageError(
			"treemand takes one CLI name. To look inside a subcommand use -i, or narrow the tree with --filter.",
			"expected one CLI name, got %d (%s)", len(args), strings.Join(args, " "))
	}
}

// flagError turns cobra's flag parsing errors into usage errors. For an
// unknown long flag it suggests the closest flag the command accepts.
func flagError(c *cobra.Command, err error) error {
	hint := "Run 'treemand --help' for all flags."
	var bad *pflag.InvalidValueError
	if errors.As(err, &bad) {
		return newUsageError(hint, "%s", invalidValueMessage(bad))
	}
	if name, ok := strings.CutPrefix(err.Error(), "unknown flag: --"); ok {
		if s := suggestFlag(c, name); s != "" {
			hint = "Did you mean --" + s + "?\n" + hint
		}
	}
	return newUsageError(hint, "%s", err.Error())
}

// invalidValueMessage says in plain words what a flag expects, as in
// `--depth must be a whole number (got "abc")`, instead of pflag's message,
// which ends in the strconv error.
func invalidValueMessage(e *pflag.InvalidValueError) string {
	f := e.GetFlag()
	name := "--" + f.Name
	if f.Shorthand != "" && f.ShorthandDeprecated == "" {
		name = "-" + f.Shorthand + ", " + name
	}
	got := fmt.Sprintf("(got %q)", e.GetValue())
	if errors.Is(e, strconv.ErrRange) {
		return name + " is out of range " + got
	}
	return name + " must be " + flagTypeWords(f.Value.Type()) + " " + got
}

// flagTypeWords names a pflag value type for a person reading an error.
func flagTypeWords(typ string) string {
	switch {
	case typ == "bool":
		return "true or false"
	case typ == "duration":
		return "a duration such as 30s or 2m"
	case strings.HasPrefix(typ, "uint"):
		return "a whole number of 0 or more"
	case strings.HasPrefix(typ, "int"):
		return "a whole number"
	case strings.HasPrefix(typ, "float"):
		return "a number"
	}
	return "a valid " + typ
}

// suggestFlag returns the flag of c (local or inherited) nearest to typed:
// one it is a prefix of, or one within two edits, as cobra suggests
// subcommands. It returns "" when nothing is close.
func suggestFlag(c *cobra.Command, typed string) string {
	typed = strings.ToLower(typed)
	if typed == "" {
		return ""
	}
	best, bestDist := "", 3
	visit := func(f *pflag.Flag) {
		if f.Hidden {
			return
		}
		d := levenshtein(typed, f.Name)
		if strings.HasPrefix(f.Name, typed) {
			d = 0
		}
		if d < bestDist {
			best, bestDist = f.Name, d
		}
	}
	c.Flags().VisitAll(visit)
	c.InheritedFlags().VisitAll(visit)
	return best
}

// levenshtein is the edit distance between a and b.
func levenshtein(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

// groupRun is the RunE of a command that only groups subcommands. With no
// argument it prints the group's help; any argument is an unknown
// subcommand, reported as a usage error that names the closest match.
func groupRun(c *cobra.Command, args []string) error {
	if len(args) == 0 {
		return c.Help()
	}
	hint := "Run '" + c.CommandPath() + " --help' for its commands."
	if s := suggestSubcommands(c, args[0]); len(s) > 0 {
		hint = "Did you mean '" + c.CommandPath() + " " + s[0] + "'?\n" + hint
	}
	return newUsageError(hint, "unknown command %q for %q", args[0], c.CommandPath())
}

// subcommandHint suggests a treemand subcommand close to a name that is not
// a CLI on PATH: a CLI and a treemand subcommand share the first argument.
func subcommandHint(root *cobra.Command, name string) string {
	if s := suggestSubcommands(root, name); len(s) > 0 {
		return "\nDid you mean 'treemand " + s[0] + "'?"
	}
	return ""
}

// suggestSubcommands returns c's subcommands close to typed, by cobra's rule
// (a prefix, or within two edits) as cobra applies it to unknown commands.
func suggestSubcommands(c *cobra.Command, typed string) []string {
	if c.SuggestionsMinimumDistance <= 0 {
		c.SuggestionsMinimumDistance = 2
	}
	return c.SuggestionsFor(typed)
}

// commandUsage is the hint of a subcommand's argument error: its usage line,
// an example when one helps, and where to read more.
func commandUsage(c *cobra.Command, example string) string {
	hint := "Usage: " + c.UseLine()
	if example != "" {
		hint += "\n  e.g. " + example
	}
	return hint + "\nRun '" + c.CommandPath() + " --help' for details."
}

// noArgs rejects any argument to a command that takes none.
func noArgs(c *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	return newUsageError(commandUsage(c, ""), "%s takes no arguments, got %q", c.CommandPath(), strings.Join(args, " "))
}

// oneCLIArg requires exactly one CLI name, as in treemand doctor git.
func oneCLIArg(c *cobra.Command, args []string) error {
	hint := commandUsage(c, c.CommandPath()+" git")
	switch len(args) {
	case 1:
		return nil
	case 0:
		return newUsageError(hint, "missing CLI name")
	default:
		return newUsageError(hint, "expected one CLI name, got %d (%s)", len(args), strings.Join(args, " "))
	}
}

// optionalCLIArg accepts at most one CLI name, as in treemand cache clear git.
func optionalCLIArg(c *cobra.Command, args []string) error {
	if len(args) <= 1 {
		return nil
	}
	return newUsageError(commandUsage(c, c.CommandPath()+" git"),
		"expected at most one CLI name, got %d (%s)", len(args), strings.Join(args, " "))
}

// configSetArgs requires a key and a value.
func configSetArgs(c *cobra.Command, args []string) error {
	hint := commandUsage(c, "treemand config set icons nerd")
	switch len(args) {
	case 2:
		return nil
	case 0:
		return newUsageError(hint, "missing key and value")
	case 1:
		return newUsageError(hint, "missing value for %s", args[0])
	default:
		return newUsageError("A value with spaces must be quoted as one argument.\n"+hint,
			"expected a key and a value, got %d (%s)", len(args), strings.Join(args, " "))
	}
}

// configGetArgs requires one key.
func configGetArgs(c *cobra.Command, args []string) error {
	hint := commandUsage(c, "treemand config get icons")
	switch len(args) {
	case 1:
		return nil
	case 0:
		return newUsageError(hint, "missing key")
	default:
		return newUsageError(hint, "expected one key, got %d (%s)", len(args), strings.Join(args, " "))
	}
}

var shells = []string{"bash", "zsh", "fish", "powershell"}

// completionArgs requires exactly one known shell.
func completionArgs(_ *cobra.Command, args []string) error {
	hint := "Usage: treemand completion <" + strings.Join(shells, "|") + ">\n" +
		"Run 'treemand completion --help' for install steps per shell."
	if len(args) == 0 {
		return newUsageError(hint, "missing shell (one of: %s)", strings.Join(shells, ", "))
	}
	if len(args) > 1 {
		return newUsageError(hint, "expected one shell, got %d", len(args))
	}
	for _, s := range shells {
		if args[0] == s {
			return nil
		}
	}
	return newUsageError(hint, "unknown shell %q (one of: %s)", args[0], strings.Join(shells, ", "))
}

// checkOutputFormat rejects an unknown --output before any discovery runs.
func checkOutputFormat(format string) error {
	switch format {
	case "", "text", "json", "yaml", "html", "markdown", "mermaid", "usage":
		return nil
	}
	return newUsageError("Choose one of: text, json, yaml, html, markdown, mermaid or usage.", "unknown output format: %s", format)
}

// checkReportFormat rejects an --output the doctor, history and presets
// reports cannot write: they are records, not trees, so they come only as
// text, JSON or YAML.
func checkReportFormat(command, format string) error {
	switch format {
	case "", "text", "json", "yaml":
		return nil
	}
	if err := checkOutputFormat(format); err != nil {
		return err
	}
	return newUsageError("Choose one of: text, json or yaml.", "treemand %s cannot write %s output", command, format)
}

// checkTimeout rejects a negative --timeout. Zero is valid: it means no limit.
func checkTimeout(seconds int) error {
	if seconds < 0 {
		return newUsageError("Pass a number of seconds, or 0 for no limit.", "invalid --timeout %d: it cannot be negative", seconds)
	}
	return nil
}
