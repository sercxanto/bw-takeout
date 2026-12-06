# Tasks

## Recommended apply setup

Model Sonnet, effort high. The code change is small and fully designed, but it sits in the teardown path, where the order of cause, limit and interrupt decides the result, and it makes one deliberate exception to the rule that no class improves a result.

## 1. Evidence

- [x] 1.1 Write `docs/research/bw-cli-code-notes-<date>.md` with the guard of `bw logout` in `bw` 2026.11.1: `exitIfNotAuthed()` before `LogoutCommand`, the text and exit code it produces, the two conditions (no active account, no access token), and the line numbers in `build/bw.js` of the npm package, with the SHA-256 of that file. State that it is code reading only, and that the status after a refused login is expected unauthenticated and not observed. Add a row to `docs/research/research-summary.md`. Verify: the line numbers point to `exitIfNotAuthed` and to the `logout` command in the bundle of the dev container, and the summary link resolves.

## 2. Classification in the client

- [x] 2.1 Change `bwcli.Client.Logout` as in design D1 and D2: forget the session key before any status query, and replace the class `exit` of a failed logout by the class from a status query without the key (unauthenticated gives `not_logged_in`, locked gives `locked`, any other state and a failed query keep `exit`, a context that ended during the query gives `cancelled`). Other classes start no query. Update the package documentation where it describes the classes. Verify with tests in `internal/bwcli` against the fake: exit code 1 with an unauthenticated, a locked, an unlocked and a failing status; exit code 0 starts no status query; the status query receives no `BW_SESSION`; a context cancelled during the query gives `cancelled` and stops the process; a logout that times out starts no query.
- [x] 2.2 Check that the fake answers a logout after a login behavior with `LogOut` as `bw` does without a login (exit code 1, `NotLoggedInLine`, status unauthenticated). Extend `internal/bwcli/fakebw` and its documentation only if it does not. Verify with a test in `internal/bwcli/bwclitest`.
- [x] 2.3 Add the scenarios of the new `bw-invocation` requirement to the spec coverage in `docs/development/testing.md`. Verify: every scenario has a row whose test names exist in the code.

## 3. Teardown, report and exit status

- [x] 3.1 Add `run.LogoutNotLoggedIn` (`not_logged_in`), the order of design D4 in `logoutResult`, and the new result in `Outcome.TeardownComplete`. Verify with tests in `internal/run`: `LogoutResultOf` with the class `not_logged_in` and no cause, with the cause skipped and with the cause limit; the existing cases of `TestLogoutResultByCause` stay unchanged.
- [x] 3.2 Print `Logout:      not needed, bw reported no login (<duration>)` in `internal/report` as in design D5. Verify: the table test of every logout result in `report_test.go` includes the new result and compares the line exactly, and the line of a run without a login is unchanged.
- [x] 3.3 Add run tests for the scenarios of the `backup-run` delta. Verify each: a login that exits with code 1 and logs the fake out gives one logout, `LogoutNotLoggedIn`, a removed profile and exit status 1; an organization export with `LogOut` (the existing `organization_test.go` case) gives `LogoutNotLoggedIn`; a published verified generation whose logout fails with an unauthenticated status gives exit status 0 and the new line; a failed logout with a locked status gives `LogoutFailed` with `locked` and exit status 4 for a published generation; a status query that hangs until the logout limit gives `LogoutLimit`; a second interrupt during the status query gives `LogoutSkipped`. The existing tests of a failed logout (`TestLogoutFails`, `TestPublishedGenerationLogoutFailed`, `TestSignalAfterTheLogoutReturned`) pass unchanged.
- [x] 3.4 Update `docs/user/usage.md` where it describes the report lines of the logout and exit status 4, and `docs/user/limitations.md` ("Interrupting a Backup") if one of its statements on the logout changes. Verify: the new line is described with its meaning, and no page still says that every failed logout command is reported as failed.
- [x] 3.5 Add the scenarios of the `backup-run` delta to the spec coverage in `docs/development/testing.md`. Verify: every new or changed scenario has a row whose test names exist in the code.

## 4. Vaultwarden suite

- [x] 4.1 In `internal/e2e/login_failure_test.go`, require the `Logout:` line to start with `not needed, bw reported no login` in both login failure scenarios, replacing the check that it is not `not needed, no login was started`. Update the description of the two scenarios in `docs/development/testing.md`. Verify: `go vet -tags vaultwarden ./internal/e2e/` passes.
- [x] 4.2 Run `go test -count=1 -tags vaultwarden -v ./internal/e2e/` in the dev container. Verify: all tests pass, and the `Logout:` lines of both login failure scenarios read `not needed, bw reported no login`. If either reads `failed`, record the class and stop for a maintainer decision (design, Risks).
- [ ] 4.3 Ask the maintainer to start `vaultwarden.yml` on the commit of this change and record the run in `docs/development/testing.md` with the commit, the duration and the `Logout:` lines. Verify: the record names a passing run.

## 5. Roadmap and checks

- [x] 5.1 Mark the follow-up "Report a logout after a refused login …" in item 5 of `docs/development/architecture.md` as done, with the change name and where the agreed behavior lives, and update the follow-up note in the record of the `vaultwarden-totp-login` runs in `docs/development/testing.md`. Verify: no page still names the `Logout:` line after a refused login as an open follow-up.
- [x] 5.2 Run `mise run check` and `openspec validate logout-when-logged-out --strict`. Verify: both pass, the skip report shows only expected skips, and `.github/expected-skips.txt` is unchanged.

## 6. Review fixes

- [x] 6.1 Review of 6 December 2026, C1 (low): the roadmap item 5 in `docs/development/architecture.md` said the change was archived and its behavior in `openspec/specs/`, before task 4.3 and the archive. Reword it as implemented, waiting for the run of `vaultwarden.yml` and the archive, with the behavior in the delta specs until then. Documentation only, no regression test. Verify: the item names no archive that did not happen.
- [x] 6.2 Review of 6 December 2026, C2 (low): the record of the local run in `docs/development/testing.md` pointed to the run of `vaultwarden.yml` "below", and no such record exists yet. Say that the run is not recorded yet, with task 4.3. Documentation only, no regression test. Verify: no link or "see below" points to a record that does not exist.

## Workflow follow-up

- Run the independent code and security reviews as `openspec/config.yaml` requires, after the last task.
- Archive the change after the reviews and the passing run of `vaultwarden.yml`.
