# Tasks

## Recommended apply setup

Model `claude-opus-5-5` at effort `medium`: the change removes branches from `internal/profile` and `internal/run` and rewrites one function, `run.prepare`, whose order of version query, status query, interrupt check and replacement must come out exactly as design D1 says; the compiler and the existing tests catch a missed caller, and one Vaultwarden test is new. A faster model risks a wrong order in `prepare`; a higher effort adds little.

## 1. Profile package (B4, B7)

- [x] 1.1 In `internal/profile/profile.go`, remove `Reason`, its five constants, `Profile.Reason`, `ErrReplaced` with its check, `ErrForeignEntry` and the call to `checkOwned`; `Replace()` takes no argument and keeps the `ErrReleased` check. Delete `owner_unix.go` and `owner_windows.go`. Rewrite the package comment and the comments of `Open`, `open`, `Replace` and `StateReplaced` to state the one rule (design D2). Verify: `go build ./internal/profile/` passes, and `GOOS=windows go vet ./internal/profile/` and `GOOS=darwin go vet ./internal/profile/` are clean.
- [x] 1.2 Update `internal/profile/profile_test.go`: delete `TestReusedProfileWithAForeignEntry` and `TestReplaceOnce`; `TestFileLeftInTheWorkingDirectory` and `TestIncompleteProfileIsReplaced` check the state `replaced` and no reason; `TestTeardownWithAStrayFile` becomes the test of the scenario "File in the working directory at teardown" under that name. Verify: `go test ./internal/profile/...` passes, and `TestReusedProfileIsReadableByTheOwnerOnly` still passes (the mode reset stays).

## 2. Run and report (B4)

- [x] 2.1 Rewrite `run.prepare` without the loop as design D1 describes: version query; for a reused profile `ConfirmKeptProfile`; on a failure of either or a status other than `unauthenticated`, end with `ErrInterrupted` when `r.ctx.Err() != nil`, otherwise `p.Replace()` and one version query with a new client without `KeptServer`. Remove `logoutLeft`, `runner.loginLeft`, the `case r.loginLeft` branch of `teardown`, the `ClassCancelled` and `ClassStart` exceptions of `replaceable` (keep at most the interrupt check), `replace`'s reason parameter, and `ProfileSetup.FoundLoggedIn`, `LoggedOutFirst` and `Reason` in `types.go`; update the comment of `PhaseProfileStatus`. Verify: `go build ./...` shows only the callers in `internal/report` and in tests as errors.
- [x] 2.2 In `internal/report/progress.go`, `ProfileState` returns `new, the server will list a new device`, `reused`, or `replaced, the kept profile could not be used, the server will list a new device`. Update the cases in `internal/report/report_test.go` (remove the two "found logged in" cases). Verify: `go test ./internal/report/...` passes.
- [x] 2.3 Update `internal/run/kept_test.go` to the one rule, each test named after its scenario: `TestProfileLeftLockedByAKilledRun` becomes `TestProfileLeftLoggedInByAKilledRun` (status `locked` → state `replaced`, no `logout` in the fake's record before `login`, the run logs in with the new profile and keeps it); `TestKeptProfileReportsAnotherServerInTheRun` becomes `TestKeptProfileNamesAnotherServer` (replaced, the run continues and publishes); `TestInterruptDuringTheLogoutBeforeTheLogin` becomes `TestInterruptDuringTheStatusQueryOfTheKeptProfile` (ends as interrupted, the profile is not replaced and still exists); `TestBWThatCannotStartKeepsTheProfile` becomes `TestBWThatCannotStartReplacesTheProfile` (replaced once, the run ends in `PhaseVersion`, no login, the new profile exists afterwards). Delete `TestLogoutBeforeTheLoginFails` and `TestLogoutBeforeTheLoginHangs`; in `TestTwoRunsReuseTheProfile` the third run, which found the profile logged in, expects the line of a replaced profile. Keep `TestVersionQueryFailsWithTheKeptProfile`, `TestTheNewProfileFailsAsWell`, `TestKeptProfileWithoutServerIsReplaced`, `TestReplacementRemovalFailsInTheRun` and `TestFailedReplacementIsNotKept` with the new report line. Verify: `go test -race ./internal/run/...` passes, and `TestProfileLeftLoggedInByAKilledRun` fails when the logout before the login is put back (try once, then restore).
- [x] 2.4 Confirm the removals with one search: `grep -rn 'FoundLoggedIn\|LoggedOutFirst\|loginLeft\|logoutLeft\|ReasonIncomplete\|ReasonWorkDir\|ReasonVersion\|ReasonStatus\|ReasonStillLoggedIn\|ErrForeignEntry\|checkOwned\|ErrReplaced\|found logged in' --include=*.go .` finds nothing. Verify: the output is empty and is named in the pull request description.

## 3. Stray file check (B7)

- [x] 3.1 Keep `TestBWLeavesACoreFile` in `internal/run/crashdump_test.go` as the test of the scenario "bw leaves a core file" of `bw-invocation` (design D4); change only a comment that names the former `backup-run` requirement, if one does. Verify: `go test ./internal/run/ -run 'TestBWLeavesACoreFile' -v` passes, and `grep -rn 'core file left by bw' --include=*.go .` finds nothing.

## 4. Vaultwarden suite

- [x] 4.1 Add `TestProfileLeftLoggedInByAKilledRun` to `internal/e2e/kept_profile_test.go` as design D5 describes: a first backup, then `bw login <email> --passwordenv <var> --raw` with `BITWARDENCLI_APPDATA_DIR` set to the kept profile's data directory (reuse the helpers of `seed_test.go`; the session key is never printed), then a second backup in the same state directory. Expect exit status 0, the verdict `verified`, the setup line ending in `(replaced, the kept profile could not be used, the server will list a new device)`, the last line `Profile:     kept`, `wantKeptProfile`, and exactly one device more over `GET /api/devices` than after the first run. Add its row to the table of the Vaultwarden tests in [testing](../../../docs/development/testing.md). Verify: `go vet -tags vaultwarden ./...` is clean and the suite passes locally with `mise run vaultwarden`, including `TestTwoBackupsKeepOneDevice`.

## 5. Documents and changelog

- [x] 5.1 Update the user pages as design D6 says: [security](../../../docs/user/security.md#the-cli-profile-of-a-server) (modes paragraph without the owner and hard link check; "A run that was killed"; "A profile that `bw` cannot use" as the one rule, without reasons and without the sentence on another server), [usage](../../../docs/user/usage.md) (three profile states), [limitations](../../../docs/user/limitations.md#using-bw) (a killed run causes a new device entry). Verify: `grep -rn 'found logged in\|logged out first\|hard link\|stayed logged in\|ends the run before the login' docs/user` finds nothing about the profile, and `go test ./cmd/bw-takeout/...` (the doc tests) passes.
- [x] 5.2 Update [architecture](../../../docs/development/architecture.md) (flow and the `run` row) and [ADR 0006](../../../docs/decisions/0006-secret-boundary.md) ("Profile lifetime" and the consequence on a `bw` that ignores the data directory), as design D6 says. Verify: `grep -n 'logout of a login left behind\|logs it out before its own login' docs/development/architecture.md docs/decisions/0006-secret-boundary.md` finds nothing, and a read of both passages matches design D1.
- [x] 5.3 Add one line under `### Changed` of `## [Unreleased]` in [CHANGELOG.md](../../../CHANGELOG.md), from the view of a person who runs the program: a kept CLI profile that a killed run left logged in, that names another server, or with which `bw --version` or `bw status` fails is now replaced by a new one instead of being logged out first or ending the run; the report says `replaced, the kept profile could not be used`, and the server lists one new device. Verify: `go run ./internal/tools/repocheck changelog` passes.

## 6. Integration checks

- [x] 6.1 Run the full checks: `mise run check` (or `gofmt -l .`, `go vet ./...`, `go vet -tags vaultwarden ./...`, `go test -race ./...`, `go run ./internal/tools/repocheck fmt`) and `openspec validate simple-kept-profile --strict`. Verify: all pass; put the commands and their result into the pull request description, not into `docs/development/testing.md`.

## Review fixes

- [x] R.1 (C1) The comments of step 2 in `internal/run/doc.go` and of `Progress.Setup` in `internal/run/types.go` state the one rule instead of the logout of a login left behind. Comments only; no test.
- [x] R.2 (C2) Delete `TestProfileLoggedOut`, whose scenario "Profile logged out" this change removes; `TestTwoRunsReuseTheProfile` and `wantNoLogoutBeforeLogin` cover the order. A removal; no new test.
- [x] R.3 (C3) Rename `TestReusedProfileIsReadableByTheOwnerOnly` to `TestReusedProfileWithAWiderMode`, the scenario of the added requirement "Profile directories are readable by the owner only". Name only; no new test.
- [x] R.4 (C3) `.github/expected-skips.txt` names the renamed test, so that its skip on Windows stays allowed, and no longer lists the deleted `TestReusedProfileWithAForeignEntry`. The Windows job of CI checks it.

## Workflow follow-up

- Review: the apply session runs the two independent reviews required by `openspec/config.yaml`, and records them in the section "Review" of design.md.
- Archive the change after the review; the archive copies the deltas into `openspec/specs/`.
