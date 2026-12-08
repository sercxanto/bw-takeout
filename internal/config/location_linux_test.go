package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/config"
)

// The default location is below the user configuration directory (design
// D5). The scenario "Default location on Linux".
func TestDefaultPathOnLinux(t *testing.T) {
	base := t.TempDir()
	t.Setenv("HOME", base)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(base, "xdg"))
	got, err := config.DefaultPath()
	if err != nil || got != filepath.Join(base, "xdg", "bw-takeout", "config.toml") {
		t.Errorf("with XDG_CONFIG_HOME: %q, %v", got, err)
	}
	if err := os.Unsetenv("XDG_CONFIG_HOME"); err != nil {
		t.Fatal(err)
	}
	got, err = config.DefaultPath()
	if err != nil || got != filepath.Join(base, ".config", "bw-takeout", "config.toml") {
		t.Errorf("without XDG_CONFIG_HOME: %q, %v", got, err)
	}
}

// Without a configuration directory the error still names the file.
func TestDefaultPathUnknown(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "relative")
	_, err := config.DefaultPath()
	wantError(t, filepath.Join("bw-takeout", "config.toml"), err, "configuration directory")
}
