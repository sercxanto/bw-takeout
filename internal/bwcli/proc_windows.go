//go:build windows

package bwcli

import "os/exec"

// ownProcessGroup leaves the default cancel, which kills the process.
// Killing a process tree on Windows is a non-goal, so after a timeout the
// Node process of an npm-installed bw may keep running; the official
// single-file bw has no intermediate process. Reading the pipes still ends
// after waitDelay.
func ownProcessGroup(cmd *exec.Cmd) {}
