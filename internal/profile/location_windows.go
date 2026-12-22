package profile

import (
	"errors"
	"os"
	"path/filepath"
)

// DefaultLocation returns the profile location: bw-takeout\profiles under
// %LocalAppData%, a state directory and not a cache.
func DefaultLocation() (string, error) {
	dir := os.Getenv("LocalAppData")
	if dir == "" || !filepath.IsAbs(dir) {
		return "", errors.New("profile location: %LocalAppData% is not an absolute path")
	}
	return filepath.Join(dir, "bw-takeout", "profiles"), nil
}
