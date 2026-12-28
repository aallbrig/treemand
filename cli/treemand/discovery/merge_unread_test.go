package discovery

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aallbrig/treemand/cli/treemand/models"
)

// listing is a strategy that lists formcli's commands without their help, as
// shell completions do.
type listing struct{}

func (listing) Name() string { return "completions" }

func (listing) Discover(context.Context, string, []string) (*models.Node, error) {
	return &models.Node{Name: "formcli", FullPath: []string{"formcli"}, Discovered: true, Children: []*models.Node{
		{Name: "alpha", FullPath: []string{"formcli", "alpha"}, Discovered: true},
	}}, nil
}

// A command another strategy listed is still unread when its help timed out,
// whichever strategy ran first; so is the root.
func TestRun_aMergedTreeKeepsWhatHelpCouldNotRead(t *testing.T) {
	for name, c := range map[string]struct {
		hangs  func(args []string) bool
		unread string
	}{
		"a command": {func(args []string) bool { return firstArg(args) == "alpha" }, "formcli alpha"},
		"the root":  {func([]string) bool { return true }, "formcli"},
	} {
		for _, helpFirst := range []bool{true, false} {
			cli := &fakeCLI{answer: func(args []string) reply {
				if c.hangs(args) {
					return reply{delay: time.Minute}
				}
				return flagOnly(args)
			}}
			d := cli.discoverer(2)
			d.Timeout = 200 * time.Millisecond
			order := []Discoverer{listing{}, d}
			if helpFirst {
				order = []Discoverer{d, listing{}}
			}
			tree, err := Run(context.Background(), order, "formcli")
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			o := models.OutcomeOf(tree)
			if o.Status != models.StatusPartial || len(o.Unread) != 1 || o.Unread[0].Command != c.unread ||
				!strings.Contains(o.Unread[0].Reason, "timed out") {
				t.Errorf("%s (help first %v): outcome %+v, want partial with %s timed out", name, helpFirst, o, c.unread)
			}
		}
	}
}
