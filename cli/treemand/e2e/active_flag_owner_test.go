//go:build !windows

package e2e

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

var (
	sgrSeq = regexp.MustCompile(`\x1b\[[0-9;]*m`)            // colour: dropped
	csiSeq = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`) // cursor moves: end a line
)

// Adding commit's --all marks it on commit's row only (#400): diff declares
// its own --all too, and its row carries no active mark.
func TestInteractive_activeFlagMarkedOnOwnerOnly(t *testing.T) {
	s := startInteractive(t, "-i", "--no-cache", "fakesibling")
	s.waitFor("diff", 15*time.Second)
	s.stepDownUntil("fakesibling commit", 12)
	s.waitFor("stage every change", 10*time.Second) // its flags are discovered

	s.send("f")
	s.waitFor("Add Flag", 5*time.Second)
	time.Sleep(200 * time.Millisecond)
	s.send("\r")                        // commit's first flag: --all
	s.waitFor("✓ --all", 5*time.Second) // the picker marks it added

	mark := len(s.screen())
	s.send("\x1b") // close the picker: the tree redraws with the mark
	s.waitFor("✓--all", 5*time.Second)
	time.Sleep(300 * time.Millisecond)

	after := csiSeq.ReplaceAllString(sgrSeq.ReplaceAllString(s.screen()[mark:], ""), "\n")
	for _, line := range strings.FieldsFunc(after, func(r rune) bool { return r == '\n' || r == '\r' }) {
		if strings.Contains(line, "diff") && strings.Contains(line, "✓") {
			t.Fatalf("diff's row carries the active mark: %q\noutput after closing the picker:\n%s", line, after)
		}
	}
	if !strings.Contains(after, "commit") {
		t.Fatalf("commit's row was not redrawn; output after closing the picker:\n%s", after)
	}
}
