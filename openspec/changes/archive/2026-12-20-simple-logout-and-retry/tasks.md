# Tasks

## Recommended apply setup

Model `claude-opus-5-5` at effort `medium`: the change removes more than it adds, but it rewrites the signal handling, the teardown logout and the stop of a call, where the order of cancel, logout, status query and removal must come out exactly as designs D1, D2 and D6 say, and it touches about a dozen test files; the compiler and the existing tests catch a missed caller, and a higher effort adds little.

## 1. Logout in bwcli and run (B5)

- [x] 1.1 In `internal/bwcli/ops.go`, `Logout` runs `bw logout`, forgets the session key and returns the error unchanged, without a status query; its comment says the caller decides with a status query (design D1). Remove the tests of the logout class in `internal/bwcli/ops_test.go` and `core_test.go`; keep or add one test that the key is forgotten after a failed logout and that a following `Status` receives no session key ("Command after logout"). Verify: `go test ./internal/bwcli/...` passes and `grep -n 'statusClass' internal/bwcli/ops.go` finds nothing.
- [x] 1.2 In `internal/run`, add `logOut(ctx, client) Logout` as design D1 describes; change `Logout` in `types.go` to `Result` with the three values `LogoutNotNeeded`, `LogoutOK`, `LogoutFailed`, `Reason` with the four reason constants, `Duration`, and `LoggedOut()`. Use it in `teardown` and in place of `logoutRefused`. Remove `logoutResult`, `errLogoutSkipped`, `Logout.Class`, `Logout.SessionForgotten`, `logoutReturned` and its helper in `export_test.go`, and `TeardownComplete`. Verify: `go build ./internal/run/` passes; callers in `internal/report` and tests are the only errors left.
- [x] 1.3 Replace `inTeardown`, `logoutDone` and `logoutSkipped` with a signal counter as design D2 describes; the second signal cancels `teardownBase` with `errSecondInterrupt`; `Interrupt.LogoutSkipped` becomes `Again`. Verify: `go vet ./internal/run/` is clean.
- [x] 1.4 Update the tests in `internal/run` to the one question, each named after its scenario: `teardown_test.go`, `logout_status_test.go` (`TestLoginRefusedByTheServer`, `TestPublishedGenerationLogoutReportsNoLogin`, `TestPublishedGenerationLogoutRefusedWhileLoggedIn` with the reason "bw is still logged in", a test of "Status query after a failed logout fails" with the reason "the status query failed", `TestStatusQueryAfterTheLogoutHangs` with "stopped at the limit", `TestSecondInterruptDuringTheStatusQuery` with "stopped by the second interrupt"), `interrupt_test.go` (`TestFirstInterruptDuringTheLogout` expects the logout not stopped and the profile kept; `TestSecondInterruptDuringTheLogout` and `TestSecondInterruptBeforeTheLogout` expect the reason of the second interrupt and the removed profile; `TestInterruptMessagesOnStandardError` the new messages), `reviewfix_test.go` (`TestLogoutResultByCause` and `TestLogoutResultOfNotLoggedIn` become one table test of `logOut`'s reasons; delete `TestSignalAfterTheLogoutReturned` and `TestFailureBeforeAnInterruptDuringTheLogout` if it tests only the removed flags), `order_test.go`, `organization_test.go` and `call_test.go` (`TestSecondInterruptDuringTheLogoutOfTheFirstAccount`). Verify: `go test -race ./internal/run/...` passes, and `TestFirstInterruptDuringTheLogout` fails when the first signal cancels `teardownBase` (try once, then restore).

## 2. Report and exit status (B5)

- [x] 2.1 In `internal/report`, `ExitStatus` gives 4 only for a published generation with `RemoveErr != nil`; the summary drops `, logout failed`; `teardown` prints the four logout lines of design D4; `InterruptMessage` gives the two messages of design D2; the comment of `ExitIncompleteTeardown` names a profile that could not be removed (design D3). Update `report_test.go` and `call_test.go`, with cases for "Published generation, logout failed" (status 0), "Published generation, profile not removed" (status 4), "Unverified and a failed logout" (call status 3), "Verified with a failed logout" (no note) and each logout line. Verify: `go test ./internal/report/... ./internal/tools/cloudcheck/...` passes.
- [x] 2.2 Confirm the removals: `grep -rn 'LogoutSkipped\|LogoutNotLoggedIn\|loggedOut()\|logoutResult\|errLogoutSkipped\|inTeardown\|logoutDone\|logoutReturned\|SessionForgotten\|TeardownComplete\|skipped by the interrupt\|stopped at the limit (\|reported no login\|logout failed' --include=*.go .` finds nothing outside `internal/tools/loginprobe`. Verify: the output is named in the pull request description.

## 3. Login retry and the end of the call (B6)

- [x] 3.1 In `internal/run/question.go`, remove `endOfInputGrace` and its wait; the end of input ends the line and counts as no at once (design D5). Delete `TestInterruptThatFollowsTheEndOfInput` in `retry_test.go`; keep `TestRetryQuestionEndsItsLineAtTheEndOfInput`. Verify: `go test -race ./internal/run/ -run 'Retry|Answer|EndOfInput' -v` passes.
- [x] 3.2 In `internal/run/call.go`, replace `endedAtAPrompt` with `endsTheCall` (failure in `PhaseLogin` and not `refusedByBW`), and let the switchboard end the call on a stop without `out.Interrupted()`, renaming its field `interrupted` to `ended` (design D6). Cut the comment of `refusedByBW` to its reason. Update `TestLoginWithoutASessionKeyEndsTheCall` and `TestCtrlCAtAPromptOfBWEndsTheCall` (no `Interrupted.` message), and add `TestLoginWithoutATerminal` (the second account not started, no message of an interrupt) and `TestThreeRefusedLoginsOfTheFirstAccount` (the second account starts its login). Verify: `go test -race ./internal/run/...` passes, and `TestLoginWithoutATerminal` fails when `endsTheCall` is put back to the two cases of `endedAtAPrompt` (try once, then restore).

## 4. Vaultwarden suite

- [x] 4.1 In `internal/e2e/login_failure_test.go`, `loginRefusedLogout` becomes `not needed (` with its comment; in `internal/e2e/calls_test.go`, `TestCtrlCAtAPromptEndsTheCall` also checks that standard error holds no line `Interrupted.` (design D7). Update the rows of both tests in [testing](../../../docs/development/testing.md) and the paragraph "Failure scenarios". Verify: `go vet -tags vaultwarden ./...` is clean and `mise run vaultwarden` passes locally; name the result in the pull request description.

## 5. Documents and changelog

- [x] 5.1 Update [usage](../../../docs/user/usage.md), [limitations](../../../docs/user/limitations.md#interrupting-a-backup) and [security](../../../docs/user/security.md) as design D8 says, describing the current state without dates. Verify: `grep -rn 'skip the logout\|Skipping the logout\|skipped by the interrupt\|reported no login\|logout failed\|stopped at the limit (' docs/user` finds nothing, the exit status table of usage names status 4 only for a profile that could not be removed, and `go test ./cmd/bw-takeout/...` (the doc tests) passes.
- [x] 5.2 Add lines under `### Changed` of `## [Unreleased]` in [CHANGELOG.md](../../../CHANGELOG.md), from the view of a person who runs the program: exit status 4 now means only that the CLI profile could not be removed, and a failed logout with a removed profile ends with the status of the verdict; the `Logout:` line reads `ok`, `not needed` or `failed (<reason>)`; a second Ctrl-C stops the logout like its limit, and a first Ctrl-C during the logout no longer skips it; in a call over several accounts, a login failure other than a refused login ends the call, and later accounts are not started. Verify: `go run ./internal/tools/repocheck changelog` passes.

## 6. Integration checks

- [x] 6.1 Run the full checks: `mise run check` (or `gofmt -l .`, `go vet ./...`, `go vet -tags vaultwarden ./...`, `GOOS=windows go vet ./...`, `go test -race ./...`, `go run ./internal/tools/repocheck fmt`) and `openspec validate simple-logout-and-retry --strict`. Verify: all pass; put the commands and their result into the pull request description, not into `docs/development/testing.md`.

## Review fixes

- [x] R1 (C1) Add the Windows caveat to the first Ctrl-C in [limitations](../../../docs/user/limitations.md#interrupting-a-backup): the console sends that Ctrl-C to `bw logout` as well, so the status query decides and the profile can be removed. Documentation only; behavior unchanged.
- [x] R2 (C2) Add tests named after the scenarios "Successful logout" (`TestSuccessfulLogout`), "Verified with a failed logout" (`TestVerifiedWithAFailedLogout`) and name "Logout without a login" on `TestLoginRefusedByTheServer`.
- [x] R3 (C3) Use the current form `failed (bw is still logged in) (1 s)` in the fixture of `TestEvaluateLogoutNotOk` in `internal/tools/cloudcheck`.
- [x] R4 (C4) Rewrap the switchboard comment in `internal/run/call.go` and group the imports of `internal/run/export_test.go`.

## Workflow follow-up

- Review: the apply session runs the two independent reviews required by `openspec/config.yaml`, and records them in a section "Review" of design.md.
- Archive the change after the review; the archive copies the deltas into `openspec/specs/`.
