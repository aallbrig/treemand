package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestFlagError_invalidValuePerType parses a bad value for every pflag value
// type treemand could declare and checks the usage error reads in plain words.
func TestFlagError_invalidValuePerType(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"--count=abc"}, `--count must be a whole number (got "abc")`},
		{[]string{"--small=300"}, `--small is out of range (got "300")`},
		{[]string{"--big=-99999999999999999999"}, `--big is out of range (got "-99999999999999999999")`},
		{[]string{"--size=-1"}, `--size must be a whole number of 0 or more (got "-1")`},
		{[]string{"--ratio=half"}, `--ratio must be a number (got "half")`},
		{[]string{"-v=maybe"}, `-v, --verbose must be true or false (got "maybe")`},
		{[]string{"--wait=soon"}, `--wait must be a duration such as 30s or 2m (got "soon")`},
		{[]string{"--ids=1,x"}, `--ids must be a whole number (got "1,x")`},
		{[]string{"--addr=nowhere"}, `--addr must be a valid ip (got "nowhere")`},
	}
	for _, c := range cases {
		t.Run(c.want, func(t *testing.T) {
			cmd := &cobra.Command{Use: "x", RunE: func(*cobra.Command, []string) error { return nil }}
			cmd.SilenceErrors, cmd.SilenceUsage = true, true
			f := cmd.Flags()
			f.Int("count", 0, "")
			f.Int8("small", 0, "")
			f.Int64("big", 0, "")
			f.Uint("size", 0, "")
			f.Float64("ratio", 0, "")
			f.BoolP("verbose", "v", false, "")
			f.Duration("wait", 0, "")
			f.IntSlice("ids", nil, "")
			f.IP("addr", nil, "")
			cmd.SetFlagErrorFunc(flagError)
			cmd.SetArgs(c.args)
			err := cmd.Execute()
			if err == nil {
				t.Fatal("want an error")
			}
			if ExitCodeFor(err) != ExitUsage {
				t.Errorf("exit %d, want %d", ExitCodeFor(err), ExitUsage)
			}
			if err.Error() != c.want {
				t.Errorf("got %q, want %q", err.Error(), c.want)
			}
			for _, leak := range []string{"strconv", "invalid syntax", "invalid argument", "parsing"} {
				if strings.Contains(FormatError(err), leak) {
					t.Errorf("leaks %q: %s", leak, FormatError(err))
				}
			}
		})
	}
}
