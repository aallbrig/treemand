// Package selfupdate replaces the running treemand with the latest release,
// reading and verifying releases exactly as install.sh does: latest.txt names
// the newest tag, <tag>/checksums.txt holds each archive's SHA-256, and with
// cosign on PATH the checksums file must carry a Sigstore signature from this
// repository's release workflow at that tag.
package selfupdate

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// DefaultBaseURL is where install.sh downloads releases from.
const DefaultBaseURL = "https://treemand.dev/releases"

// signerRepo is the repository whose release workflow signs checksums.txt.
const signerRepo = "aallbrig/treemand"

// maxDownload bounds any one download; a release archive is a few MB.
const maxDownload = 256 << 20

// Source is a release location with install.sh's layout.
type Source struct {
	BaseURL string
	Client  *http.Client
}

// Latest returns the newest release tag, from latest.txt.
func (s Source) Latest(ctx context.Context) (string, error) {
	body, err := s.get(ctx, "latest.txt")
	if err != nil {
		return "", err
	}
	tag := strings.TrimSpace(string(body))
	if _, ok := parse(tag); !ok {
		return "", fmt.Errorf("%s/latest.txt does not name a release", s.BaseURL)
	}
	return tag, nil
}

func (s Source) get(ctx context.Context, path string) ([]byte, error) {
	url := strings.TrimSuffix(s.BaseURL, "/") + "/" + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("could not download %s: %s", url, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return nil, fmt.Errorf("could not download %s: %w", url, err)
	}
	if len(body) > maxDownload {
		return nil, fmt.Errorf("%s is larger than %d bytes", url, maxDownload)
	}
	return body, nil
}

// Newer reports whether release tag latest is newer than current. ok is
// false when either is not a vMAJOR.MINOR.PATCH release version.
func Newer(latest, current string) (newer, ok bool) {
	l, okL := parse(latest)
	c, okC := parse(current)
	if !okL || !okC {
		return false, false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i], true
		}
	}
	return false, true
}

// parse reads a release version, vMAJOR.MINOR.PATCH. A pre-release, build
// suffix or Go pseudo-version (v0.0.0-2026...-abcdef) is not a release.
func parse(v string) ([3]int, bool) {
	var out [3]int
	rest, ok := strings.CutPrefix(v, "v")
	if !ok || strings.ContainsAny(rest, "-+") {
		return out, false
	}
	parts := strings.Split(rest, ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// Install fetches one release for one platform and puts it in place.
type Install struct {
	Source
	Version  string // the tag, for example v0.24.0
	OS, Arch string // GOOS and GOARCH names, as the archives use
	Cosign   string // the cosign command; the check is skipped when it is not found
	ManPage  string // the installed treemand.1 to refresh too; "" for none
	Log      io.Writer
	Warn     io.Writer
}

func (in Install) asset() string { return "treemand_" + in.OS + "_" + in.Arch + ".tar.gz" }

// Run downloads, verifies and unpacks the release, then atomically replaces
// exe. Nothing is changed unless every check passes.
func (in Install) Run(ctx context.Context, exe string) error {
	asset := in.asset()
	fmt.Fprintf(in.Log, "downloading %s (%s)\n", asset, in.Version)
	archive, err := in.get(ctx, in.Version+"/"+asset)
	if err != nil {
		return err
	}
	sums, err := in.get(ctx, in.Version+"/checksums.txt")
	if err != nil {
		return err
	}
	if err := in.verifySignature(ctx, sums); err != nil {
		return err
	}
	if err := verifyChecksum(asset, archive, sums); err != nil {
		return err
	}
	fmt.Fprintf(in.Log, "checksum OK (%s)\n", sha256hex(archive))
	bin, err := extract(archive, "treemand_"+in.OS+"_"+in.Arch)
	if err != nil {
		return fmt.Errorf("%s: %w; nothing was installed", asset, err)
	}
	if err := Replace(exe, bin, 0o755); err != nil {
		return err
	}
	in.refreshManPage(archive)
	return nil
}

// refreshManPage replaces the installed man page with the release's, as
// install.sh would. The binary is already updated, so a failure only warns.
func (in Install) refreshManPage(archive []byte) {
	if in.ManPage == "" {
		return
	}
	if _, err := os.Stat(in.ManPage); err != nil {
		return
	}
	page, err := extract(archive, "treemand.1")
	if err == nil {
		err = Replace(in.ManPage, page, 0o644)
	}
	if err != nil {
		fmt.Fprintf(in.Warn, "could not update the man page %s: %v\n", in.ManPage, err)
		return
	}
	fmt.Fprintf(in.Log, "updated man page %s\n", in.ManPage)
}

// verifySignature checks checksums.txt with cosign, pinned to the release
// workflow at this tag, as install.sh does. Without cosign it warns and
// relies on the checksum alone.
func (in Install) verifySignature(ctx context.Context, sums []byte) error {
	cosign, err := exec.LookPath(in.Cosign)
	if err != nil {
		fmt.Fprintln(in.Warn, "cosign not found; skipped the signature check (the checksum is still verified). Install cosign to verify releases: https://docs.sigstore.dev/cosign/system_config/installation/")
		return nil
	}
	bundle, err := in.get(ctx, in.Version+"/checksums.txt.sigstore.json")
	if err != nil {
		return fmt.Errorf("checksums.txt.sigstore.json is missing for %s; nothing was installed: %w", in.Version, err)
	}
	dir, err := os.MkdirTemp("", "treemand-update-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	sumsPath, bundlePath := filepath.Join(dir, "checksums.txt"), filepath.Join(dir, "checksums.txt.sigstore.json")
	if err := os.WriteFile(sumsPath, sums, 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(bundlePath, bundle, 0o600); err != nil {
		return err
	}
	identity := "https://github.com/" + signerRepo + "/.github/workflows/release.yml@refs/tags/" + in.Version
	cmd := exec.CommandContext(ctx, cosign, "verify-blob",
		"--bundle", bundlePath,
		"--certificate-identity", identity,
		"--certificate-oidc-issuer", "https://token.actions.githubusercontent.com",
		sumsPath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("signature check failed for %s checksums.txt (needs cosign v2.4.2 or newer); nothing was installed: %s",
			in.Version, strings.TrimSpace(stderr.String()))
	}
	fmt.Fprintf(in.Log, "signature OK (signed by %s release workflow, %s)\n", signerRepo, in.Version)
	return nil
}

func verifyChecksum(asset string, archive, sums []byte) error {
	want := ""
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) == 2 && f[1] == asset {
			want = f[0]
		}
	}
	if want == "" {
		return fmt.Errorf("checksums.txt has no entry for %s; nothing was installed", asset)
	}
	if have := sha256hex(archive); have != want {
		return fmt.Errorf("checksum mismatch for %s (expected %s, got %s); nothing was installed", asset, want, have)
	}
	return nil
}

func sha256hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// extract returns the regular file called name from a .tar.gz archive.
func extract(archive []byte, name string) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf("could not unpack: %w", err)
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("the archive does not contain %s", name)
		}
		if err != nil {
			return nil, fmt.Errorf("could not unpack: %w", err)
		}
		if h.Typeflag == tar.TypeReg && filepath.Base(h.Name) == name {
			body, err := io.ReadAll(io.LimitReader(tr, maxDownload+1))
			if err == nil && len(body) > maxDownload {
				err = fmt.Errorf("%s is larger than %d bytes", name, maxDownload)
			}
			return body, err
		}
	}
}

// CheckWritable fails with a clear message when exe's directory does not
// let treemand create the file it renames over exe.
func CheckWritable(exe string) error {
	dir := filepath.Dir(exe)
	f, err := os.CreateTemp(dir, ".treemand.*")
	if err != nil {
		return fmt.Errorf("%s is not writable, so %s cannot be replaced (run treemand update as a user who can write there, or reinstall with install.sh --dir): %w",
			dir, filepath.Base(exe), err)
	}
	name := f.Name()
	f.Close()
	return os.Remove(name)
}

// Replace writes bin next to exe under a temporary name, then renames it over
// exe with mode, so exe is never half-written, even while it runs.
func Replace(exe string, bin []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(exe), ".treemand.*")
	if err != nil {
		return fmt.Errorf("%w; nothing was installed", err)
	}
	tmp := f.Name()
	_, werr := f.Write(bin)
	cerr := f.Close()
	if err := errors.Join(werr, cerr, os.Chmod(tmp, mode)); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("writing %s: %w; nothing was installed", tmp, err)
	}
	if err := os.Rename(tmp, exe); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("replacing %s: %w; nothing was installed", exe, err)
	}
	return nil
}

// Managed explains how to update exe when a package manager installed it
// (Homebrew, or a Linux package in /usr/bin), or returns "" when treemand
// may replace exe itself. exe is the resolved path of the binary: Homebrew's
// bin/treemand is a symlink into its Cellar, so only the Cellar counts, never
// the whole prefix (an install.sh --system binary in /usr/local/bin shares
// Intel Homebrew's prefix). homebrewCellar is $HOMEBREW_CELLAR, for a Cellar
// not named Cellar.
func Managed(exe, homebrewCellar string) string {
	slashed := filepath.ToSlash(exe)
	switch {
	case strings.Contains(slashed, "/Cellar/"),
		homebrewCellar != "" && strings.HasPrefix(slashed, filepath.ToSlash(homebrewCellar)+"/"):
		return "Homebrew installed " + exe + "; update it with: brew upgrade treemand"
	case slashed == "/usr/bin/treemand":
		return "a system package installed " + exe + "; update it with your package manager (for example: sudo apt upgrade treemand, or sudo dnf upgrade treemand)"
	}
	return ""
}
