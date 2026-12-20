# Proposal

## Why

Three pieces of the product serve a case that no user reaches: a reference inventory that production never passes to the verification, a listing of per-run profiles that only development builds between 18 November and 6 December 2026 created, and a handling of the former `--account` flag that no release had. Each carries code, tests, spec text and documents that a reader has to understand and a reviewer has to keep in line. Removing them now, before `v0.1.0`, costs nothing for users and shortens what later changes have to read. The decisions A1, A2 and C9 are taken in [the consolidation design](../../../docs/superpowers/specs/2026-12-20-consolidation-design.md); this change carries them out.

## What Changes

- **Reference inventory (A1).** `verify.Verify` loses its second parameter. The comparison with a reference inventory, its nine reason codes `reference_*`, the types `capture.Reference*` and the reference part of the test fixtures go. The result always lists the standing limits `credential_identity_not_checked` and `attachment_content_not_checked`; production always produced exactly this. The tests that show that a swapped passkey passes without a finding stay, as evidence of the limits.
- **Per-run profiles of earlier versions (A2).** The run no longer lists profile directories of the form `profile-<time>-<random>`. Gone: `profile.Leftovers`, `Leftover`, `ParseName`, `FormerLocation`, `NamePrefix`, `Store.FormerLocation`, `Store.Now`, `run.Deps.Leftovers`, `Outcome.Leftovers.Profiles` and `ProfilesErr`, the report lines "Leftover profile" and "Leftover profiles: not listed", and the paragraph about such profiles in [security](../../../docs/user/security.md#leftovers). The listing of `.partial` generations in the target stays.
- **Former `--account` flag and names that start with `-` (C9).** An account name starts with a letter or a digit. The hint for `--account` with `formerAccounts`, the handling of a literal `--` and the message "flags come before the account names" go; `--account` becomes an unknown flag, and a flag after a name fails the name check like any other argument that is no account name. Both backup commands stay ([ADR 0011](../../../docs/decisions/0011-backup-commands.md)).
- **BREAKING for a configuration file of `v0.1.0-rc.1` that names an account starting with `-` or `_`.** The first character is now a letter or a digit, so `[account.-x]` and `[account._x]` are refused. The user sees this under Changed in the changelog.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `capture-verification`: removes the requirement "Reference inventory comparison"; "Scope statement and standing limits" is split into "Result states its scope" and "Result lists the standing limits", which no longer speak of a supplied inventory, and the latter takes over the scenario that a swapped credential passes.
- `bw-profile`: removes the requirement "Leftover profiles are reported and never removed".
- `backup-run`: "Report shows the setup and the leftovers" lists leftover partial generations only; "Two backup commands" continues as "Backup commands take their inputs from one source", without the former account flag; the scenario "Flag after a name" of "Accounts of a call are named as arguments" no longer expects the message "flags come before the account names".
- `backup-config`: "Accounts are sections with restricted names" requires a letter or a digit as first character.

## Impact

- **Code:** `internal/verify` (`Verify`, `result`, `Reasons`, reason and limit comments), `internal/capture/model.go`, `internal/profile/profile.go` and the location files, `internal/run` (`Deps`, `Outcome`, `prepare` call site), `internal/report/progress.go`, `internal/config/config.go`, `cmd/bw-takeout/main.go`.
- **Tests:** the reference fixtures in `internal/capture/capturetest`, the callers of `verify.Verify`, `internal/archive/archivetest`, `internal/manifest`, the leftover tests of `internal/profile`, `internal/run` and `internal/report`, the former-flag tests of `cmd/bw-takeout`. The Vaultwarden suite keeps its own seeded-vault inventory, which does not use `capture.Reference`, and is not touched.
- **Documentation:** [limitations](../../../docs/user/limitations.md), [security](../../../docs/user/security.md), [usage](../../../docs/user/usage.md), [configuration](../../../docs/user/configuration.md), [architecture](../../../docs/development/architecture.md), [testing](../../../docs/development/testing.md), and the ADRs [0004](../../../docs/decisions/0004-completeness-verdict.md), [0010](../../../docs/decisions/0010-configuration-format.md) and [0011](../../../docs/decisions/0011-backup-commands.md), each by a sentence.
- **Format and evidence:** the archive format version 1 does not change. The stored verification result is the one production wrote before, so the committed reference generation still verifies. The research notes under `docs/research/` stay unchanged.
- **Open evidence:** the maintainer checks their own systems once for profile directories of the per-run form before the listing goes (A2); the result goes into the pull request description.
