package cmd

import (
	"bytes"
	"io"
	"testing"
)

func TestHeldWriter_keepsLinesUntilReleased(t *testing.T) {
	var out bytes.Buffer
	w := &heldWriter{out: &out}
	_, _ = io.WriteString(w, "before ")
	release := w.hold()
	_, _ = io.WriteString(w, "during ")
	if out.String() != "before " {
		t.Errorf("a held line was written: %q", out.String())
	}
	release()
	_, _ = io.WriteString(w, "after")
	if out.String() != "before during after" {
		t.Errorf("got %q", out.String())
	}
}
