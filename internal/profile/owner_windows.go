package profile

// checkOwned checks nothing on Windows, which has no POSIX owners; access
// control lists are not set for the profile (non-goal).
func checkOwned(string) error { return nil }
