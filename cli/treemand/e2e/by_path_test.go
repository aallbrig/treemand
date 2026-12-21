package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// treePaths flattens a --output=json tree to its nodes' paths below the root,
// so a tree discovered by path and one discovered by name compare equal when
// only the root's own name differs.
func treePaths(t *testing.T, out string) []string {
	t.Helper()
	type node struct {
		Name     string `json:"name"`
		Children []node `json:"children"`
	}
	var root node
	if err := json.Unmarshal([]byte(out), &root); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	var paths []string
	var walk func(prefix string, n node)
	walk = func(prefix string, n node) {
		for _, c := range n.Children {
			p := strings.TrimPrefix(prefix+" "+c.Name, " ")
			paths = append(paths, p)
			walk(p, c)
		}
	}
	walk("", root)
	return paths
}

// treemand /path/to/cli gives the tree treemand cli gives (#395): the help
// text names the program, not the path it was run from, so its usage and
// example rows that start with that name are not children.
func TestByPath_treeMatchesByName(t *testing.T) {
	selfDir := filepath.Dir(binPath)
	onPath := []string{"PATH=" + fakeDir + string(os.PathListSeparator) + selfDir + string(os.PathListSeparator) + os.Getenv("PATH")}
	for _, tc := range []struct{ name, path string }{
		{"fakebrew", filepath.Join(fakeDir, "fakebrew")},
		{"treemand", binPath},
	} {
		t.Run(tc.name, func(t *testing.T) {
			byName := run(t, 30*time.Second, onPath, "--no-cache", "--output=json", "--depth=1", tc.name)
			byPath := run(t, 30*time.Second, onPath, "--no-cache", "--output=json", "--depth=1", tc.path)
			if byName.exit != 0 || byPath.exit != 0 {
				t.Fatalf("exit by name %d, by path %d\nstderr by name: %s\nstderr by path: %s", byName.exit, byPath.exit, byName.stderr, byPath.stderr)
			}
			want, got := treePaths(t, byName.stdout), treePaths(t, byPath.stdout)
			if len(want) == 0 {
				t.Fatalf("by name found no commands:\n%s", byName.stdout)
			}
			if !slices.Equal(got, want) {
				t.Errorf("tree by path differs from tree by name\nby path: %v\nby name: %v", got, want)
			}
			for _, p := range got {
				if strings.HasPrefix(p, tc.name) {
					t.Errorf("by path lists the CLI itself as a child: %q", p)
				}
			}
		})
	}
}
