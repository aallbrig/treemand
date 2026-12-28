package e2e

import (
	"archive/zip"
	"bytes"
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
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/windows/registry"

	"github.com/aallbrig/treemand/cli/treemand/internal/fakecli"
)

// The published Windows installer, run by both PowerShells against a fake
// release whose binary is a real treemand stamped installedVersion.
const (
	installPS1 = "../../../www/treemand/static/install.ps1"
	winAsset   = "treemand_windows_amd64.zip"
	// unsignedVersion is served without a signature bundle, latest with one.
	unsignedVersion = "v0.0.9"
)

// winRelease is a release server with the treemand.dev layout, install.ps1 included.
type winRelease struct {
	latest    string
	archive   []byte
	checksums string
}

func newWinRelease(t *testing.T) *winRelease {
	t.Helper()
	exe, err := os.ReadFile(versionedTreemand(t))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("treemand_windows_amd64.exe")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(exe); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(buf.Bytes())
	return &winRelease{
		latest:    installedVersion,
		archive:   buf.Bytes(),
		checksums: fmt.Sprintf("%s  treemand_linux_amd64.tar.gz\n%s  %s\n", strings.Repeat("0", 64), hex.EncodeToString(sum[:]), winAsset),
	}
}

func (r *winRelease) serve(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/install.ps1":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			http.ServeFile(w, req, installPS1)
		case "/latest.txt":
			fmt.Fprintln(w, r.latest)
		case "/" + installedVersion + "/" + winAsset, "/" + unsignedVersion + "/" + winAsset:
			_, _ = w.Write(r.archive)
		case "/" + installedVersion + "/checksums.txt", "/" + unsignedVersion + "/checksums.txt":
			fmt.Fprint(w, r.checksums)
		case "/" + installedVersion + "/checksums.txt.sigstore.json":
			fmt.Fprintln(w, `{"fake":"bundle"}`)
		default:
			http.NotFound(w, req)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// installer runs install.ps1 for one test: its own LOCALAPPDATA, and its own
// registry key in place of the user's real PATH.
type installer struct {
	shell, base, local, key string
	extraEnv                []string
}

// eachShell runs f with Windows PowerShell 5.1 and, where installed, PowerShell 7.
func eachShell(t *testing.T, f func(t *testing.T, in *installer)) {
	t.Helper()
	for _, shell := range []string{"powershell", "pwsh"} {
		t.Run(shell, func(t *testing.T) {
			if _, err := exec.LookPath(shell); err != nil {
				t.Skipf("%s is not installed", shell)
			}
			f(t, newInstaller(t, shell, newWinRelease(t).serve(t)))
		})
	}
}

func newInstaller(t *testing.T, shell, base string) *installer {
	t.Helper()
	parent := `Software\treemand-test`
	name := filepath.Base(t.TempDir()) + "-" + filepath.Base(filepath.Dir(t.TempDir()))
	key := parent + `\` + name
	t.Cleanup(func() {
		_ = registry.DeleteKey(registry.CURRENT_USER, key)
		_ = registry.DeleteKey(registry.CURRENT_USER, parent) // only once it is empty
	})
	return &installer{shell: shell, base: base, local: filepath.Join(t.TempDir(), "Local App Data"), key: key}
}

func (in *installer) dir() string { return filepath.Join(in.local, "Programs", "treemand") }
func (in *installer) exe() string { return filepath.Join(in.dir(), "treemand.exe") }

// command runs PowerShell code under the Windows default execution policy.
func (in *installer) command(t *testing.T, code string) result {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, in.shell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Restricted", "-Command", code)
	// The real environment: PowerShell needs more of it than treemand does. Its
	// module path must not leak from one PowerShell into the other.
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(kv), "PSMODULEPATH=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "LOCALAPPDATA="+in.local, "TREEMAND_BASE_URL="+in.base, "TREEMAND_ENV_KEY="+in.key, "NO_COLOR=1", noCosign)
	cmd.Env = append(cmd.Env, in.extraEnv...)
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
		t.Fatalf("running %s: %v", in.shell, err)
	}
	return res
}

// run passes options the way the Installation page documents.
func (in *installer) run(t *testing.T, options string) result {
	t.Helper()
	return in.command(t, "& ([scriptblock]::Create((irm "+in.base+"/install.ps1))) "+options)
}

func (in *installer) mustRun(t *testing.T, options string) result {
	t.Helper()
	r := in.run(t, options)
	if r.exit != 0 {
		t.Fatalf("install.ps1 %s: exit %d\nstdout: %s\nstderr: %s", options, r.exit, r.stdout, r.stderr)
	}
	return r
}

// mustRefuse checks that a run fails with want in its error and installs nothing.
func (in *installer) mustRefuse(t *testing.T, options string, want string) {
	t.Helper()
	r := in.run(t, options)
	if r.exit == 0 {
		t.Fatalf("install.ps1 %s succeeded: %s", options, r.stdout)
	}
	// PowerShell wraps error text to the console width.
	if got := strings.Join(strings.Fields(r.stderr), ""); !strings.Contains(got, strings.ReplaceAll(want, " ", "")) {
		t.Errorf("install.ps1 %s: stderr lacks %q:\n%s", options, want, r.stderr)
	}
	if _, err := os.Stat(in.exe()); err == nil {
		t.Errorf("install.ps1 %s installed %s", options, in.exe())
	}
}

func (in *installer) setUserPath(t *testing.T, value string) {
	t.Helper()
	k, _, err := registry.CreateKey(registry.CURRENT_USER, in.key, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	if err := k.SetExpandStringValue("Path", value); err != nil {
		t.Fatal(err)
	}
}

// userPath is the stored PATH, unexpanded, which must stay expandable.
func (in *installer) userPath(t *testing.T) string {
	t.Helper()
	k, err := registry.OpenKey(registry.CURRENT_USER, in.key, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	value, kind, err := k.GetStringValue("Path")
	if err != nil {
		t.Fatal(err)
	}
	if kind != registry.EXPAND_SZ {
		t.Errorf("PATH stored as registry type %d, want REG_EXPAND_SZ", kind)
	}
	return value
}

// throwawayVars are the installer's broadcast variables still in the real user environment.
func throwawayVars(t *testing.T) []string {
	t.Helper()
	k, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	names, err := k.ReadValueNames(-1)
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(names, func(n string) bool { return !strings.HasPrefix(n, "treemand-install-") })
}

func (in *installer) mustLeaveNoStrays(t *testing.T) {
	t.Helper()
	if strays, _ := filepath.Glob(filepath.Join(in.dir(), ".treemand*")); len(strays) != 0 {
		t.Errorf("temporary files left behind: %v", strays)
	}
}

// The one-liner as documented: installs the latest release, keeps the user's
// other PATH entries as written, works in the same session, and does not leak
// into it or close it. A second run changes nothing; --uninstall undoes it all.
func TestInstallPS1OneLinerAndUninstall(t *testing.T) {
	eachShell(t, func(t *testing.T, in *installer) {
		const before = `%USERPROFILE%\bin;C:\tools`
		in.setUserPath(t, before)
		oneLiner := "irm " + in.base + "/install.ps1 | iex; treemand version; \"still here: $ErrorActionPreference $(Test-Path function:Save-Url)\""
		for _, pass := range []string{"install", "reinstall"} {
			r := in.command(t, oneLiner)
			if r.exit != 0 {
				t.Fatalf("%s: exit %d\nstdout: %s\nstderr: %s", pass, r.exit, r.stdout, r.stderr)
			}
			mustContain(t, "stdout", r.stdout, "checksum OK", "cosign not found", "installed "+in.exe(), "still here: Continue False")
			if n := strings.Count(r.stdout, "treemand "+installedVersion); n != 2 {
				t.Errorf("%s: version printed %d times, want 2 (installer, then by name):\n%s", pass, n, r.stdout)
			}
			if got, want := in.userPath(t), before+";"+in.dir(); got != want {
				t.Errorf("%s: PATH = %q, want %q", pass, got, want)
			}
			in.mustLeaveNoStrays(t)
		}
		r := in.mustRun(t, "--uninstall")
		mustContain(t, "stdout", r.stdout, "removed "+in.exe(), "from your PATH")
		if _, err := os.Stat(in.dir()); !os.IsNotExist(err) {
			t.Errorf("--uninstall left %s (%v)", in.dir(), err)
		}
		if vars := throwawayVars(t); len(vars) != 0 {
			t.Errorf("variables left in the user environment: %v", vars)
		}
		if got := in.userPath(t); got != before {
			t.Errorf("PATH after --uninstall = %q, want %q", got, before)
		}
	})
}

// A version pin (with or without v), another directory and --no-path; and
// uninstalling from a shared directory leaves the directory and PATH alone.
func TestInstallPS1Options(t *testing.T) {
	eachShell(t, func(t *testing.T, in *installer) {
		in.mustRun(t, "-Version "+strings.TrimPrefix(unsignedVersion, "v")+" -NoPath")
		if v := runExe(t, in.exe(), nil, "version"); !strings.Contains(v.stdout, installedVersion) {
			t.Errorf("version says %q", v.stdout)
		}
		if got := in.userPath(t); got != "" {
			t.Errorf("--no-path changed PATH to %q", got)
		}

		shared := filepath.Join(t.TempDir(), "my bin")
		in.mustRun(t, "--dir '"+shared+"'")
		other := filepath.Join(shared, "other.exe")
		if err := os.WriteFile(other, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		in.mustRun(t, "--uninstall --dir '"+shared+"'")
		if _, err := os.Stat(filepath.Join(shared, "treemand.exe")); !os.IsNotExist(err) {
			t.Errorf("treemand.exe still in %s (%v)", shared, err)
		}
		if _, err := os.Stat(other); err != nil {
			t.Errorf("--uninstall removed another program: %v", err)
		}
		if got := in.userPath(t); got != shared {
			t.Errorf("PATH = %q, want the shared directory %q kept", got, shared)
		}

		help := in.mustRun(t, "--help")
		mustContain(t, "stdout", help.stdout, "Usage: install.ps1", "--version", "--uninstall")
		dry := in.mustRun(t, "--dry-run --dir '"+filepath.Join(shared, "dry")+"'")
		mustContain(t, "stdout", dry.stdout, "would download", "would install")
		if _, err := os.Stat(filepath.Join(shared, "dry")); err == nil {
			t.Error("--dry-run created the directory")
		}
	})
}

// A treemand that is running can be upgraded; the file moved aside goes away
// with the next install.
func TestInstallPS1ReplacesARunningTreemand(t *testing.T) {
	eachShell(t, func(t *testing.T, in *installer) {
		in.mustRun(t, "")
		running := exec.Command(in.exe(), "mcp")
		stdin, err := running.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := running.Start(); err != nil {
			t.Fatal(err)
		}
		in.mustRun(t, "")
		if v := runExe(t, in.exe(), nil, "version"); !strings.Contains(v.stdout, installedVersion) {
			t.Errorf("version says %q", v.stdout)
		}
		_ = stdin.Close()
		_ = running.Wait()
		in.mustRun(t, "")
		in.mustLeaveNoStrays(t)
	})
}

// Uninstalling while an upgraded-away treemand still runs says so, and a second
// --uninstall finishes the job.
func TestInstallPS1UninstallResumes(t *testing.T) {
	eachShell(t, func(t *testing.T, in *installer) {
		in.mustRun(t, "")
		running := exec.Command(in.exe(), "mcp")
		stdin, err := running.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := running.Start(); err != nil {
			t.Fatal(err)
		}
		in.mustRun(t, "")
		r := in.mustRun(t, "--uninstall")
		mustContain(t, "stdout", r.stdout, "removed "+in.exe(), "still running")
		_ = stdin.Close()
		_ = running.Wait()
		in.mustRun(t, "--uninstall")
		if _, err := os.Stat(in.dir()); !os.IsNotExist(err) {
			t.Errorf("--uninstall left %s (%v)", in.dir(), err)
		}
		if got := in.userPath(t); got != "" {
			t.Errorf("PATH after --uninstall = %q", got)
		}
	})
}

// PATH is judged by what is saved, not by this session; another treemand that
// comes first is reported; and a .treemand config directory beside the binary
// is not mistaken for a leftover.
func TestInstallPS1ExistingSetups(t *testing.T) {
	eachShell(t, func(t *testing.T, in *installer) {
		old := t.TempDir()
		data, err := os.ReadFile(versionedTreemand(t))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(old, "treemand.exe"), data, 0o700); err != nil {
			t.Fatal(err)
		}
		config := filepath.Join(in.dir(), ".treemand")
		if err := os.MkdirAll(config, 0o700); err != nil {
			t.Fatal(err)
		}
		in.extraEnv = []string{"PATH=" + strings.Join([]string{old, in.dir(), os.Getenv("PATH")}, ";")}
		r := in.mustRun(t, "")
		mustContain(t, "stdout", r.stdout, "another treemand comes first on your PATH: "+filepath.Join(old, "treemand.exe"))
		if got := in.userPath(t); got != in.dir() {
			t.Errorf("PATH = %q, want %q saved although the session has it", got, in.dir())
		}
		in.mustRun(t, "--uninstall")
		if _, err := os.Stat(config); err != nil {
			t.Errorf("the config directory is gone: %v", err)
		}
	})
}

// With cosign, the signature must be the release workflow's at that exact tag.
func TestInstallPS1VerifiesTheSignature(t *testing.T) {
	eachShell(t, func(t *testing.T, in *installer) {
		dir := t.TempDir()
		log := filepath.Join(dir, "cosign.log")
		good, bad := filepath.Join(dir, "good"), filepath.Join(dir, "bad")
		if err := fakecli.Write(good, "printf '%s\\n' \"$@\" > '"+log+"'\necho 'Verified OK' >&2\n"); err != nil {
			t.Fatal(err)
		}
		if err := fakecli.Write(bad, "echo 'none of the expected identities matched' >&2\nexit 1\n"); err != nil {
			t.Fatal(err)
		}

		in.mustRefuse(t, "--require-signature", "cosign is required by --require-signature")
		in.extraEnv = []string{"TREEMAND_COSIGN=" + fakecli.File(bad)}
		in.mustRefuse(t, "", "signature check failed")
		in.extraEnv = []string{"TREEMAND_COSIGN=" + fakecli.File(good)}
		in.mustRefuse(t, "--version "+unsignedVersion, "refusing to install without a signature")

		r := in.mustRun(t, "--require-signature")
		mustContain(t, "stdout", r.stdout, "signature OK", "checksum OK")
		args, _ := os.ReadFile(log)
		mustContain(t, "cosign arguments", string(args), "verify-blob",
			"https://github.com/aallbrig/treemand/.github/workflows/release.yml@refs/tags/"+installedVersion,
			"https://token.actions.githubusercontent.com")
	})
}

// Anything that does not check out is refused, says why, and installs nothing.
func TestInstallPS1Refuses(t *testing.T) {
	eachShell(t, func(t *testing.T, in *installer) {
		in.mustRefuse(t, "--bogus", "unknown option: --bogus")
		in.mustRefuse(t, "--version", "--version needs a value")
		in.mustRefuse(t, "--version v9.9.9", "could not download")
		in.mustRefuse(t, "--uninstall", "treemand is not installed in")

		tampered := newWinRelease(t)
		tampered.archive = append(tampered.archive, "tampered"...)
		in.base = tampered.serve(t)
		in.mustRefuse(t, "", "checksum mismatch")

		unlisted := newWinRelease(t)
		unlisted.checksums = ""
		in.base = unlisted.serve(t)
		in.mustRefuse(t, "", "checksums.txt has no entry for")

		garbled := newWinRelease(t)
		garbled.latest = "<html>"
		in.base = garbled.serve(t)
		in.mustRefuse(t, "", "does not name a release")

		in.extraEnv = []string{"TREEMAND_ARCH=x86"}
		in.mustRefuse(t, "", "unsupported CPU architecture")
	})
}
