//go:build !windows

package main

import "syscall"

// execProgram becomes the program at path, in this process. It only returns
// if it couldn't.
func execProgram(path string, command, env []string) error {
	// nosemgrep: go.lang.security.audit.dangerous-syscall-exec.dangerous-syscall-exec -- the popup's command from its installed plugin manifest (swapInto), as before the split
	return syscall.Exec(path, command, env)
}
