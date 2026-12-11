package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// ChangelogName is the changelog in the repository root (design D6 of the
// change first-release-candidate).
const ChangelogName = "CHANGELOG.md"

// semverCore is a semantic version 2.0.0 without build metadata and
// without the leading v: major, minor and patch without leading zeros,
// and an optional pre-release part of dot-separated identifiers, where a
// numeric identifier has no leading zero.
const semverCore = `(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)` +
	`(?:-((?:0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)(?:\.(?:0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*))*))?`

var (
	versionPattern = regexp.MustCompile(`^` + semverCore + `$`)
	tagPattern     = regexp.MustCompile(`^v` + semverCore + `$`)
	// releaseHeading is "## [<version>] - <date>". The version and the
	// date are checked on their own, so that a message can name them.
	releaseHeading = regexp.MustCompile(`^## \[([^\]]*)\] - (.*)$`)
)

const unreleasedHeading = "## [Unreleased]"

// entryHeadings are the headings of Keep a Changelog that the spec allows.
var entryHeadings = []string{"Added", "Changed", "Deprecated", "Removed", "Fixed", "Security"}

const tagRule = "a release tag is v followed by a semantic version 2.0.0 without build metadata, such as v0.1.0 or v0.1.0-rc.1"

// releaseTag checks a tag and prints the version without the v and whether
// it is a pre-release, in the form of GITHUB_OUTPUT (design D4 and D6).
func releaseTag(tag string, stdout, stderr io.Writer) int {
	m := tagPattern.FindStringSubmatch(tag)
	if m == nil {
		fmt.Fprintf(stderr, "tag %q refused: %s\n", tag, tagRule)
		return 1
	}
	fmt.Fprintf(stdout, "version=%s\nprerelease=%t\n", strings.TrimPrefix(tag, "v"), m[4] != "")
	return 0
}

// section is one level-two section of the changelog.
type section struct {
	line    int
	version string // empty for Unreleased
	body    []string
}

// readChangelog reads the changelog in dir with line feeds only.
func readChangelog(dir string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(dir, ChangelogName))
	if err != nil {
		return nil, err
	}
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	var lines []string
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines, sc.Err()
}

// fenced reports for each line whether it lies in a fenced code block or
// is a fence, so that a heading inside a code block is not taken for one.
func fenced(lines []string) []bool {
	out := make([]bool, len(lines))
	in := false
	for i, l := range lines {
		if strings.HasPrefix(l, "```") {
			out[i] = true
			in = !in
			continue
		}
		out[i] = in
	}
	return out
}

// problems collects the messages of the changelog check.
type problems []string

func (p *problems) add(line int, format string, args ...any) {
	*p = append(*p, fmt.Sprintf("%s:%d: ", ChangelogName, line)+fmt.Sprintf(format, args...))
}

// parseChangelog splits the changelog into its sections and checks the
// form of the spec: Unreleased first, then one dated section per version
// in descending order, each version once, entries under the six headings.
func parseChangelog(lines []string) ([]section, problems) {
	var ps problems
	var sections []section
	code := fenced(lines)
	for i, l := range lines {
		n := i + 1
		if code[i] {
			if len(sections) > 0 {
				sections[len(sections)-1].body = append(sections[len(sections)-1].body, l)
			}
			continue
		}
		switch {
		case strings.HasPrefix(l, "## "):
			s := section{line: n}
			if l == unreleasedHeading {
				if len(sections) > 0 {
					ps.add(n, "%s must be the first section", unreleasedHeading)
				}
			} else if m := releaseHeading.FindStringSubmatch(l); m != nil {
				s.version = m[1]
				if !versionPattern.MatchString(m[1]) {
					ps.add(n, "version %q is not a semantic version 2.0.0 without v and without build metadata", m[1])
				}
				if _, err := time.Parse("2006-01-02", m[2]); err != nil || len(m[2]) != 10 {
					ps.add(n, "date %q of version %s is not a date YYYY-MM-DD", m[2], m[1])
				}
			} else {
				ps.add(n, "heading %q is neither %q nor \"## [<version>] - <YYYY-MM-DD>\"", l, unreleasedHeading)
				s.version = "?"
			}
			if len(sections) == 0 && l != unreleasedHeading {
				ps.add(n, "the first section must be %s", unreleasedHeading)
			}
			sections = append(sections, s)
		case len(sections) == 0:
			// The preface: a title and text, no entries.
			if strings.HasPrefix(l, "#") && !strings.HasPrefix(l, "# ") {
				ps.add(n, "heading %q before %s", l, unreleasedHeading)
			}
			if strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "* ") {
				ps.add(n, "entry before %s", unreleasedHeading)
			}
		default:
			sections[len(sections)-1].body = append(sections[len(sections)-1].body, l)
		}
	}
	if len(sections) == 0 {
		ps.add(len(lines), "no section %s", unreleasedHeading)
	}
	for _, s := range sections {
		checkBody(s, &ps)
	}
	checkOrder(sections, &ps)
	return sections, ps
}

// isContent reports whether a line of a section is content: neither empty
// nor one of the entry headings, so that a section of headings alone is
// empty (review fix C3).
func isContent(l string) bool {
	t := strings.TrimSpace(l)
	return t != "" && !strings.HasPrefix(t, "### ")
}

// checkBody checks that every entry stands under one of the six headings,
// and that a released version has content.
func checkBody(s section, ps *problems) {
	underHeading := false
	content := false
	code := fenced(s.body)
	for i, l := range s.body {
		n := s.line + 1 + i
		if isContent(l) {
			content = true
		}
		if code[i] {
			continue
		}
		switch {
		case strings.HasPrefix(l, "### "):
			name := strings.TrimPrefix(l, "### ")
			known := false
			for _, h := range entryHeadings {
				known = known || name == h
			}
			if !known {
				ps.add(n, "heading %q is not one of %s", name, strings.Join(entryHeadings, ", "))
			}
			underHeading = true
		case strings.HasPrefix(l, "#"):
			ps.add(n, "heading %q: a section holds only the headings %s", l, strings.Join(entryHeadings, ", "))
		case strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "* "):
			if !underHeading {
				ps.add(n, "entry outside of the headings %s", strings.Join(entryHeadings, ", "))
			}
		}
	}
	if s.version != "" && s.version != "?" && !content {
		ps.add(s.line, "version %s has no content", s.version)
	}
}

// checkOrder checks that each version appears once and that the versions
// descend.
func checkOrder(sections []section, ps *problems) {
	seen := map[string]int{}
	var prev *section
	for i := range sections {
		s := &sections[i]
		if s.version == "" || !versionPattern.MatchString(s.version) {
			continue
		}
		if first, ok := seen[s.version]; ok {
			ps.add(s.line, "version %s appears twice, first in line %d", s.version, first)
			continue
		}
		seen[s.version] = s.line
		if prev != nil && compareVersions(prev.version, s.version) < 0 {
			ps.add(s.line, "versions out of order: %s stands above %s", prev.version, s.version)
		}
		prev = s
	}
}

// compareVersions compares two versions that match versionPattern by the
// precedence of semantic versioning 2.0.0: -1, 0 or 1.
func compareVersions(a, b string) int {
	ma, mb := versionPattern.FindStringSubmatch(a), versionPattern.FindStringSubmatch(b)
	for i := 1; i <= 3; i++ {
		if c := compareNumbers(ma[i], mb[i]); c != 0 {
			return c
		}
	}
	pa, pb := ma[4], mb[4]
	switch {
	case pa == "" && pb == "":
		return 0
	case pa == "":
		return 1
	case pb == "":
		return -1
	}
	ia, ib := strings.Split(pa, "."), strings.Split(pb, ".")
	for i := 0; i < len(ia) && i < len(ib); i++ {
		if c := compareIdentifiers(ia[i], ib[i]); c != 0 {
			return c
		}
	}
	return compareInts(len(ia), len(ib))
}

func isNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// compareNumbers compares two numbers without leading zeros, of any
// length.
func compareNumbers(a, b string) int {
	if c := compareInts(len(a), len(b)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}

func compareIdentifiers(a, b string) int {
	na, nb := isNumeric(a), isNumeric(b)
	switch {
	case na && nb:
		return compareNumbers(a, b)
	case na:
		return -1
	case nb:
		return 1
	}
	return strings.Compare(a, b)
}

func compareInts(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// checkChangelog runs the form check of the spec on the changelog in dir.
func checkChangelog(dir string, stdout, stderr io.Writer) int {
	lines, err := readChangelog(dir)
	if err != nil {
		fmt.Fprintln(stderr, "changelog:", err)
		return 2
	}
	if _, ps := parseChangelog(lines); len(ps) > 0 {
		for _, p := range ps {
			fmt.Fprintln(stdout, p)
		}
		return 1
	}
	return 0
}

// releaseNotes prints the lines below the heading of one version up to the
// next section, without leading and trailing empty lines and with one line
// feed at the end. It fails for a missing or empty section and for a
// version given with its v.
func releaseNotes(dir, version string, stdout, stderr io.Writer) int {
	if !versionPattern.MatchString(version) {
		fmt.Fprintf(stderr, "version %q refused: give a semantic version 2.0.0 without v and without build metadata, such as 0.1.0-rc.1\n", version)
		return 2
	}
	lines, err := readChangelog(dir)
	if err != nil {
		fmt.Fprintln(stderr, "changelog:", err)
		return 2
	}
	sections, _ := parseChangelog(lines)
	for _, s := range sections {
		if s.version != version {
			continue
		}
		body := s.body
		for len(body) > 0 && strings.TrimSpace(body[0]) == "" {
			body = body[1:]
		}
		for len(body) > 0 && strings.TrimSpace(body[len(body)-1]) == "" {
			body = body[:len(body)-1]
		}
		if !slices.ContainsFunc(body, isContent) {
			fmt.Fprintf(stderr, "%s: the section of version %s is empty\n", ChangelogName, version)
			return 1
		}
		io.WriteString(stdout, strings.Join(body, "\n")+"\n")
		return 0
	}
	fmt.Fprintf(stderr, "%s: no section for version %s\n", ChangelogName, version)
	return 1
}
