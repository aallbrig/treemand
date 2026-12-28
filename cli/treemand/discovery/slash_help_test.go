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

const systemRoot = `C:\Windows`

func TestIsWindowsSystemTool(t *testing.T) {
	for bin, want := range map[string]bool{
		`C:\WINDOWS\system32\attrib.exe`:                            true,
		`c:/windows/System32/Wbem/WMIC.exe`:                         true,
		`C:\Windows\explorer.exe`:                                   true,
		`C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`: true,
		`C:\Windows\System32\OpenSSH\ssh.exe`:                       false,
		`C:\WindowsTools\gh.exe`:                                    false,
		`C:\Program Files\Git\cmd\git.exe`:                          false,
		`attrib`:                                                    false,
	} {
		if got := isWindowsSystemTool(bin, systemRoot); got != want {
			t.Errorf("isWindowsSystemTool(%q) = %v, want %v", bin, got, want)
		}
	}
	if isWindowsSystemTool(`C:\Windows\System32\attrib.exe`, "") {
		t.Error("without a Windows directory nothing is a system tool")
	}
}

// askRoot runs the root's help chain for a Windows tool at bin.
func askRoot(cli *fakeCLI, bin string, args ...string) (string, error) {
	d := cli.discoverer(1)
	d.goos, d.windowsDir = "windows", systemRoot
	return d.runHelp(context.Background(), bin, args)
}

func TestRunHelp_aWindowsSystemToolGetsNothingButSlashHelp(t *testing.T) {
	// attrib acts on any other argument: "-h" unhides files.
	cli := &fakeCLI{answer: func(args []string) reply {
		if lastArg(args) == "/?" {
			return reply{out: "Displays or changes file attributes.\r\n\r\n  /S      Processes matching files\r\n  /?      Help\r\n"}
		}
		return reply{out: "acted\n"}
	}}
	if s, err := askRoot(cli, `C:\Windows\System32\attrib.exe`); err != nil || !strings.HasPrefix(s, "Displays") {
		t.Errorf("runHelp = %q, %v", s, err)
	}
	if got := cli.calls(); !slices.Equal(got, []string{"/?"}) {
		t.Errorf("calls = %q, want only /?", got)
	}
}

func TestRunHelp_aNodeOfASlashCLIThatRefusesIsSentNothingElse(t *testing.T) {
	cli := &fakeCLI{answer: func(args []string) reply {
		if len(args) == 1 {
			return reply{out: "Usage: net [/V]\n\nCommands:\n  stop   Stops a service\n"}
		}
		return refused("System error 123 has occurred.\n")
	}}
	d := cli.discoverer(2)
	d.goos, d.windowsDir = "windows", systemRoot
	bin := `C:\Windows\System32\net.exe`
	if _, err := d.runHelp(context.Background(), bin, nil); err != nil {
		t.Fatal(err)
	}
	if s, err := d.runHelp(context.Background(), bin, []string{"stop"}); err == nil {
		// Windows' own tools are taken at their word; the point is what ran.
		t.Logf("stop answered %q", s)
	}
	for _, c := range cli.calls() {
		if !strings.HasSuffix(c, "/?") {
			t.Errorf("sent %q to a CLI whose help is /?", c)
		}
	}
}

func TestRunHelp_aPortedSystemToolKeepsItsFlagHelp(t *testing.T) {
	for name, slashAnswer := range map[string]string{
		"tar":  "Usage:\n  List:    tar -tf <archive-filename>\n  Help:    tar --help\n",
		"curl": "curl: (3) URL rejected: No host part in the URL\n",
	} {
		cli := &fakeCLI{answer: func(args []string) reply {
			if lastArg(args) == "/?" {
				return refused(slashAnswer)
			}
			return flagOnly(args)
		}}
		s, err := askRoot(cli, `C:\Windows\System32\`+name)
		if err != nil || !strings.Contains(s, "--verbose") {
			t.Errorf("%s: runHelp = %q, %v; want its --help", name, s, err)
		}
	}
}

func TestRunHelp_anErrorForSlashHelpIsNotHelp(t *testing.T) {
	cli := &fakeCLI{answer: func(args []string) reply {
		if lastArg(args) == "help" {
			return cobraHelp(nil)
		}
		return refused("what is " + lastArg(args) + "? error: unknown option")
	}}
	s, err := askRoot(cli, `C:\tools\formcli.exe`)
	if err != nil || !strings.Contains(s, "--verbose") {
		t.Errorf("runHelp = %q, %v; want the positional help", s, err)
	}
}

func TestSanitizeHelp_windowsEncodings(t *testing.T) {
	in := "S\x00F\x00C\x00\r\x00\r\x00\n\x00/\x00?\x00"
	if got := SanitizeHelp(in); got != "SFC\n/?" {
		t.Errorf("SanitizeHelp = %q", got)
	}
}
