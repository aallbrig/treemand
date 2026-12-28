package e2e

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/aallbrig/treemand/cli/treemand/internal/fakecli"
)

// The release the installed binary reports, and the one the fake server offers.
const (
	installedVersion = "v0.1.0"
	newerVersion     = "v0.2.0"
)

var (
	versionedOnce sync.Once
	versionedBin  string
	errVersioned  error
)

// versionedTreemand builds treemand once with a release version stamped in,
// as the release workflow does, and returns its path.
func versionedTreemand(t *testing.T) string {
	t.Helper()
	versionedOnce.Do(func() {
		dir, err := os.MkdirTemp("", "treemand-e2e-versioned-")
		if err != nil {
			errVersioned = err
			return
		}
		versionedBin = filepath.Join(dir, "treemand")
		build := exec.Command("go", "build", "-o", versionedBin,
			"-ldflags", "-X github.com/aallbrig/treemand/cli/treemand/cmd.Version="+installedVersion, ".")
		build.Dir = ".."
		build.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := build.CombinedOutput(); err != nil {
			errVersioned = fmt.Errorf("%w\n%s", err, out)
		}
	})
	if errVersioned != nil {
		t.Fatalf("building a versioned treemand: %v", errVersioned)
	}
	return versionedBin
}

// installAt copies the versioned binary to dir/treemand and returns its path.
func installAt(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(versionedTreemand(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "treemand")
	if err := os.WriteFile(exe, data, 0o755); err != nil {
		t.Fatal(err)
	}
	// The real path: on macOS the temp dir is behind a symlink, and update
	// names the binary it replaces by its resolved path.
	real, err := filepath.EvalSymlinks(exe)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

// fakeRelease is a release server with the layout install.sh reads:
// latest.txt, then <version>/<archive> and <version>/checksums.txt.
type fakeRelease struct {
	latest   string
	archive  []byte // treemand_<os>_<arch>.tar.gz
	checksum string // the archive's line in checksums.txt
}

// newFakeRelease offers newerVersion, whose "binary" is a script that prints it.
func newFakeRelease(t *testing.T) *fakeRelease {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("treemand update does not support Windows yet (#685)")
	}
	bin := "#!/bin/sh\necho 'treemand " + newerVersion + " (fake)'\n"
	archive := tarGz(t, map[string]string{
		"treemand_" + runtime.GOOS + "_" + runtime.GOARCH: bin,
		"treemand.1": ".TH TREEMAND 1\n",
	})
	sum := sha256.Sum256(archive)
	return &fakeRelease{latest: newerVersion, archive: archive, checksum: hex.EncodeToString(sum[:])}
}

func (f *fakeRelease) serve(t *testing.T) string {
	t.Helper()
	asset := "treemand_" + runtime.GOOS + "_" + runtime.GOARCH + ".tar.gz"
	mux := http.NewServeMux()
	mux.HandleFunc("/latest.txt", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, f.latest)
	})
	mux.HandleFunc("/"+newerVersion+"/"+asset, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(f.archive)
	})
	mux.HandleFunc("/"+newerVersion+"/checksums.txt", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%s  %s\n%s  treemand_other_os.tar.gz\n", f.checksum, asset, strings.Repeat("0", 64))
	})
	mux.HandleFunc("/"+newerVersion+"/checksums.txt.sigstore.json", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, `{"fake":"bundle"}`)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

func tarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// runExe runs a treemand at exe (not the shared test binary) with the test env.
func runExe(t *testing.T, exe string, extraEnv []string, args ...string) result {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Env = env(t, extraEnv...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	res := result{stdout: stdout.String(), stderr: stderr.String()}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exitErr):
		res.exit = exitErr.ExitCode()
	default:
		t.Fatalf("running %s %v: %v", exe, args, err)
	}
	return res
}

// On Windows, where an executable in use cannot be replaced by a rename,
// update says so and names the PowerShell installer, which can.
func TestUpdateRefusesOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows only")
	}
	r := run(t, limit, nil, "update")
	if r.exit == 0 {
		t.Fatalf("update succeeded: %s", r.stdout)
	}
	mustContain(t, "stderr", r.stderr, "does not support Windows yet", "irm https://treemand.dev/install.ps1", "--dir '")
}

// noCosign makes the signature check skip, as on a machine without cosign.
const noCosign = "TREEMAND_COSIGN=treemand-test-no-such-cosign"

// treemand update reports the installed and latest versions and changes
// nothing when they match (#356).
func TestUpdateUpToDate(t *testing.T) {
	rel := newFakeRelease(t)
	rel.latest = installedVersion
	exe := installAt(t, filepath.Join(t.TempDir(), "bin"))
	r := runExe(t, exe, []string{"TREEMAND_BASE_URL=" + rel.serve(t), noCosign}, "update")
	if r.exit != 0 {
		t.Fatalf("exit %d, stderr: %s", r.exit, r.stderr)
	}
	mustContain(t, "stdout", r.stdout, "current  "+installedVersion, "latest   "+installedVersion, "up to date")
	if v := runExe(t, exe, nil, "version"); !strings.Contains(v.stdout, installedVersion) {
		t.Errorf("binary changed: version says %q", v.stdout)
	}
}

// --check reports a newer release without installing it.
func TestUpdateCheckOnlyReports(t *testing.T) {
	rel := newFakeRelease(t)
	exe := installAt(t, filepath.Join(t.TempDir(), "bin"))
	r := runExe(t, exe, []string{"TREEMAND_BASE_URL=" + rel.serve(t), noCosign}, "update", "--check")
	if r.exit != 0 {
		t.Fatalf("exit %d, stderr: %s", r.exit, r.stderr)
	}
	mustContain(t, "stdout", r.stdout, "current  "+installedVersion, "latest   "+newerVersion, "treemand update")
	if v := runExe(t, exe, nil, "version"); !strings.Contains(v.stdout, installedVersion) {
		t.Errorf("--check replaced the binary: version says %q", v.stdout)
	}
}

// update downloads the archive, verifies the signature with cosign (pinned
// to the release workflow at the tag, as install.sh does) and the checksum,
// then replaces the binary in place.
func TestUpdateVerifiesAndReplaces(t *testing.T) {
	rel := newFakeRelease(t)
	dir := t.TempDir()
	exe := installAt(t, filepath.Join(dir, "bin"))
	cosignLog := filepath.Join(dir, "cosign.log")
	cosign := filepath.Join(dir, "cosign")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + cosignLog + "'\n"
	if err := fakecli.Write(cosign, script); err != nil {
		t.Fatal(err)
	}
	// install.sh put a man page under XDG_DATA_HOME; update refreshes it.
	man := filepath.Join(dir, "share", "man", "man1", "treemand.1")
	if err := os.MkdirAll(filepath.Dir(man), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(man, []byte("old page"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := runExe(t, exe, []string{"TREEMAND_BASE_URL=" + rel.serve(t), "TREEMAND_COSIGN=" + cosign,
		"XDG_DATA_HOME=" + filepath.Join(dir, "share")}, "update")
	if r.exit != 0 {
		t.Fatalf("exit %d, stdout: %s\nstderr: %s", r.exit, r.stdout, r.stderr)
	}
	if page, _ := os.ReadFile(man); string(page) != ".TH TREEMAND 1\n" {
		t.Errorf("man page not refreshed: %q", page)
	}
	mustContain(t, "stdout", r.stdout, "current  "+installedVersion, "latest   "+newerVersion,
		"signature OK", "checksum OK", "updated "+exe+" to "+newerVersion)
	if v := runExe(t, exe, nil, "version"); !strings.Contains(v.stdout, newerVersion) {
		t.Errorf("binary not replaced: version says %q", v.stdout)
	}
	args, _ := os.ReadFile(cosignLog)
	mustContain(t, "cosign arguments", string(args), "verify-blob",
		"https://github.com/aallbrig/treemand/.github/workflows/release.yml@refs/tags/"+newerVersion,
		"https://token.actions.githubusercontent.com")
	strays, _ := filepath.Glob(filepath.Join(dir, "bin", ".treemand*"))
	if len(strays) != 0 {
		t.Errorf("update left temporary files: %v", strays)
	}
}

// A failed signature check installs nothing.
func TestUpdateRefusesBadSignature(t *testing.T) {
	rel := newFakeRelease(t)
	dir := t.TempDir()
	exe := installAt(t, filepath.Join(dir, "bin"))
	cosign := filepath.Join(dir, "cosign")
	if err := fakecli.Write(cosign, "echo 'none of the expected identities matched' >&2\nexit 1\n"); err != nil {
		t.Fatal(err)
	}
	r := runExe(t, exe, []string{"TREEMAND_BASE_URL=" + rel.serve(t), "TREEMAND_COSIGN=" + cosign}, "update")
	if r.exit == 0 {
		t.Fatalf("update with a bad signature succeeded: %s", r.stdout)
	}
	mustContain(t, "stderr", r.stderr, "signature check failed", "nothing was installed")
	if v := runExe(t, exe, nil, "version"); !strings.Contains(v.stdout, installedVersion) {
		t.Errorf("binary replaced despite the bad signature: %q", v.stdout)
	}
}

// An archive that does not match checksums.txt is refused and the installed
// binary is left as it was.
func TestUpdateRefusesChecksumMismatch(t *testing.T) {
	rel := newFakeRelease(t)
	rel.checksum = strings.Repeat("ab", 32)
	dir := t.TempDir()
	exe := installAt(t, filepath.Join(dir, "bin"))
	r := runExe(t, exe, []string{"TREEMAND_BASE_URL=" + rel.serve(t), noCosign}, "update")
	if r.exit == 0 {
		t.Fatalf("update with a bad checksum succeeded: %s", r.stdout)
	}
	mustContain(t, "stderr", r.stderr, "checksum mismatch", "nothing was installed")
	if v := runExe(t, exe, nil, "version"); !strings.Contains(v.stdout, installedVersion) {
		t.Errorf("binary replaced despite the mismatch: %q", v.stdout)
	}
	strays, _ := filepath.Glob(filepath.Join(dir, "bin", ".treemand*"))
	if len(strays) != 0 {
		t.Errorf("update left temporary files: %v", strays)
	}
}

// A binary in a Homebrew Cellar is the package manager's: update leaves it
// alone and prints the brew command instead.
func TestUpdateLeavesHomebrewInstallAlone(t *testing.T) {
	rel := newFakeRelease(t)
	exe := installAt(t, filepath.Join(t.TempDir(), "Cellar", "treemand", "0.1.0", "bin"))
	r := runExe(t, exe, []string{"TREEMAND_BASE_URL=" + rel.serve(t), noCosign}, "update")
	if r.exit == 0 {
		t.Fatalf("update of a Homebrew install succeeded: %s", r.stdout)
	}
	mustContain(t, "stderr", r.stderr, "Homebrew", "brew upgrade treemand")
	if v := runExe(t, exe, nil, "version"); !strings.Contains(v.stdout, installedVersion) {
		t.Errorf("Homebrew binary replaced: %q", v.stdout)
	}
}

// A directory treemand cannot write to fails clearly, before downloading.
func TestUpdateFailsClearlyWhenNotWritable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write to any directory")
	}
	rel := newFakeRelease(t)
	exe := installAt(t, filepath.Join(t.TempDir(), "bin"))
	bin := filepath.Dir(exe)
	if err := os.Chmod(bin, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(bin, 0o755) })
	r := runExe(t, exe, []string{"TREEMAND_BASE_URL=" + rel.serve(t), noCosign}, "update")
	if r.exit == 0 {
		t.Fatalf("update into a read-only directory succeeded: %s", r.stdout)
	}
	mustContain(t, "stderr", r.stderr, bin+" is not writable")
}
