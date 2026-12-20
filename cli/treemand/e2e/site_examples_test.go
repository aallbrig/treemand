package e2e

import (
	"flag"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

var updateExamples = flag.Bool("update-examples", false, "rewrite the site's example outputs (www/treemand/assets/examples) from the built binary")

// siteDir is the website's Hugo root, relative to this package.
const siteDir = "../../../www/treemand"

// siteExample is one command the docs show with its output.
type siteExample struct {
	id   string
	args []string
}

// TestSiteExamples runs every command the docs show with its output
// (www/treemand/data/examples.yaml) and checks the page's copy of the output
// (assets/examples/<id>.txt) is what the binary prints, so Getting started
// never shows output a reader would not see. -update-examples rewrites them.
func TestSiteExamples(t *testing.T) {
	// `treemand treemand` must find this build, not one installed on the host.
	path := "PATH=" + filepath.Dir(binPath) + string(os.PathListSeparator) + fakeDir + string(os.PathListSeparator) + os.Getenv("PATH")
	for _, ex := range loadSiteExamples(t) {
		t.Run(ex.id, func(t *testing.T) {
			res := run(t, 30*time.Second, []string{path, "NO_COLOR=1"}, ex.args...)
			if res.exit != 0 {
				t.Fatalf("treemand %s exited %d: %s", strings.Join(ex.args, " "), res.exit, res.stderr)
			}
			file := filepath.Join(siteDir, "assets", "examples", ex.id+".txt")
			if *updateExamples {
				writeFile(t, file, res.stdout)
				return
			}
			want, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("%v (run `task site:examples`)", err)
			}
			if string(want) != res.stdout {
				t.Errorf("%s is stale: run `task site:examples`\nbinary prints:\n%s\npage shows:\n%s", file, res.stdout, want)
			}
		})
	}
}

// loadSiteExamples reads data/examples.yaml, sorted by id.
func loadSiteExamples(t *testing.T) []siteExample {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(siteDir, "data", "examples.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var byID map[string]struct {
		Args []string `yaml:"args"`
	}
	if err := yaml.Unmarshal(raw, &byID); err != nil {
		t.Fatalf("data/examples.yaml: %v", err)
	}
	if len(byID) == 0 {
		t.Fatal("data/examples.yaml lists no examples")
	}
	out := make([]siteExample, 0, len(byID))
	for id, ex := range byID {
		out = append(out, siteExample{id: id, args: ex.Args})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
	return out
}

func writeFile(t *testing.T, file, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
