package profile

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// lockOffsetHigh places the locked byte far beyond the end of the empty
// lock file. A lock of Windows also blocks reads of its range, and a
// range beyond the end of the file is never read.
const lockOffsetHigh = 0x40000000

// tryLock takes an exclusive lock on one byte of the open file with
// LockFileEx, without waiting. The lock belongs to the handle, so a second
// handle of the same file, in this process or another one, does not get
// it. The system releases it when the handle is closed or the process
// ends.
func tryLock(f *os.File) error {
	ol := windows.Overlapped{OffsetHigh: lockOffsetHigh}
	err := windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &ol)
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return errLocked
	}
	return err
}

// unlock releases the lock of tryLock. Closing the handle releases it as
// well.
func unlock(f *os.File) error {
	ol := windows.Overlapped{OffsetHigh: lockOffsetHigh}
	return windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, &ol)
}
