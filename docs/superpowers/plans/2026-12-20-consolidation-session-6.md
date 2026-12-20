# Consolidation Session 6: Development Tools Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Carry out decision C10: remove `internal/tools/loginprobe` and the test strategy's section "Manual Login Exercise", cut `repocheck changelog` to two checks, cut `skipreport/workflow_test.go` to the commit pins and the permissions of `release.yml`, and shorten the tests of `cloudcheck`, which is now run only when needed.

**Architecture:** Development tools and their documents only. Each task removes one piece, and the tests that stay must pass before and after the removal. The procedure for Vaultwarden that only the login exercise held (fetch, certificate, start, port) moves word for word into the manual backup exercise, which uses it. Product code under `cmd/` and `internal/` outside `internal/tools/` does not change, and neither do the specs or the changelog.

**Tech Stack:** Go 1.27 (standard library only in the tools), Markdown, `git`, `python3` for the throwaway link check, `mise run check`.

**Spec:** [2026-12-20-consolidation-design.md](../specs/2026-12-20-consolidation-design.md), decision C10, session 6. The maintainer added two decisions on 20 December 2026, which the design now records: the permission check of `release.yml` stays, and session 7 (`consolidate-specs`) cuts the requirement "The changelog keeps one form" to the two checks of C10.

## Global Constraints

- Repository content in English. Commit messages end with the co-author line of the session's attribution reminder.
- Infrastructure plan: no OpenSpec change, no line in `CHANGELOG.md`, no change under `openspec/specs/`. Until session 7, the scenarios "Versions out of order" and "Version twice" of `release-distribution` have no test, and the design records that.
- No change to Go files outside `internal/tools/`. `repocheck fmt`, `keys`, `notices`, `release-tag` and `release-notes` keep their behavior, and so do the skip report and `cloudcheck` itself. Only the tests of `cloudcheck` change.
- Do not touch `openspec/changes/archive/` or any plan under `docs/superpowers/plans/` other than this one. The research notes under `docs/research/` keep their wording. The only change there is the link fix of Task 1 Step 6.
- Moved instructions keep their wording. The only exceptions are the edits that Task 1 lists.
- Comments in code that a task rewrites state their reason and cite no change name, design ID or review finding ([CONTRIBUTING](../../../CONTRIBUTING.md)). Comments in code the task does not touch wait for session 8 (D4).
- Each test of a spec scenario carries the scenario's name. The test of the scenario "Permissions" is `TestPermissions`.

## Review Focus

- A page still links to `testing.md#manual-login-exercise`. GitHub then opens the top of the page without an error. Three pages cite it today: `integrations.md` (twice) and two research notes. The link check of Task 1 finds such a link, and it runs again in Task 5.
- The manual backup exercise loses the Vaultwarden setup it relied on ("Follow steps 1 to 4 of the login exercise"), or the macOS download of `bw` with its hash ("as in step 8 of the login exercise"). Task 1 Step 4 moves both, and Step 7 greps for the four pinned digests and the port.
- The cut changelog check lets a real `CHANGELOG.md` through that `release-notes` then reads differently, so a release text changes without notice. Task 2 Step 1 saves the release text of every version before the change, and Step 5 compares it after.
- The cut workflow test no longer notices a broader right in `release.yml`, the only workflow with write rights. `TestPermissions` in Task 3 runs on altered copies of the file, and each copy must be caught.
- A shortened `cloudcheck` test file drops the one assertion that matters for privacy: without `-keep` the work directory, which holds the whole vault, is removed. Task 4 keeps it in `TestRunPasses`, along with `TestRecordHoldsNoSecret`.

---

### Task 1: Remove loginprobe and the Manual Login Exercise

**Files:**
- Delete: `internal/tools/loginprobe/main.go`, `internal/tools/loginprobe/main_test.go`
- Modify: `docs/development/testing.md`, `docs/development/integrations.md`, `docs/research/login-exercise-2026-11-15.md` (one link), `docs/research/vaultwarden-registration-spike-2026-11-21.md` (one link)
- Throwaway, in the session's scratchpad: `linkcheck.py`, `links-before.txt`, `facts.txt`

**Interfaces:**
- Produces: the anchor `testing.md#manual-backup-exercise`, which now holds the Vaultwarden setup as step 1a to 1d. Task 5 relies on the link check written here.

- [ ] **Step 1: Branch and commit the plan.** From a clean `main`, `git switch -c consolidate-dev-tools`. Commit this plan and the change to the consolidation design that records the two decisions: `git add docs/superpowers && git commit -m "Plan consolidation session 6 and record two decisions on C10"`.

- [ ] **Step 2: Copy the link checker.** Copy the Python block of Task 1 Step 2 of the [session 1 plan](2026-12-20-consolidation-session-1.md) into `<scratchpad>/linkcheck.py`, unchanged. Run `python3 <scratchpad>/linkcheck.py > <scratchpad>/links-before.txt` and keep the output. From here on, "the link check passes" means that it prints no line that is not in `links-before.txt`.

- [ ] **Step 3: Delete the tool.** Run `git rm -r internal/tools/loginprobe`. Then `go build ./... && go vet ./...` passes, and `go mod tidy -diff` prints nothing. The tool imports only the standard library and `internal/bwcli`, and every `bwcli` name it uses has other callers.

- [ ] **Step 4: Move the Vaultwarden setup into the backup exercise** in `docs/development/testing.md`. The step numbers of the backup exercise stay 1 to 7, because the [note of 18 November 2026](../../research/backup-exercise-2026-11-18.md) cites them.
  - Replace the paragraph `**1. Start the server.** Follow steps 1 to 4 of the login exercise: fetch Vaultwarden 1.37.4, create the certificate, start the server and forward port 8087.` with `**1. Start the server.** Vaultwarden runs inside the dev container on loopback, as in the [live probe](../research/vaultwarden-live-probe-2026-11-14.md), and its port is forwarded to the host.` After it, add steps 1 to 4 of the login exercise, from `**1. Fetch Vaultwarden 1.37.4.**` up to the paragraph of step 4, with their code blocks, word for word. Their bold labels become `**1a.**`, `**1b.**`, `**1c.**` and `**1d.**`. Step 1b changes in one place: ``which the tool sets from `-ca` `` becomes ``which `bw-takeout` sets from `--ca` `` (`internal/bwcli/env.go` sets `NODE_EXTRA_CA_CERTS` from the CA file).
  - In the intro of the exercise, `against the Vaultwarden instance of the [login exercise](#manual-login-exercise), with a synthetic account` becomes `against a Vaultwarden instance in the dev container, with a synthetic account`.
  - In step 2, the sentence `The account of the login exercise can be reused.` goes.
  - In step 6, `as in step 8 of the login exercise, with` becomes `with`. After the paragraph, add the sentence ``Fetch `bw` in a folder outside the project, in Terminal on the Mac:``. Then add the `curl`/`shasum`/`unzip`/`./bw --version` block of login step 8 and the sentence that follows it, up to ``the exercise uses the `bw-bit-` build.``, word for word.
  - In step 7, ``remove `.local/backup-exercise` `` becomes ``remove `.local/vaultwarden`, `.local/backup-exercise` ``.

- [ ] **Step 5: Remove the section and its references** in `docs/development/testing.md`.
  - Delete the whole section from `### Manual Login Exercise` up to, but not including, `## Collection Tests`.
  - In the first paragraph of the page, `such as the login, the backup against Bitwarden Cloud` becomes `such as a backup at a terminal against Vaultwarden, the backup against Bitwarden Cloud`.
  - Under "Not covered" of the Vaultwarden tests, `The [manual login exercise](#manual-login-exercise) and the [manual backup exercise](#manual-backup-exercise) stay for macOS and the interrupt cases.` becomes `The [manual backup exercise](#manual-backup-exercise) stays for macOS and the interrupt cases.`

- [ ] **Step 6: Relink.**

| File | Old | New |
|---|---|---|
| `docs/development/integrations.md` (line 5) | `[manual login exercise](testing.md#manual-login-exercise) run Vaultwarden` | `[manual backup exercise](testing.md#manual-backup-exercise) run Vaultwarden` |
| `docs/development/integrations.md` (line 57) | `as in step 1 of the [manual login exercise](testing.md#manual-login-exercise)` | `as in step 1a of the [manual backup exercise](testing.md#manual-backup-exercise)` |
| `docs/research/login-exercise-2026-11-15.md`, `docs/research/vaultwarden-registration-spike-2026-11-21.md` | the target `../development/testing.md#manual-login-exercise` | `https://github.com/sercxanto/bw-takeout/blob/24e8603643b706ee6f215b0fb87352b18ec17fe0/docs/development/testing.md#manual-login-exercise`, the procedure as it stood when these notes cited it. The link texts stay. |

The rows of the tested `bw` versions in `integrations.md` (lines 31 and 32) name the login exercise as history and link to its research note. They stay.

- [ ] **Step 7: Run the checks.**
  - Write `<scratchpad>/facts.txt` with one string per line: `sha256:19ea2b669945d842dadc3d500f2d6a795866a003330f59a47b9634658bae98bb`, `sha256:c82bc74bb0a88821fd3fbce48e7867e8aca4e492e512970a309d02a629ab91d4`, `ae658947f85964e934d7673d9cab4c0edbce8e6167422d6ff3b10008e125421d`, `845b659c61251c2b6ac88c2f9ddfe72f7d17f28a27cd4c424f0893a6aea9cbc9`, `ROCKET_PORT=8087`, `subjectAltName=DNS:localhost,IP:127.0.0.1`, `Web-Vault Version file missing`, `**1d. Forward the port.**`.
  - `while IFS= read -r s; do grep -qF -- "$s" docs/development/testing.md || echo "missing: $s"; done < <scratchpad>/facts.txt` prints nothing.
  - `git grep -n 'loginprobe\|manual-login-exercise\|login exercise' -- docs/development docs/user docs/decisions docs/README.md CONTRIBUTING.md README.md .github mise.toml '*.go'` prints only `docs/decisions/0002-go.md:14` and lines 31 and 32 of `integrations.md`, which name the exercise as history and link to its research note.
  - The link check passes, and `go test ./...` passes.

- [ ] **Step 8: Commit.** `git add -A internal/tools/loginprobe docs && git commit -m "Remove loginprobe and the manual login exercise (consolidation session 6)"`.

### Task 2: Cut repocheck changelog to two checks

**Files:**
- Modify: `internal/tools/repocheck/changelog.go`, `internal/tools/repocheck/changelog_test.go`

**Interfaces:**
- Consumes: nothing from Task 1.
- Produces: `parseChangelog(lines []string) ([]section, problems)` with the same signature. `section.version` holds the text between the brackets of a `## [<text>]` heading (`Unreleased` for that section) and is empty for any other `## ` heading. `releaseTag` and `releaseNotes` keep their signatures and their output.

- [ ] **Step 1: Save the current release texts.** For each version in `CHANGELOG.md`, run `go run ./internal/tools/repocheck release-notes <version>` and save the output to `<scratchpad>/notes-<version>.txt`. Today that is only `0.1.0-rc.1`; take the list with `grep -oP '^## \[\K[0-9][^\]]*' CHANGELOG.md`.

- [ ] **Step 2: Cut the tests** in `changelog_test.go`.
  - `TestChangelogForms` keeps the cases `unknown heading`, `unreleased missing`, `unreleased not first`, `no section`, `entry outside a heading`, `entry in the preface` and `deeper heading`, with their current expectations. The cases `version twice`, `date missing`, `bad date`, `short date`, `version with v`, `build metadata` and `empty version` go.
  - `TestChangelogOutOfOrderNamesBothVersions` and `TestCompareVersions` go.
  - `TestChangelogSectionWithOnlyHeadings` becomes `TestReleaseNotesSectionWithOnlyHeadings`. It keeps only the `release-notes` assertion (exit 1, empty stdout, `empty` on stderr), and its comment says that a section of headings alone has no release text.
  - `TestReleaseTag`, `TestChangelogWellFormed`, `TestChangelogMissing`, `TestReleaseNotes…` and `TestUsageOfReleaseCommands` stay as they are.
  - The file comment that names the change `first-release-candidate` becomes `// The tests of this file belong to the spec release-distribution.`

- [ ] **Step 3: Run** `go test ./internal/tools/repocheck/`. Expected: PASS, because the old code still meets every test that stays.

- [ ] **Step 4: Cut the code** in `changelog.go`.
  - `parseChangelog` keeps the preface checks ("heading … before", "entry before"), the three messages about `## [Unreleased]` ("must be the first section", "the first section must be", "no section"), the fenced-code handling, and `checkBody` for every section.
  - The validation of a release heading goes: the `releaseHeading` pattern, the semantic-version and date messages, the message `heading %q is neither …`, and the `time` import. Set `version` as the Interfaces block says.
  - `checkBody` keeps the check of the six `### ` headings, of deeper headings and of entries outside the headings. The check `version %s has no content` goes.
  - `checkOrder`, `compareVersions`, `isNumeric`, `compareNumbers`, `compareIdentifiers` and `compareInts` go.
  - `semverCore`, `versionPattern`, `tagPattern`, `tagRule`, `isContent`, `readChangelog`, `fenced`, `problems`, `checkChangelog`, `releaseTag` and `releaseNotes` stay. The comment of `isContent` states its reason: a section that holds only entry headings has no release text. The comment of `ChangelogName` loses its design reference. The comment of `parseChangelog` names the two checks.

- [ ] **Step 5: Run the checks.** `go test ./internal/tools/repocheck/` passes, and `go vet ./internal/tools/repocheck/` passes. `go run ./internal/tools/repocheck changelog` exits 0. For each saved version, `go run ./internal/tools/repocheck release-notes <version> | diff - <scratchpad>/notes-<version>.txt` prints nothing. `git grep -n 'compareVersions\|checkOrder\|releaseHeading' internal` prints nothing.

- [ ] **Step 6: Commit.** `git add internal/tools/repocheck && git commit -m "Cut the changelog check to two rules (consolidation session 6)"`.

### Task 3: Cut the workflow tests to the pins and the release permissions

**Files:**
- Modify: `internal/tools/skipreport/workflow_test.go`, `docs/development/integrations.md`, `docs/development/testing.md`

**Interfaces:**
- Consumes: nothing from earlier tasks.
- Produces, all in `workflow_test.go`: `readWorkflow(t *testing.T, name string) string` (kept); `jobBlocks(text string) map[string]string` and `jobPermissions(block string) []string` (kept unchanged); new `pinProblems(text string) []string`; new `permissionProblems(text string) []string`.

- [ ] **Step 1: Write the new tests** in `workflow_test.go`, next to the old ones for now.
  - `pinProblems` returns one message for each line that contains `uses:` and whose trimmed text does not match `` `uses: \S+@[0-9a-f]{40} # v\d+\.\d+\.\d+$` ``, the pattern the file uses today.
  - `TestActionsPinnedByCommit` reads every `*.yml` file in `../../../.github/workflows`. It reports `pinProblems` for each file, and it fails when no file holds a `uses:` line or when `release.yml` is not among the files.
  - `permissionProblems` returns a message when:
    - the text lacks `"\npermissions:\n  contents: read\n\n"`;
    - the text contains `secrets.`;
    - `jobBlocks` does not give exactly the jobs `check`, `build` and `publish`;
    - `jobPermissions` of `check` or of `build` is not exactly `[contents: read]`, or the block contains `write`;
    - `jobPermissions` of `publish` is not exactly `[attestations: write, contents: write, id-token: write]`.

    It also returns every message of `pinProblems(text)`, because the scenario requires that every `uses` line names a full commit.
  - `TestPermissions` (scenario "Permissions" of `release-distribution`) expects no problem for `release.yml`. It then runs subtests on altered copies, and each one must give at least one problem:

| Subtest | Old text in `release.yml` | New text |
|---|---|---|
| `write in build` | the `build:` block header up to `      contents: read\n`, as in today's `TestReleaseWorkflowMutations` | the same with `contents: write` |
| `more rights in publish` | `      id-token: write\n` | `      id-token: write\n      packages: write\n` |
| `unpinned action` | the first match of `@[0-9a-f]{40}` | `@main` |
| `top-level write` | `\npermissions:\n  contents: read\n\n` | `\npermissions:\n  contents: write\n\n` |

  Each subtest first checks that the old text occurs, as the current test does.

- [ ] **Step 2: Run** `go test -run 'TestActionsPinnedByCommit|TestPermissions' -v ./internal/tools/skipreport/`. Expected: PASS, with all four subtests passing.

- [ ] **Step 3: Delete the rest** of `workflow_test.go`: `checkCommon`, `checkStructure`, `checkMiseSetup`, `pathLists`, `TestWorkflowStructure`, `checkVaultwarden`, `triggers`, `TestTestPathsFilter`, `TestChecksRunOnEveryChange`, `TestMiseRefusesUnlockedTools`, `TestLockfileCheckComesFirst`, `TestDevcontainerWorkflow`, `TestCheckRunsInOrder`, `releaseProblems`, `TestReleaseWorkflow` and `TestReleaseWorkflowMutations`. The file comment says what stays: the pins of every workflow, and the permissions of `release.yml`, the only workflow with write rights. The remaining rules of the workflows rest on review.

- [ ] **Step 4: Update the documents.**
  - In `integrations.md` line 14, ``which `TestWorkflowStructure` and `TestReleaseWorkflow` check`` becomes ``which `TestActionsPinnedByCommit` checks``.
  - In `integrations.md` line 82, the sentence from `` `TestReleaseWorkflow` in `internal/tools/skipreport` checks `` to `catches a changed copy.` becomes: `` `TestPermissions` in `internal/tools/skipreport` checks that `check` and `build` only read, that `publish` holds exactly the rights for contents, attestations and the identity token, and that every action is pinned, and it shows on changed copies that the check catches a broader right. The other rules of this paragraph rest on review. ``
  - In `testing.md`, under `## Race Tests`, the sentence `` `TestWorkflowStructure` checks the condition.`` goes.

- [ ] **Step 5: Run the checks.** `go test ./internal/tools/skipreport/` passes. `git grep -n 'TestWorkflowStructure\|TestReleaseWorkflow\|TestDevcontainerWorkflow\|TestCheckRunsInOrder' -- ':!openspec/changes/archive' ':!docs/superpowers/plans'` prints nothing. The link check passes.

- [ ] **Step 6: Commit.** `git add internal/tools/skipreport docs/development && git commit -m "Cut the workflow tests to pins and release permissions (consolidation session 6)"`.

### Task 4: Shorten the cloudcheck tests

**Files:**
- Modify: `internal/tools/cloudcheck/checks_test.go`, `internal/tools/cloudcheck/main_test.go`, `internal/tools/cloudcheck/record_test.go`, `internal/tools/cloudcheck/report_test.go`, `docs/development/testing.md`

**Interfaces:**
- Consumes: the unchanged `evaluate(rounds [2]Round, exp Expect) []Check`, `evaluateInterrupt(r Round) []Check`, `parseRun(text string) RunReport` and `renderRecord(...)`. Also the existing helpers `goodRound`, `goodRounds`, `find`, `newStub`, `runWith` and `workPath`.

- [ ] **Step 1: `checks_test.go`.** Replace the single-case tests with two table tests. `TestEvaluateInterrupt` and the helpers stay.
  - `TestEvaluatePasses` takes the cases `intact` (today's `TestEvaluateAllPass`), `warnings` (today's `TestEvaluateWarningsAreNotFailures`) and `round 1 reused` (today's `TestEvaluateRound1ProfileReusedIsFine`). Each expects every check to pass. A fourth case, `expected counts given`, uses `Expect{Items: 4, Attachments: 2}` and also expects that the check `expected counts` exists and passes.
  - `TestEvaluateFailsOneCheck` has cases `{name string; change func(*[2]Round); exp Expect; check string}`. Each case expects the named check to fail. The cases take the changes of today's tests word for word:

| Case | Check that fails |
|---|---|
| failed verdict | `round 1: verdict verified, no findings` |
| findings in the run | `round 2: verdict verified, no findings` |
| findings in verify | `round 2: verify intact and verified, no findings` |
| failed download | `round 1: all downloads ok` |
| exit status | `round 1: exit status 0` |
| round 2 new profile | `round 2: profile reused` |
| logout failed | `round 2: logout ok` |
| verify not intact | `round 1: verify intact and verified, no findings` |
| counts differ | `rounds agree on items and attachments` |
| expected counts wrong (`Expect{Items: 5, Attachments: 2}`) | `expected counts` |
| not a candidate, one case for each version of today's `TestEvaluateVersionNotCandidate` that must fail | `version is a release candidate` |
| verify tool mismatch | `verify names the version of the run` |

  The assertion of today's `TestEvaluateExpectedCounts` that `expected counts` is absent without expectations goes into the `intact` case.

- [ ] **Step 2: `main_test.go`.**
  - `TestRunPasses` takes over three assertions: from `TestRunVerifiesEveryGeneration`, that `verify` runs once for each generation; from `TestRunShowsTheReportOnStandardError`, that the report is on standard error; and from `TestRunStartsOnlyTheBackupsInteractively`, the loop over `s.interactive`. It keeps its check that the work directory is gone without `-keep`.
  - These tests go: `TestRunVerifiesEveryGeneration`, `TestRunShowsTheReportOnStandardError`, `TestRunStartsOnlyTheBackupsInteractively`, `TestRunPassesTheOptionalFlags`, `TestRunKeepsTheWorkDirectory`, `TestRunWhenTheProgramCannotStart`, `TestRunWhenABackupCannotStart` and `TestRunExpectedCounts`.
  - These stay: `TestThrowawayKey`, `TestRunFailsOnAFailedCheck`, `TestRunRefusesAnExistingWorkDirectory`, `TestRunInterruptRound`, `TestRunUsageErrors`, `TestRunStopsAfterARoundWithoutAGeneration`, `TestHelperProcess` and both `TestRealStart…`.

- [ ] **Step 3: `record_test.go` and `report_test.go`.**
  - `TestRecordWithInterruptRound` goes.
  - `TestParseRunNewProfileState`, `TestParseRunPathWithParentheses` and `TestParseRunKeptProfileEnd` become the table test `TestParseRunProfileLines`, with one case each and the same inputs and expectations.
  - The other tests stay.

- [ ] **Step 4: Run** `go test -count=1 ./internal/tools/cloudcheck/` (PASS) and `wc -l internal/tools/cloudcheck/*_test.go`. The total is at most 620 lines, down from 802. If it is larger, look for helpers left without a caller (`go vet` does not report them; `git grep` each helper name).

- [ ] **Step 5: Say when the exercise runs.** In `testing.md`, the first sentence of `## Cloud and Windows Exercise` (`The exercise answers two criteria … on Windows.`) becomes: ``The exercise runs a backup against Bitwarden Cloud with the real `bw`, on Windows or on Linux. The maintainer runs it when a change or a new `bw` calls for it, not before every release; it answered two criteria for `v0.1.0` in [releases](releases.md#criteria-for-v010), a backup run against Bitwarden Cloud with a release candidate and a test with the real `bw` on Windows.``

- [ ] **Step 6: Commit.** `git add internal/tools/cloudcheck docs/development/testing.md && git commit -m "Shorten the cloudcheck tests (consolidation session 6)"`.

### Task 5: Whole-branch check

**Files:** none new.

- [ ] **Step 1: Run** `mise run check`. It passes, and the skip report shows only expected skips. No line of `.github/expected-skips.txt` names `loginprobe` or a removed test, so the file does not change.
- [ ] **Step 2: Run** the link check of Task 1; it passes. `git diff --stat main -- cmd internal ':!internal/tools' openspec CHANGELOG.md` prints nothing.
- [ ] **Step 3: Compare sizes** for the PR text: `git diff --shortstat main -- internal/tools` and `wc -l docs/development/testing.md` against `main`, where the page has 411 lines.
- [ ] **Step 4: Ask the maintainer** before pushing. Then push the branch and open a PR titled "Remove loginprobe and cut the development checks (consolidation session 6)". Its body names C10 and the two decisions of 20 December 2026, the commands that ran (`mise run check`, the link check, the release-text comparison of Task 2), and the gap until session 7: the scenarios "Versions out of order" and "Version twice" of `release-distribution` have no test. It ends with the PR attribution line of the session's reminder.
