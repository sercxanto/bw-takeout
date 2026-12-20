# Design

## Context

This is session 2 of the [consolidation](../../../docs/superpowers/specs/2026-12-20-consolidation-design.md). The decisions A1, A2 and C9 are taken there; this design names what each removes and how, and does not reopen them. A decision that turns out not to hold during implementation goes back to the maintainer. See proposal.md for the motivation.

What the code does today:

- `verify.Verify(c, ref)` compares the capture with a `capture.Reference` when `ref` is not nil. Every caller in production passes `nil` ([run.go](../../../internal/run/run.go) line 603); only tests pass a reference, built by the fixtures of `internal/capture/capturetest`. `result(withReference)` adds the limits `credential_identity_not_checked` and `attachment_content_not_checked` when there is none, so every stored result already lists them.
- `profile.Store.Leftovers` lists per-run profiles in the profile location and in the former cache location; `run` calls it after the profile is opened and the report prints one line per profile. `.partial` generations in the target are listed by `publish.ListPartial` and are a separate path.
- `backupArgs` defines the flag `account` only to answer with `formerAccounts`, and handles `--` and a flag after a name with messages of their own. A name may start with `-` or `_`, which is why `--` was needed.

## Goals / Non-Goals

**Goals:**

- Remove the code, tests, spec text and document passages that serve the three cases, so that no dead parameter, field, reason code or message stays behind.
- Keep every behavior a user can observe, except the three below that the changelog names: the first character of an account name, the end of the hint for `--account`, and the end of the message "flags come before the account names".

**Non-Goals:**

- The archive format, publishing, offline verification and the Vaultwarden suite stay as they are. The suite compares a seeded inventory of its own and does not use `capture.Reference`; its comments are not touched.
- The test of the committed reference generation of format version 1 (`internal/archive/reference_test.go`, the scenarios "Reference generation …" of `offline-verification`) is not related to the reference inventory and stays.
- B4 to B7 and C8 (own changes), and the rewording of dated user pages (D3, last pass).

## Decisions

### D1. The reference inventory goes (A1)

`Verify(c *capture.Capture) *Result`. Removed from `internal/verify`: `verifier.reference`, `referencePasskeys`, `referenceAttachments`, the helpers that only they call (`keyFingerprint`, `intp` if nothing else uses it), the nine `Reference*` reasons and their entries in `Reasons()`, the parameter of `result`, and the comments that speak of a reference inventory. `result` always adds `LimitAttachmentInventory`, `LimitCredentialIdentity` and `LimitAttachmentContent`; the comments of the two limits name the cause (no independent source of credentials and of attachment content) instead of the missing inventory. The names of the limit codes do not change, so a stored result and the committed reference generation of format version 1 stay as they are.

Removed from the types and fixtures: `capture.Reference`, `ReferenceItem`, `ReferencePasskey`, `ReferenceAttachment`; `Fixture.Reference` with its aliases, the code that records it while the fixture is built (`fixture.go`, `organization.go`), `referenceAttachment`, `passkeySpec.reference`, `setReferencePasskey` and the reference comparison of `diff.go`. A fixture variant that swaps a passkey keeps its change of the documents. `archivetest.Verification` loses its `withReference` parameter. The tests that looped over `withReference` run once. `internal/run/hybrid_test.go` counted items with `len(f.Reference.Items)`; it takes the count from the item list of the fixture.

Kept as evidence of the limits: the tests that show that a swapped passkey and a wrong key pass without a finding and that the result lists the two limits. They move under the scenario "Swapped credential" of "Result lists the standing limits".

*Alternative: keep `Verify` as it is and delete only the call sites in tests.* Rejected: the parameter, the nine reasons and the second code path stay for readers and reviewers, which is what A1 removes.

### D2. The listing of per-run profiles goes (A2)

Removed from `internal/profile`: `Leftover`, `Store.Leftovers`, `ParseName`, `FormerLocation`, `Store.FormerLocation` with its method, `Store.Now` with `now()` (only the listing read the clock), `NamePrefix`, `perRunPattern` and the imports and constants that only they used. `Store` keeps `Location`, `RemoveAll`, `Created` and `chmod`. The comment of `DefaultLocation` on Windows no longer says that the location is also the former one.

Removed from `internal/run`: `Deps.Leftovers`, the call that fills `Outcome.Leftovers.Profiles` and `ProfilesErr`, and the branch of `withDefaults` that set it. The type `Leftovers` keeps `Partials` and `Target`, and `Progress.Leftovers` keeps its name: only the partial generations are left to report, and a rename would touch every recorder of the tests for no gain. In `internal/report`, the lines "Leftover profile" and "Leftover profiles: not listed" go; "Leftover partial" and "Leftovers:   none" stay, the latter when there is no partial generation.

Documentation: the second paragraph of [security](../../../docs/user/security.md#leftovers) goes and the heading stays for `.partial` directories, so that the link from [usage](../../../docs/user/usage.md) holds; the bullet in usage names partial generations only; the row `profile` in [architecture](../../../docs/development/architecture.md) and the line about hashing before and after the listing in [testing](../../../docs/development/testing.md) lose the listing.

The maintainer checks their own systems once, before the code goes (first task). Whoever else ran a development build of 18 November to 6 December 2026 finds the directories by their name `profile-<time>-<random>`; the proposal names the place. The spec requirement is removed with a Reason and a Migration. The Purpose of `bw-profile` names the listing and is edited directly in the main spec when the change is applied, as the schema instructions ask, because a delta does not carry the Purpose of an existing capability.

*Alternative: keep a one-line hint in the documentation for people who ran a development build.* Rejected by A2: the builds were never released, and the maintainer's own check covers the one known case.

### D3. Account names start with a letter or a digit (C9)

`namePattern` in `internal/config` becomes `^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`. It decides all three places that use it: the sections of the file, the arguments of `backup` and `ValidName`. The first character excludes `-`, so an argument that starts with `-` is never a name, and `_`, which has no use of its own and keeps the rule one sentence.

In `backupArgs` of `cmd/bw-takeout/main.go`: the flag `account`, its `listFlag`, the branch for it, `terminated`, the loop that answers "flags come before the account names" and `formerAccounts` go. Then:

- `--account home` is an unknown flag, which `flag` reports, and the command prints its usage with exit status 2, like any unknown flag.
- `backup home --config x` stops flag parsing at `home`, so `--config` and `x` arrive as names. `--config` fails the name check in `config.LoadAll`, which reports "account name argument" without repeating the value, with exit status 2. The call has no message of its own any more; the maintainer's decision calls this an ordinary unknown flag.
- `backup -- -x` has the argument `-x`, which fails the name check in the same way. The literal `--` is consumed by the flag parser and means nothing else.

The check for a name given twice keeps its guard `config.ValidName`, so an invalid argument is still never repeated in a message. The hints that name the other command for the input flags stay.

Documentation: one sentence in [ADR 0010](../../../docs/decisions/0010-configuration-format.md) (a name starts with a letter or a digit, so that no argument that starts with `-` is a name); the name rule in [configuration](../../../docs/user/configuration.md); in [usage](../../../docs/user/usage.md) the paragraph on flags and `--`, and the row for exit status 2. The ADR 0011 line "The former flag `--account` is a usage error that shows the new form" is removed, because it would be false. The maintainer wrote "ADR 0011 unchanged" for the decision itself; this line is not part of it, but the apply session reports the edit so that the maintainer can object.

*Alternative: allow `-` and keep `--`.* This is today's behavior; it needs the terminated-flag logic and a message for each way to get it wrong, which is what C9 removes.

### D4. No new ADR

None of the three is a lasting decision that is hard to reverse or changes an integration boundary, and none touches a security assumption: the standing limits are the ones [ADR 0004](../../../docs/decisions/0004-completeness-verdict.md) already states. The consequence line of ADR 0004 loses the words "Without an independent reference inventory" and says that a swapped passkey and a wrong key pass because no independent source of credentials exists.

### D5. Changelog

The change that users see is the account name: one line under `Changed` for the first character, which also says that the hint for `--account` is gone. A1 and A2 add no line. The line is written from the view of a person who runs the program.

## Risks / Trade-offs

- A configuration file of `v0.1.0-rc.1` with a section such as `[account._x]` is refused after the update → the error names the section, and the changelog line says what to rename. No such name is known; likelihood: plausible but rare.
- A person who ran a development build of 18 November to 6 December 2026 no longer sees the leftover profiles in the report; each holds access tokens and an encrypted vault cache → the maintainer checks their own systems before the removal, and the profile location is named in the proposal. Likelihood: observed once, on development builds only.
- A user who still types `--account home` sees the usage text instead of a hint → accepted; no release had this form.
- The verification loses its only test of an inventory comparison → none of it ran in production, and the tests of the standing limits stay.
- Names removed by mistake that another path uses (`intp`, `timeLayout`, `NamePrefix` of `publish`) → `go vet` and the build fail at once; the publish constant of the same name is a different one and stays.

## Review

Two independent reviews ran after the last task, one for code and one for security, against base `24f81f1`.

- C1 (code, medium, plausible): confirmed. `LoadAll` read the file before it checked the names, so a flag after a name without a file at the default location gave "the configuration file does not exist" instead of the name error that D3 describes. Fixed by R1: the name check comes first; regression tests in `internal/config` and `cmd/bw-takeout`.
- C2 (code, low, observed): confirmed. Two scenarios of the delta had no test of their name, and the proposal did not name the split of "Scope statement and standing limits" or the successor of "Two backup commands". Fixed by R2; no change of behavior.
- C3 (code, low, observed): confirmed. Three comments in `capturetest` still spoke of the reference inventory. Fixed by R3.
- Security review: no finding. Theoretical case: a person other than the maintainer who ran a development build between 18 November and 6 December 2026 is no longer told about a per-run profile with access tokens; accepted by A2 and D2.

