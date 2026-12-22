// Package crashdump limits what a crash of the run, or of a bw process it
// starts, can write to disk. On Linux and macOS, Limit sets the soft and the
// hard core file size limit of the process to zero, which every child
// inherits. On Linux it also marks the process itself as not dumpable. On
// Windows it changes nothing. The hard limit is zero as well, because a soft
// limit alone would let bw, or a Node option, raise the limit again. See the
// specification backup-run.
package crashdump

import "errors"

// Protection tells what holds after Limit.
type Protection struct {
	// CoreLimit is true when the soft and the hard core file size limit
	// are zero.
	CoreLimit bool
	// NotDumpable is true when the process is marked as not dumpable.
	NotDumpable bool
}

// The errors carry no detail beyond what failed: the report does not need to
// tell them apart, and the cause is never in user data. A read-back that
// differs from the set value gives the same error as a failed set.
var (
	ErrCoreLimit = errors.New("core file size limit cannot be set to zero")
	ErrDumpable  = errors.New("process cannot be marked as not dumpable")
)
