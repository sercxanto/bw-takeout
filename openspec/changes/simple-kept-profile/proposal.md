# Proposal

## Why

The kept CLI profile of a server has grown a branch for every way a kept profile can turn out unusable: a logout of a login that a killed run left behind, with a second status query and two report lines; a run that ends when the status names another server; a walk over every entry to check owner and hard links; a loop in `run.prepare`; and five replacement reasons. Each branch has its own tests and spec text, and most of them guard cases that only a killed run or a changed system produces. `bw logout` clears local state only and calls no server endpoint ([code notes of 15 November 2026](../../../docs/research/bw-cli-code-notes-2026-11-15.md), item 10), so removing the profile directory has the same effect on the tokens as logging out first. Decisions B4 and B7 of [the consolidation design](../../../docs/superpowers/specs/2026-12-20-consolidation-design.md) fold all of this into one rule; this change carries them out before `v0.1.0`, and before session 5 reworks the logout.

## What Changes

- **One rule for a kept profile (B4).** A kept profile is used only when it is complete (both directories present, the working directory empty), the version query succeeds with it and `bw status` reports unauthenticated for the server of the run. In every other case the run removes it and creates a new one, once. An interrupt ends the run instead, as in every other phase.
- **No logout before the login.** A kept profile found locked or unlocked is replaced, not logged out. The report lines "reused, found logged in" and "reused, found logged in and logged out first" go, and so do the second status query, `ProfileSetup.FoundLoggedIn` and `LoggedOutFirst`, `runner.loginLeft` and `logoutLeft`.
- **Another server replaces the profile.** A kept profile whose status names another server than the run was given no longer ends the run; it is replaced like any other unusable profile. The `data.json` check after the version query of the new profile still ends a run in which `bw` does not use the data directory.
- **No owner and hard link walk.** `checkOwned`, `ErrForeignEntry` and `owner_unix.go` / `owner_windows.go` go. Resetting the reused profile to mode 0700 before the first `bw` process stays.
- **One replacement line.** The five reasons (`ReasonIncomplete`, `ReasonWorkDir`, `ReasonVersion`, `ReasonStatus`, `ReasonStillLoggedIn`), `profile.Reason`, `Profile.Reason`, `ProfileSetup.Reason` and the guard `ErrReplaced` go. The setup line of a replaced profile reads `replaced, the kept profile could not be used, the server will list a new device`.
- **The stray file check stays (B7).** After every `bw` command a file in the working directory fails the command, and teardown does not keep a profile with a file in its working directory. The requirement "A core file left by bw ends the run" of `backup-run` goes; its test becomes a scenario of "Output stays in memory" in `bw-invocation`.
- **Visible:** one line under `Changed` in the changelog. The price is one new device entry on the server after a killed run.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `bw-profile`: "A kept profile that cannot be used is replaced" states the one rule, with scenarios for a profile found logged in and one that names another server; "Profile is readable by the owner only" is removed and continues as "Profile directories are readable by the owner only", without the owner and hard link check and its scenario (a delta cannot drop one scenario from a modified requirement); "Teardown keeps a logged-out profile" states that a file in the working directory removes the profile, which the removed core file requirement carried until now.
- `backup-run`: removes "A profile left logged in is logged out before the login" and "A core file left by bw ends the run"; "Report names the state of the profile" names new, reused or replaced, with one line for a replacement.
- `bw-invocation`: "Output stays in memory" gains the scenario of a core file left during the snapshot.

## Impact

- **Code:** `internal/profile/profile.go` (`open`, `Replace`, `State`, `Reason`, errors), `internal/profile/owner_unix.go` and `owner_windows.go` (deleted), `internal/run/run.go` (`prepare`, `logoutLeft`, `replaceable`, `replace`, teardown), `internal/run/types.go` (`ProfileSetup`, the comment of `PhaseProfileStatus`), `internal/report/progress.go` (`ProfileState`). `internal/bwcli` keeps `ConfirmKeptProfile` and its classes.
- **Tests:** `internal/profile/profile_test.go`, `internal/run/kept_test.go`, `internal/run/crashdump_test.go` (the core file test), `internal/report/report_test.go`, and a new test in the Vaultwarden suite (`internal/e2e`) for a profile left logged in.
- **Documentation:** [security](../../../docs/user/security.md#the-cli-profile-of-a-server), [usage](../../../docs/user/usage.md) (the profile states), [limitations](../../../docs/user/limitations.md#using-bw), [architecture](../../../docs/development/architecture.md) (flow and the `run` row), [ADR 0006](../../../docs/decisions/0006-secret-boundary.md) (profile lifetime and the consequence on a `bw` that ignores the data directory), and [CHANGELOG](../../../CHANGELOG.md).
- **Unchanged:** the lock per profile, one profile per server, the profile location, the `data.json` check, the mode reset, teardown and the logout after a login, the archive format, publishing and offline verification. The logout and the login retry are session 5 (`simple-logout-and-retry`).
- **Open evidence:** that removing a logged-in profile has the same effect on the tokens as `bw logout` rests on code reading of `bw` 2026.10.1 (item 10 of the code notes); the Vaultwarden test of this change shows that the run after a left login succeeds with one new device and no error from the server.
