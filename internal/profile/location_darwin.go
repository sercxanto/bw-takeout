package profile

import (
	"fmt"
	"os"
	"path/filepath"
)

// DefaultLocation returns the profile location: bw-takeout/profiles under
// ~/Library/Application Support, the place of application data that is not a
// cache.
func DefaultLocation() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("profile location: %w", err)
	}
	return filepath.Join(home, "Library", "Application Support", "bw-takeout", "profiles"), nil
}
