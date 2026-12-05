package main

import (
	"errors"
	"os"
	"os/exec"
)

// execProgram runs the program at path with the environment env, on this
// terminal, and ends this process with its exit code: Windows can't become
// another program in place. It only returns if it couldn't start it.
func execProgram(path string, command, env []string) error {
	// nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command -- the popup's command from its installed plugin manifest (swapInto), as on unix
	cmd := exec.Command(path, command[1:]...)
	cmd.Env = env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		os.Exit(0)
	case errors.As(err, &exit):
		os.Exit(exit.ExitCode())
	}
	return err
}
