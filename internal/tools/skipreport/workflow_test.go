package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The dev container has no YAML parser and the module has no YAML
// dependency, so these tests read the workflows under .github/workflows as
// plain text. They check the structure that the pins, the matrix and the
// path filters rely on. They do not replace a YAML parser: GitHub validates
// the files on the first run.

func readWorkflow(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile("../../../.github/workflows/" + name)
	if err != nil {
		t.Fatal(err)
	}
	// A Windows checkout may convert line endings.
	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// checkCommon checks what every workflow that sets up tools with mise must
// hold and returns the number of its uses lines.
func checkCommon(t *testing.T, text string) int {
	t.Helper()
	n := checkStructure(t, text)
	checkMiseSetup(t, text)
	return n
}

// checkStructure checks what every workflow must hold, whether it sets up
// tools with mise or not, and returns the number of its uses lines.
func checkStructure(t *testing.T, text string) int {
	t.Helper()
	if strings.Contains(text, "\t") {
		t.Error("the file contains a tab")
	}
	prev := 0
	for i, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if indent%2 != 0 {
			t.Errorf("line %d: odd indentation %d", i+1, indent)
		}
		if indent > prev+2 {
			t.Errorf("line %d: indentation jumps from %d to %d", i+1, prev, indent)
		}
		prev = indent
	}

	pin := regexp.MustCompile(`uses: \S+@[0-9a-f]{40} # v\d+\.\d+\.\d+$`)
	n := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "uses:") {
			n++
			if !pin.MatchString(strings.TrimSpace(line)) {
				t.Errorf("not pinned by full SHA with tag comment: %s", line)
			}
		}
		if strings.Contains(line, "runs-on:") && !strings.Contains(line, "matrix.os") && !regexp.MustCompile(`-\d+\.\d+$`).MatchString(line) {
			t.Errorf("runner without versioned label: %s", line)
		}
	}
	for _, need := range []string{"permissions:\n  contents: read\n", "persist-credentials: false"} {
		if !strings.Contains(text, need) {
			t.Errorf("missing %q", need)
		}
	}
	if strings.Contains(text, "secrets.") || strings.Contains(text, "pull_request_target") {
		t.Error("the workflow names a secret or pull_request_target")
	}
	return n
}

// checkMiseSetup checks the setup of the tools in a workflow that uses
// mise-action.
func checkMiseSetup(t *testing.T, text string) {
	t.Helper()
	// The tools come from mise.toml and mise.lock, so setup-go has no place
	// here, and the cache of mise-action stays off, so that no run restores
	// a cache another run wrote.
	if strings.Contains(text, "actions/setup-go") {
		t.Error("the workflow sets up Go with setup-go instead of mise")
	}
	if !strings.Contains(text, "cache: false") {
		t.Error(`missing "cache: false" for mise-action`)
	}
	if !regexp.MustCompile(`(?m)^          version: \d{4}\.\d+\.\d+$`).MatchString(text) {
		t.Error("mise-action is not pinned to an exact mise version")
	}
	// Every tool is installed with --locked. A subset would leave the other
	// tools to the first mise run, which installs them without the lockfile.
	if !regexp.MustCompile(`(?m)^          install_args: --locked$`).MatchString(text) {
		t.Error("mise-action does not install every tool with --locked")
	}
}

// pathLists returns the path filter lists of the workflow, one per trigger
// that has one, as the lines under "paths:".
func pathLists(text string) []string {
	var out []string
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != "paths:" {
			continue
		}
		var list []string
		for _, next := range lines[i+1:] {
			trimmed := strings.TrimSpace(next)
			if !strings.HasPrefix(trimmed, "- ") {
				break
			}
			list = append(list, trimmed)
		}
		out = append(out, strings.Join(list, "\n"))
	}
	return out
}

func TestWorkflowStructure(t *testing.T) {
	ci := readWorkflow(t, "ci.yml")
	checks := readWorkflow(t, "checks.yml")
	uses := 0
	t.Run("ci.yml", func(t *testing.T) { uses += checkCommon(t, ci) })
	t.Run("checks.yml", func(t *testing.T) { uses += checkCommon(t, checks) })
	if uses != 4 {
		t.Errorf("%d uses lines in both workflows, want 4", uses)
	}

	m := regexp.MustCompile(`(?m)^        os: \[([^\]]*)\]$`).FindStringSubmatch(ci)
	if m == nil {
		t.Fatal("matrix line not found in ci.yml")
	}
	var got []string
	for _, s := range strings.Split(m[1], ",") {
		got = append(got, strings.TrimSpace(s))
	}
	want := []string{"ubuntu-24.04", "macos-26", "windows-2025"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("matrix runners %v, want %v", got, want)
	}

	// The race tests run on the Linux runner only, see the test strategy.
	if !regexp.MustCompile(`(?m)^      - name: Test with race detector\n        if: runner\.os == 'Linux'$`).MatchString(ci) {
		t.Error("race step in ci.yml is not limited to Linux")
	}

	t.Run("vaultwarden.yml", func(t *testing.T) { checkVaultwarden(t, readWorkflow(t, "vaultwarden.yml")) })
}

// checkVaultwarden checks the workflow of the Vaultwarden tests: it starts
// by hand only, holds the common checks, and runs the suite with the tools
// of mise.toml on the runner.
func checkVaultwarden(t *testing.T, text string) {
	t.Helper()
	if n := checkCommon(t, text); n != 2 {
		t.Errorf("%d uses lines, want the checkout and mise-action", n)
	}
	if got := triggers(text); strings.Join(got, " ") != "workflow_dispatch" {
		t.Errorf("triggers %v, want only workflow_dispatch", got)
	}
	for _, need := range []string{"mise run setup", "mise run vaultwarden", "timeout-minutes: 30"} {
		if !strings.Contains(text, need) {
			t.Errorf("missing %q", need)
		}
	}
	for _, never := range []string{"upload-artifact", "actions/cache", "docker build", "docker run"} {
		if strings.Contains(text, never) {
			t.Errorf("the workflow uses %s", never)
		}
	}
}

// triggers returns the events under the top-level key on:, as the keys
// indented by two spaces.
func triggers(text string) []string {
	var out []string
	in := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if indent == 0 {
			in = trimmed == "on:"
			continue
		}
		if in && indent == 2 {
			name, _, _ := strings.Cut(trimmed, ":")
			out = append(out, name)
		}
	}
	return out
}

// The test matrix runs on changes to Go code and its inputs. Both triggers
// use the same list, and the list names every input of the tests.
func TestTestPathsFilter(t *testing.T) {
	lists := pathLists(readWorkflow(t, "ci.yml"))
	if len(lists) != 2 {
		t.Fatalf("%d path lists in ci.yml, want one under push and one under pull_request", len(lists))
	}
	if lists[0] != lists[1] {
		t.Errorf("path lists differ:\n%s\n---\n%s", lists[0], lists[1])
	}
	for _, need := range []string{`- "**.go"`, "- go.mod", "- go.sum", "- mise.toml", "- mise.lock", "- .github/workflows/ci.yml", "- .github/expected-skips.txt"} {
		if !strings.Contains(lists[0]+"\n", need+"\n") {
			t.Errorf("path list lacks %s", need)
		}
	}
}

// The checks that cover every file, among them the key-material search,
// run on every change, so checks.yml has no path filter.
func TestChecksRunOnEveryChange(t *testing.T) {
	text := readWorkflow(t, "checks.yml")
	if lists := pathLists(text); len(lists) != 0 || strings.Contains(text, "paths-ignore") {
		t.Error("checks.yml filters by path")
	}
	// Formatting, vet (also with the Vaultwarden tag), module tidiness and the
	// key-material search are tasks of mise.toml, run through the lint task.
	// The lockfile check keeps mise.lock equal to mise.toml.
	for _, need := range []string{"mise run lint", "mise lock --check"} {
		if !strings.Contains(text, need) {
			t.Errorf("checks.yml lacks %q", need)
		}
	}
}

// With locked = true mise refuses to resolve a tool that mise.lock does not
// pin, and it does not rewrite the lockfile on its own. Without it, a changed
// version in mise.toml installs without a checksum and the lockfile check
// passes.
func TestMiseRefusesUnlockedTools(t *testing.T) {
	raw, err := os.ReadFile("../../../mise.toml")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^locked = true$`).MatchString(strings.ReplaceAll(string(raw), "\r\n", "\n")) {
		t.Error("mise.toml lacks locked = true under [settings]")
	}
}

// The lockfile check runs right after the tools are set up, before any task
// can change the lockfile.
func TestLockfileCheckComesFirst(t *testing.T) {
	text := readWorkflow(t, "checks.yml")
	lock := strings.Index(text, "run: mise lock --check")
	lint := strings.Index(text, "run: mise run lint")
	if lock < 0 || lint < 0 || lock > lint {
		t.Errorf("lockfile check at %d, lint at %d, want the check first", lock, lint)
	}
}

// The workflow of the dev container builds the image and runs its start
// script in it, because no other workflow does. It runs when the dev
// container or what its start script installs changes.
func TestDevcontainerWorkflow(t *testing.T) {
	text := readWorkflow(t, "devcontainer.yml")
	if n := checkStructure(t, text); n != 1 {
		t.Errorf("%d uses lines, want only the checkout", n)
	}
	got := triggers(text)
	if strings.Join(got, " ") != "push pull_request workflow_dispatch" {
		t.Errorf("triggers %v, want push, pull_request and workflow_dispatch", got)
	}
	lists := pathLists(text)
	if len(lists) != 2 || lists[0] != lists[1] {
		t.Fatalf("want one equal path list under push and pull_request, got %q", lists)
	}
	for _, need := range []string{"- .devcontainer/**", "- mise.toml", "- mise.lock", "- .github/workflows/devcontainer.yml"} {
		if !strings.Contains(lists[0]+"\n", need+"\n") {
			t.Errorf("path list lacks %s", need)
		}
	}
	// The old image came from the Go image and held an SSH client, which git
	// needs to push with the keys of the host agent. The slim Debian base
	// does not, so the workflow checks the programs a contributor uses.
	// python3 with its standard library: agent tools and scripts expect it,
	// and the package python3-minimal, which other packages pull in, has
	// no json module.
	for _, need := range []string{"docker build -t bw-takeout-dev .devcontainer", "bash .devcontainer/setup.sh", "timeout-minutes: 30", "ssh -V", "git --version", "python3 -c"} {
		if !strings.Contains(text, need) {
			t.Errorf("missing %q", need)
		}
	}
	for _, never := range []string{"upload-artifact", "actions/cache", "--privileged", "docker.sock"} {
		if strings.Contains(text, never) {
			t.Errorf("the workflow uses %s", never)
		}
	}
}

// mise runs the dependencies of a task in parallel. The task check runs
// lint, test and race one after the other, so that their output stays apart
// and the race run does not share the machine with the test run.
func TestCheckRunsInOrder(t *testing.T) {
	raw, err := os.ReadFile("../../../mise.toml")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	_, section, ok := strings.Cut(text, "[tasks.check]\n")
	if !ok {
		t.Fatal("mise.toml has no task check")
	}
	if strings.Contains(section, "depends") {
		t.Error("the task check lists dependencies, which mise runs in parallel")
	}
	want := `run = [{ task = "lint" }, { task = "test" }, { task = "race" }]`
	if !strings.Contains(section, want) {
		t.Errorf("the task check lacks %s", want)
	}
}
