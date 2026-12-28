package cmd_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/aallbrig/treemand/cli/treemand/cmd"
)

// updateWith runs `treemand update args...` as release version against a
// server whose latest.txt says latest. It never reaches the download: the
// cases below stop before it, so the test binary is never replaced.
func updateWith(t *testing.T, version, latest string, args ...string) (string, error) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("treemand update does not support Windows yet (#685)")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/latest.txt" {
			t.Errorf("unexpected download of %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		fmt.Fprintln(w, latest)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("TREEMAND_BASE_URL", srv.URL)
	old := cmd.Version
	cmd.Version = version
	t.Cleanup(func() { cmd.Version = old })
	c := cmd.NewRootCmd()
	for _, sub := range c.Commands() {
		if f := sub.Flags().Lookup("check"); f != nil {
			_ = f.Value.Set("false")
			f.Changed = false
		}
	}
	return runCmd(append([]string{"update"}, args...)...)
}

// testExeDir is the resolved directory of the running test binary, which
// update treats as the installed treemand.
func testExeDir(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	real, err := filepath.EvalSymlinks(exe)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(real)
}

func TestUpdate_devBuildRefused(t *testing.T) {
	_, err := updateWith(t, "dev", "v0.2.0")
	if err == nil || !strings.Contains(err.Error(), "development build") {
		t.Errorf("err = %v; want a development build refusal", err)
	}
}

func TestUpdate_upToDate(t *testing.T) {
	out, err := updateWith(t, "v0.2.0", "v0.2.0")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"current  v0.2.0", "latest   v0.2.0", "up to date"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q lacks %q", out, want)
		}
	}
}

func TestUpdate_checkReportsNewer(t *testing.T) {
	t.Setenv("HOMEBREW_CELLAR", "")
	out, err := updateWith(t, "v0.1.0", "v0.2.0", "--check")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "latest   v0.2.0") || !strings.Contains(out, "run treemand update") {
		t.Errorf("output = %q", out)
	}
}

// A package-managed install: --check names the package manager's command,
// and update refuses to replace the binary.
func TestUpdate_managedInstall(t *testing.T) {
	t.Setenv("HOMEBREW_CELLAR", filepath.Dir(testExeDir(t)))
	out, err := updateWith(t, "v0.1.0", "v0.2.0", "--check")
	if err != nil || !strings.Contains(out, "brew upgrade treemand") {
		t.Errorf("--check: out %q, err %v", out, err)
	}
	_, err = updateWith(t, "v0.1.0", "v0.2.0")
	if err == nil || !strings.Contains(err.Error(), "brew upgrade treemand") {
		t.Errorf("update: err = %v; want the brew command", err)
	}
}

func TestUpdate_badLatest(t *testing.T) {
	_, err := updateWith(t, "v0.1.0", "not a version")
	if err == nil || !strings.Contains(err.Error(), "does not name a release") {
		t.Errorf("err = %v", err)
	}
}
