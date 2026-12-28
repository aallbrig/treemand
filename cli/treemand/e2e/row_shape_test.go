//go:build !windows

package e2e

import (
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"
)

// At 80x24 a command with a few long flags keeps its description, and one
// without a description says so: every row has the same shape (#409).
func TestInteractive_treeRowsShareOneShape(t *testing.T) {
	s := startSized(t, &pty.Winsize{Rows: 24, Cols: 80}, darkBackground, nil, "-i", "--no-cache", "fakeshape")
	s.waitFor("move  ·  Move a", 15*time.Second)
	s.waitFor("[3 flags]", 15*time.Second)
	s.waitFor("plain  ·  no desc", 5*time.Second)
	if screen := s.screen(); strings.Contains(screen, "[--") {
		t.Errorf("a row lists its flags instead of counting them:\n%s", screen)
	}
}
