package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/adrg/xdg"
)

// Dirs are the directories of the user that a path of the file can start
// with.
type Dirs struct {
	Home      string
	Documents string
	Downloads string
	Desktop   string
}

// SystemDirs returns the directories of the platform. On Linux the user
// directories come from the XDG_*_DIR variables and user-dirs.dirs, which
// is how the platform defines them, not an expansion of a value.
//
// Without a home directory all are unknown: the library would take / for
// it, so that xdg:documents would silently mean /Documents.
func SystemDirs() Dirs {
	home, err := os.UserHomeDir()
	if err != nil {
		return Dirs{}
	}
	return Dirs{
		Home:      home,
		Documents: xdg.UserDirs.Documents,
		Downloads: xdg.UserDirs.Download,
		Desktop:   xdg.UserDirs.Desktop,
	}
}

var (
	errEmptyPath = errors.New("empty path")
	errPrefix    = errors.New("unsupported prefix: only ~, xdg:documents, xdg:downloads and xdg:desktop, alone or before a path separator")
	errNoDir     = errors.New("the user directory of the prefix cannot be determined")
)

// resolve turns a path value of the file into the path the run uses
// (design D4): ~ and the three xdg: names stand for a directory of the
// user, an absolute path stays as it is, and any other path refers to dir,
// the directory of the file. No environment variable is expanded.
func resolve(value, dir string, dirs Dirs) (string, error) {
	switch {
	case value == "":
		return "", errEmptyPath
	case strings.HasPrefix(value, "~"):
		return below(dirs.Home, value[1:])
	case strings.HasPrefix(value, "xdg:"):
		name := value[len("xdg:"):]
		for _, u := range []struct{ name, dir string }{
			{"documents", dirs.Documents}, {"downloads", dirs.Downloads}, {"desktop", dirs.Desktop},
		} {
			if rest, ok := strings.CutPrefix(name, u.name); ok {
				return below(u.dir, rest)
			}
		}
		return "", errPrefix
	case filepath.IsAbs(value):
		return value, nil
	}
	return filepath.Join(dir, value), nil
}

// below returns base joined with rest, which follows a prefix and is empty
// or starts with a path separator.
func below(base, rest string) (string, error) {
	if rest != "" && !os.IsPathSeparator(rest[0]) {
		return "", errPrefix
	}
	// A relative base would make the path depend on something else.
	if !filepath.IsAbs(base) {
		return "", errNoDir
	}
	return filepath.Join(base, rest), nil
}
