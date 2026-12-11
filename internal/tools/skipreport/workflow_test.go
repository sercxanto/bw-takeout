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

// releaseProblems checks the structure of release.yml that the requirement
// "The workflow holds no more rights than it needs" of the spec
// release-distribution relies on (design D4 of first-release-candidate).
func releaseProblems(text string) []string {
	var p []string
	add := func(format string, args ...any) { p = append(p, fmt.Sprintf(format, args...)) }
	if got := triggers(text); strings.Join(got, " ") != "push workflow_dispatch" {
		add("triggers %v, want push and workflow_dispatch", got)
	}
	if !strings.Contains(text, "on:\n  push:\n    tags: [\"v*\"]\n  workflow_dispatch:\n") {
		add("push does not trigger on the tags v* only")
	}
	if !strings.Contains(text, "\npermissions:\n  contents: read\n\n") {
		add("the top-level permissions are not contents: read alone")
	}
	if !strings.Contains(text, "cancel-in-progress: false") {
		add("a run can be cancelled halfway")
	}
	jobs := jobBlocks(text)
	if len(jobs) != 3 {
		add("jobs %v, want check, build and publish", slices.Sorted(maps.Keys(jobs)))
	}
	for _, name := range []string{"check", "build"} {
		block, ok := jobs[name]
		if !ok {
			add("no job %s", name)
			continue
		}
		if got := jobPermissions(block); strings.Join(got, " ") != "contents: read" {
			add("job %s declares the permissions %v, want contents: read only", name, got)
		}
		if strings.Contains(block, "write") || strings.Contains(block, "gh release create") || strings.Contains(block, "attest-build-provenance") {
			add("job %s writes or publishes", name)
		}
	}
	publish, ok := jobs["publish"]
	if !ok {
		add("no job publish")
		return p
	}
	want := []string{"attestations: write", "contents: write", "id-token: write"}
	if got := jobPermissions(publish); !slices.Equal(got, want) {
		add("job publish declares the permissions %v, want %v", got, want)
	}
	if !strings.Contains(publish, "\n    needs: [check, build]\n") {
		add("job publish does not need check and build")
	}
	if !strings.Contains(publish, "\n    if: github.event_name == 'push' && github.ref_type == 'tag'\n") {
		add("job publish does not run only for a pushed tag")
	}
	// The job with write rights runs no code of the repository and no tool
	// of mise.toml: it publishes the archives the build job made.
	for _, never := range []string{"actions/checkout", "mise", "go run", "go build"} {
		if strings.Contains(publish, never) {
			add("job publish uses %s", never)
		}
	}
	for _, need := range []string{"attest-build-provenance", "gh release create", "--verify-tag", "--notes-file", "SHA256SUMS", "GH_TOKEN: ${{ github.token }}"} {
		if !strings.Contains(publish, need) {
			add("job publish lacks %q", need)
		}
	}
	if !strings.Contains(jobs["build"], "\n    needs: check\n") {
		add("job build does not need check")
	}
	// Only the push of a tag is a release run; the checks of the tag and
	// of the binaries depend on it.
	const release = "\n    env:\n      RELEASE: ${{ github.event_name == 'push' && github.ref_type == 'tag' }}\n"
	for _, name := range []string{"check", "build"} {
		if !strings.Contains(jobs[name], release) {
			add("job %s does not define RELEASE as the push of a tag", name)
		}
	}
	for _, need := range []string{"fetch-depth: 0", "fetch-tags: true", "CGO_ENABLED=0", "-trimpath", "gzip -n", "vcs.modified=false"} {
		if !strings.Contains(jobs["build"], need) {
			add("job build lacks %q", need)
		}
	}
	for _, need := range []string{"release-tag", "release-notes", "merge-base --is-ancestor", "mise run lint", "mise run test"} {
		if !strings.Contains(jobs["check"], need) {
			add("job check lacks %q", need)
		}
	}
	// Inputs and the tag reach the shell only through environment
	// variables, never through an expression inside a run script.
	inRun := false
	for i, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "run: |") {
			inRun = true
			continue
		}
		if inRun && !strings.HasPrefix(line, "          ") && trimmed != "" {
			inRun = false
		}
		if (inRun || strings.HasPrefix(trimmed, "run: ")) && strings.Contains(line, "${{") {
			add("line %d: an expression inside a run script", i+1)
		}
	}
	return p
}

func TestReleaseWorkflow(t *testing.T) {
	text := readWorkflow(t, "release.yml")
	if n := checkCommon(t, text); n != 9 {
		t.Errorf("%d uses lines, want 9", n)
	}
	for _, p := range releaseProblems(text) {
		t.Error(p)
	}
}

// Each mutation of release.yml breaks one rule, and the check finds it.
func TestReleaseWorkflowMutations(t *testing.T) {
	text := readWorkflow(t, "release.yml")
	for _, c := range []struct{ name, old, new string }{
		{"write in build", "  build:\n    name: build\n    needs: check\n    runs-on: ubuntu-24.04\n    timeout-minutes: 30\n    permissions:\n      contents: read\n",
			"  build:\n    name: build\n    needs: check\n    runs-on: ubuntu-24.04\n    timeout-minutes: 30\n    permissions:\n      contents: write\n"},
		{"write in check", "  check:\n    name: check\n    runs-on: ubuntu-24.04\n    timeout-minutes: 30\n    permissions:\n      contents: read\n",
			"  check:\n    name: check\n    runs-on: ubuntu-24.04\n    timeout-minutes: 30\n    permissions:\n      contents: read\n      packages: write\n"},
		{"more rights in publish", "      id-token: write\n", "      id-token: write\n      packages: write\n"},
		{"publish without needs", "    needs: [check, build]\n", "    needs: [build]\n"},
		{"publish for any event", "    if: github.event_name == 'push' && github.ref_type == 'tag'\n", ""},
		{"top-level write", "\npermissions:\n  contents: read\n\n", "\npermissions:\n  contents: write\n\n"},
		{"branch trigger", "    tags: [\"v*\"]\n", "    tags: [\"v*\"]\n    branches: [main]\n"},
		{"pull request", "  workflow_dispatch:\n    inputs:", "  pull_request:\n  workflow_dispatch:\n    inputs:"},
		{"expression in a script", `mise exec -- go run ./internal/tools/repocheck release-tag "$tag"`, `mise exec -- go run ./internal/tools/repocheck release-tag "${{ inputs.version }}"`},
		{"release on any push", "RELEASE: ${{ github.event_name == 'push' && github.ref_type == 'tag' }}\n    outputs:", "RELEASE: ${{ github.event_name == 'push' }}\n    outputs:"},
		{"checkout in publish", "      - name: Fetch the archives\n", "      - name: Check out\n        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1\n\n      - name: Fetch the archives\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if !strings.Contains(text, c.old) {
				t.Fatalf("release.yml lacks %q", c.old)
			}
			if p := releaseProblems(strings.Replace(text, c.old, c.new, 1)); len(p) == 0 {
				t.Error("no problem found")
			}
		})
	}
}
