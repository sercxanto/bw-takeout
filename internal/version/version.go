// Package version names the version of the running program from the build
// information that Go records in the binary, and decides whether a version
// is a release version, so that every build that is not an exact release tag
// counts as test software. It uses the standard library only, so that every
// command may import it.
package version

import (
	"regexp"
	"runtime"
	"runtime/debug"
)

// Name is the name of the program in the version line and the manifest.
const Name = "bw-takeout"

// Devel is the version of a build that records no module version.
const Devel = "(devel)"

// commitLength is the number of characters of the commit in Line.
const commitLength = 12

// read returns the build information. Replace swaps it in tests.
var read = debug.ReadBuildInfo

// Replace makes the functions of this package read info instead of the
// build information of the binary, and returns a function that restores
// it. A nil info stands for a binary without build information. It is
// meant for tests, which must not run in parallel with a reader.
func Replace(info *debug.BuildInfo) (restore func()) {
	old := read
	read = func() (*debug.BuildInfo, bool) { return info, info != nil }
	return func() { read = old }
}

// Tool is the version of the program: the module version that the build
// recorded, such as v0.1.0-rc.1 or a pseudo-version, or "(devel)" when it
// recorded none.
func Tool() string {
	if info, ok := read(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return Devel
}

// Commit is the revision the build recorded and whether the tree was
// modified. ok is false when the build recorded no revision, as for a
// binary that go install built from the module cache.
func Commit() (rev string, modified, ok bool) {
	info, found := read()
	if !found {
		return "", false, false
	}
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	if rev == "" {
		return "", false, false
	}
	return rev, modified, true
}

// Line is the output of --version, for example
// "bw-takeout v0.1.0-rc.1 (commit 02d25bca7983, go1.27.3, linux/amd64)".
// The commit is shortened to 12 characters and followed by "+dirty" for a
// modified tree; a build without a revision shows "commit unknown".
func Line() string {
	commit := "unknown"
	if rev, modified, ok := Commit(); ok {
		if len(rev) > commitLength {
			rev = rev[:commitLength]
		}
		commit = rev
		if modified {
			commit += "+dirty"
		}
	}
	return Name + " " + Tool() + " (commit " + commit + ", " + goVersion() + ", " + runtime.GOOS + "/" + runtime.GOARCH + ")"
}

// goVersion is the Go version of the build, or of the runtime when the
// build information names none.
func goVersion() string {
	if info, ok := read(); ok && info.GoVersion != "" {
		return info.GoVersion
	}
	return runtime.Version()
}

// release is a version without a pre-release part, build metadata or
// leading zeros.
var release = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// IsRelease reports whether v is a release version: "v", then major, minor
// and patch, and nothing after them. A pre-release, a pseudo-version, a
// version with build metadata such as "+dirty", "(devel)" and an empty
// string are not.
func IsRelease(v string) bool { return release.MatchString(v) }
