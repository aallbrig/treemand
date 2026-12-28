package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/aallbrig/treemand/cli/treemand/selfupdate"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update treemand to the latest release",
	Long: `Check treemand.dev for the latest release and, when it is newer, replace this
treemand with it in place.

The download is checked exactly as install.sh checks it: the archive must match
its SHA-256 in checksums.txt, and when cosign is on PATH, checksums.txt must carry
a Sigstore signature from treemand's release workflow at that tag. Nothing is
changed unless every check passes, and the binary is swapped in one rename.

A treemand installed by Homebrew or a system package is left alone: update prints
the package manager's command instead. --check only reports the versions.
TREEMAND_BASE_URL points at another release mirror, as it does for install.sh.`,
	Example: `  treemand update
  treemand update --check`,
	Args: noArgs,
	RunE: runUpdate,
}

func init() {
	updateCmd.Flags().Bool("check", false, "Only report the installed and latest versions")
}

// envOr returns the environment variable key, or def when it is unset.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func runUpdate(cmd *cobra.Command, _ []string) error {
	if runtime.GOOS == "windows" {
		return errUpdateOnWindows(executable())
	}
	if _, ok := selfupdate.Newer(Version, Version); !ok {
		return fmt.Errorf("this treemand is a development build (%s), not a release, so there is nothing to compare; install a release with: curl -fsSL https://treemand.dev/install.sh | sh", Version)
	}
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	src := selfupdate.Source{BaseURL: envOr("TREEMAND_BASE_URL", selfupdate.DefaultBaseURL), Client: &http.Client{Timeout: 5 * time.Minute}}
	latest, err := src.Latest(ctx)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "current  %s\nlatest   %s\n", Version, latest)
	if newer, _ := selfupdate.Newer(latest, Version); !newer {
		fmt.Fprintln(out, "treemand is up to date")
		return nil
	}
	exe, err := executable()
	if err != nil {
		return err
	}
	managed := selfupdate.Managed(exe, os.Getenv("HOMEBREW_CELLAR"))
	check, _ := cmd.Flags().GetBool("check")
	switch {
	case check && managed != "":
		fmt.Fprintln(out, managed)
		return nil
	case check:
		fmt.Fprintln(out, "a newer release is available; run treemand update to install it")
		return nil
	case managed != "":
		return errors.New(managed)
	}
	return installUpdate(ctx, cmd, src, latest, exe)
}

// errUpdateOnWindows names the installer command that replaces the treemand at
// exe: with --dir, because it may not be in the installer's default directory.
// It takes executable's results, err included.
func errUpdateOnWindows(exe string, err error) error {
	if err != nil {
		return err
	}
	dir := strings.ReplaceAll(filepath.Dir(exe), "'", "''")
	return fmt.Errorf("treemand update does not support Windows yet; to get the latest release, run this in PowerShell: & ([scriptblock]::Create((irm https://treemand.dev/install.ps1))) --dir '%s'", dir)
}

// installUpdate replaces exe with release tag from src.
func installUpdate(ctx context.Context, cmd *cobra.Command, src selfupdate.Source, tag, exe string) error {
	if err := selfupdate.CheckWritable(exe); err != nil {
		return err
	}
	in := selfupdate.Install{
		Source:  src,
		Version: tag,
		OS:      runtime.GOOS,
		Arch:    runtime.GOARCH,
		Cosign:  envOr("TREEMAND_COSIGN", "cosign"),
		ManPage: manPageFor(exe),
		Log:     cmd.OutOrStdout(),
		Warn:    cmd.ErrOrStderr(),
	}
	if err := in.Run(ctx, exe); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "updated %s to %s\n", exe, tag)
	return nil
}

// manPageFor is where install.sh put the man page for a binary at exe:
// beside /usr/local/bin for --system, else under XDG_DATA_HOME or ~/.local/share.
func manPageFor(exe string) string {
	if filepath.Dir(exe) == "/usr/local/bin" {
		return "/usr/local/share/man/man1/treemand.1"
	}
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "man", "man1", "treemand.1")
}

// executable is the resolved path of the running treemand, so that a symlink
// on PATH is followed to the file that is replaced (and a Homebrew symlink to
// its Cellar).
func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("could not find the running treemand: %w", err)
	}
	real, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return "", fmt.Errorf("could not resolve %s: %w", exe, err)
	}
	return real, nil
}
