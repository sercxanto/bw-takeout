# Design

## Context

This is session 3 of the [consolidation](../../../docs/superpowers/specs/2026-12-20-consolidation-design.md). Decision C8 is taken there, by the maintainer on 20 December 2026. This design names what it removes and how, and does not reopen it. A decision that turns out not to hold during implementation goes back to the maintainer. See proposal.md for the motivation.

What the code does today:

- `internal/capture/keys.go` holds the known keys of each place of the four export documents as a tree (`shape`), the walk `unknownKeys`, the identifier rule `pathKey` with the placeholder `OtherKey`, and `unknownItemTypes`. `parse.go` calls it at the end of both export parsers and counts item types outside `typeObjectKeys` in the plaintext parser.
- `verify.exportKeys` turns the recorded paths into `export_key_unknown` (at most `MaxUnknownKeyPaths` = 32 per document), `export_key_unknown_omitted` and `export_item_type_unknown`. `result.go` holds the codes, the constant and the field `ItemType` of a finding, which only the last warning sets. `Field` is also used by passkey findings and stays.
- The Vaultwarden suite checks the report: `wantNoUnknownExportKeys` fails on a report line with one of the three codes. It runs after the intact backup, the organization backup and the scenario of the calls.
- `typeObjectKeys` also drives the format recognition of an item in both parsers (`parse.go`), so it stays.

## Goals / Non-Goals

**Goals:**

- The product no longer compares export keys. The Vaultwarden suite fails on a key path in the exports of its own backup that its known paths do not hold.
- Nothing a user sees in a verdict changes: no check that decides the verdict is touched.

**Non-Goals:**

- The archive format, publishing, offline verification and what the suite seeds. The seed stays four logins; the suite does not gain item types.
- A check of the exports at run time in another form, for example a count of unknown keys without names. Decision C8 removes the signal from the product.
- The rewording of dated user pages beyond the passages this change touches (D3, last pass).

## Decisions

### D1. The key comparison leaves the product (C8)

Removed from `internal/capture`: `keys.go` with the shapes, `unknownKeys`, `walkKeys`, `pathKey`, `OtherKey`, `maxIdentifierLength` and `unknownItemTypes`; `UnknownKey` and `UnknownItemType` and the fields `UnknownKeys` of `PlaintextExport` and `EncryptedExport` and `UnknownItemTypes` of `PlaintextExport` in `model.go`; the two calls and the `types` map of the plaintext parser; the paragraphs of the package documentation on the key sets and the unknown item types. `anyInt` goes if nothing else calls it. `typeObjectKeys` and the format recognition stay.

Removed from `internal/verify`: `exportKeys` and its call, the three reasons with their entries in `Reasons()`, `MaxUnknownKeyPaths`, and the field `ItemType` of `Finding`, which no other finding sets. The comment of `Field` no longer names an export key path. `internal/report` prints `item_type` for a finding; that line goes with the field.

The verdict does not change, because the three warnings never changed it. An item of an unknown type stays unverified through the format check of the encrypted export, as before.

*Alternative: keep the warnings and add the test next to them.* Rejected by C8: the product then still carries the walk, the rule for key text, the cap and three requirements for a signal that only the maintainer can use.

### D2. The suite reads the exports and fails on an unknown key path (C8)

A new file `internal/e2e/exportkeys_test.go` (build tag `vaultwarden`, like the package) holds the known key paths and the walk. The sets are the ones that move out of `keys.go`: the union of the keys of the export models of `bw` 2026.10.1, 2026.11.1 and 2026.11.2, with the sources in the [code notes of 19 December 2026](../../../docs/research/bw-cli-code-notes-2026-12-19.md#export-keys). A new `bw` version that adds a key makes the suite fail; the maintainer reads the code notes of that version and extends the sets in the same change that moves the pin.

The check opens the generation of the run as `readGeneration` does (the identity file of the run, `archive.Read`) and walks, for each entry that is an export, the keys that the sets cover: the plaintext and the encrypted export of the person, and the two exports of each chosen organization. It fails with the document, the key path and, for a path with an array element, the number of elements that carry it. The walk keeps the rules of the product walk, because they decide what a failure means: the value of an unknown key is not walked, a known key with a value of an unexpected type is not walked, and a known key that is absent is no failure. It needs no identifier rule and no cap: the vault is synthetic and the failure message goes to the test log of the maintainer.

The new function replaces `wantNoUnknownExportKeys` and `exportKeyReasons` at the three call sites (`scenarios_test.go`, `calls_test.go`, `organization_test.go`), takes the generation directory and the identity file where the scenario has them, and is called after the scenario's own checks of the generation. Where a scenario reads the generation already, it passes the same entries rather than decrypting again if that is the smaller change; a second decryption is acceptable.

Unit tests of the walk in `internal/e2e/exportkeys_unit_test.go`, next to the existing `*_unit_test.go` files that need no server: an unknown key at document level, on an item, in a passkey and in a folder or collection is reported with its path; every known key passes, including the data key of a blob item and the key of a legacy item; the value of an unknown key is not walked; a known key with an unexpected value type is not walked. They carry the names of the cases they cover and are the evidence that the check can fail.

*Alternative: put the sets in `internal/capture` as exported test data.* Rejected: a non-test file would keep the sets in the binary, which C8 removes.

*Alternative: also seed items of every type so the suite exercises every set.* Not part of C8; see the first risk below. It would change the seed, the run times and the Vaultwarden evidence, and goes to the maintainer if wanted.

### D3. Documents say what a user can rely on

- [limitations](../../../docs/user/limitations.md): the bullet "What a new key or item type of `bw` means" is rewritten to what holds now: the exports are stored as `bw` wrote them; a key this project does not know is neither reported nor judged; the checks that decide the verdict are the ones listed; the one case that stays verified without a signal is a later `bw` that stores passkeys under a new key in both exports, because both sides then show no passkeys under the known key and the counts agree. The maintainer finds such a change when the pin moves, a user with a newer `bw` does not. The sentence names the Vaultwarden suite and the code notes of each `bw` version as the place where the maintainer finds it.
- [security](../../../docs/user/security.md): the section "Key Names in the Report" goes with its residual-risk paragraph, because no key name reaches an output any more. [ADR 0006](../../../docs/decisions/0006-secret-boundary.md): the failure paragraph loses its one exception, and the sentence that follows it holds without it.
- [ADR 0007](../../../docs/decisions/0007-bw-versions.md): the bullet "Differences in the export fields are reported at run time" becomes: export differences are found when the pin moves, by the Vaultwarden suite and the code notes; a user with a newer `bw` relies on the checks that decide the verdict, which this project does not tie to a version. The bullet "What the client relies on is checked on every run" stays. The Consequences gain one line that a new key of `bw` goes unnoticed at run time, next to the behavior change that already does. The edit is dated 20 December 2026 and cites the maintainer's decision. No new ADR: this updates the consequence of an accepted one and adds no lasting decision of its own.
- [testing](../../../docs/development/testing.md), [architecture](../../../docs/development/architecture.md) and [integrations](../../../docs/development/integrations.md): sentences that describe the warnings as current behavior (the Vaultwarden table row of `TestIntactVaultIsVerified` and `TestOrganizationBackupIsVerified`, the seeding paragraph, the fixture paragraph) name the key check of the suite instead. The line of architecture about "a check of the item lists for unknown keys and item types" among the open items goes, because both the warnings and that open item no longer exist. Rows of dated exercises, such as the Cloud and Windows exercise, stay: they record what a run showed.
- [CHANGELOG.md](../../../CHANGELOG.md): one line under Removed. The line under Fixed that says `bw` 2026.11.2 no longer shows the warning `export_key_unknown` for `httpAuthenticationEnabled` goes, because that release carries no such warning any more and the line would name a message that nobody can see. This is an editorial assumption of this change; the maintainer can keep the line.

## Risks / Trade-offs

- [The suite exercises only the keys of its seeded items: four logins with passkeys, uris and one archived item, and the organization items. The sets for cards, identities, notes, SSH keys, bank accounts, licenses, passports, custom fields and password history stay in the test, but no live export writes them.] → A new key there is found by the code notes of the new `bw` version, which compare the export model classes with the sets. The limitation is recorded in the testing page. A wider seed is a decision of the maintainer.
- [A user with a newer `bw` gets no signal of a new export key, and the case in D3 passes unnoticed.] → The price C8 names. The limitation text says so, with the one case that matters, and ADR 0007 records that the maintainer finds differences when the pin moves.
- [The suite runs when the maintainer or CI triggers it, so a `bw` update between two runs of the suite is not seen.] → The pin moves only through a change, and `vaultwarden.yml` runs on such a change.
- [An old archive of `v0.1.0-rc.1` holds the removed warnings and the field `item_type`.] → `verify` counts the warnings of a stored result without reading their codes, so the archive verifies and the count of warnings stays. A test shows this with a stored result that holds an `export_item_type_unknown` warning; the cause is observed, because the Cloud exercise of 19 December 2026 wrote such an archive.
- [Removing `ItemType` from `Finding` changes the Go type that tests build findings with.] → The compiler finds every caller; the field has no other user than the removed warning and one line of `report_test.go`.

## Review

Independent code and security reviews of 20 December 2026. The security review reported no finding.

- C1 (code, low): comments in the new suite file and the new offline test cite the change and decision C8 although they state the reason. Confirmed, fixed by R1.
- C2 (code, low): the scenario "Key path of an unknown export key" keeps a name that speaks of a key path. Rejected: the test carries the scenario's name by convention, the name still describes the input, and the delta keeps it so that it reads as a modification of the existing scenario; a rename is left to the maintainer.
- C3 (code, low, simplification): the suite repeats the four document names of `capture` as its own constants. Rejected: the four constants keep the key check of the suite independent of the product package whose comparison it replaces.
