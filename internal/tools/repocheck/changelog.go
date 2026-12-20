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
)

// ChangelogName is the changelog in the repository root.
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
	// bracketVersion matches the start of a section heading, "## [<text>]".
	bracketVersion = regexp.MustCompile(`^## \[([^\]]*)\]`)
)

const unreleasedHeading = "## [Unreleased]"

// entryHeadings are the headings of Keep a Changelog that the spec allows.
var entryHeadings = []string{"Added", "Changed", "Deprecated", "Removed", "Fixed", "Security"}

const tagRule = "a release tag is v followed by a semantic version 2.0.0 without build metadata, such as v0.1.0 or v0.1.0-rc.1"

// releaseTag checks a tag and prints the version without the v and whether
// it is a pre-release, in the form of GITHUB_OUTPUT.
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
	version string // the text between the brackets of the heading; empty for any other heading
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

// parseChangelog splits the changelog into its sections and makes two
// checks: ## [Unreleased] is the first section, and every entry stands
// under one of the six headings.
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
			if m := bracketVersion.FindStringSubmatch(l); m != nil {
				s.version = m[1]
			}
			if l == unreleasedHeading && len(sections) > 0 {
				ps.add(n, "%s must be the first section", unreleasedHeading)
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
	return sections, ps
}

// isContent reports whether a line of a section is content: neither empty
// nor one of the entry headings, so that a section that holds only entry
// headings has no release text.
func isContent(l string) bool {
	t := strings.TrimSpace(l)
	return t != "" && !strings.HasPrefix(t, "### ")
}

// checkBody checks that every entry stands under one of the six headings.
func checkBody(s section, ps *problems) {
	underHeading := false
	code := fenced(s.body)
	for i, l := range s.body {
		n := s.line + 1 + i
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
}

// checkChangelog runs the two checks on the changelog in dir.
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
