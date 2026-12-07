package main

import (
	"errors"
	"math"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// noWindow starts a console program without a window of its own flashing up.
func noWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW, HideWindow: true}
}

// readProcessEnv: Windows doesn't show another process's environment.
func readProcessEnv(pid int) (map[string]string, error) {
	return nil, errors.New("a process's environment can't be read on Windows")
}

// processExe is the program a process runs, by its full path.
func processExe(pid int) (string, error) {
	h, err := openProcess(pid)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return "", err
	}
	return windows.UTF16ToString(buf[:n]), nil
}

// openProcess opens a process to ask about it. A pid Windows can't have (from
// a damaged pid file) is refused rather than wrapped onto another process.
func openProcess(pid int) (windows.Handle, error) {
	if pid <= 0 || pid > math.MaxUint32 {
		return 0, errors.New("no such process")
	}
	return windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
}

// openFiles: what a process has open isn't listed on Windows.
func openFiles(pid int) []string { return nil }

// samplerUnit: on Windows the sampler starts as is, detached.
func samplerUnit(self, logPath string) *exec.Cmd { return nil }

// stillActive is the exit code GetExitCodeProcess gives a process that hasn't
// exited.
const stillActive = 259

// pidAlive is whether a process is running.
func pidAlive(pid int) bool {
	h, err := openProcess(pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	return windows.GetExitCodeProcess(h, &code) == nil && code == stillActive
}
