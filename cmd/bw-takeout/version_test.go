package main

import (
	"bytes"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/report"
	"github.com/sercxanto/bw-takeout/internal/version"
)

// Requirement "The version command" of the spec tool-version.

const testRevision = "02d25bca7983f1c2d3e4f5a6b7c8d9e0f1a2b3c4"

func buildInfo(v string, settings ...debug.BuildSetting) *debug.BuildInfo {
	return &debug.BuildInfo{GoVersion: "go1.27.3", Main: debug.Module{Path: "github.com/sercxanto/bw-takeout", Version: v}, Settings: settings}
}

// dispatchVersion runs --version in this process with the given build
// information.
func dispatchVersion(t *testing.T, info *debug.BuildInfo, args ...string) (int, string, string) {
	t.Helper()
	defer version.Replace(info)()
	var stdout, stderr bytes.Buffer
	code := dispatch(append([]string{"--version"}, args...), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestVersionOfTaggedBuild(t *testing.T) {
	code, stdout, stderr := dispatchVersion(t, buildInfo("v0.1.0-rc.1",
		debug.BuildSetting{Key: "vcs.revision", Value: testRevision},
		debug.BuildSetting{Key: "vcs.modified", Value: "false"}))
	want := "bw-takeout v0.1.0-rc.1 (commit 02d25bca7983, go1.27.3, " + runtime.GOOS + "/" + runtime.GOARCH + ")\n"
	if code != 0 || stdout != want || stderr != "" {
		t.Fatalf("status %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestVersionOfBuildWithoutCommit(t *testing.T) {
	code, stdout, _ := dispatchVersion(t, buildInfo("v0.1.0-rc.1"))
	if code != 0 || !strings.HasPrefix(stdout, "bw-takeout v0.1.0-rc.1 (commit unknown, ") {
		t.Fatalf("status %d, stdout %q", code, stdout)
	}
}

func TestVersionOfDevelopmentBuild(t *testing.T) {
	for _, info := range []*debug.BuildInfo{buildInfo(""), buildInfo("(devel)"), nil} {
		code, stdout, _ := dispatchVersion(t, info)
		if code != 0 || !strings.HasPrefix(stdout, "bw-takeout (devel) (commit ") {
			t.Fatalf("status %d, stdout %q", code, stdout)
		}
	}
}

func TestVersionWithFurtherArgument(t *testing.T) {
	for _, extra := range [][]string{{"verify"}, {"--version"}, {""}} {
		code, stdout, stderr := dispatchVersion(t, buildInfo("v0.1.0"), extra...)
		if code != exitUsage || stdout != "" || stderr != usage {
			t.Fatalf("%q: status %d, stdout %q, stderr %q", extra, code, stdout, stderr)
		}
	}
}

// TestVersionNeedsNothing runs the built binary with an empty program
// search path in an empty working directory and without a terminal. As in
// TestSystemWithoutBW, the empty search path is tested on Unix only.
func TestVersionNeedsNothing(t *testing.T) {
	env := []string{"PATH="}
	if runtime.GOOS == "windows" {
		env = nil
	}
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)
	o := runCommand(t, env, "--version")
	if o.code != 0 || o.stderr != "" || !strings.HasPrefix(o.stdout, "bw-takeout ") || strings.Count(o.stdout, "\n") != 1 {
		t.Fatal(o)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("working directory holds %v, %v", entries, err)
	}
}

// versionLines returns the version line of a report of the built binary
// and the note that follows it for a version that is not a release
// version. The binary of these tests is built from the working tree, so
// its version is a release version only in a clean checkout of a release
// tag.
func versionLines(t *testing.T, stdout string) string {
	t.Helper()
	_, rest, ok := strings.Cut(stdout, "\nVersion:     ")
	if !ok {
		t.Fatalf("no version line\n%s", stdout)
	}
	v, _, _ := strings.Cut(rest, "\n")
	lines := "Version:     " + v + "\n"
	if !version.IsRelease(v) {
		lines += "Note:        " + report.PreReleaseNote + "\n"
	}
	return lines
}
