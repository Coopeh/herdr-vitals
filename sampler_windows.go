package main

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// tryLock takes f's lock, if no one has it. Windows lets it go when the
// handle closes or the process ends.
func tryLock(f *os.File) bool {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
		0, 1, 0, new(windows.Overlapped)) == nil
}

// startSampler starts the sampler, writing to log, and lets it go: with no
// console, in a process group of its own, and out of the job the caller runs
// in where it may (a job that ends with its last command takes the sampler
// along, unless the job lets processes break away).
func startSampler(self string, log *os.File) bool {
	if inKillingJob() {
		return false
	}
	const detached = windows.CREATE_NEW_PROCESS_GROUP | windows.DETACHED_PROCESS | windows.CREATE_NO_WINDOW
	for _, flags := range []uint32{detached | windows.CREATE_BREAKAWAY_FROM_JOB, detached} {
		// nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command -- self is os.Executable(), this program
		cmd := exec.Command(self, "sampler")
		cmd.Stdout, cmd.Stderr = log, log
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags, HideWindow: true}
		if cmd.Start() == nil {
			_ = cmd.Process.Release()
			return true
		}
	}
	return false
}

// inKillingJob is whether this process runs in a job object that ends its
// processes when it closes, with no way to break away from it. herdr-core runs
// every command in one, so a sampler started from there would be killed as the
// command ends: better not to start it, and have history and alerts start it
// some other way. A process in no job makes the query fail, so it isn't one.
func inKillingJob() bool {
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	err := windows.QueryInformationJobObject(0, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)), nil)
	if err != nil {
		return false
	}
	flags := info.BasicLimitInformation.LimitFlags
	return flags&windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE != 0 &&
		flags&(windows.JOB_OBJECT_LIMIT_BREAKAWAY_OK|windows.JOB_OBJECT_LIMIT_SILENT_BREAKAWAY_OK) == 0
}

// restartSampler starts the program now at self as the sampler, for this one
// to end (a running program can't be replaced on Windows). It has let go of
// its lock by now, so the new one takes it.
func restartSampler(self string) error {
	log, err := openSamplerLog()
	if err != nil {
		return err
	}
	defer log.Close()
	if !startSampler(self, log) {
		return errors.New("couldn't start the sampler")
	}
	return nil
}
