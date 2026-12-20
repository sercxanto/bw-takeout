# Design

## Context

This is session 4 of the [consolidation](../../../docs/superpowers/specs/2026-12-20-consolidation-design.md). The decisions B4 and B7 are taken there; this design names what each removes and how, and does not reopen them. A decision that turns out not to hold during implementation goes back to the maintainer. See proposal.md for the motivation.

What the code does today:

- `profile.Store.Open` locks the profile and, for a kept one, replaces it when a directory is missing (`ReasonIncomplete`) or the working directory is not empty (`ReasonWorkDir`), then walks every entry with `checkOwned` (owner, type, hard links; `ErrForeignEntry` ends the run) and resets the mode with `restrict`.
- `run.prepare` loops: version query, and for a kept profile `ConfirmKeptProfile`. A failure that `replaceable` allows (not interrupted, not `ClassCancelled`, not `ClassStart`) replaces the profile with `ReasonVersion` or `ReasonStatus`; `ClassProfileNotUsed` from the status (another server) ends the run. A status that is not unauthenticated sets `FoundLoggedIn` and `loginLeft`, runs `logoutLeft` within the logout limit, queries the status again, and either continues (`LoggedOutFirst`) or replaces with `ReasonStillLoggedIn`. `Profile.Replace` refuses a second call with `ErrReplaced`.
- `teardown` removes the profile when `loginLeft` is still set. `Profile.Teardown` keeps a profile only when the logout reports logged out, no replacement removal failed, and the working directory is empty.
- `bwcli` fails any command that leaves a file in the working directory with `ClassStrayFile`. `TestBWLeavesACoreFile` in `internal/run/crashdump_test.go` covers the backup-run requirement "A core file left by bw ends the run".

## Goals / Non-Goals

**Goals:**

- One rule decides whether a kept profile is used; everything else replaces it once, with one report line.
- Remove the code, tests, spec text and document passages of the branches B4 names, so that no dead field, reason, error or phase comment stays behind.

**Non-Goals:**

- The logout after a login, its result values, `errLogoutLimit`, `errLogoutSkipped`, `inTeardown`, `logoutDone`, `logoutSkipped`, `logoutReturned` and `Logout.SessionForgotten`: session 5 (`simple-logout-and-retry`, B5 and B6). This change removes only `logoutLeft`, the one logout that B4 makes unnecessary.
- `internal/bwcli`: `ConfirmKeptProfile`, `KeptServer`, the classes `ClassProfileNotUsed` and `ClassOutput` of the status, and the stray file check stay as they are. The `bw-invocation` scenarios of a kept profile that reports another server or no server describe the invocation and still hold.
- The lock, the profile name and location, the mode reset, `Profile.Teardown` and its `removeFailed` guard.
- Renaming test files after behavior (`kept_test.go`), which is session 8 (D4).

## Decisions

### D1. The one rule in `run.prepare` (B4)

`prepare` runs without a loop:

1. Build the client. For a profile in state `reused`, set `KeptServer`.
2. Version query. For a new or replaced profile, any failure ends the run in `PhaseVersion`, as today.
3. For a reused profile: when the version query failed, or `ConfirmKeptProfile` failed, or the status is not `unauthenticated`, and the run was not interrupted, call `p.Replace()`, build a new client without `KeptServer`, and run the version query once more (step 2 for a replaced profile). When the run was interrupted, end with `ErrInterrupted` in the phase that ran, without a replacement.

`replaceable` shrinks to the check `r.ctx.Err() == nil`, inlined or kept as a one-line helper; the exceptions for `ClassCancelled` and `ClassStart` go. `ClassCancelled` only comes from the run's own context, which the interrupt check already covers. A `bw` that cannot start (`ClassStart`) now replaces the kept profile, and the version query of the new profile fails the same way and ends the run; the new profile is kept at teardown because no login started. That costs the kept profile and one device entry once `bw` works again, which is the price B4 accepts for "every other case". The maintainer accepted this on 20 December 2026; `TestBWThatCannotStartKeepsTheProfile` becomes the test of this behavior under a name that says it.

Another server: `ConfirmKeptProfile` still fails with `ClassProfileNotUsed`, and the run now replaces the profile instead of ending. The protection that reason guarded, a `bw` that ignores the data directory, stays in force through the `data.json` check after the version query of the new profile: its data directory is empty, so a `bw` that writes elsewhere leaves no `data.json` there and the run ends with `ClassProfileNotUsed` before the login.

Removed from `internal/run`: the loop, `logoutLeft`, `runner.loginLeft` and the `case r.loginLeft` branch of `teardown`, `ProfileSetup.FoundLoggedIn`, `LoggedOutFirst` and `Reason`. `PhaseProfileStatus` stays, because an interrupt during the status query ends the run in it; its comment no longer mentions a logout.

*Alternative: keep the logout of a left login and drop only the second status query.* Rejected by B4: `bw logout` calls no server endpoint ([code notes](../../../docs/research/bw-cli-code-notes-2026-11-15.md), item 10), so the logout only saves the one new device entry, at the price of a second logout path with its own limit, interrupt and report handling.

### D2. `internal/profile` (B4, B7)

- `open`: a kept profile with a missing directory or a non-empty working directory is replaced, as today, with no reason. `checkOwned` and the call to it go, with `ErrForeignEntry`, `owner_unix.go` and `owner_windows.go`. `restrict` stays and runs for every reused profile.
- `Replace()` takes no argument. `Reason`, its five constants and `Profile.Reason` go. `ErrReplaced` and its check go: `open` replaces only a reused profile and `prepare` replaces only a profile still in state `reused`, so a second call has no caller. `Replace` keeps the check that the lock is held (`ErrReleased`).
- The package comment and the comments of `Open`, `Replace` and `StateReplaced` state the one rule instead of the design decisions D2 to D8 of reuse-cli-profile.

### D3. Report (B4)

`report.ProfileState` maps `new` to `new, the server will list a new device`, `reused` to `reused` and `replaced` to `replaced, the kept profile could not be used, the server will list a new device`. The lines with "found logged in" go.

### D4. The core file test moves (B7)

The requirement "A core file left by bw ends the run" goes from `backup-run`, and its scenario becomes "bw leaves a core file" of "Output stays in memory" in `bw-invocation`. The test `TestBWLeavesACoreFile` already carries the scenario's name and checks the class `ClassStrayFile`, the untouched target and the removed profile, so it stays as it is in `internal/run`; only its comment, if any, names the new place of the scenario. Moving it out of `crashdump_test.go` waits for the file renames of session 8 (D4). The separate replacement reason for a non-empty working directory goes with D2. Teardown that does not keep a profile with a file in its working directory is now stated in "Teardown keeps a logged-out profile" of `bw-profile`, with the scenario that `TestTeardownWithAStrayFile` already covers.

### D5. Vaultwarden suite

One new test in `internal/e2e/kept_profile_test.go`, named after the scenario "Profile left logged in by a killed run": a first backup keeps the profile; the test then logs in with the real `bw` and that profile's data directory (`BITWARDENCLI_APPDATA_DIR`, the password from an environment variable as `seedVault` does), and leaves it logged in, as a killed run would; a second backup in the same state directory exits with status 0 and the verdict `verified`, its setup line names the replaced profile with the new line, its last line is `Profile:     kept`, and the device list over the API holds exactly one device more than after the first run. It shows the price of B4 on a real server and that the server accepts a login from a new profile while the old device is still logged in. `TestTwoBackupsKeepOneDevice` stays unchanged and still shows the reused profile.

### D6. Documents and ADR

- [security](../../../docs/user/security.md#the-cli-profile-of-a-server): the sentences on the owner and hard link check go from the paragraph on modes; "A run that was killed" says that the next run removes the profile and continues with a new one, and the server lists a new device; "A profile that `bw` cannot use" states the one rule, without reasons and without the sentence on another server.
- [usage](../../../docs/user/usage.md): the list of profile states has three entries.
- [limitations](../../../docs/user/limitations.md#using-bw): the device entry bullet names a killed run among the causes of a new device entry.
- [architecture](../../../docs/development/architecture.md): the flow says "for a kept profile the status, and a replacement of a kept profile that cannot be used" instead of the logout of a login left behind.
- [ADR 0006](../../../docs/decisions/0006-secret-boundary.md): in "Profile lifetime" the sentence on a profile found logged in says that the run replaces it; the consequence on a `bw` that ignores the data directory changes: a kept profile that names another server is replaced and the new profile's `data.json` check ends the run, so only the case in which the user's own profile is set to the same server and logged out remains, and the run would then log in with it. No new ADR: the change narrows how an accepted decision is carried out and moves no boundary.
- [CHANGELOG](../../../CHANGELOG.md): one line under `Changed`.

## Risks / Trade-offs

- A killed run costs one new device entry and, on Bitwarden Cloud, an email → accepted by B4; the report names the replacement. Likelihood: plausible, each time a run is killed after its login.
- Without the owner and hard link walk, a file that another local user placed in a kept profile while its mode was wider would receive the tokens of the next login → accepted by B4; it needs a widened mode and a second local user acting in that window, and the mode reset still closes the profile from then on. Likelihood: theoretical; recorded here and not in the user pages, because the user pages no longer promise the check.
- A run on a machine where `bw` cannot start replaces the kept profile → one new device entry once `bw` works again; accepted by the maintainer under D1. Likelihood: plausible, rare.
- A kept profile replaced by mistake because the status query failed for a passing reason (a slow disk, a timeout) → one new device entry; before, the same failure also replaced it (`ReasonStatus`), so nothing changes. Likelihood: plausible, rare.

## Migration Plan

None. A kept profile of `v0.1.0-rc.1` is used or replaced by the one rule; nothing on disk changes form.

## Review

Code review and security review of 20 December 2026, each in a fresh context.

- C1 (low, observed): confirmed. The comments in `internal/run/doc.go` and on `Progress.Setup` still named the logout of a login left behind; rewritten to the one rule (task R.1).
- C2 (low, observed): confirmed, simplification. `TestProfileLoggedOut` named a removed scenario and repeated what `TestTwoRunsReuseTheProfile` checks; deleted (task R.2).
- C3 (low, observed): confirmed. The test of "Reused profile with a wider mode" carried the name of the removed requirement; renamed (task R.3). The rename first failed the Windows job of CI, because the list of expected skips still held the old name; the list now names the new test and drops the deleted `TestReusedProfileWithAForeignEntry` (task R.4).
- C4 (low, observed): confirmed, outside the change. The edit of the apply rule in `openspec/config.yaml` is workflow infrastructure that the maintainer asked for in the apply session; it is committed separately from this change, with no code change here.
- Security review: no observed or plausible finding.
- Theoretical, both reviewers: an interrupt between the return of a status `locked` and the interrupt check in `prepare` ends the run and keeps the kept profile logged in until the next run, which replaces it. Rejected as theoretical; the tokens were already on disk from the killed run.
- Theoretical, security review: without the owner and hard link walk, a file another local user placed in a kept profile while its mode was wider would receive the tokens of the next login. Already accepted under Risks.
- Theoretical, security review: a `bw` that ignores the data directory with the user's own profile set to the same server and logged out; unchanged, stated in ADR 0006.
