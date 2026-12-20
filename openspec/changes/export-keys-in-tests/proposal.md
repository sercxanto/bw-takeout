# Proposal

## Why

Every run compares the keys of both exports with a list of known keys and warns about each key it does not know, about each unknown item type, and about the keys it left out above a cap of 32 per document. The warnings never change the verdict, and no user can act on them: the key is stored byte for byte anyway, and a release of this project has to add it to the list before the warning goes away. Its price is code that walks four documents, a rule that keeps key text out of the report (`<other>`), three requirements with their scenarios, two exceptions in other requirements, a paragraph on the security page and many tests. The signal that matters is for the maintainer: a new `bw` version that changes the export. That signal belongs to the Vaultwarden suite, which runs when the pin of `bw` moves. The decision C8 is taken in [the consolidation design](../../../docs/superpowers/specs/2026-12-20-consolidation-design.md) (session 3), by the maintainer on 20 December 2026; this change carries it out.

## What Changes

- **Unknown export keys: a test only (C8).** The known-key sets move from `internal/capture` into the Vaultwarden suite. The suite reads the plaintext and the encrypted export (and each organization export) from the generation it made, and fails on a key path that its sets do not hold. A new field of a pinned `bw` shows up there, when the pin moves, and not in a user's report.
- **Removed from the product:** the warnings `export_key_unknown`, `export_key_unknown_omitted` and `export_item_type_unknown`, the constant `MaxUnknownKeyPaths`, the key sets and walk in `internal/capture/keys.go` with the `<other>` rule and the identifier rule, `UnknownKey`, `UnknownItemType` and the fields `UnknownKeys` and `UnknownItemTypes` of both export types, the field `item_type` of a finding, and the paragraph on key names in the report.
- **Kept:** every export is stored byte for byte. An item of an unknown type stays unverified through the format check of the encrypted export. The checks that decide the verdict are unchanged, so a user with a newer `bw` relies on them, as [ADR 0007](../../../docs/decisions/0007-bw-versions.md) says after this change.
- **Archives already written:** the verification result of an archive written by `v0.1.0-rc.1` may hold one of the three warnings (the Cloud exercise of 19 December 2026 produced them). `bw-takeout verify` only counts the warnings of a stored result and does not read their codes, so such an archive stays readable and verifiable. The archive format version 1 does not change.
- The line "Removed" under `## [Unreleased]` in the changelog tells users that the three warnings are gone.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `capture-verification`: removes the requirements "Export keys unknown to this project are reported", "Item types unknown to this project are reported" and "Reported key paths hold no content".
- `backup-run`: "Report holds no vault content and no bw text" loses the exception for key paths and its scenario "Key path of an unknown export key".
- `bw-invocation`: "Failures carry a class and no CLI text" loses the exception for key paths.

## Impact

- **Code:** `internal/capture` (`keys.go`, `model.go`, `parse.go`, `doc.go`), `internal/verify` (`verify.go`, `result.go`), `internal/report` only if it names the removed field (`item_type`).
- **Tests:** the unit tests of the key rule go (`internal/capture/keys_test.go`, `keys_internal_test.go`, `internal/verify/exportkeys_test.go`, the three warning cases of `internal/report/report_test.go` and `internal/run/redaction_test.go`). The Vaultwarden suite gains the key check in a new file `internal/e2e/exportkeys_test.go`, replacing `wantNoUnknownExportKeys`, which reads the report.
- **Documentation:** [security](../../../docs/user/security.md) (the section "Key Names in the Report"), [limitations](../../../docs/user/limitations.md) (the bullet on a new key or item type), [ADR 0007](../../../docs/decisions/0007-bw-versions.md), [ADR 0006](../../../docs/decisions/0006-secret-boundary.md) (the exception for key paths), [testing](../../../docs/development/testing.md), [architecture](../../../docs/development/architecture.md) and [integrations](../../../docs/development/integrations.md) where they name the warnings as current behavior.
- **Evidence limit:** the suite seeds logins only (with passkeys, attachments and one archived item), so its check sees only the keys that these items write. The key sets of the other item types stay in the test but no live export exercises them. A new key at one of those places is found by the code notes of the new `bw` version, not by the suite. The design records this as a limitation.
- **Format and evidence:** the archive format version 1 does not change. The research notes under `docs/research/` stay unchanged.
- **Open evidence:** the Vaultwarden suite runs with the pinned `bw` and passes, and runs once with `httpAuthenticationEnabled` taken out of its key sets to show that it fails on the key; the results go into the pull request description.
