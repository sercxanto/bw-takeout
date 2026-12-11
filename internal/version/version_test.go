package version_test

import (
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/version"
)

// TestIsRelease covers the scenarios of "Only a plain version is a release
// version" of the spec tool-version.
func TestIsRelease(t *testing.T) {
	for _, tc := range []struct {
		v    string
		want bool
	}{
		{"v0.1.0", true},
		{"v1.0.0", true},
		{"v10.20.30", true},
		{"v0.1.0-rc.1", false},
		{"v0.1.1-0.20261210213011-361ec08299f0", false},
		{"v0.1.0-rc.1.0.20261210213011-361ec08299f0", false},
		{"v0.1.0+dirty", false},
		{"v0.1.0+build5", false},
		{"(devel)", false},
		{"", false},
		{"v01.2.3", false},
		{"v1.02.3", false},
		{"v1.2.03", false},
		{"v1.2", false},
		{"0.1.0", false},
		{"v0.1.0\n", false},
		{" v0.1.0", false},
	} {
		if got := version.IsRelease(tc.v); got != tc.want {
			t.Errorf("IsRelease(%q) = %v, want %v", tc.v, got, tc.want)
		}
	}
}

func info(v string, settings ...string) *debug.BuildInfo {
	bi := &debug.BuildInfo{GoVersion: "go1.27.3", Main: debug.Module{Path: "github.com/sercxanto/bw-takeout", Version: v}}
	for i := 0; i+1 < len(settings); i += 2 {
		bi.Settings = append(bi.Settings, debug.BuildSetting{Key: settings[i], Value: settings[i+1]})
	}
	return bi
}

const rev = "02d25bca7983f1c2d3e4f5a6b7c8d9e0f1a2b3c4"

// TestLine covers the three forms of the commit part: clean, modified and
// none recorded.
func TestLine(t *testing.T) {
	platform := runtime.GOOS + "/" + runtime.GOARCH
	for _, tc := range []struct {
		name string
		info *debug.BuildInfo
		want string
	}{
		{"clean", info("v0.1.0-rc.1", "vcs.revision", rev, "vcs.modified", "false"), "bw-takeout v0.1.0-rc.1 (commit 02d25bca7983, go1.27.3, " + platform + ")"},
		{"modified", info("v0.1.0-rc.1.0.20261210213011-02d25bca7983+dirty", "vcs.revision", rev, "vcs.modified", "true"), "bw-takeout v0.1.0-rc.1.0.20261210213011-02d25bca7983+dirty (commit 02d25bca7983+dirty, go1.27.3, " + platform + ")"},
		{"none recorded", info("v0.1.0-rc.1"), "bw-takeout v0.1.0-rc.1 (commit unknown, go1.27.3, " + platform + ")"},
		{"short revision", info("v0.1.0", "vcs.revision", "abc"), "bw-takeout v0.1.0 (commit abc, go1.27.3, " + platform + ")"},
		{"development", info("", "vcs.revision", rev), "bw-takeout (devel) (commit 02d25bca7983, go1.27.3, " + platform + ")"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer version.Replace(tc.info)()
			if got := version.Line(); got != tc.want {
				t.Errorf("Line() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNoBuildInformation(t *testing.T) {
	defer version.Replace(nil)()
	if got := version.Tool(); got != version.Devel {
		t.Errorf("Tool() = %q", got)
	}
	if _, _, ok := version.Commit(); ok {
		t.Error("Commit() reports a revision")
	}
	want := "bw-takeout (devel) (commit unknown, " + runtime.Version() + ", " + runtime.GOOS + "/" + runtime.GOARCH + ")"
	if got := version.Line(); got != want {
		t.Errorf("Line() = %q, want %q", got, want)
	}
}

func TestTool(t *testing.T) {
	for _, v := range []string{"v0.1.0", "v0.1.0-rc.1", "(devel)"} {
		restore := version.Replace(info(v))
		if got := version.Tool(); got != v {
			t.Errorf("Tool() = %q, want %q", got, v)
		}
		restore()
	}
	restore := version.Replace(info(""))
	defer restore()
	if got := version.Tool(); got != version.Devel {
		t.Errorf("Tool() for an empty version = %q", got)
	}
}

func TestCommit(t *testing.T) {
	defer version.Replace(info("v0.1.0", "vcs.revision", rev, "vcs.modified", "true"))()
	r, modified, ok := version.Commit()
	if r != rev || !modified || !ok {
		t.Errorf("Commit() = %q, %v, %v", r, modified, ok)
	}
}

// TestRestore checks that the restore function brings back the reader of
// the binary.
func TestRestore(t *testing.T) {
	before := version.Line()
	version.Replace(info("v9.9.9"))()
	if got := version.Line(); got != before {
		t.Errorf("after restore %q, before %q", got, before)
	}
}
