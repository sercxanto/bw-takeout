package main

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The dev container has no YAML parser and the module has no YAML
// dependency, so these tests read the workflows under .github/workflows as
// plain text. They check the pins of every workflow and the permissions of
// release.yml, the only workflow with write rights. The remaining rules of
// the workflows rest on review. GitHub validates the files on the first run.

func readWorkflow(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile("../../../.github/workflows/" + name)
	if err != nil {
		t.Fatal(err)
	}
	// A Windows checkout may convert line endings.
	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// jobBlocks returns the text of each job under the top-level key jobs:, by
// its name, as the lines indented by more than two spaces below it.
func jobBlocks(text string) map[string]string {
	out := map[string]string{}
	in, name := false, ""
	var lines []string
	flush := func() {
		if name != "" {
			out[name] = strings.Join(lines, "\n") + "\n"
		}
		name, lines = "", nil
	}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		indent := len(line) - len(strings.TrimLeft(line, " "))
		switch {
		case trimmed == "" || strings.HasPrefix(trimmed, "#"):
			if name != "" {
				lines = append(lines, line)
			}
		case indent == 0:
			flush()
			in = trimmed == "jobs:"
		case in && indent == 2:
			flush()
			name = strings.TrimSuffix(trimmed, ":")
		case name != "":
			lines = append(lines, line)
		}
	}
	flush()
	return out
}

// jobPermissions returns the lines under "permissions:" of a job block,
// sorted, or nil when the job declares none.
func jobPermissions(block string) []string {
	var out []string
	lines := strings.Split(block, "\n")
	for i, line := range lines {
		if line != "    permissions:" {
			continue
		}
		for _, next := range lines[i+1:] {
			if !strings.HasPrefix(next, "      ") {
				break
			}
			out = append(out, strings.TrimSpace(next))
		}
	}
	slices.Sort(out)
	return out
}

// pinProblems returns one message for each line that uses an action and
// does not name a full commit with its version in a comment.
func pinProblems(text string) []string {
	pin := regexp.MustCompile(`uses: \S+@[0-9a-f]{40} # v\d+\.\d+\.\d+$`)
	var p []string
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "uses:") && !pin.MatchString(strings.TrimSpace(line)) {
			p = append(p, fmt.Sprintf("not pinned by full SHA with tag comment: %s", line))
		}
	}
	return p
}

func TestActionsPinnedByCommit(t *testing.T) {
	files, err := os.ReadDir("../../../.github/workflows")
	if err != nil {
		t.Fatal(err)
	}
	uses, release := 0, false
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".yml") {
			continue
		}
		release = release || f.Name() == "release.yml"
		text := readWorkflow(t, f.Name())
		uses += strings.Count(text, "uses:")
		for _, p := range pinProblems(text) {
			t.Errorf("%s: %s", f.Name(), p)
		}
	}
	if uses == 0 {
		t.Error("no workflow holds a uses line")
	}
	if !release {
		t.Error("release.yml is not among the workflows")
	}
}

// permissionProblems checks the rights of release.yml, the only workflow
// that can write: the file reads by default, check and build only read,
// publish holds exactly the rights for contents, attestations and the
// identity token, no secret is used and every action is pinned.
func permissionProblems(text string) []string {
	p := pinProblems(text)
	add := func(format string, args ...any) { p = append(p, fmt.Sprintf(format, args...)) }
	if !strings.Contains(text, "\npermissions:\n  contents: read\n\n") {
		add("the top-level permissions are not contents: read alone")
	}
	if strings.Contains(text, "secrets.") {
		add("the workflow uses a secret")
	}
	jobs := jobBlocks(text)
	if got := slices.Sorted(maps.Keys(jobs)); !slices.Equal(got, []string{"build", "check", "publish"}) {
		add("jobs %v, want check, build and publish", got)
	}
	for _, name := range []string{"check", "build"} {
		block := jobs[name]
		if got := jobPermissions(block); !slices.Equal(got, []string{"contents: read"}) {
			add("job %s declares the permissions %v, want contents: read only", name, got)
		}
		if strings.Contains(block, "write") {
			add("job %s writes", name)
		}
	}
	want := []string{"attestations: write", "contents: write", "id-token: write"}
	if got := jobPermissions(jobs["publish"]); !slices.Equal(got, want) {
		add("job publish declares the permissions %v, want %v", got, want)
	}
	return p
}

// Scenario "Permissions" of release-distribution. Each altered copy of
// release.yml holds a broader right, and the check finds it.
func TestPermissions(t *testing.T) {
	text := readWorkflow(t, "release.yml")
	for _, p := range permissionProblems(text) {
		t.Error(p)
	}
	firstPin := regexp.MustCompile(`@[0-9a-f]{40}`).FindString(text)
	for _, c := range []struct{ name, old, new string }{
		{"write in build", "  build:\n    name: build\n    needs: check\n    runs-on: ubuntu-24.04\n    timeout-minutes: 30\n    permissions:\n      contents: read\n",
			"  build:\n    name: build\n    needs: check\n    runs-on: ubuntu-24.04\n    timeout-minutes: 30\n    permissions:\n      contents: write\n"},
		{"more rights in publish", "      id-token: write\n", "      id-token: write\n      packages: write\n"},
		{"unpinned action", firstPin, "@main"},
		{"top-level write", "\npermissions:\n  contents: read\n\n", "\npermissions:\n  contents: write\n\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.old == "" || !strings.Contains(text, c.old) {
				t.Fatalf("release.yml lacks %q", c.old)
			}
			if p := permissionProblems(strings.Replace(text, c.old, c.new, 1)); len(p) == 0 {
				t.Error("no problem found")
			}
		})
	}
}
