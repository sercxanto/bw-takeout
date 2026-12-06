//go:build !darwin && !windows

package profile

import (
	"path/filepath"
	"testing"
)

func TestDefaultLocationOnLinux(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", "")
	got, err := DefaultLocation()
	if want := filepath.Join(home, ".local", "state", "bw-takeout", "profiles"); err != nil || got != want {
		t.Errorf("got %s, %v, want %s", got, err, want)
	}
}

func TestStateDirectoryGivenOnLinux(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	got, err := DefaultLocation()
	if want := filepath.Join(state, "bw-takeout", "profiles"); err != nil || got != want {
		t.Errorf("got %s, %v, want %s", got, err, want)
	}
}

func TestRelativeStateDirectoryIsIgnoredOnLinux(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", "relative/state")
	got, err := DefaultLocation()
	if want := filepath.Join(home, ".local", "state", "bw-takeout", "profiles"); err != nil || got != want {
		t.Errorf("got %s, %v, want %s", got, err, want)
	}
}

func TestDefaultStoreUsesTheStateDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	p, err := (&Store{}).Open(testServer)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Release()
	if filepath.Dir(p.Path) != filepath.Join(home, ".local", "state", "bw-takeout", "profiles") {
		t.Errorf("profile at %s", p.Path)
	}
	former, err := FormerLocation()
	if err != nil || former != filepath.Join(home, ".cache", "bw-takeout", "profiles") {
		t.Errorf("former location %s, %v", former, err)
	}
}
