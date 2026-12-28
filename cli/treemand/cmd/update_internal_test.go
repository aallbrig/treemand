package cmd

import (
	"errors"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// On Windows update prints an installer command that can be pasted as it is,
// for the directory this treemand is in.
func TestErrUpdateOnWindows(t *testing.T) {
	dir := filepath.Join("C", "it's here")
	got := errUpdateOnWindows(filepath.Join(dir, "treemand.exe"), nil).Error()
	want := "& ([scriptblock]::Create((irm https://treemand.dev/install.ps1))) --dir '" + strings.ReplaceAll(dir, "'", "''") + "'"
	if !strings.HasSuffix(got, want) {
		t.Errorf("message = %q, want it to end with %q", got, want)
	}
	lost := errors.New("no path")
	if err := errUpdateOnWindows("", lost); !errors.Is(err, lost) {
		t.Errorf("err = %v, want %v", err, lost)
	}
}

// update refreshes the man page where install.sh put it.
func TestManPageFor(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("treemand update does not support Windows yet (#685)")
	}
	if got := manPageFor("/usr/local/bin/treemand"); got != "/usr/local/share/man/man1/treemand.1" {
		t.Errorf("--system install: %q", got)
	}
	t.Setenv("XDG_DATA_HOME", "/data")
	if got := manPageFor("/home/me/.local/bin/treemand"); got != filepath.Join("/data", "man", "man1", "treemand.1") {
		t.Errorf("XDG_DATA_HOME: %q", got)
	}
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", "/home/me")
	if got := manPageFor("/home/me/bin/treemand"); got != filepath.Join("/home/me", ".local", "share", "man", "man1", "treemand.1") {
		t.Errorf("default: %q", got)
	}
}
