//go:build unix

package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/config"
)

// Review fix 7.3 (C10): "a/link/../config.toml" is the file the system opens
// for it, not the one that removing ".." from the text would give. The
// paths inside refer to the directory of the file that was read.
func TestFileBehindALinkAndDotDot(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"a", "b", filepath.Join("b", "dir")} {
		if err := os.Mkdir(filepath.Join(root, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "b", "dir"), filepath.Join(root, "a", "link")); err != nil {
		t.Fatal(err)
	}
	// The wrong file, which the shortened text would name.
	for file, target := range map[string]string{filepath.Join("a", "config.toml"): "wrong", filepath.Join("b", "config.toml"): "right"} {
		content := withPath(target)
		if err := os.WriteFile(filepath.Join(root, file), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(root)
	for _, given := range []string{root + "/a/link/../config.toml", "a/link/../config.toml"} {
		a, err := config.Load(given, "home", testDirs(t))
		if err != nil {
			t.Fatal(err)
		}
		if a.File != filepath.Join(root, "b", "config.toml") || a.Target != filepath.Join(root, "b", "right") {
			t.Errorf("%s: file %q, target %q", given, a.File, a.Target)
		}
	}
}

// A file that is itself a link keeps its own directory: the paths refer to
// where the link is, not to where it points (design D4).
func TestLinkedFileKeepsItsDirectory(t *testing.T) {
	real := write(t, home)
	link := filepath.Join(t.TempDir(), "config.toml")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	a, err := config.Load(link, "home", testDirs(t))
	if err != nil {
		t.Fatal(err)
	}
	if a.File != link || a.Target != filepath.Join(filepath.Dir(link), "backup") {
		t.Errorf("file %q, target %q", a.File, a.Target)
	}
}

// Review fix 8.1 (second round, C1): in a working directory that was entered
// through a symbolic link, ".." leads to the parent of the directory the
// link names, not to the parent of the link.
func TestDotDotFromALinkedWorkingDirectory(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"home", "real", filepath.Join("real", "sub")} {
		if err := os.Mkdir(filepath.Join(root, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "real", "sub"), filepath.Join(root, "home", "link")); err != nil {
		t.Fatal(err)
	}
	write := func(file, target string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, file), []byte(withPath(target)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join("real", "config.toml"), "right")
	check := func() {
		t.Helper()
		a, err := config.Load("../config.toml", "home", testDirs(t))
		if err != nil {
			t.Fatal(err)
		}
		if a.File != filepath.Join(root, "real", "config.toml") || a.Target != filepath.Join(root, "real", "right") {
			t.Errorf("file %q, target %q", a.File, a.Target)
		}
	}
	t.Chdir(filepath.Join(root, "home", "link"))
	check()
	// With another file where the shortened text leads.
	write(filepath.Join("home", "config.toml"), "wrong")
	check()
	// A file that is itself a link keeps its own name and directory.
	write("elsewhere.toml", "right")
	if err := os.Remove(filepath.Join(root, "real", "config.toml")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "elsewhere.toml"), filepath.Join(root, "real", "config.toml")); err != nil {
		t.Fatal(err)
	}
	check()
}
