package config_test

import (
	"path/filepath"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/config"
)

// Requirement "The configuration file has a default location": a file that
// does not exist or cannot be read is an error that names its path and the
// standalone command.
func TestMissingOrUnreadableFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "bw-takeout", "config.toml")
	_, err := config.Load(missing, "home", testDirs(t))
	wantError(t, missing, err, "does not exist", "bw-takeout backup-standalone")

	// A directory cannot be read as a file on any platform.
	unreadable := t.TempDir()
	_, err = config.Load(unreadable, "home", testDirs(t))
	wantError(t, unreadable, err, "cannot read", "bw-takeout backup-standalone")
}
