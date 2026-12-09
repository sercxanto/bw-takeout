package config_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/config"
)

// withPath returns an account whose target is value, written as a TOML
// literal string, so that a backslash stands for itself.
func withPath(value string) string {
	return strings.Replace(home, `target = "backup"`, "target = '"+value+"'", 1)
}

// Requirement "Paths in the file are portable" (design D4).
func TestPathsInTheFile(t *testing.T) {
	dirs := testDirs(t)
	absolute := t.TempDir() + string(filepath.Separator) + "a" + string(filepath.Separator) + ".." + string(filepath.Separator) + "b"
	path := write(t, home)
	dir := filepath.Dir(path)
	// Neither the working directory nor the environment changes a path.
	t.Chdir(t.TempDir())
	t.Setenv("BW_TAKEOUT_TEST", filepath.Join(dir, "elsewhere"))

	cases := []struct{ name, value, want string }{
		{"home directory", "~/backup/home", filepath.Join(dirs.Home, "backup", "home")},
		{"home directory alone", "~", dirs.Home},
		{"relative path", "recipients", filepath.Join(dir, "recipients")},
		{"up from the directory of the file", "../up", filepath.Join(filepath.Dir(dir), "up")},
		{"documents directory", "xdg:documents/bw/home", filepath.Join(dirs.Documents, "bw", "home")},
		{"documents directory alone", "xdg:documents", dirs.Documents},
		{"downloads directory", "xdg:downloads/bw", filepath.Join(dirs.Downloads, "bw")},
		{"desktop directory", "xdg:desktop/bw", filepath.Join(dirs.Desktop, "bw")},
		{"environment variable not expanded", "$HOME/backup", filepath.Join(dir, "$HOME", "backup")},
		{"braced variable not expanded", "${BW_TAKEOUT_TEST}", filepath.Join(dir, "${BW_TAKEOUT_TEST}")},
		{"Windows variable not expanded", "%BW_TAKEOUT_TEST%", filepath.Join(dir, "%BW_TAKEOUT_TEST%")},
		{"tilde later in the path", "a/~/b", filepath.Join(dir, "a", "~", "b")},
		{"absolute path unchanged", absolute, absolute},
	}
	if runtime.GOOS == "windows" {
		cases = append(cases, struct{ name, value, want string }{"tilde with a backslash", `~\x`, filepath.Join(dirs.Home, "x")})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(withPath(c.value)), 0o600); err != nil {
				t.Fatal(err)
			}
			a, err := config.Load(path, "home", dirs)
			if err != nil {
				t.Fatal(err)
			}
			if a.Target != c.want {
				t.Errorf("target %q, want %q", a.Target, c.want)
			}
		})
	}
}

// The scenario "Unsupported prefixes".
func TestUnsupportedPrefixes(t *testing.T) {
	values := []string{"~bob/backup", "~backup", "xdg:music/backup", "xdg:documentsx", "xdg:", "xdg:/backup"}
	if runtime.GOOS != "windows" {
		// A backslash separates only on Windows.
		values = append(values, `~\x`, `xdg:documents\x`)
	}
	var cases []errorCase
	for _, value := range values {
		cases = append(cases, errorCase{name: value, content: withPath(value), parts: []string{"account.home.target", "prefix"}})
	}
	runErrorCases(t, cases)
}

// Every path key is resolved, bw too: a value without a separator names a
// file next to the configuration file, not one on the search path.
func TestBWNextToTheFile(t *testing.T) {
	a, path := mustLoad(t, home+`bw = "bw"`, "home")
	if want := filepath.Join(filepath.Dir(path), "bw"); a.BW != want {
		t.Errorf("bw %q, want %q", a.BW, want)
	}
}

// A relative path of the file itself refers to the working directory, and
// its directory is the base of the paths inside.
func TestRelativeFilePath(t *testing.T) {
	path := write(t, home)
	t.Chdir(filepath.Dir(path))
	a, err := config.Load("config.toml", "home", testDirs(t))
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if a.File != filepath.Join(dir, "config.toml") || a.Target != filepath.Join(dir, "backup") {
		t.Errorf("file %q, target %q, working directory %q", a.File, a.Target, dir)
	}
}

// A user directory that the platform does not give as an absolute path is
// an error, never a path relative to something else.
func TestUnknownUserDirectory(t *testing.T) {
	for _, value := range []string{"~/backup", "xdg:documents/backup", "xdg:downloads", "xdg:desktop"} {
		for _, dirs := range []config.Dirs{{}, {Home: "rel", Documents: "rel", Downloads: "rel", Desktop: "rel"}} {
			path := write(t, withPath(value))
			_, err := config.Load(path, "home", dirs)
			wantError(t, path, err, "account.home.target", "cannot be determined")
		}
	}
}
