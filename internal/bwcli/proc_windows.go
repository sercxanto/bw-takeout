//go:build windows

package bwcli

import "os/exec"

// ownProcessGroup leaves the default cancel, which kills the process.
// Killing a process tree on Windows is a non-goal; the official
// single-file bw has no intermediate process, and reading the pipes still
// ends after waitDelay.
func ownProcessGroup(cmd *exec.Cmd) {}
