//go:build !windows

package main

// dieTogether is only needed on Windows, the only place the shim is used.
func dieTogether() error { return nil }
