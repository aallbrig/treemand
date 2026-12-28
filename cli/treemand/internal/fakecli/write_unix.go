//go:build !windows

package fakecli

import "os"

// Write installs body, a shell script, as the command path.
func Write(path, body string) error {
	return os.WriteFile(path, []byte(Script(body)), 0o755) //nolint:gosec // a fake CLI must be executable
}

// File is the executable file behind the command path.
func File(path string) string { return path }

// Remove deletes a command Write installed.
func Remove(path string) error { return os.Remove(path) }
