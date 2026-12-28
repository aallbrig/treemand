package discovery

import (
	"context"
	"slices"
	"strings"
	"testing"
)

// slashOnly answers only "/?", like a native Windows CLI: every other
// argument is an error, and a positional "help" is acted on.
func slashOnly(args []string) reply {
	switch l := lastArg(args); l {
	case "/?":
		if len(args) > 1 {
			return reply{out: "Usage: formcli " + args[0] + " [/V]\n\nOptions:\n  --deep  go deeper\n"}
		}
		return reply{out: "formcli manages things.\n\nCommands:\n  alpha  first\n  beta   second\n"}
	case "help":
		return reply{out: "did something to help\n"}
	default:
		return reply{out: "ERROR: Invalid argument/option - '" + l + "'.\nType \"FORMCLI /?\" for usage.\n", exit: 1}
	}
}

func discoverOn(t *testing.T, goos string, cli *fakeCLI) *HelpDiscoverer {
	t.Helper()
	d := cli.discoverer(2)
	d.goos = goos
	if _, err := d.Discover(context.Background(), "formcli", nil); err != nil {
		t.Logf("discover: %v", err)
	}
	return d
}

func TestRunHelp_windowsAsksSlashHelpAfterBothFlagsAndBeforeAnyWord(t *testing.T) {
	cli := &fakeCLI{answer: slashOnly}
	d := discoverOn(t, "windows", cli)
	calls := cli.calls()
	if len(calls) != 5 || calls[2] != "/?" {
		t.Fatalf("calls = %q, want both flag forms, then /?, then /? once per child", calls)
	}
	for _, c := range calls[3:] {
		if c != "alpha /?" && c != "beta /?" {
			t.Errorf("a child was asked %q; want the learned /?", c)
		}
	}
	if got := cli.sentPositionalHelp(); len(got) > 0 {
		t.Errorf("positional help sent although /? works: %q", got)
	}
	if d.HelpForm() != "/?" {
		t.Errorf("HelpForm() = %q, want /?", d.HelpForm())
	}
}

func TestRunHelp_slashHelpIsNeverSentOffWindows(t *testing.T) {
	for _, goos := range []string{"linux", "darwin"} {
		cli := &fakeCLI{answer: slashOnly}
		discoverOn(t, goos, cli)
		for _, c := range cli.calls() {
			if strings.Contains(c, "/?") {
				t.Errorf("%s: sent %q; there /? is a path", goos, c)
			}
		}
	}
}

func TestRunHelp_slashHelpIsNotSentWhileAFlagFormWorks(t *testing.T) {
	for name, answer := range map[string]func([]string) reply{"--help": flagOnly, "-h": shortOnly} {
		cli := &fakeCLI{answer: answer}
		discoverOn(t, "windows", cli)
		if slices.ContainsFunc(cli.calls(), func(c string) bool { return strings.HasSuffix(c, "/?") }) {
			t.Errorf("a CLI that answers %s was sent /?: %q", name, cli.calls())
		}
	}
}

func TestRunHelp_windowsStillReachesPositionalHelp(t *testing.T) {
	cli := &fakeCLI{answer: suffixOnly}
	discoverOn(t, "windows", cli)
	if len(cli.sentPositionalHelp()) == 0 {
		t.Errorf("an aws-style CLI was never asked its help word: %q", cli.calls())
	}
}
