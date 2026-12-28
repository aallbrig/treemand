//go:build !windows

package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type jsonFlag struct {
	Name string `json:"name"`
}

type jsonFull struct {
	Name     string      `json:"name"`
	Stub     bool        `json:"stub"`
	Flags    []jsonFlag  `json:"flags"`
	Children []*jsonFull `json:"children"`
}

// TestStream_theTUIOpensBeforeSlowSubcommandsAnswer is issue #68: with every
// subcommand taking 2s, an up-front crawl keeps the screen blank for at least
// 4s (two levels). The TUI must instead be usable as soon as the root is read
// and fill the rest in.
func TestStream_theTUIOpensBeforeSlowSubcommandsAnswer(t *testing.T) {
	envs, logPath, _ := cacheEnv(t)
	envs = append(envs, "FAKE_DELAY=2")
	start := time.Now()
	s := startWithEnv(t, envs, "-i", "fakeslow")
	s.waitFor("beta", 10*time.Second)
	if opened := time.Since(start); opened > 1500*time.Millisecond {
		t.Errorf("the TUI took %v to show the tree; it should not wait for subcommands", opened)
	}
	s.waitFor("discovering…", 2*time.Second) // background progress is shown
	s.waitFor("discovered", 15*time.Second)  // and finishes
	s.send("q")
	if code := s.exitCode(10 * time.Second); code != 0 {
		t.Fatalf("exit %d", code)
	}

	// Everything discovered in the background was cached: a non-interactive
	// run is complete and never touches the CLI.
	resetLog(t, logPath)
	res := run(t, 20*time.Second, envs, "--output=json", "fakeslow")
	if n := invocations(t, logPath); n != 0 {
		t.Errorf("the cached tree was incomplete: %d invocations on the next run", n)
	}
	assertComplete(t, res.stdout)
}

// TestStream_quittingMidCrawlStillGivesCompleteOutputLater: the partial tree
// saved by an interrupted session is finished on the next non-interactive run.
func TestStream_quittingMidCrawlStillGivesCompleteOutputLater(t *testing.T) {
	envs, logPath, _ := cacheEnv(t)
	s := startWithEnv(t, append(envs, "FAKE_DELAY=3"), "-i", "fakeslow")
	s.waitFor("beta", 10*time.Second)
	s.send("q") // long before the 3s subcommands answer
	if code := s.exitCode(10 * time.Second); code != 0 {
		t.Fatalf("exit %d", code)
	}
	resetLog(t, logPath)
	res := run(t, 30*time.Second, envs, "--output=json", "fakeslow")
	if invocations(t, logPath) == 0 {
		t.Errorf("the pending subcommands were never discovered")
	}
	assertComplete(t, res.stdout)
}

// openGate creates the file a fakestream command waits for.
func openGate(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestStream_theTreeGrowsWhileDiscoveryRuns is issue #420: discovering every
// command up front (two strategies), the TUI lists the root's commands and
// takes keys while one of them has not answered, and labels the partial tree
// once discovery finishes.
func TestStream_theTreeGrowsWhileDiscoveryRuns(t *testing.T) {
	gate := filepath.Join(t.TempDir(), "gate")
	s := startWithEnv(t, []string{"FAKE_GATE=" + gate}, "-i", "--no-cache", "--strategy=help,man", "fakestream")
	s.waitFor("waits", 10*time.Second)
	s.waitFor("discovering…", 2*time.Second)
	s.waitFor("Answer at once", 2*time.Second) // quick's own help is in
	s.waitFor("could not get help", 5*time.Second)
	s.stepDownUntil("fakestream waits", 4)
	if strings.Contains(s.screen(), "partial tree") {
		t.Errorf("the tree was called partial before discovery finished:\n%s", s.screen())
	}

	openGate(t, gate)
	s.waitFor("partial tree", 10*time.Second)
	s.waitFor("--late-flag", 5*time.Second) // the selection stayed on waits
	s.stepDownUntil("fakestream broken", 4)
	s.waitFor("Its help could not be read", 5*time.Second)
	s.send("q")
	if code := s.exitCode(10 * time.Second); code != 0 {
		t.Errorf("exit %d", code)
	}
}

// TestStream_theTUIOpensBeforeTheRootAnswers: a CLI whose own help is slow
// opens at once on its name, takes keys, and fills in when it answers.
func TestStream_theTUIOpensBeforeTheRootAnswers(t *testing.T) {
	gate := filepath.Join(t.TempDir(), "gate")
	s := startWithEnv(t, []string{"FAKE_ROOT_GATE=" + gate}, "-i", "--no-cache", "fakestream")
	s.waitFor("Discovering fakestream", 3*time.Second)
	s.send("?")
	s.waitFor("Key", 3*time.Second)
	s.send("?")
	openGate(t, gate)
	s.waitFor("quick", 10*time.Second)
	s.send("q")
	if code := s.exitCode(10 * time.Second); code != 0 {
		t.Errorf("exit %d", code)
	}
}

// TestStream_quittingDuringDiscoveryCachesNothing: a tree cut short by the
// user leaving must not pass for the CLI's tree on the next run.
func TestStream_quittingDuringDiscoveryCachesNothing(t *testing.T) {
	envs, _, _ := cacheEnv(t)
	gate := filepath.Join(t.TempDir(), "gate")
	envs = append(envs, "FAKE_GATE="+gate)
	s := startWithEnv(t, envs, "-i", "--strategy=help,man", "fakestream")
	s.waitFor("waits", 10*time.Second)
	s.send("q")
	if code := s.exitCode(5 * time.Second); code != 0 {
		t.Fatalf("exit %d", code)
	}
	openGate(t, gate)
	res := run(t, 30*time.Second, envs, "--output=json", "--strategy=help,man", "fakestream")
	mustContain(t, "stdout", res.stdout, "--late-flag")
}

func assertComplete(t *testing.T, out string) {
	t.Helper()
	var root jsonFull
	if err := jsonUnmarshal(out, &root); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if len(root.Children) != 2 {
		t.Fatalf("want alpha and beta, got %+v", root.Children)
	}
	for _, c := range root.Children {
		if c.Stub || len(c.Flags) == 0 {
			t.Errorf("%s is incomplete (stub=%v, %d flags)", c.Name, c.Stub, len(c.Flags))
		}
		if len(c.Children) != 1 || c.Children[0].Stub || len(c.Children[0].Flags) == 0 {
			t.Errorf("%s deep is missing or incomplete: %+v", c.Name, c.Children)
		}
	}
}
