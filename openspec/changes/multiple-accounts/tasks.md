# Tasks

## Recommended apply setup

Model Opus, effort high. Most parts are small and fully designed, but the call layer moves signal handling out of the run (design D4), and an interrupt between two accounts or during a teardown is easy to get subtly wrong and hard to see in review.

## 1. ADR

- [x] 1.1 Write ADR 0011 "Backup commands" with status proposed (design D8): context, the two commands `backup` and `backup-standalone`, account names as arguments, all accounts in the order of the file without names, the alternatives of D1 and D2, and the consequence that the command names and the meaning of a call without names are hard to change once a release exists. Link ADR 0010 and this design. Add it to `docs/decisions/README.md`. Verify: the ADR list links it and names it proposed.

## 2. Accounts from the file

- [x] 2.1 Add `config.LoadAll(path, names, dirs)` as in design D2: the whole file is read and checked as today; named accounts come back in the order given, without names every account in the order of its first key in `MetaData.Keys`; an unknown name, an invalid name and a file without accounts (for a call without names) are `*Error`s that name the file and never repeat a value. Fold `Load` into it or keep it, whichever is smaller. Verify with table tests for every scenario of the `backup-config` delta, plus: a section written partly with dotted keys keeps the position of its first key, `[account.b]` before `[account.a]` keeps that order, and an error in an account that is not named still fails.
- [x] 2.2 Update `docs/user/configuration.md`: `bw-takeout backup` without names backs up every account in the order of the file, the example calls, "One run backs up one account" removed, and the usage error for a file without accounts. Add the rows of the `backup-config` delta to the spec coverage in `docs/development/testing.md`. Verify by reading the page against the `backup-config` delta, and that every new row names a test that exists (`go test -list`).

## 3. Two commands

- [x] 3.1 Split `cmd/bw-takeout` as in design D1 and D2: `backup-standalone` with the present flag path and flags; `backup` with `--config` and account names as arguments, refusing an argument that starts with `-` after a name, a name given twice, the former input flags with the message that names `backup-standalone`, and `--account` with the message that shows `bw-takeout backup <name>`. Separate usage texts for both commands and a top-level usage that lists `backup`, `backup-standalone` and `verify`. Verify with tests in `cmd/bw-takeout` for every scenario of "Two backup commands", "Accounts of a call are named as arguments" and the modified "Backup inputs are flags", "Organizations are chosen by flag", "The email flag names the login address", and of "Flags keep their meaning without a file" and "The configuration file has a default location" of `backup-config`, each asserting through the fake `bw` that no `bw` process was started and no profile was created where the scenario says so. `docs_test.go` matches the new usage texts.
- [x] 3.2 Move the existing tests of the flag way to `backup-standalone` and of `--account` to names as arguments, without weakening what they assert. Verify: `go test ./cmd/...` passes, and `git diff --stat` shows no deleted test function without a replacement under a new name.
- [x] 3.3 Update every call of `backup` in `README.md`, `docs/user/usage.md` (the command synopsis, the two ways of giving inputs, the flag table), `docs/user/security.md`, `docs/user/recovery.md`, `docs/user/limitations.md`, `docs/development/getting-started.md` and `docs/development/integrations.md`. Verify: `grep -rn -- "--account\|backup --server" README.md docs/user docs/development` prints only lines that describe the former form or its error message.

## 4. The call layer

- [x] 4.1 Export the checks of a run as `run.Check` (design D3, step 1), unchanged in what they check and with the same `Outcome` on failure, and let `Run` keep checking before its first `bw` process. Verify: the existing tests of `internal/run` pass unchanged, and a new test calls `Check` with a missing target and asserts that no profile store method was called.
- [x] 4.2 Add the call over several accounts to `internal/run` (design D3): checks of every account first, skipped accounts reported through the progress interface before the first run, runs in order, one outcome per account and `nil` for an account not started. Verify with tests against the fake `bw` for every scenario of "Every account is checked before the first bw process" and "Accounts are backed up one after the other", including "Two accounts on one server" with a kept profile, plus: a crash dump limit that cannot be set skips every account and starts no `bw` process.
- [x] 4.3 Move the reading of the process signals to the call (design D4): one reader for the call, a channel per run, forwarding while a run is active, recording between runs. Verify with tests for every scenario of "An interrupt ends the remaining accounts", plus these failure cases: a signal injected between the teardown of the first and the checks of the second account starts no `bw` process for the second and prints no logout message; a second interrupt during the logout of the first account skips that logout as today and starts no second account; an interrupt during the checks of all accounts starts no run. Run the new tests with `-race`.
- [x] 4.4 Update `docs/development/architecture.md`: the planned flow with the call over several accounts, the `run` component, and roadmap item 5 with this change. Add the rows of the scenarios of tasks 4.2 and 4.3 to the spec coverage in `docs/development/testing.md`. Verify by reading against design D3 and D4, and that every new row names a test that exists.

## 5. Header, summary and exit status

- [x] 5.1 Print the header of design D5 in the report before the setup lines of each account, and on standard error when standard output is not a terminal; `cmd/bw-takeout` decides this once with `term.IsTerminal` and passes it in. One `report.Writer` per run (design D6). Verify with tests for every scenario of "A header names each account before its login", with standard output as a buffer (not a terminal) and with a fake that reports a terminal, and a test that `backup-standalone` writes no header to either stream.
- [x] 5.2 Add `report.Summary` and `report.CallExitStatus` (design D6 and D7). Verify with table tests for every scenario of "A summary closes a call over several accounts" and "Exit status of a call over several accounts", plus: a published generation with a failed logout shows `, logout failed`; a call over one account returns that account's status for each of 0, 1, 3 and 4; the redaction test runs a call over two accounts with sentinels in both vaults and finds no sentinel in standard output or standard error.
- [x] 5.3 Update `docs/user/usage.md` with the order of accounts, skipped accounts, the header and where it appears, the summary with its result words, the exit status of a call, and that the answer no after a refused login skips an account while Ctrl-C ends the call. Update `docs/user/limitations.md` (interrupting a call over several accounts) and `docs/user/security.md` (decoded copies of an earlier account can stay in memory while later accounts run, design risks). Add the rows of tasks 5.1 and 5.2 to the spec coverage. Verify by reading both pages against the `backup-run` delta, and that every new row names a test that exists.

## 6. Vaultwarden suite

- [x] 6.1 Change the scenarios of `internal/e2e` to the new commands: the flag scenarios call `backup-standalone`, the scenario through the configuration file calls `backup home`. Add a scenario that backs up two synthetic accounts of the same server in one call of `backup` without names, both with two-step login, from a configuration file with both sections. Verify: `go vet -tags vaultwarden ./internal/e2e/` passes.
- [x] 6.2 Run `go test -count=1 -tags vaultwarden -v ./internal/e2e/` in the dev container. Verify: all tests pass; in the new scenario both accounts are verified, the headers `Account 1 of 2` and `Account 2 of 2` appear before the respective logins, the second account reports the profile as reused, the summary names both as verified, the exit status is 0, and the device list of each account holds one entry. If the second account gets a second device entry or a new device prompt, record it in the design and stop for a maintainer decision.
- [x] 6.3 Ask the maintainer to start `vaultwarden.yml` on the commit of this change and record the run in `docs/development/testing.md` with the commit, the duration and the header and summary lines of the scenario with two accounts. Verify: the record names a passing run.

## 7. Integration

- [x] 7.1 Run `mise run check` and `openspec validate multiple-accounts --strict`. Verify: both pass, and `go test -race ./...` passes in the dev container.

## Review fixes

First round of 9 December 2026.

- [x] 8.1 C2: an account name that starts with `-` passes the file but could not be named as an argument, also not after `--`. `backup` now takes every argument after a literal `--` as an account name. Test: `main.TestNameAfterTheTerminator`.
- [x] 8.2 C3: a repeated invalid account name was echoed in the message about the repetition, and the hint for a repeated `--account` showed a call that repeats the name. Only valid names are checked for repetition now, an invalid one fails as before without its value, and the hint names each account once. Tests: `main.TestRepeatedInvalidNameIsNotRepeated`, cases of `main.TestFormerAccountFlag`.
- [x] 8.3 C4: the coverage table of named-accounts names tests that this change renamed. A note below it points to the new names.

Second round of 9 December 2026, and the maintainer decision of 10 December 2026 on the open finding of the first round.

- [x] 8.4 C1 and S1 (maintainer decision of 10 December 2026): Ctrl-C at a prompt of `bw` reached only `bw`, so the call started the next account, whose login prompted again. A login that `bw` ended by a signal now ends the call as an interrupt does: the account tears down, `Interrupted.` goes to standard error, and no later account starts. Spec delta, usage and limitations updated. Tests: `TestCtrlCAtAPromptOfBWEndsTheCall`, `e2e.TestCtrlCAtAPromptEndsTheCall`.
- [x] 8.5 C1 of the second round: the hint for the former `--account` showed `bw-takeout backup -x` for a name that needs `--`, and left out the names given as arguments. The hint now names the arguments as well and puts `--` before the names when one starts with `-`; the usage text mentions `--`. Tests: cases of `main.TestFormerAccountFlag`.

Third round of 10 December 2026.

- [x] 8.6 C1: the hint for the former `--account` showed a flag after a name, such as `--config`, as an account name. Arguments from the first one that starts with `-` are left out of the hint unless they follow `--`. Test: a case of `main.TestFormerAccountFlag`.
- [x] 8.7 C2: the comment of `endedAtAPrompt` and design D4 said that the login of `bw` runs in its own process group. It stays in the process group of `bw-takeout`; raw mode is why the terminal sends no interrupt signal. Wording only.
- [x] 8.8 S1 (maintainer decision of 10 December 2026): `bw` 2026.10.1 ends its login at Ctrl-C at a prompt with exit code 0 and no session key, which did not end the call. A login with exit code 0 and no session key now ends the call as one that `bw` ended by a signal does. Spec delta, design D4 and limitations updated. Test: `TestLoginWithoutASessionKeyEndsTheCall`.

## Workflow follow-up

- Update the Purpose of `openspec/specs/backup-run/spec.md` when archiving: it backs up one or more accounts, not one.
- Archive the change after the independent reviews and a passing run of `vaultwarden.yml`.
