package main

import (
	"strings"
	"testing"
)

// The tests of this file belong to the change first-release-candidate,
// spec release-distribution.

// Scenarios of "Only a valid version tag starts a release" that concern
// the form of the tag.
func TestReleaseTag(t *testing.T) {
	for _, c := range []struct {
		tag, out string
	}{
		{"v0.1.0-rc.1", "version=0.1.0-rc.1\nprerelease=true\n"},
		{"v0.1.0", "version=0.1.0\nprerelease=false\n"},
		{"v1.20.300", "version=1.20.300\nprerelease=false\n"},
		{"v0.1.0-rc.10", "version=0.1.0-rc.10\nprerelease=true\n"},
		{"v1.0.0-alpha.beta.1", "version=1.0.0-alpha.beta.1\nprerelease=true\n"},
		{"v1.0.0-0a", "version=1.0.0-0a\nprerelease=true\n"},
	} {
		code, out, errOut := runTool(t.TempDir(), "release-tag", c.tag)
		if code != 0 || out != c.out || errOut != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", c.tag, code, out, errOut)
		}
	}
	for _, tag := range []string{
		"v0.1", "v01.2.3", "v0.1.0+build5", "v0.1.0-rc.1+build5", "0.1.0", "v0.01.0", "v0.1.00",
		"v0.1.0-rc.01", "v0.1.0-", "v0.1.0-rc..1", "v0.1.0-rc_1", "V0.1.0", "v0.1.0 ", "v0.1.0\n", "", "refs/tags/v0.1.0",
	} {
		code, out, errOut := runTool(t.TempDir(), "release-tag", tag)
		if code != 1 || out != "" || !strings.Contains(errOut, tagRule) {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", tag, code, out, errOut)
		}
	}
}

const preface = `# Changelog

All notable changes to bw-takeout are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

`

func changelogDir(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, ChangelogName, content)
	return dir
}

const wellFormed = preface + `## [Unreleased]

## [0.1.0-rc.2] - 2026-12-20

### Added

- A Windows archive.

## [0.1.0-rc.1] - 2026-12-12

The first release candidate.

### Added

- Backup of one or several accounts.
`

// Scenarios of "The changelog keeps one form".
func TestChangelogWellFormed(t *testing.T) {
	for name, content := range map[string]string{
		"well-formed":      wellFormed,
		"crlf":             strings.ReplaceAll(wellFormed, "\n", "\r\n"),
		"only unreleased":  preface + "## [Unreleased]\n",
		"unreleased entry": preface + "## [Unreleased]\n\n### Fixed\n\n- A fix.\n",
		"code block":       preface + "## [Unreleased]\n\n### Added\n\n- Run:\n\n```sh\n## not a heading\n- not an entry\n```\n",
		"release > pre":    preface + "## [Unreleased]\n\n## [0.1.0] - 2026-12-30\n\n### Added\n\n- x\n\n## [0.1.0-rc.10] - 2026-12-21\n\n### Added\n\n- x\n\n## [0.1.0-rc.2] - 2026-12-20\n\n### Added\n\n- x\n",
	} {
		code, out, errOut := runTool(changelogDir(t, content), "changelog")
		if code != 0 || out != "" || errOut != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", name, code, out, errOut)
		}
	}
}

func TestChangelogForms(t *testing.T) {
	for _, c := range []struct {
		name, content string
		want          []string
	}{
		{"unknown heading", preface + "## [Unreleased]\n\n### Misc\n\n- x\n", []string{`"Misc"`}},
		{"version twice", strings.Replace(wellFormed, "0.1.0-rc.2", "0.1.0-rc.1", 1), []string{"0.1.0-rc.1 appears twice"}},
		{"unreleased missing", strings.Replace(wellFormed, "## [Unreleased]\n\n", "", 1), []string{"first section must be ## [Unreleased]"}},
		{"unreleased not first", preface + "## [0.1.0] - 2026-12-12\n\n### Added\n\n- x\n\n## [Unreleased]\n", []string{"must be the first section"}},
		{"no section", preface, []string{"no section"}},
		{"date missing", preface + "## [Unreleased]\n\n## [0.1.0]\n\n### Added\n\n- x\n", []string{`"## [0.1.0]"`}},
		{"bad date", preface + "## [Unreleased]\n\n## [0.1.0] - 2026-13-01\n\n### Added\n\n- x\n", []string{`date "2026-13-01"`}},
		{"short date", preface + "## [Unreleased]\n\n## [0.1.0] - 2026-1-01\n\n### Added\n\n- x\n", []string{`date "2026-1-01"`}},
		{"version with v", preface + "## [Unreleased]\n\n## [v0.1.0] - 2026-12-12\n\n### Added\n\n- x\n", []string{`version "v0.1.0"`}},
		{"build metadata", preface + "## [Unreleased]\n\n## [0.1.0+b] - 2026-12-12\n\n### Added\n\n- x\n", []string{`version "0.1.0+b"`}},
		{"entry outside a heading", preface + "## [Unreleased]\n\n- x\n", []string{"entry outside"}},
		{"entry in the preface", "# Changelog\n\n- x\n\n## [Unreleased]\n", []string{"entry before"}},
		{"deeper heading", preface + "## [Unreleased]\n\n### Added\n\n#### Details\n", []string{`"#### Details"`}},
		{"empty version", preface + "## [Unreleased]\n\n## [0.1.0] - 2026-12-12\n\n", []string{"0.1.0 has no content"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out, _ := runTool(changelogDir(t, c.content), "changelog")
			if code != 1 {
				t.Fatalf("exit %d, stdout %q", code, out)
			}
			for _, w := range c.want {
				if !strings.Contains(out, w) {
					t.Errorf("output lacks %q\n%s", w, out)
				}
			}
		})
	}
}

// Scenario "Versions out of order": the message names the two versions.
func TestChangelogOutOfOrderNamesBothVersions(t *testing.T) {
	content := preface + "## [Unreleased]\n\n## [0.1.0-rc.1] - 2026-12-12\n\n### Added\n\n- x\n\n## [0.1.0-rc.2] - 2026-12-20\n\n### Added\n\n- y\n"
	code, out, _ := runTool(changelogDir(t, content), "changelog")
	if code != 1 || !strings.Contains(out, "0.1.0-rc.1 stands above 0.1.0-rc.2") {
		t.Errorf("exit %d, stdout %q", code, out)
	}
}

func TestChangelogMissing(t *testing.T) {
	code, _, errOut := runTool(t.TempDir(), "changelog")
	if code != 2 || errOut == "" {
		t.Errorf("exit %d, stderr %q", code, errOut)
	}
}

func TestCompareVersions(t *testing.T) {
	// Ascending, from the example of semantic versioning 2.0.0, item 11.
	order := []string{"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "1.0.0", "1.0.1", "1.1.0", "2.0.0", "10.0.0"}
	for i := range order {
		for j := range order {
			want := compareInts(i, j)
			if got := compareVersions(order[i], order[j]); got != want {
				t.Errorf("compare(%s, %s) = %d, want %d", order[i], order[j], got, want)
			}
		}
	}
}

// Scenarios of "The release text is the changelog section".
func TestReleaseNotes(t *testing.T) {
	dir := changelogDir(t, wellFormed)
	code, out, errOut := runTool(dir, "release-notes", "0.1.0-rc.1")
	if want := "The first release candidate.\n\n### Added\n\n- Backup of one or several accounts.\n"; code != 0 || out != want || errOut != "" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	code, out, _ = runTool(dir, "release-notes", "0.1.0-rc.2")
	if want := "### Added\n\n- A Windows archive.\n"; code != 0 || out != want {
		t.Errorf("rc.2: exit %d, stdout %q", code, out)
	}
}

func TestReleaseNotesSectionMissing(t *testing.T) {
	code, out, errOut := runTool(changelogDir(t, wellFormed), "release-notes", "0.1.0-rc.3")
	if code != 1 || out != "" || !strings.Contains(errOut, "no section for version 0.1.0-rc.3") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
}

func TestReleaseNotesSectionEmpty(t *testing.T) {
	content := preface + "## [Unreleased]\n\n## [0.1.0] - 2026-12-12\n\n\n"
	code, out, errOut := runTool(changelogDir(t, content), "release-notes", "0.1.0")
	if code != 1 || out != "" || !strings.Contains(errOut, "empty") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	// Unreleased is never a release text.
	code, _, _ = runTool(changelogDir(t, wellFormed), "release-notes", "Unreleased")
	if code != 2 {
		t.Errorf("Unreleased: exit %d", code)
	}
}

func TestReleaseNotesRefusesTheTag(t *testing.T) {
	code, out, errOut := runTool(changelogDir(t, wellFormed), "release-notes", "v0.1.0-rc.1")
	if code != 2 || out != "" || !strings.Contains(errOut, "without v") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
}

func TestUsageOfReleaseCommands(t *testing.T) {
	for _, args := range [][]string{{"release-tag"}, {"release-notes"}, {"release-tag", "v0.1.0", "x"}, {"changelog", "x"}} {
		code, _, errOut := runTool(t.TempDir(), args...)
		if code != 2 || !strings.Contains(errOut, "usage") {
			t.Errorf("args %v: exit %d, stderr %q", args, code, errOut)
		}
	}
}

// Review fix C3: a section that holds only entry headings has no content,
// so the form check and the release text refuse it.
func TestChangelogSectionWithOnlyHeadings(t *testing.T) {
	content := preface + "## [Unreleased]\n\n## [0.1.0-rc.1] - 2026-12-10\n\n### Added\n\n### Fixed\n"
	dir := changelogDir(t, content)
	if code, out, _ := runTool(dir, "changelog"); code != 1 || !strings.Contains(out, "0.1.0-rc.1 has no content") {
		t.Errorf("changelog: exit %d, stdout %q", code, out)
	}
	if code, out, errOut := runTool(dir, "release-notes", "0.1.0-rc.1"); code != 1 || out != "" || !strings.Contains(errOut, "empty") {
		t.Errorf("release-notes: exit %d, stdout %q, stderr %q", code, out, errOut)
	}
}
