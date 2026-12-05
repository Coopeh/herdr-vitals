//go:build !windows

package main

import (
	"os"
	"syscall"
)

// pidAlive is whether a process is running: signal 0 only checks it can be
// signalled.
func pidAlive(pid int) bool {
	p, err := os.FindProcess(pid)
	return err == nil && p.Signal(syscall.Signal(0)) == nil
}
