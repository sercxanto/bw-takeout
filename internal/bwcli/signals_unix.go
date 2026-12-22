//go:build unix

package bwcli

import (
	"os"
	"syscall"
)

// interruptSignals are the signals the terminal sends to the foreground
// process group from the keyboard. The login holds them while bw runs, so
// that an interrupt cannot end the caller before it has restored the
// terminal state.
var interruptSignals = []os.Signal{os.Interrupt, syscall.SIGQUIT}
