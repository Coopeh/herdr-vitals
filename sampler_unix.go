//go:build !windows

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// tryLock takes f's lock, if no one has it. Go opens the file close-on-exec,
// so the lock is let go of on a restart.
func tryLock(f *os.File) bool {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil
}

// startSampler starts the sampler, writing to log, and lets it go.
func startSampler(self string, log *os.File) bool {
	// nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command -- self is os.Executable(), this program
	cmd := exec.Command(self, "sampler")
	cmd.Stdout, cmd.Stderr = log, log
	// Its own session, so it outlives whoever started it: herdr may end a
	// hook's process group once the hook returns.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if cmd.Start() != nil {
		return false
	}
	_ = cmd.Process.Release()
	return true
}

// restartSampler becomes the sampler again, as the program now at self. It
// only returns if it couldn't.
func restartSampler(self string) error {
	// nosemgrep: go.lang.security.audit.dangerous-syscall-exec.dangerous-syscall-exec -- self is os.Executable(), this program
	return syscall.Exec(self, []string{self, "sampler"}, os.Environ())
}
