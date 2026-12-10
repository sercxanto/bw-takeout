package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// DefaultPath returns the file that is read without the flag --config:
// bw-takeout/config.toml in the user configuration directory of the
// platform (design D5). On Windows that is %AppData%. An error is an
// *Error.
func DefaultPath() (string, error) {
	name := filepath.Join("bw-takeout", "config.toml")
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", &Error{File: name, Reason: fmt.Sprintf("cannot determine the user configuration directory: %v", err) + standalone}
	}
	return filepath.Join(dir, name), nil
}
