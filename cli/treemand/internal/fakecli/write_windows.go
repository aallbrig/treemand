package fakecli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// Read before any test changes PATH or the home directory.
var (
	startEnv     = os.Environ()
	startTmp     = os.TempDir()
	goBin, goErr = exec.LookPath("go")
	shBin, shErr = exec.LookPath("sh")
)

// launcher builds the shim once per test binary.
var launcher = sync.OnceValues(func() ([]byte, error) {
	if err := errors.Join(goErr, shErr); err != nil {
		return nil, fmt.Errorf("fake CLIs on Windows need go and sh (Git for Windows) on PATH: %w", err)
	}
	dir, err := os.MkdirTemp("", "treemand-shim-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	exe := filepath.Join(dir, "shim.exe")
	build := exec.Command(goBin, "build", "-o", exe,
		"-ldflags=-X 'main.sh="+realShell(shBin)+"' -X 'main.tmp="+startTmp+"'",
		"github.com/aallbrig/treemand/cli/treemand/internal/fakecli/shim")
	build.Env = startEnv
	if out, err := build.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("building the fake CLI launcher: %w\n%s", err, out)
	}
	return os.ReadFile(exe)
})

// realShell skips Git's bin\sh.exe, a wrapper that starts usr\bin\sh.exe.
func realShell(sh string) string {
	if real := filepath.Join(filepath.Dir(sh), "..", "usr", "bin", "sh.exe"); fileExists(real) {
		return real
	}
	return sh
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// Write installs body, a shell script, as the command path: path.exe, which
// runs path.sh. The script is also appended to the launcher (Windows ignores
// trailing bytes), so a changed script is a changed executable, as on Unix.
func Write(path, body string) error {
	exe, err := launcher()
	if err != nil {
		return err
	}
	script := []byte(Script(body))
	if err := os.WriteFile(path+".sh", script, 0o600); err != nil {
		return err
	}
	return os.WriteFile(path+".exe", append(exe[:len(exe):len(exe)], script...), 0o700) //nolint:gosec // a fake CLI must be executable
}

// File is the executable file behind the command path.
func File(path string) string { return path + ".exe" }

// Remove deletes a command Write installed.
func Remove(path string) error {
	return errors.Join(os.Remove(path+".sh"), os.Remove(path+".exe"))
}
