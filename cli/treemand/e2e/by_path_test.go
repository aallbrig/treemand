package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// treeBelowRoot is a printed tree without its root line, which is the only
// line that names the CLI the way it was given.
func treeBelowRoot(out string) string {
	_, below, _ := strings.Cut(out, "\n")
	return below
}

// treemand /path/to/cli gives the tree treemand cli gives (#395): the help
// text names the program, not the path it was run from, so its usage and
// example rows that start with that name are read as the program's own.
func TestByPath_treeMatchesByName(t *testing.T) {
	onPath := []string{"PATH=" + fakeDir + string(os.PathListSeparator) + filepath.Dir(binPath) + string(os.PathListSeparator) + os.Getenv("PATH")}
	for name, path := range map[string]string{"fakebrew": filepath.Join(fakeDir, "fakebrew"), "treemand": binPath} {
		t.Run(name, func(t *testing.T) {
			byName := run(t, 30*time.Second, onPath, "--no-cache", "--commands-only", "--depth=1", name)
			byPath := run(t, 30*time.Second, onPath, "--no-cache", "--commands-only", "--depth=1", path)
			want, got := treeBelowRoot(byName.stdout), treeBelowRoot(byPath.stdout)
			if byName.exit != 0 || strings.TrimSpace(want) == "" {
				t.Fatalf("by name: exit %d, no commands\nstdout: %s\nstderr: %s", byName.exit, byName.stdout, byName.stderr)
			}
			if byPath.exit != 0 || got != want {
				t.Errorf("by path (exit %d) differs from by name\nby path:\n%s\nby name:\n%s", byPath.exit, got, want)
			}
		})
	}
}
