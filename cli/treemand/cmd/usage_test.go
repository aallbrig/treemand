package cmd_test

import (
	"strings"
	"testing"
)

func TestUsage_specOnStdoutNoNote(t *testing.T) {
	out, errOut, err := runCmdStdin(stdinToolHelp, "--stdin", "--output=usage", "nosuchtool-92")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	for _, want := range []string{`name "nosuchtool-92"`, `flag "-q --quiet" help="Say less"`, `cmd "alpha" help="First" // not discovered`} {
		if !strings.Contains(out, want) {
			t.Errorf("spec is missing %q:\n%s", want, out)
		}
	}
	// The spec marks undiscovered commands itself; the text tree's note
	// would only repeat it.
	if errOut != "" {
		t.Errorf("stderr = %q, want nothing", errOut)
	}
}
