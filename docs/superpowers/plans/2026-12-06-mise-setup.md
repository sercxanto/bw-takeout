# mise Setup Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `mise.toml` and `mise.lock` hold every tool version and the build, test and lint tasks, and the dev container, `ci.yml`, `checks.yml` and contributors on any system use them.

**Architecture:** mise pins Go, Node and age with checksums in `mise.lock`. The Dockerfile installs only a pinned mise binary (SHA-256 per architecture) and system packages; the build context stays `.devcontainer`. The tools come from the checkout at container start: `postCreateCommand` runs `mise install --locked` and `mise run setup` into a named volume. The workflows, including `vaultwarden.yml`, set up tools through a SHA-pinned `jdx/mise-action` on the runner and call the same tasks a contributor runs. This follows the pattern of the project rs-timelog. The shell logic of `checks.yml` moves into a small Go tool, so the tasks run on Windows without bash. `bw` and OpenSpec stay on `.devcontainer/package-lock.json` through `npm ci`.

**Tech Stack:** mise (version chosen in Task 2), Go 1.27.3, Node 24, age v1.3.2, GitHub Actions, Docker.

**Spec:** [docs/superpowers/specs/2026-12-06-mise-setup-design.md](../specs/2026-12-06-mise-setup-design.md)

## Global Constraints

- Branch `mise-setup`. Never commit to `main`. Commit messages and all repository content in English. End commit messages with the attribution line the session was given.
- Pins never loosen: actions by full commit SHA with a `# vX.Y.Z` comment, runners by versioned label, images by digest, tools by `mise.lock` checksums, npm packages by `.devcontainer/package-lock.json`.
- Go 1.27.3, Node 24 (current major of the Dockerfile), age v1.3.2 (library `filippo.io/age` v1.3.2 in `go.mod` stays separate), `@bitwarden/cli` 2026.11.1, `@fission-ai/openspec` 2.0.0. These values move; they are not changed.
- `mise.lock` holds entries for `linux-x64`, `linux-arm64`, `macos-arm64`, `windows-x64`. Lockfile revision 4 needs mise 2026.11.1 or later.
- Tasks call only `go`, `mise`, `npm` and `git` commands. No bash syntax in a task. A pipe is allowed, it works in `sh` and `cmd`.
- CI keeps: no secrets, no `pull_request_target`, `permissions: contents: read`, `persist-credentials: false`, no cache of any kind (`cache: false` on `mise-action`).
- `ci.yml` keeps its path filter. Add `mise.toml` and `mise.lock` to it; both path lists stay equal.
- The tools are not part of the image. They live in a named Docker volume for `MISE_DATA_DIR`, owned by `vscode`. Setup is idempotent and a second run without network changes nothing.
- `vaultwarden.yml` no longer builds the image. It runs `mise run setup` and `mise run vaultwarden` on the runner after `jdx/mise-action`.
- No change to product code, to `.github/expected-skips.txt` or to test content outside the workflow test.
- ADR status is `proposed`. Acceptance is a project decision.
- Do not claim Windows or macOS contributor setups were tried by hand. Only CI covers them.

## Review Focus

- A Go file that `gofmt` would change makes `mise run lint` fail, on every platform (Task 1).
- A file that holds key material fails the key search, and the excluded documentation files do not (Task 1).
- `mise.lock` out of date against `mise.toml` fails CI instead of installing something unpinned (Task 4).
- Container start without network after a first successful start still finds `go`, `node`, `age`, `bw` and `openspec`, and the failure with an empty volume and no network says what is missing (Task 3).
- A checkout with Windows line endings still passes the workflow test (Task 4, the test keeps its `\r\n` handling).

---

### Task 1: Repository checks as a Go tool

**Files:**
- Create: `internal/tools/repocheck/main.go`, `internal/tools/repocheck/main_test.go`
- Commit with it: `docs/superpowers/specs/2026-12-06-mise-setup-design.md`, `docs/superpowers/plans/2026-12-06-mise-setup.md`

**Interfaces:**
- Produces: `go run ./internal/tools/repocheck fmt` and `go run ./internal/tools/repocheck keys`, each run in the repository root, exit 0 when clean, 1 when it found something (and listed it on standard output), 2 on a usage or execution error. Package-internal: `func run(args []string, dir string, stdout, stderr io.Writer) int`.

- [ ] **Step 1: Write the failing tests** in `main_test.go` as table-style tests on temporary directories (`t.TempDir()`, `git init` inside for `keys`): `TestFmtCleanTree` (a formatted file, exit 0, no output), `TestFmtListsUnformattedFile` (a file `x.go` with `package x;func  F(){}` , exit 1, stdout names `x.go`), `TestKeysFindsKeyMaterial` (an untracked file holding a line built at run time from `"BEGIN " + "PRIVATE KEY"`, exit 1, stdout names the file), `TestKeysSkipsExcludedFiles` (the same content in `docs/development/testing.md` and `.github/workflows/checks.yml`, exit 0), `TestUsage` (no argument and an unknown argument give exit 2). Build the key strings by concatenation so the test file itself does not match the search.
- [ ] **Step 2: Run** `go test ./internal/tools/repocheck/` — expect FAIL, `run` undefined.
- [ ] **Step 3: Implement** `run`. `fmt` runs `gofmt -l .` in `dir` and fails on non-empty output. `keys` runs `git grep --untracked -I -E <the four patterns of checks.yml> -- . ':!docs/development/testing.md' ':!.github/workflows/checks.yml'` through `os/exec` without a shell, treats git's exit 1 as "nothing found" and prints the message `Key material found in the repository.` on a match. Keep the four patterns in the source as concatenated pieces, so that the search does not find this file; the file is excluded as well if that is simpler (then add its path to the exclusion list and to the tests).
- [ ] **Step 4: Run** `go test ./internal/tools/repocheck/ && go vet ./... && gofmt -l .` — expect PASS and no output. Then `go run ./internal/tools/repocheck keys` in the repository — expect exit 0.
- [ ] **Step 5: Commit** `git add internal/tools/repocheck docs/superpowers && git commit -m "Add repocheck for formatting and key material"`.

### Task 2: mise.toml, tasks and lockfile

**Files:**
- Create: `mise.toml`, `mise.lock`
- Modify: `.gitignore` only if `mise` writes local files that must not be committed

**Interfaces:**
- Consumes: Task 1 commands.
- Produces: tasks `setup`, `build`, `fmt`, `vet`, `lint`, `test`, `race`, `vaultwarden`, `check`; tools `go`, `node`, `age`; a `[env]` path entry `.devcontainer/node_modules/.bin` so `bw` and `openspec` resolve after `setup`; a `[settings]` pin of the minimum mise version (`min_version`).

- [ ] **Step 1: Install mise** for the current user outside the repository, from a release asset of the version chosen here. Look up the newest release first (v2026.12.3 was the newest seen on 2026-12-06), verify the checksum or signature published with the release, and record the version and where you took it from in the commit message. Run `mise --version`.
- [ ] **Step 2: Write `mise.toml`.** Tools: `go` from `go.mod` through `idiomatic_version_file_enable_tools = ["go"]`, `node = "24"` pinned to the exact patch the lock resolves, `age = "1.3.2"`. Tasks as follows, each with a one-line `description`:
  - `setup`: `npm ci --no-audit --no-fund --prefix .devcontainer`
  - `build`: `go build -o .local/bin/bw-takeout ./cmd/bw-takeout`
  - `fmt`: `go run ./internal/tools/repocheck fmt`
  - `vet`: `go vet ./...` and `go vet -tags vaultwarden ./...`
  - `lint`: depends on `fmt`, `vet`, runs `go mod tidy -diff` and `go run ./internal/tools/repocheck keys`
  - `test`: `go test -count=1 -json ./... | go run ./internal/tools/skipreport`
  - `race`: `go test -count=1 -race ./...` with `CGO_ENABLED=1`
  - `vaultwarden`: `go test -count=1 -tags vaultwarden -v ./internal/e2e/`
  - `check`: depends on `lint`, `test`, `race`
- [ ] **Step 3: Check whether mise reads Go 1.27.3 from `go.mod`.** Run `mise install` and `mise exec -- go version`; expect `go1.27.3`. If mise does not resolve the exact patch, write `go = "1.27.3"` in `mise.toml` instead and add to Task 4 a step in `checks.yml` that fails when `go.mod` and `mise.toml` differ. Record which case applied.
- [ ] **Step 4: Create the lockfile** with `mise lock --platform linux-x64,linux-arm64,macos-arm64,windows-x64`. Expect `mise.lock` with a checksum for every tool and platform. Inspect it: no entry may lack a checksum. If one does, do not commit it; report which tool and platform and stop for a decision.
- [ ] **Step 5: Run** `mise run setup && mise run check` — expect PASS. Run `mise run lint` once with a deliberately unformatted file added, expect FAIL, then remove the file.
- [ ] **Step 6: Commit** `git add mise.toml mise.lock && git commit -m "Add mise with pinned tools, lockfile and tasks"`.

### Task 3: Dev container with mise at container start

**Files:**
- Modify: `.devcontainer/Dockerfile`, `.devcontainer/devcontainer.json`
- Create: `.devcontainer/setup.sh`
- Unchanged: `.devcontainer/package.json`, `.devcontainer/package-lock.json` and `.devcontainer/.dockerignore`. The build context stays `.devcontainer`.

**Interfaces:**
- Consumes: `mise.toml`, `mise.lock` from the checkout, the `setup` task from Task 2.
- Produces: a container where `go`, `node`, `npm`, `age`, `age-keygen`, `bw` and `openspec` are on `PATH` after `postCreateCommand` finished, with tools kept in the named volume `bw-takeout-tools`.

- [ ] **Step 1: Rewrite the Dockerfile.** Base: a slim Debian 12 image pinned by digest (resolve the digest of the current `debian:bookworm-slim` and keep the `@sha256:` form, Dependabot keeps updating it). Install `git`, `ca-certificates`, `curl`, `tar`, `xz-utils`, `bash`, which the old Go image carried or the tests and recovery commands use. Install the mise binary from a release asset of the version from Task 2, verified by a SHA-256 per architecture written in the Dockerfile (`amd64` and `arm64`), with `mise --version` as last check. Keep `useradd vscode`, `ENV OPENSPEC_TELEMETRY=0`. Set `MISE_DATA_DIR=/var/cache/bw-takeout-tools/mise`, create `/var/cache/bw-takeout-tools` owned by `vscode`, and put `${MISE_DATA_DIR}/shims` and `/workspaces/bw-takeout/.devcontainer/node_modules/.bin` on `PATH` through `ENV`. Do not `COPY` project files.
- [ ] **Step 2: Write `.devcontainer/setup.sh`** (bash, `set -euo pipefail`): `mise trust` for the repository's `mise.toml`, `mise install --locked`, `mise run setup`, then `go version && node --version && age --version && bw --version && openspec --version`. If `mise install` fails, print one line that says the tools are missing and that network access is needed for the first start, and exit non-zero.
- [ ] **Step 3: Change `devcontainer.json`:** add `"mounts"` with `source=bw-takeout-tools,target=/var/cache/bw-takeout-tools,type=volume`, `"postCreateCommand": "bash .devcontainer/setup.sh"`, `"waitFor": "postCreateCommand"`, and `remoteEnv.PATH` with the shims directory in front so extension processes find the tools. Keep name, hostname and remote user.
- [ ] **Step 4: Build and check.** Run `docker build -t bw-takeout-dev .devcontainer` — expect success and `mise --version`. Start a container from it with the volume and the checkout mounted as in the dev container, run `bash .devcontainer/setup.sh` — expect the five version lines and Go 1.27.3. Run it a second time with `--network none` — expect the same lines and no download. Run it with an empty volume and `--network none` — expect the clear failure message and a non-zero exit.
- [ ] **Step 5: Run the suite** in that container: `mise run check` — expect PASS.
- [ ] **Step 6: Commit** `git add .devcontainer && git commit -m "Install tools through mise at dev container start"`.

### Task 4: Workflows and the workflow test

**Files:**
- Modify: `.github/workflows/ci.yml`, `.github/workflows/checks.yml`, `.github/workflows/vaultwarden.yml`, `internal/tools/skipreport/workflow_test.go`

**Interfaces:**
- Consumes: tasks from Task 2.

- [ ] **Step 1: Update the test first.** In `workflow_test.go`: the expected number of `uses` lines in all three workflows becomes 6 (checkout and `jdx/mise-action` in each) and the Vaultwarden check expects 2 instead of 1; `checkCommon` requires `cache: false` when the text contains `jdx/mise-action@` as it did for `setup-go`, and no workflow may contain `actions/setup-go` any more; `checkVaultwarden` expects the pinned checkout and `jdx/mise-action` (two `uses` lines, none for `setup-go`), `mise run setup`, `mise run vaultwarden`, `timeout-minutes: 30`, only the `workflow_dispatch` trigger, and no `docker build`; the `checks.yml` needs become `mise run lint` and the lock check from Step 3; `TestTestPathsFilter` also requires `- mise.toml` and `- mise.lock`. Run `go test ./internal/tools/skipreport/` — expect FAIL.
- [ ] **Step 2: Change `ci.yml`.** Replace `setup-go` and the age install by `jdx/mise-action`, pinned by the full SHA of its newest release with a `# vX.Y.Z` comment (resolve it with `git ls-remote https://github.com/jdx/mise-action 'refs/tags/<tag>' 'refs/tags/<tag>^{}'`, taking the peeled entry), with the pinned mise `version`, `cache: false`, `install_args: --locked`, and no `experimental` mode. Steps: show versions, `mise run vet`, `mise run test`, and on Linux only `mise run race` (the step keeps its name `Test with race detector` and `if: runner.os == 'Linux'`). Add `mise.toml` and `mise.lock` to both path lists.
- [ ] **Step 3: Change `checks.yml`.** Same tool setup; steps: `mise run lint`, and a lock check: `mise lock --platform ... ` followed by `git diff --exit-code mise.lock`, or mise's own offline lock check if the pinned version has one (look it up in the release notes and use it if present). If Task 2 chose the explicit Go pin, add the comparison of `go.mod` and `mise.toml` here.
- [ ] **Step 4: Change `vaultwarden.yml`:** replace the image build and `docker run` by `jdx/mise-action` (same pins as `ci.yml`), `mise run setup` and `mise run vaultwarden`, with `HOME`, `GOCACHE` and `GOMODCACHE` left at the runner defaults. Update the header comment: the suite now runs with the same pinned tools as the dev container, on Linux amd64, not in the image. Keep the trigger, the 30-minute limit and the no-secrets, no-cache rules.
- [ ] **Step 5: Run** `go test ./internal/tools/skipreport/ && mise run check` — expect PASS. Then edit `mise.toml` to a different `age` version without updating the lock and run the lock check from Step 3 — expect FAIL; revert.
- [ ] **Step 6: Commit** `git add .github internal/tools/skipreport && git commit -m "Set up CI through mise"`.

### Task 5: Documentation and ADR

**Files:**
- Modify: `docs/development/getting-started.md`, `docs/development/integrations.md`, `docs/development/testing.md` (only the sections that name the commands or the Dockerfile pins), `docs/README.md` (navigator entries for the ADR and for `docs/superpowers/`), `CONTRIBUTING.md` and `AGENTS.md` (the rule below)
- Create: `docs/decisions/0009-mise.md`, entry in `docs/decisions/README.md`

- [ ] **Step 1: ADR 0009**, status `proposed`: context (versions in five places, three platforms, contributors outside the container), decision (mise holds tool versions, checksums and tasks, `npm ci` stays for `bw` and OpenSpec), alternatives (A and B from the design, npm backend of mise, no tool manager), consequences (hand-maintained versions because Dependabot does not read `mise.toml`, a pinned mise version to keep current, lockfile platforms to extend).
- [ ] **Step 2: Update the pages.** `getting-started.md`: a section "Setup outside the dev container" (`mise install`, `mise run setup`, `mise run check`) and `mise run` names beside the plain commands; keep the plain commands for readers who inspect what a task does. `integrations.md`: replace the age pin sentence "keep these two equal", the Go and age rows of the CI pin table and the Dockerfile description by the `mise.toml` and `mise.lock` pins, add the mise version pin and how to update it (`mise lock`, review the lock diff, rebuild the image), and say that Dependabot does not cover it. `CONTRIBUTING.md`: one sentence naming `mise run check`, and one sentence that OpenSpec changes are for user-facing behavior and that infrastructure changes such as tooling and CI use a design and a plan under `docs/superpowers/` with no OpenSpec change; the same rule in one sentence in `AGENTS.md`. `integrations.md` also states that `vaultwarden.yml` no longer runs in the dev container image and that the tools of the dev container are installed at first start into a volume, so the first start needs network access. Verify every command you document by running it.
- [ ] **Step 3: Run** `mise run check` — expect PASS (the docs are part of the key search). Check links with `git grep -n "](.*\.md" docs/development/getting-started.md docs/decisions/0009-mise.md` and open each target path.
- [ ] **Step 4: Commit** `git add docs CONTRIBUTING.md && git commit -m "Document mise and propose ADR 0009"`.

### Task 6: Evidence on the branch

- [ ] **Step 1:** Push the branch (`git push -u origin mise-setup`) and open a pull request with the description required by CONTRIBUTING.md: the change, its impact, the tests run, the CI run, and the remaining gaps (Windows and macOS contributor setups covered by CI only; Dependabot blind to `mise.toml`).
- [ ] **Step 2:** Wait for `CI` and `Checks` on the pull request — expect all green on `ubuntu-24.04`, `macos-26`, `windows-2025`. On a failure, read the log, fix the cause in the owning task's files and push; do not skip a platform.
- [ ] **Step 3:** Start `Vaultwarden` by hand on the branch (`gh workflow run vaultwarden.yml --ref mise-setup`) and wait — expect green. Record the run links in `docs/development/testing.md` in the section style of earlier runs and in the pull request, and commit that with `Record the CI runs of the mise setup`.
- [ ] **Step 4:** Fresh checkout test: clone the branch into an empty directory on this machine without the dev container's `go`, node and age on the `PATH` if practical, run `mise install && mise run setup && mise run check`, and record the result honestly, including what could not be tried.
- [ ] **Step 5:** Report to the user with the pull request link. Do not merge.
