package fakecli_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/aallbrig/treemand/cli/treemand/internal/fakecli"
)

func TestWrite_installsARunnableCommand(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "greet")
	if got := fakecli.Script("#!/bin/sh\n"); got != "#!/bin/sh\n" {
		t.Errorf("Script repeated the shebang: %q", got)
	}
	if err := fakecli.Write(path, `printf 'hello %s\n' "$2"; exit 3`+"\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(fakecli.File(path)); err != nil {
		t.Errorf("File: %v", err)
	}
	t.Setenv("PATH", dir)
	out, err := exec.Command("greet", "--to", "a b").Output()
	if string(out) != "hello a b\n" {
		t.Errorf("output = %q (%v)", out, err)
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Errorf("err = %v, want exit code 3", err)
	}
	if err := fakecli.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath("greet"); err == nil {
		t.Error("greet is still there after Remove")
	}
}
