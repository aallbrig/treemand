package cmd_test

import (
	"regexp"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/aallbrig/treemand/cli/treemand/cmd"
)

// statesDefault matches a flag description that names its own default, such
// as "(default 80)", "unicode (default)" or "(default: ~/.config/...)".
// A value named "default" in a list ("default, columns") does not match.
var statesDefault = regexp.MustCompile(`(?i)\(default\b|\bdefault\)|\bdefault:`)

// No flag description states its default: cobra prints it from the flag's
// value, so a description that also states it says it twice, or says
// something the flag does not do (#391).
func TestFlagDescriptionsLeaveDefaultsToCobra(t *testing.T) {
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		check := func(f *pflag.Flag) {
			if statesDefault.MatchString(f.Usage) {
				t.Errorf("%s --%s: description states its default: %q", c.CommandPath(), f.Name, f.Usage)
			}
		}
		c.LocalFlags().VisitAll(check)
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(cmd.NewRootCmd())
}
