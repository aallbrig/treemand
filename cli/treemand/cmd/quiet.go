package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// hintf writes a hint (advice that is not a warning or an error) to cmd's
// stderr, unless --quiet is set.
func hintf(cmd *cobra.Command, format string, a ...any) {
	if cfgQuiet {
		return
	}
	fmt.Fprintf(cmd.ErrOrStderr(), format, a...)
}
