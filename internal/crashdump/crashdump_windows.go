//go:build windows

package crashdump

// Limit changes nothing on Windows and reports that crash dumps are not
// limited, because no mechanism exists there yet. The run states this and
// continues.
func Limit() (Protection, error) { return Protection{}, nil }
