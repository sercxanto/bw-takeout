package profile

import (
	"path/filepath"
	"testing"
)

func TestDefaultLocationOnWindows(t *testing.T) {
	local := t.TempDir()
	t.Setenv("LocalAppData", local)
	got, err := DefaultLocation()
	if want := filepath.Join(local, "bw-takeout", "profiles"); err != nil || got != want {
		t.Errorf("got %s, %v, want %s", got, err, want)
	}
	// The former location is the same directory, and its leftovers are
	// listed once.
	former, err := FormerLocation()
	if err != nil || former != got {
		t.Errorf("former location %s, %v", former, err)
	}
}

func TestRelativeLocalAppDataOnWindows(t *testing.T) {
	t.Setenv("LocalAppData", `relative\dir`)
	if _, err := DefaultLocation(); err == nil {
		t.Error("relative LocalAppData accepted")
	}
}
