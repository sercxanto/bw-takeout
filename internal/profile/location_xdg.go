//go:build !darwin && !windows

package profile

import (
	"fmt"
	"os"
	"path/filepath"
)

// DefaultLocation returns the profile location: bw-takeout/profiles under
// XDG_STATE_HOME when it is an absolute path, and under ~/.local/state
// otherwise, as the XDG Base Directory Specification asks. A relative
// XDG_STATE_HOME is ignored. The place is a state directory and not the cache
// directory, which a cache cleaner may empty at any time.
func DefaultLocation() (string, error) {
	if dir := os.Getenv("XDG_STATE_HOME"); dir != "" && filepath.IsAbs(dir) {
		return filepath.Join(dir, "bw-takeout", "profiles"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("profile location: %w", err)
	}
	return filepath.Join(home, ".local", "state", "bw-takeout", "profiles"), nil
}
