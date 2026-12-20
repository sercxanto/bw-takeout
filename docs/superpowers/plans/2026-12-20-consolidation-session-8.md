# Consolidation Session 8: Comments and Test File Names Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Carry out decision D4: every reference in a Go file to a change, a design decision or a review finding becomes the reason in one sentence or goes, and the test files named after changes or reviews get names after behavior.

**Architecture:** Comments, three test failure messages and file names only. A throwaway declaration dump, taken on `main` before the first edit and again after each task, proves that no declaration, no build constraint and no line of code changed apart from the three messages. The work is cut by package, so that each task ends with a clean reference search for its directories and a green test run.

**Tech Stack:** Go 1.27 (`go/parser`, `go/printer` for the throwaway dump), `git grep -E`, `gofmt`, `mise run check`, `go vet -tags vaultwarden ./...`.

**Spec:** [2026-12-20-consolidation-design.md](../specs/2026-12-20-consolidation-design.md), decision D4, session 8.

## Global Constraints

- Repository content in English. Commit messages end with the co-author line of the session's attribution reminder.
- Infrastructure plan: no OpenSpec change, no line in `CHANGELOG.md`, no change under `openspec/specs/`, `docs/user/` or `docs/decisions/`.
- No behavior change. The only non-comment edits are the three test messages of Task 1 Step 4 and the file moves of the table "Renames". Test function names stay, because `docs/development/testing.md` and the code reviewer cite them.
- A comment states its reason itself and cites no change name, design ID, review date, review fix number or finding ID ([CONTRIBUTING](../../../CONTRIBUTING.md)). A pointer to a design stays only where the reason does not fit in about three comment lines, and then it is a path with the decision's ID: `(openspec/changes/archive/2026-11-18-capture-collection/design.md, D11)`. Expect at most about ten such pointers in the whole tree.
- Links to `docs/research/` notes, ADRs (`ADR 0006`), `docs/superpowers/specs/` designs, the Bitwarden sources and dated research ("the live probe of 14 November 2026") are evidence and stay.
- A file comment that only names the change its tests came from (`// The tests of this file belong to the change hybrid-age-recipients.`) becomes `// The tests of this file belong to the spec <capability>.` with the capability under `openspec/specs/` whose scenarios the tests cover, or goes when no spec fits.
- Do not touch `openspec/changes/archive/`, `docs/research/` or any plan other than this one.
- Doc comments stay valid for `gofmt` and `go doc`: a doc comment still starts with the name it documents.

## Review Focus

- A rewritten comment states a reason that the cited decision does not give, so a later reader trusts a wrong rationale, most likely on security comments in `internal/bwcli`, `internal/run` and `internal/crashdump`. Each task's rewrite rule makes the implementer read the cited decision first; the reviewer of a task samples five rewrites against their designs.
- A deleted citation was the only statement of why an odd-looking line exists (an extra status query, a wipe, a limit), so the next cleanup removes the line. The rule keeps or writes the reason whenever the code alone does not show it.
- A moved test loses its build constraint or lands in a file with another one (`//go:build unix`, `vaultwarden && linux`), so it silently stops running on a platform. The declaration dump records the constraint of each declaration, and Task 8 runs `go vet -tags vaultwarden ./...` and `GOOS=windows go vet ./...`.
- A comment edit reflows a doc comment so that `go doc` shows it under another name, or breaks a `//go:build` or `//nolint` line. The dump catches changed build lines; `gofmt -l` and `go vet` run after every task.
- Docs or tools cite a renamed test file by path (`testing.md` cites `export_test.go`, `kill_test.go`, `fetch_test.go`, `exportkeys_test.go`, `seed_test.go`, none of which is renamed). Task 8 greps every doc for each old file name.

## The reference search

`<scratchpad>/refs.sh` prints every hit, as `file:line:text`, for the directories given as arguments (all `*.go` files when none):

```bash
#!/usr/bin/env bash
cd /workspaces/bw-takeout
names=$(ls openspec/changes/archive/ | sed 's/^[0-9]\{4\}-[0-9]\{2\}-[0-9]\{2\}-//' | paste -sd'|')
P="\b[Dd]esign [A-Z]?[0-9]+\b|\b[Ff]indings? [A-Z]?[0-9]+|[Rr]eview (of|round|fix)|\b($names)\b|\b[Dd]ecisions? [A-Z][0-9]+\b|\b(D|C|S)[0-9]{1,2}\b|openspec/changes"
if [ $# -eq 0 ]; then set -- '*.go'; else set -- $(printf '%s/*.go ' "$@"); fi
git grep -nE "$P" -- "$@"
```

A git pathspec `*` also matches `/`, so a directory argument includes its subdirectories. On `main` it prints 615 lines in 151 files. "The search is clean" for a directory means that every line it prints is one of:
- a kept pointer under the rule of Global Constraints (the line, or the comment it belongs to, holds an `openspec/changes/archive/…/design.md` path);
- a known false positive: the case name `"C1 control character"` in `internal/bwcli/email_test.go`, and the collection names `C1` and `C2` in `internal/e2e/organization_test.go`.

## Rewrite rule (every task)

For each hit, in the order of the file:
1. Find the cited decision or finding. A change name gives `openspec/changes/archive/*-<name>/design.md`. A bare `design D3` belongs to the change that created the file or the comment: `git log --diff-filter=A --format=%s -- <file>` or `git log -S'design D3' --format=%s -- <file>` names it. Review fixes and findings are in the review section of that design.
2. If the comment already states the reason without the citation, delete the citation and its parentheses only.
3. Otherwise replace the citation with the reason in one sentence taken from the decision, not invented.
4. If the reason does not fit in about three lines, keep a pointer as a path (Global Constraints).
5. A prefix such as `Review fix 7.2 of named-accounts (C7):` goes; the sentence after it stays and starts with a capital letter.

## Renames

| Old | New | Notes |
|---|---|---|
| `cmd/bw-takeout/hybrid_test.go` | `cmd/bw-takeout/keyfiles_test.go` | recipients and identity files, the key commands of the usage page |
| `internal/run/hybrid_test.go` | `internal/run/recipients_test.go` | |
| `internal/bwcli/kept_test.go` | `internal/bwcli/profile_check_test.go` | status and version query of a kept or new profile |
| `internal/run/kept_test.go` | `internal/run/profile_reuse_test.go` | |
| `internal/e2e/kept_profile_test.go` | `internal/e2e/profile_reuse_test.go` | keeps `//go:build vaultwarden && linux` |
| `internal/e2e/review_unit_test.go` | `internal/e2e/hygiene_unit_test.go` | keeps its build line |
| `internal/config/reviewfix_test.go` | `internal/config/decode_test.go` | `TestSystemDirsWithoutAHome` moves to `location_test.go` |
| `internal/config/reviewfix_unix_test.go` | `internal/config/links_unix_test.go` | keeps `//go:build unix` |
| `internal/run/reviewfix_test.go` | `internal/run/publish_failure_test.go` | `TestPanicKeepsTeardown` moves to `teardown_test.go`; `TestLogOutReasons` and `TestFailureBeforeAnInterruptDuringTheLogout` move to `logout_status_test.go`; `flushFailingPublisher`, `blockAbort` and `partials` stay with the publish and abort tests |

Use `git mv` for a rename, so that history follows. A moved test takes its comment along, and the target file's imports are fixed with `goimports`-equivalent edits by hand (`go vet` shows a missing or unused import). `internal/archive/reference_test.go` (the reference generation of format version 1) and `internal/bwcli/bwclitest/first_test.go` (the fake's `First` behavior) are named after behavior and stay.

---

### Task 1: Branch, baseline and the test messages

**Files:**
- Throwaway, in the session's scratchpad: `refs.sh`, `declsum/main.go`, `decls-main.txt`, `refs-main.txt`
- Modify: `internal/archive/organization_test.go`, `internal/report/report_test.go`, `internal/run/crashdump_test.go` (one string each)

**Interfaces:**
- Produces: `go run <scratchpad>/declsum <repo>` prints the declaration dump; "the dump matches" in later tasks means `diff <scratchpad>/decls-main.txt <(go run <scratchpad>/declsum /workspaces/bw-takeout)` prints only the three message lines of Step 4.

- [ ] **Step 1: Branch and commit the plan.** From a clean `main`, `git switch -c consolidate-comments`; `git add docs/superpowers/plans/2026-12-20-consolidation-session-8.md && git commit -m "Plan consolidation session 8"`.

- [ ] **Step 2: Write `<scratchpad>/declsum/main.go`** (standard library only, `package main`). For every `*.go` file under the argument, skipping `.git` and `testdata`: parse it with `parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)` (no `ParseComments`), read its `//go:build` line from the raw source, and for each top-level declaration except imports print one record `<dir>\t<package>\t<build line or "-">\t<declaration>`, where the declaration is printed with `go/printer` and its newlines replaced by `\n` escapes. Sort all records and print them. The file name is not part of a record, so a test moved between files of one package with the same build line leaves the dump unchanged.

- [ ] **Step 3: Record the baseline.** `go run <scratchpad>/declsum /workspaces/bw-takeout > <scratchpad>/decls-main.txt`; `bash <scratchpad>/refs.sh > <scratchpad>/refs-main.txt; wc -l < <scratchpad>/refs-main.txt` prints about 615.

- [ ] **Step 4: Rewrite the three test messages** that cite a design:
  - `internal/archive/organization_test.go`: `"entry names differ from design D7"` → `"entry names differ from the organization layout"`.
  - `internal/report/report_test.go`: `"exit constants differ from design D7"` → `"exit constants differ from the documented exit statuses"`.
  - `internal/run/crashdump_test.go`: drop ` (design D3)` from the `t.Skip` message.
  Check each new wording against the comment above the assertion and adjust it to name what the test compares.

- [ ] **Step 5: Verify.** `go test ./internal/archive/ ./internal/report/ ./internal/run/` passes. The dump matches (three changed records, each one of these three messages).

- [ ] **Step 6: Commit.** `git add internal && git commit -m "Name what three tests compare instead of a design ID"`.

### Task 2: cmd/bw-takeout

**Files:** Modify every hit file under `cmd/bw-takeout/` (main.go has 17 hits); rename `hybrid_test.go` → `keyfiles_test.go`.

**Interfaces:** Consumes the dump and `refs.sh` of Task 1.

- [ ] **Step 1: Rename** with `git mv` (table "Renames").
- [ ] **Step 2: Rewrite** each hit of `bash <scratchpad>/refs.sh cmd/bw-takeout` by the rewrite rule.
- [ ] **Step 3: Verify.** `gofmt -l cmd` prints nothing; `go vet ./cmd/...` and `go test ./cmd/...` pass; the search is clean for `cmd/bw-takeout`; the dump matches.
- [ ] **Step 4: Commit.** `git add -A cmd && git commit -m "State reasons instead of change references in cmd/bw-takeout"`.

### Task 3: internal/run

**Files:** Modify the hit files under `internal/run/` (types.go 26, run.go 21, call.go 12, doc.go 10, …), `teardown_test.go`, `logout_status_test.go`; rename `hybrid_test.go`, `kept_test.go`, `reviewfix_test.go` (table "Renames").

- [ ] **Step 1: Rename and move** the tests as the table says. The doc comment of `doc.go` that links `openspec/changes/archive/2026-11-18-interactive-backup-run/design.md` keeps the link only if the package comment's reasons do not fit in it; otherwise the link goes.
- [ ] **Step 2: Rewrite** each hit of `bash <scratchpad>/refs.sh internal/run`.
- [ ] **Step 3: Verify.** `gofmt -l internal/run` prints nothing; `go vet ./internal/run/` and `go test -count=1 ./internal/run/` pass; `GOOS=windows go vet ./internal/run/` passes; the search is clean; the dump matches.
- [ ] **Step 4: Commit.** `git add -A internal/run && git commit -m "State reasons instead of change references in internal/run"`.

### Task 4: internal/bwcli

**Files:** Modify the hit files under `internal/bwcli/`, `internal/bwcli/bwclitest/`, `internal/bwcli/fakebw/` (fakebw/main.go 14, client.go 13, ops.go 12, bwclitest.go 11, …); rename `kept_test.go` → `profile_check_test.go`.

- [ ] **Step 1: Rename.**
- [ ] **Step 2: Rewrite** each hit of `bash <scratchpad>/refs.sh internal/bwcli internal/bwcli/bwclitest internal/bwcli/fakebw`. The references of `fakebw/main.go` to the live probe and the code notes under `docs/research/` stay.
- [ ] **Step 3: Verify.** `gofmt -l internal/bwcli` prints nothing; `go vet ./internal/bwcli/...`, `GOOS=windows go vet ./internal/bwcli/...` and `go test -count=1 ./internal/bwcli/...` pass; the search is clean for the three directories; the dump matches.
- [ ] **Step 4: Commit.** `git add -A internal/bwcli && git commit -m "State reasons instead of change references in internal/bwcli"`.

### Task 5: Archive, verification and publishing

**Files:** Modify the hit files under `internal/archive/`, `internal/archive/archivetest/`, `internal/verify/` (verify.go 26), `internal/offline/`, `internal/manifest/`, `internal/publish/`, `internal/vaultid/`, `internal/printable/`, `internal/version/`. No renames.

- [ ] **Step 1: Rewrite** each hit of `bash <scratchpad>/refs.sh internal/archive internal/archive/archivetest internal/verify internal/offline internal/manifest internal/publish internal/vaultid internal/printable internal/version`.
- [ ] **Step 2: Verify.** `gofmt -l internal` prints nothing; `go vet` and `go test -count=1` pass for these packages; the search is clean for them; the dump matches.
- [ ] **Step 3: Commit.** `git add internal && git commit -m "State reasons instead of change references in the archive packages"`.

### Task 6: Capture, collection, report, configuration, profile and crash dumps

**Files:** Modify the hit files under `internal/capture/` (doc.go 21, model.go), `internal/capture/capturetest/`, `internal/collect/`, `internal/report/` (report.go 16, progress.go 10, call.go), `internal/config/`, `internal/profile/`, `internal/crashdump/`, and `internal/config/location_test.go`; rename the two `reviewfix` files of `internal/config` (table "Renames").

- [ ] **Step 1: Rename and move.** `TestSystemDirsWithoutAHome` goes to `location_test.go` with its comment.
- [ ] **Step 2: Rewrite** each hit of `bash <scratchpad>/refs.sh internal/capture internal/capture/capturetest internal/collect internal/report internal/config internal/profile internal/crashdump`. The Bitwarden source links in `capture/doc.go` stay. The link of `collect/doc.go` to its archived design follows the rule of Task 3 Step 1.
- [ ] **Step 3: Verify.** `gofmt -l internal` prints nothing; `go vet`, `GOOS=windows go vet` and `go test -count=1` pass for these packages; the search is clean for them; the dump matches.
- [ ] **Step 4: Commit.** `git add -A internal && git commit -m "State reasons instead of change references in capture, collect, report, config, profile and crashdump"`.

### Task 7: The Vaultwarden suite and the development tools

**Files:** Modify the hit files under `internal/e2e/` (seed_test.go 12, login_failure_test.go 10, …) and `internal/tools/cloudcheck/`, `internal/tools/repocheck/`, `internal/tools/skipreport/`; rename `internal/e2e/kept_profile_test.go` and `internal/e2e/review_unit_test.go` (table "Renames").

- [ ] **Step 1: Rename.** Both files keep `//go:build vaultwarden && linux` as their first line.
- [ ] **Step 2: Rewrite** each hit of `bash <scratchpad>/refs.sh internal/e2e internal/e2e/testdata/promptchild internal/tools/cloudcheck internal/tools/repocheck internal/tools/skipreport`. The link of `cloudcheck/main.go` to `docs/superpowers/specs/2026-12-14-cloudcheck-design.md` stays.
- [ ] **Step 3: Verify.** `gofmt -l internal` prints nothing; `go vet -tags vaultwarden ./internal/e2e/` passes; `go test -tags vaultwarden -run 'TestRedactAddressInVerifyOutput|TestPackageFilesAreTaggedTests' ./internal/e2e/` passes without a server (the full suite runs in Task 8); `go test -count=1 ./internal/tools/...` passes; the search is clean for these directories; the dump matches.
- [ ] **Step 4: Commit.** `git add -A internal && git commit -m "State reasons instead of change references in the suite and the tools"`.

### Task 8: Whole-tree check and PR

- [ ] **Step 1: Search the whole tree.** `bash <scratchpad>/refs.sh` prints only kept pointers and the known false positives. Count the kept pointers for the PR; more than about ten goes back to the maintainer before the PR.
- [ ] **Step 2: Search the docs for old file names.** `git grep -nE 'hybrid_test|kept_test|kept_profile_test|review_unit_test|reviewfix' -- ':!openspec/changes/archive' ':!docs/superpowers/plans' ':!docs/superpowers/specs' ':!docs/research'` prints nothing.
- [ ] **Step 3: Run the checks.** `mise run check` passes; `go vet -tags vaultwarden ./...` and `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...` pass; the dump matches; `git diff --stat main` lists only `*.go` files and this plan, with nine renames.
- [ ] **Step 4: Run the Vaultwarden suite** (`mise run vaultwarden`) in the dev container, because two of its files were renamed and many of its comments changed. It passes.
- [ ] **Step 5: Ask the maintainer** before pushing. Then push the branch and open a PR titled "State reasons instead of change references in comments (consolidation session 8)". Its body names D4, the count of rewritten references (from `refs-main.txt`) and of kept pointers, the renames, the commands that ran and their result (`mise run check`, the vet runs, the Vaultwarden suite, the declaration dump with its three expected message changes), and no remaining gap unless one was found. It ends with the PR attribution line of the session's reminder.
