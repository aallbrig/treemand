package cmd

import (
	"bytes"
	"io"
	"os"
	"sync"
)

// logs is where log lines go: stderr, except while the TUI owns the screen.
var logs = &heldWriter{out: os.Stderr}

// heldWriter passes writes to out, or keeps them while it is held.
type heldWriter struct {
	mu   sync.Mutex
	out  io.Writer
	held bool
	kept bytes.Buffer
}

// to sends later writes to out.
func (w *heldWriter) to(out io.Writer) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.out = out
}

// Write implements io.Writer.
func (w *heldWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.held {
		return w.kept.Write(p)
	}
	return w.out.Write(p)
}

// hold keeps what is written from now on until the returned func writes it out.
func (w *heldWriter) hold() (release func()) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.held = true
	return func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		w.held = false
		_, _ = w.kept.WriteTo(w.out)
	}
}
