# cloudcheck Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A development tool that runs `bw-takeout` twice against a server, checks the result and prints a record without secrets, for the Windows and Cloud exercise.

**Architecture:** One `package main` under `internal/tools/cloudcheck`, split into report parsing, checks, the record and a thin process part. Process starting goes through one function type so the tests use canned reports. The maintainer types password and code in the real console; the program passes its standard input and standard error to the child.

**Tech Stack:** Go 1.27.3, standard library and `filippo.io/age` (already a dependency) for the throwaway key.

**Spec:** [2026-12-14-cloudcheck-design.md](../specs/2026-12-14-cloudcheck-design.md)

## Global Constraints

- Repository content in English, commit messages end with `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`.
- No credential is a flag, a file or typed by the program. The record holds no account address, no account ID, no path, no item ID and no text `bw` wrote.
- The package is imported by nothing, as `internal/tools/loginprobe`. Standard library plus `filippo.io/age` only.
- The program builds for `GOOS=windows GOARCH=amd64` and `linux` with `CGO_ENABLED=0`.
- Exit status: 0 all checks passed, 1 a check failed, 2 usage or environment error.
- `mise run lint` and `mise run test` pass; the expected-skips list needs no change.

## Review Focus

- The report of a failed verdict or a failed download must fail its check, not pass on exit status alone.
- A report that holds an account address, an ID, a path or an item ID must not reach the record.
- A work directory that exists, or a `bw-takeout` that cannot start, ends with status 2 and no record, before any prompt.
- Ctrl-C of the maintainer during a normal round must not kill `cloudcheck`; the round fails and the record is still printed.
- Round 2 with a `new` profile (the kept profile did not work) must fail, with the state in the detail.

---

### Task 1: Parse the reports

**Files:**
- Create: `internal/tools/cloudcheck/report.go`, `internal/tools/cloudcheck/report_test.go`

**Interfaces:**
- Produces:
  - `type RunReport struct { Version, BWVersion, BWSHA256, Server, ProfileState, Verdict, Logout, ProfileEnd, Generation string; Planned, DownloadsOK, DownloadsFailed, Findings, Warnings, LoginAttempts int; FindingKinds []string; InterruptedIn, FailedPhase string }`
  - `func parseRun(text string) RunReport`
  - `type VerifyReport struct { Tool, Verdict string; Items, Attachments, Findings, Warnings int; Intact bool }`
  - `func parseVerify(text string) VerifyReport`

- [ ] **Step 1: Write the failing tests** in `report_test.go`, with a full report of a verified run as a raw string taken from the line formats of `internal/report/progress.go` and `report.go`: `TestParseRunVerified` (version `v0.1.0-rc.1`, bw version `2026.11.1` and its hash, `Profile:     /home/u/.local/state/x (reused)` gives state `reused`, `Attachments: 2 planned` and `  1/2 ok`, `  2/2 ok` give 2 and 2, verdict `verified`, 0 findings, `Logout:      ok (0.5 s)`, `Profile:     removed` gives `ProfileEnd` `removed`, generation path), `TestParseRunNewProfileState` (`(new, the server will list a new device)` gives `new, the server will list a new device`), `TestParseRunFindings` (two lines under `Findings:    2` such as `  failed passkey_count_mismatch item=ABC expected=1 found=0` give `FindingKinds` `["failed passkey_count_mismatch", ...]` and never the `item=` part), `TestParseRunFailedDownload` (`  1/2 failed (timeout), item X, attachment Y` counts one failure), `TestParseRunInterrupted` (`Interrupted during export.` gives `InterruptedIn` `export`; `Failed:      login: ...` gives `FailedPhase` `login`), `TestParseRunPathWithParentheses` (a profile path `/tmp/a (b)/p (kept)`-like value still yields the last parenthesis as the state), `TestParseVerify` (the lines `Tool:        bw-takeout v0.1.0-rc.1`, `Items:       4`, `Attachments: 2`, `Archive:     intact, 7 entries match the manifest`, `Verdict:     verified`, `Findings:    0`, `Warnings:    0`).

- [ ] **Step 2: Run** `go test ./internal/tools/cloudcheck/` and expect a compile failure (`undefined: parseRun`).

- [ ] **Step 3: Implement** both functions in `report.go`. Read line by line; match fixed prefixes with the padded labels of the report writer (`"Version:     "`, `"bw version:  "`, `"Profile:     "`, and so on). The `Profile:` line with a state is the one whose rest ends in `)` and holds ` (`; the state is the text after the last ` (`. Lines starting with two spaces belong to the preceding `Findings:` or `Warnings:` block; keep severity and reason code only (first two words). The line `  <n>/<m> ok` and `  <n>/<m> failed` count downloads. Unknown lines are ignored.

- [ ] **Step 4: Run** `go test ./internal/tools/cloudcheck/` and expect PASS.

- [ ] **Step 5: Commit** `git add internal/tools/cloudcheck && git commit -m "Parse the reports of a run and of verify (cloudcheck)"` with the co-author line.

### Task 2: The checks

**Files:**
- Create: `internal/tools/cloudcheck/checks.go`, `internal/tools/cloudcheck/checks_test.go`

**Interfaces:**
- Consumes: `RunReport`, `VerifyReport`.
- Produces:
  - `type Round struct { Run RunReport; RunExit int; Verify VerifyReport; VerifyExit int }`
  - `type Expect struct { Items, Attachments int }` (negative: not given)
  - `type Check struct { Name string; Pass bool; Detail string }`
  - `func evaluate(rounds [2]Round, exp Expect) []Check`
  - `func evaluateInterrupt(r Round) []Check`

- [ ] **Step 1: Write the failing tests**: `TestEvaluateAllPass` (two good rounds, round 1 state `new, ...`, round 2 `reused`, equal counts 4 and 2: every check passes), `TestEvaluateFailedVerdict` (round 1 verdict `unverified` fails the check named `round 1: verdict verified, no findings or warnings`), `TestEvaluateFailedDownload`, `TestEvaluateExitStatus` (exit 3 fails `round 1: exit status 0`), `TestEvaluateRound2ProfileNew` (round 2 state `new, ...` fails `round 2: profile reused` and the detail names the state), `TestEvaluateLogoutNotOk`, `TestEvaluateCountsDiffer` (items 4 and 5), `TestEvaluateExpectedCounts` (given 4 and 2 pass, given 5 fails, negative skips the check), `TestEvaluateVersionNotCandidate` (`(devel)` fails `version is a release candidate`, `v0.1.0-rc.2` passes), `TestEvaluateVerifyToolMismatch` (verify names another version than the run), `TestEvaluateInterrupt` (exit 1, `InterruptedIn` set, `Logout` set, generation `none published` all pass; exit 0 with a generation fails).

- [ ] **Step 2: Run** the tests and expect a compile failure.

- [ ] **Step 3: Implement** `evaluate` and `evaluateInterrupt` with the check names above and `round 1: exit status 0`, `round N: all downloads ok`, `round N: logout ok`, `round N: verify intact and verified`, `rounds agree on items and attachments`, `expected counts`, `version is a release candidate` (regular expression `^v\d+\.\d+\.\d+-rc\.\d+$`), `verify names the version of the run`. Round 1 accepts the profile state `new` or `reused` and records it in the detail.

- [ ] **Step 4: Run** the tests and expect PASS.

- [ ] **Step 5: Commit** `"Check the rounds of the exercise (cloudcheck)"`.

### Task 3: The record

**Files:**
- Create: `internal/tools/cloudcheck/record.go`, `internal/tools/cloudcheck/record_test.go`

**Interfaces:**
- Consumes: `Round`, `Check`.
- Produces: `type Meta struct { Date time.Time; GOOS, GOARCH, Program, Server string }` and `func renderRecord(m Meta, rounds [2]Round, interrupt *Round, checks []Check) string`.

- [ ] **Step 1: Write the failing tests**: `TestRecordNamesTheResults` (the Markdown holds the date as `14 December 2026`, `windows/amd64`, the program line, the `bw` version and hash, both profile states, the counts and a row `pass` or `fail` per check), `TestRecordHoldsNoSecret` (run reports parsed from text with `Account:     alice@example.org (11111111-2222-3333-4444-555555555555)`, a profile path under `C:\Users\alice\`, a generation path and item IDs in findings: none of these strings, nor the words `alice`, appear in the output), `TestRecordWithoutInterruptRound`.

- [ ] **Step 2: Run** and expect a compile failure.

- [ ] **Step 3: Implement** `renderRecord`: a heading `### Cloud and Windows exercise of <date>`, a table of facts, a table of checks with the detail, and the list of finding kinds per round. It reads only the structured fields of `RunReport` and `VerifyReport`, so no path or address can reach it. The generation path is not printed.

- [ ] **Step 4: Run** and expect PASS.

- [ ] **Step 5: Commit** `"Render the record of the exercise (cloudcheck)"`.

### Task 4: The program

**Files:**
- Create: `internal/tools/cloudcheck/main.go`, `internal/tools/cloudcheck/main_test.go`, `internal/tools/cloudcheck/start.go`

**Interfaces:**
- Consumes: Tasks 1 to 3.
- Produces:
  - `type startFunc func(exe string, args []string, stdout io.Writer, interactive bool) (exit int, err error)`
  - `type deps struct { start startFunc; now func() time.Time }`
  - `func run(args []string, stdout, stderr io.Writer, d deps) int`
  - `func realStart(...)` in `start.go`.

- [ ] **Step 1: Write the failing tests** with a stub `start` that answers by the second argument: `TestRunPasses` (the stub prints a verified report for `backup-standalone` and a verify output for `verify`, `--version` prints `bw-takeout v0.1.0-rc.1 (commit abc, go1.27.3, linux/amd64)`; status 0, the record is on stdout, the work directory is gone, and both backup calls got `--server https://vault.bitwarden.com`, a `--target` and `--recipients-file` inside the work directory, and `--email` only when given), `TestRunKeepsTheWorkDirectory` (`-keep`), `TestRunFailsOnAFailedCheck` (status 1 and the record still printed), `TestRunRefusesAnExistingWorkDirectory` (status 2, the stub is never called for `backup-standalone`), `TestRunWhenTheProgramCannotStart` (the stub returns an error for `--version`: status 2, no record), `TestRunInterruptRound` (`-interrupt` adds a third `backup-standalone` call and `evaluateInterrupt` rows), `TestRunUsageErrors` (missing `-takeout`, a negative `-expect-items` other than the default is allowed as not given), `TestThrowawayKey` (the identity and recipients files in the work directory parse with `age.ParseX25519Identity` and `age.ParseX25519Recipient`, and the recipient matches the identity).

- [ ] **Step 2: Run** and expect a compile failure.

- [ ] **Step 3: Implement** `run`. Flags: `-takeout`, `-bw`, `-email`, `-server` (default `https://vault.bitwarden.com`), `-work`, `-expect-items`, `-expect-attachments` (both default -1), `-interrupt`, `-keep`. Order: read the flags; run `--version` of the program; create the work directory with mode 0700 (`os.Mkdir`, so an existing one fails; without `-work` use `os.MkdirTemp`) and the key files with `age.GenerateX25519Identity`; for each round print one line on standard error that names the round and tells the maintainer to type the password and the code; start `backup-standalone` interactively with stdout copied into a buffer and to `stdout`; then `verify --identity <file> <generation>` with the path taken from the `Generation:` line (a round without a generation skips verify and counts as failed); after the rounds, `evaluate`, print the record, remove the work directory unless `-keep`. `-bw` is passed as `--bw` only when given. `realStart` in `start.go` runs the command with the standard input and standard error of the process when `interactive`, copies stdout through `io.MultiWriter`, and registers `signal.Notify` for `os.Interrupt` for the whole run so a Ctrl-C reaches the child and not `cloudcheck`; an exit code of the child is returned as `exit`, not as an error.

- [ ] **Step 4: Run** `go test ./internal/tools/cloudcheck/` and `GOOS=windows GOARCH=amd64 go vet ./internal/tools/cloudcheck/`; expect PASS and no output.

- [ ] **Step 5: Commit** `"Run the exercise against a server (cloudcheck)"`.

### Task 5: Documentation and the build for the VM

**Files:**
- Modify: `docs/development/testing.md` (a section `Cloud and Windows exercise` next to the manual backup exercise: purpose, the command line, what the maintainer types and checks by hand, the results table to fill in), `docs/development/releases.md` (the two criteria name this exercise)

- [ ] **Step 1: Write the section** in `testing.md`. It gives the command for Windows and Linux, says that no result is recorded yet, and names the manual steps of the design. No result is invented.
- [ ] **Step 2: Run** `mise run lint` and `mise run test`; expect both to pass.
- [ ] **Step 3: Build** into `.local/dist/` (ignored by git): `bw-takeout.exe` for windows/amd64 from a worktree of the tag `v0.1.0-rc.1`, `cloudcheck.exe` from this branch, and `bw-takeout` for the architecture of the dev container from the same tag, with `CGO_ENABLED=0`. Check with `go version -m` that the Windows `bw-takeout.exe` records `v0.1.0-rc.1`.
- [ ] **Step 4: Commit** `"Document the Cloud and Windows exercise (cloudcheck)"`.
