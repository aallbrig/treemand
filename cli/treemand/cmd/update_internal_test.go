package cmd

import (
	"path/filepath"
	"runtime"
	"testing"
)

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
