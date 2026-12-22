//go:build windows

package bwcli

import "os"

// interruptSignals are the console events that end a process. The login
// holds them while bw runs, so that an interrupt cannot end the caller
// before it has restored the terminal state.
var interruptSignals = []os.Signal{os.Interrupt}
