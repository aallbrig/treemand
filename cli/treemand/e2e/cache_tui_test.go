//go:build !windows

package e2e

import (
	"encoding/json"
	"testing"
	"time"
)

func TestCache_commandsExpandedInTheTUIAreRemembered(t *testing.T) {
	envs, logPath, _ := cacheEnv(t)
	// A stub threshold of 2 leaves fakecache's three commands as stubs.
	s := startWithEnv(t, envs, "-i", "--stub-threshold=2", "fakecache")
	s.waitFor("fakecache alpha", 10*time.Second) // the TUI opens on alpha and discovers it
	s.waitFor("only for alpha", 10*time.Second)
	s.stepDownUntil("fakecache beta", 3) // landing on a stub discovers it
	s.waitFor("expanded: beta", 10*time.Second)
	s.send("q")
	if code := s.exitCode(10 * time.Second); code != 0 {
		t.Fatalf("treemand -i exited %d", code)
	}

	resetLog(t, logPath)
	res := run(t, 20*time.Second, envs, "--output=json", "--stub-threshold=2", "fakecache")
	if n := invocations(t, logPath); n != 0 {
		t.Errorf("the second run touched the CLI %d times", n)
	}
	tree := jsonTree(t, res.stdout)
	for _, name := range []string{"alpha", "beta"} {
		if n := child(t, tree, name); n.Stub || len(n.Children) == 0 {
			t.Errorf("%s, discovered in the TUI, came back from the cache as a stub: %+v", name, n)
		}
	}
	if gamma := child(t, tree, "gamma"); !gamma.Stub {
		t.Errorf("gamma was never selected but is no longer a stub")
	}
}

type jsonNode struct {
	Name     string      `json:"name"`
	Stub     bool        `json:"stub"`
	Children []*jsonNode `json:"children"`
}

func child(t *testing.T, root *jsonNode, name string) *jsonNode {
	t.Helper()
	for _, c := range root.Children {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no child %q in %+v", name, root.Children)
	return nil
}

func jsonTree(t *testing.T, out string) *jsonNode {
	t.Helper()
	var n jsonNode
	if err := json.Unmarshal([]byte(out), &n); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	return &n
}

func jsonUnmarshal(s string, v any) error { return json.Unmarshal([]byte(s), v) }
