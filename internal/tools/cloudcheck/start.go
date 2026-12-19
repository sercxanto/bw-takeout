package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
)

// realStart runs a program in the console of this process. Its output is
// copied to stdout. An interactive program gets the standard input and the
// standard error of this process, so that its prompts reach the maintainer.
func realStart(exe string, args []string, stdout io.Writer, interactive bool) (int, error) {
	cmd := exec.Command(exe, args...)
	cmd.Stdout = stdout
	if interactive {
		cmd.Stdin = os.Stdin
		cmd.Stderr = os.Stderr
	}
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), nil
	}
	return 0, err
}
