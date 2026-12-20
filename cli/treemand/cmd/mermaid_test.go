package cmd_test

import (
	"fmt"
	"strings"
	"testing"
)

func TestMermaid_diagramOnStdoutNoNote(t *testing.T) {
	out, errOut, err := runCmdStdin(stdinToolHelp, "--stdin", "--output=mermaid", "nosuchtool-92")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	for _, want := range []string{"```mermaid\nflowchart LR\n", `n0["nosuchtool-92"]`, `["alpha"]`, "n0 --> n2"} {
		if !strings.Contains(out, want) {
			t.Errorf("diagram is missing %q:\n%s", want, out)
		}
	}
	// The text tree's stub note explains (…) marks a diagram does not draw.
	if errOut != "" {
		t.Errorf("stderr = %q, want nothing", errOut)
	}
}

func TestMermaid_warnsPastMermaidLimits(t *testing.T) {
	var help strings.Builder
	help.WriteString("Usage: nosuchtool-93 COMMAND\n\nCommands:\n")
	for i := range 501 {
		fmt.Fprintf(&help, "  cmd%03d  Command %d\n", i, i)
	}
	out, errOut, err := runCmdStdin(help.String(), "--stdin", "--output=mermaid", "nosuchtool-93")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if strings.Count(out, " --> ") != 501 {
		t.Fatalf("want 501 links, got %d", strings.Count(out, " --> "))
	}
	if !strings.Contains(errOut, "501 links") || !strings.Contains(errOut, "--depth") || strings.Contains(out, "--depth") {
		t.Errorf("the size warning belongs on stderr: stderr = %q", errOut)
	}
}
