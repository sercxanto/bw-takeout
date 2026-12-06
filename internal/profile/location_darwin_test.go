package profile

import (
	"path/filepath"
	"testing"
)

func TestDefaultLocationOnMacOS(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	got, err := DefaultLocation()
	if want := filepath.Join(home, "Library", "Application Support", "bw-takeout", "profiles"); err != nil || got != want {
		t.Errorf("got %s, %v, want %s", got, err, want)
	}
	former, err := FormerLocation()
	if want := filepath.Join(home, "Library", "Caches", "bw-takeout", "profiles"); err != nil || former != want {
		t.Errorf("former location %s, %v, want %s", former, err, want)
	}
}
