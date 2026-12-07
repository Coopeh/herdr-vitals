//go:build !windows

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// noWindow: a program started here has no console window to hide.
func noWindow(*exec.Cmd) {}

// pidAlive is whether a process is running: signal 0 only checks it can be
// signalled.
func pidAlive(pid int) bool {
	p, err := os.FindProcess(pid)
	return err == nil && p.Signal(syscall.Signal(0)) == nil
}
