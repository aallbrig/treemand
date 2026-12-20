package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// commandSyntaxFile is the Reference page's Command syntax block
// ({{< command-syntax >}}), generated from the binary's own help.
var commandSyntaxFile = filepath.Join(siteDir, "assets", "reference", "command-syntax.txt")

// TestSiteCommandSyntax checks the Reference page lists every command
// `treemand --help` does, with its usage line, so the page cannot drift from
// the CLI. -update-examples (task site:examples) rewrites it.
func TestSiteCommandSyntax(t *testing.T) {
	got := commandSyntax(t)
	if *updateExamples {
		writeFile(t, commandSyntaxFile, got)
		return
	}
	want, err := os.ReadFile(commandSyntaxFile)
	if err != nil {
		t.Fatalf("%v (run `task site:examples`)", err)
	}
	if string(want) != got {
		t.Errorf("%s is stale: run `task site:examples`\nbinary has:\n%s\npage shows:\n%s", commandSyntaxFile, got, want)
	}
}

// commandSyntax builds the block: each command's short description as a
// comment above its usage line, root first, then the commands in the order
// `treemand --help` lists them (help itself left out). A command with
// subcommands shows them as [a|b|c].
func commandSyntax(t *testing.T) string {
	t.Helper()
	root := treemandHelp(t)
	var b strings.Builder
	b.WriteString("# " + strings.SplitN(root, "\n", 2)[0] + "\n")
	b.WriteString(helpSection(root, "Usage:")[0] + "\n")
	for _, line := range helpSection(root, "Available Commands:") {
		name, short, _ := strings.Cut(line, " ")
		if name == "help" {
			continue
		}
		b.WriteString("\n# " + strings.TrimSpace(short) + "\n")
		b.WriteString(usageLine(treemandHelp(t, name)) + "\n")
	}
	return b.String()
}

// usageLine is a command's first usage line, with "[command]" spelled out as
// its subcommands when it has them.
func usageLine(help string) string {
	usage := helpSection(help, "Usage:")
	subs := helpSection(help, "Available Commands:")
	if len(subs) == 0 {
		return usage[0]
	}
	names := make([]string, len(subs))
	for i, s := range subs {
		names[i], _, _ = strings.Cut(s, " ")
	}
	return strings.TrimSuffix(usage[len(usage)-1], "[command]") + "[" + strings.Join(names, "|") + "]"
}

// treemandHelp is `treemand <args> --help`.
func treemandHelp(t *testing.T, args ...string) string {
	t.Helper()
	res := run(t, 10*time.Second, []string{"NO_COLOR=1"}, append(args, "--help")...)
	if res.exit != 0 {
		t.Fatalf("treemand %s --help exited %d: %s", strings.Join(args, " "), res.exit, res.stderr)
	}
	return res.stdout
}

// helpSection returns the trimmed lines under a cobra help header, up to the
// blank line that ends the section.
func helpSection(help, header string) []string {
	_, rest, found := strings.Cut(help, "\n"+header+"\n")
	if !found {
		return nil
	}
	section, _, _ := strings.Cut(rest, "\n\n")
	var lines []string
	for _, l := range strings.Split(section, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}
