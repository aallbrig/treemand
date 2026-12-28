package selfupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/aallbrig/treemand/cli/treemand/internal/fakecli"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		latest, current string
		newer, ok       bool
	}{
		{"v0.2.0", "v0.1.0", true, true},
		{"v0.1.0", "v0.1.0", false, true},
		{"v0.1.0", "v0.2.0", false, true},
		{"v1.0.0", "v0.99.99", true, true},
		{"v0.10.0", "v0.9.0", true, true},
		{"v0.1.1", "v0.1.0", true, true},
		{"v0.2.0", "v0.2.0-rc.1", false, false},
		{"v0.2.0", "v0.0.0-20261201120000-abcdef123456", false, false},
		{"v0.2.0", "v0.1.0+dirty", false, false},
		{"v0.2.0", "dev", false, false},
		{"0.2.0", "v0.1.0", false, false},
		{"v0.2", "v0.1.0", false, false},
		{"v0.x.0", "v0.1.0", false, false},
		{"v0.-1.0", "v0.1.0", false, false},
	}
	for _, c := range cases {
		newer, ok := Newer(c.latest, c.current)
		if newer != c.newer || ok != c.ok {
			t.Errorf("Newer(%q, %q) = %v, %v; want %v, %v", c.latest, c.current, newer, ok, c.newer, c.ok)
		}
	}
}

func TestManaged(t *testing.T) {
	cases := []struct {
		exe, prefix, want string
	}{
		{"/opt/homebrew/Cellar/treemand/0.1.0/bin/treemand", "", "brew upgrade treemand"},
		{"/srv/brew/kegs/treemand/0.1.0/bin/treemand", "/srv/brew/kegs", "brew upgrade treemand"},
		{"/usr/local/bin/treemand", "/usr/local/Cellar", ""},
		{"/usr/bin/treemand", "", "package manager"},
		{"/home/me/.local/bin/treemand", "/home/linuxbrew/.linuxbrew/Cellar", ""},
		{"/usr/local/bin/treemand", "", ""},
	}
	for _, c := range cases {
		got := Managed(c.exe, c.prefix)
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("Managed(%q, %q) = %q; want it to contain %q", c.exe, c.prefix, got, c.want)
		}
	}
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

func TestExtract(t *testing.T) {
	archive := tarGz(t, map[string]string{"dir/treemand_linux_amd64": "BIN", "README.md": "doc"})
	got, err := extract(archive, "treemand_linux_amd64")
	if err != nil || string(got) != "BIN" {
		t.Fatalf("extract = %q, %v", got, err)
	}
	if _, err := extract(archive, "treemand_darwin_arm64"); err == nil || !strings.Contains(err.Error(), "does not contain") {
		t.Errorf("missing member: err = %v", err)
	}
	if _, err := extract([]byte("not gzip"), "x"); err == nil || !strings.Contains(err.Error(), "could not unpack") {
		t.Errorf("bad archive: err = %v", err)
	}
	gzOnly := func() []byte {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		_, _ = gz.Write([]byte("not a tar header, far too short"))
		_ = gz.Close()
		return buf.Bytes()
	}()
	if _, err := extract(gzOnly, "x"); err == nil {
		t.Error("a gzip stream that is not a tar extracted without error")
	}
}

func TestVerifyChecksum(t *testing.T) {
	archive := []byte("archive")
	sum := sha256hex(archive)
	sums := []byte(sum + "  a.tar.gz\n" + strings.Repeat("0", 64) + "  b.tar.gz\n")
	if err := verifyChecksum("a.tar.gz", archive, sums); err != nil {
		t.Errorf("matching checksum: %v", err)
	}
	if err := verifyChecksum("b.tar.gz", archive, sums); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Errorf("mismatch: err = %v", err)
	}
	if err := verifyChecksum("c.tar.gz", archive, sums); err == nil || !strings.Contains(err.Error(), "no entry for c.tar.gz") {
		t.Errorf("missing entry: err = %v", err)
	}
}

// hasMode reports whether info has the permissions want. Windows has no Unix
// permission bits, so there it always does.
func hasMode(info os.FileInfo, want os.FileMode) bool {
	return runtime.GOOS == "windows" || info.Mode().Perm() == want
}

func TestReplaceAndCheckWritable(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "treemand")
	if err := os.WriteFile(exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := CheckWritable(exe); err != nil {
		t.Fatalf("CheckWritable: %v", err)
	}
	if err := Replace(exe, []byte("new"), 0o755); err != nil {
		t.Fatalf("Replace: %v", err)
	}
	got, _ := os.ReadFile(exe)
	info, _ := os.Stat(exe)
	if string(got) != "new" || !hasMode(info, 0o755) {
		t.Errorf("after Replace: %q, mode %v", got, info.Mode())
	}
	missing := filepath.Join(dir, "no-such-dir", "treemand")
	if err := CheckWritable(missing); err == nil || !strings.Contains(err.Error(), "is not writable") {
		t.Errorf("CheckWritable(missing dir) = %v", err)
	}
	if err := Replace(missing, []byte("x"), 0o755); err == nil || !strings.Contains(err.Error(), "nothing was installed") {
		t.Errorf("Replace(missing dir) = %v", err)
	}
	// A directory in exe's place cannot be renamed over.
	asDir := filepath.Join(dir, "adir")
	if err := os.MkdirAll(filepath.Join(asDir, "child"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Replace(asDir, []byte("x"), 0o755); err == nil {
		t.Error("Replace over a non-empty directory succeeded")
	}
	strays, _ := filepath.Glob(filepath.Join(dir, ".treemand*"))
	if len(strays) != 0 {
		t.Errorf("temporary files left: %v", strays)
	}
}

// release serves files by path, 404 for the rest.
func release(t *testing.T, files map[string][]byte) Source {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := files[strings.TrimPrefix(r.URL.Path, "/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return Source{BaseURL: srv.URL + "/"}
}

func TestLatest(t *testing.T) {
	ctx := context.Background()
	if got, err := release(t, map[string][]byte{"latest.txt": []byte("v0.3.1\n")}).Latest(ctx); err != nil || got != "v0.3.1" {
		t.Errorf("Latest = %q, %v", got, err)
	}
	if _, err := release(t, map[string][]byte{"latest.txt": []byte("<html>")}).Latest(ctx); err == nil || !strings.Contains(err.Error(), "does not name a release") {
		t.Errorf("garbage latest.txt: err = %v", err)
	}
	if _, err := release(t, nil).Latest(ctx); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("missing latest.txt: err = %v", err)
	}
	if _, err := (Source{BaseURL: "http://127.0.0.1:1"}).Latest(ctx); err == nil || !strings.Contains(err.Error(), "could not download") {
		t.Errorf("unreachable: err = %v", err)
	}
	if _, err := (Source{BaseURL: "http://bad host"}).Latest(ctx); err == nil {
		t.Error("an invalid URL did not fail")
	}
}

func TestInstallRun(t *testing.T) {
	archive := tarGz(t, map[string]string{"treemand_linux_amd64": "NEW"})
	good := map[string][]byte{
		"v0.2.0/treemand_linux_amd64.tar.gz": archive,
		"v0.2.0/checksums.txt":               []byte(sha256hex(archive) + "  treemand_linux_amd64.tar.gz\n"),
	}
	newInstall := func(files map[string][]byte, arch string) (Install, *bytes.Buffer) {
		var warn bytes.Buffer
		return Install{Source: release(t, files), Version: "v0.2.0", OS: "linux", Arch: arch,
			Cosign: "treemand-test-no-such-cosign", Log: io.Discard, Warn: &warn}, &warn
	}
	exe := filepath.Join(t.TempDir(), "treemand")
	if err := os.WriteFile(exe, []byte("OLD"), 0o755); err != nil {
		t.Fatal(err)
	}

	in, warn := newInstall(good, "amd64")
	if err := in.Run(context.Background(), exe); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "NEW" {
		t.Errorf("exe = %q after Run", got)
	}
	if !strings.Contains(warn.String(), "cosign not found") {
		t.Errorf("no warning without cosign: %q", warn.String())
	}

	// An archive with no binary for this platform, under a matching checksum.
	wrong := tarGz(t, map[string]string{"other": "X"})
	files := map[string][]byte{
		"v0.2.0/treemand_linux_arm64.tar.gz": wrong,
		"v0.2.0/checksums.txt":               []byte(sha256hex(wrong) + "  treemand_linux_arm64.tar.gz\n"),
	}
	in, _ = newInstall(files, "arm64")
	if err := in.Run(context.Background(), exe); err == nil || !strings.Contains(err.Error(), "nothing was installed") {
		t.Errorf("archive without the binary: err = %v", err)
	}
	in, _ = newInstall(map[string][]byte{"v0.2.0/treemand_linux_amd64.tar.gz": archive}, "amd64")
	if err := in.Run(context.Background(), exe); err == nil || !strings.Contains(err.Error(), "checksums.txt") {
		t.Errorf("missing checksums.txt: err = %v", err)
	}
	in, _ = newInstall(nil, "amd64")
	if err := in.Run(context.Background(), exe); err == nil {
		t.Error("missing archive: no error")
	}
}

// With cosign present but no bundle published, the update is refused.
func TestInstallRefusesMissingBundle(t *testing.T) {
	archive := tarGz(t, map[string]string{"treemand_linux_amd64": "NEW"})
	files := map[string][]byte{
		"v0.2.0/treemand_linux_amd64.tar.gz": archive,
		"v0.2.0/checksums.txt":               []byte(sha256hex(archive) + "  treemand_linux_amd64.tar.gz\n"),
	}
	cosign := filepath.Join(t.TempDir(), "cosign")
	if err := fakecli.Write(cosign, "exit 0\n"); err != nil {
		t.Fatal(err)
	}
	in := Install{Source: release(t, files), Version: "v0.2.0", OS: "linux", Arch: "amd64",
		Cosign: cosign, Log: io.Discard, Warn: io.Discard}
	exe := filepath.Join(t.TempDir(), "treemand")
	if err := os.WriteFile(exe, []byte("OLD"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := in.Run(context.Background(), exe); err == nil || !strings.Contains(err.Error(), "sigstore.json is missing") {
		t.Errorf("missing bundle: err = %v", err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "OLD" {
		t.Errorf("exe replaced despite the missing bundle: %q", got)
	}
}

// cosign is run on checksums.txt with the bundle; its verdict decides.
func TestInstallSignature(t *testing.T) {
	archive := tarGz(t, map[string]string{"treemand_linux_amd64": "NEW"})
	files := map[string][]byte{
		"v0.2.0/treemand_linux_amd64.tar.gz": archive,
		"v0.2.0/checksums.txt":               []byte(sha256hex(archive) + "  treemand_linux_amd64.tar.gz\n"),
		"v0.2.0/checksums.txt.sigstore.json": []byte("{}"),
	}
	for _, c := range []struct {
		name, script, want string
	}{
		{"valid", "#!/bin/sh\nexit 0\n", "NEW"},
		{"invalid", "#!/bin/sh\necho 'no matching identity' >&2\nexit 1\n", "OLD"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			cosign := filepath.Join(dir, "cosign")
			if err := fakecli.Write(cosign, c.script); err != nil {
				t.Fatal(err)
			}
			exe := filepath.Join(dir, "treemand")
			if err := os.WriteFile(exe, []byte("OLD"), 0o755); err != nil {
				t.Fatal(err)
			}
			var log bytes.Buffer
			in := Install{Source: release(t, files), Version: "v0.2.0", OS: "linux", Arch: "amd64",
				Cosign: cosign, Log: &log, Warn: io.Discard}
			err := in.Run(context.Background(), exe)
			if got, _ := os.ReadFile(exe); string(got) != c.want {
				t.Errorf("exe = %q (err %v), want %q", got, err, c.want)
			}
			if c.want == "OLD" && (err == nil || !strings.Contains(err.Error(), "no matching identity")) {
				t.Errorf("err = %v; want cosign's message", err)
			}
			if c.want == "NEW" && !strings.Contains(log.String(), "signature OK") {
				t.Errorf("log = %q", log.String())
			}
		})
	}
}

// The installed man page is refreshed from the release; a missing one is left
// missing, and a failure only warns, since the binary is already updated.
func TestInstallRefreshesManPage(t *testing.T) {
	archive := tarGz(t, map[string]string{"treemand_linux_amd64": "NEW", "treemand.1": "PAGE"})
	noPage := tarGz(t, map[string]string{"treemand_linux_amd64": "NEW"})
	for _, c := range []struct {
		name    string
		archive []byte
		exists  bool
		want    string
		warn    string
	}{
		{"refreshed", archive, true, "PAGE", ""},
		{"not installed", archive, false, "", ""},
		{"not in the release", noPage, true, "OLD", "could not update the man page"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			exe, man := filepath.Join(dir, "treemand"), filepath.Join(dir, "treemand.1")
			if err := os.WriteFile(exe, []byte("OLD"), 0o755); err != nil {
				t.Fatal(err)
			}
			if c.exists {
				if err := os.WriteFile(man, []byte("OLD"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			files := map[string][]byte{
				"v0.2.0/treemand_linux_amd64.tar.gz": c.archive,
				"v0.2.0/checksums.txt":               []byte(sha256hex(c.archive) + "  treemand_linux_amd64.tar.gz\n"),
			}
			var warn bytes.Buffer
			in := Install{Source: release(t, files), Version: "v0.2.0", OS: "linux", Arch: "amd64",
				Cosign: "treemand-test-no-such-cosign", ManPage: man, Log: io.Discard, Warn: &warn}
			if err := in.Run(context.Background(), exe); err != nil {
				t.Fatal(err)
			}
			page, _ := os.ReadFile(man)
			if string(page) != c.want {
				t.Errorf("man page = %q, want %q", page, c.want)
			}
			if c.warn != "" && !strings.Contains(warn.String(), c.warn) {
				t.Errorf("warning = %q, want %q", warn.String(), c.warn)
			}
			if info, err := os.Stat(man); err == nil && c.want == "PAGE" && !hasMode(info, 0o644) {
				t.Errorf("man page mode = %v", info.Mode())
			}
		})
	}
}
