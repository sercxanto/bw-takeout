# Design

## Context

See [proposal.md](proposal.md) for the motivation and scope. This is the state the design builds on, checked on 19 December 2026:

- **The layout has not moved since the candidate.** `git diff v0.1.0-rc.1 HEAD` over `internal/manifest`, `internal/archive/writer.go`, `internal/archive/reader.go` and `internal/publish` is empty. In `internal/archive/archive.go`, `recovery.go` and `internal/verify/verify.go` the diff holds the hybrid recipients and identities (`hybrid-age-recipients`) and one sentence of `RECOVERY.txt`; no entry name, attribute or manifest key. A backup of `v0.1.0-rc.1` is therefore already a generation of format version 1 as it is frozen here.
- **What a reader enforces today.** `manifest.Parse` refuses a format name other than `bw-takeout-generation`, a missing or other `format_version`, a missing `organizations` key and a malformed entry list, and ignores unknown additional keys. `archive.Read` accepts only regular files with defined names, requires `RECOVERY.txt` first and `manifest.json` last, and compares every entry with size and SHA-256 of the manifest. `RECOVERY.txt` is not compared with a fixed text, only with its manifest hash.
- **What `verify` reads of the embedded result.** `internal/offline` reads `verdict`, `findings` and `warnings` of the stored result and nothing else; a test checks that these keys exist in the serialized result of package `verify`.
- **What tests exist for the layout.** Many tests of `internal/archive` and `internal/manifest` check single rules, among them the order of entries (`TestEntryOrderAndAttributes`), the earlier layouts that are refused (`TestArchiveOfTheEarlierLayout`) and the recovery with the age and tar commands. No test holds the whole list of names, attributes and manifest keys in one place, and none reads an archive that was written by an earlier program. The two earlier layout changes passed because each was made on purpose; nothing would have stopped an accidental one.
- **What a committed key would cost.** [testing](../../../../docs/development/testing.md) says that no key is committed, and `repocheck` searches for key patterns in the repository. A reference generation therefore cannot be an encrypted file with its identity next to it.
- **ADR 0005 already is the decision.** It says that the format version and the names become a promise and that a new version needs a reader that still opens version 1. The ADR criteria of [CONTRIBUTING](../../../../CONTRIBUTING.md) are met by that ADR, not by this change; this change makes the decision accepted and enforceable.

## Goals / Non-Goals

**Goals:**

- A reader of the specs can tell which parts of a generation are fixed and what a later change may do without a new format version.
- A change of a fixed part fails a test with a message that names the part and points to a new format version, and a version of the program that cannot open an archive of version 1 written today fails a test.
- ADR 0005 is accepted and the criterion of [releases](../../../../docs/development/releases.md#criteria-for-v010) is met.

**Non-Goals:**

- Any change to the layout or to non-test code. If a test of this change finds that the code differs from ADR 0005, the apply session stops and asks (D6).
- Freezing the serialization of the findings, the wording of messages and of `RECOVERY.txt`, the exit statuses and the report. They are governed by their own specs and ADRs and may change without a new format version.
- A compatibility rule for archives of the earlier layouts that were refused before the candidate (three documents, no organization list). Nobody relies on them, as ADR 0005 records.
- A second reader for a future version 2, a migration tool or a version negotiation.

## Decisions

### D1: The freeze is stated in three specs and in ADR 0005, with no new ADR

`backup-archive` holds what a generation of version 1 consists of: the container and entry names, the entry attributes, the manifest keys, the keys of the embedded result that readers use, and the rule for compatible additions. `generation-publishing` holds the directory name and the markers, which it already specifies as behavior; the new requirement adds the promise that they are fixed. `offline-verification` holds the promise that every later version reads version 1. ADR 0005 gets `Status: accepted` with the date, and its consequences are rewritten from "becomes a promise" to what the freeze fixes. The earlier sentences about two redefinitions stay as history.

*Alternative considered:* a new ADR for the freeze. Rejected: ADR 0005 and ADR 0012 already decide it, and a second ADR would split one decision across two documents. The ADR criteria are checked against ADR 0005, which stays the place.

*Alternative considered:* keep the promise in the ADR only. Rejected: that is the state that allowed two silent redefinitions, and a reader of the specs would not learn what a new version is needed for.

### D2: Compatible additions are optional manifest keys and the wording of `RECOVERY.txt`, and nothing else

A later version may add an optional manifest key, because every reader ignores unknown keys (already implemented and tested), and may reword `RECOVERY.txt`, because only its manifest hash is checked. Everything else is a new format version: another entry name or order, a new required entry, a key that is removed, renamed or reinterpreted, a key that turns from required into optional or the reverse, a changed attribute, directory name or marker. The `organizations` key shows the cost of the reverse rule: it is required, so a reader of version 1 refuses a manifest without it, and that is what the frozen contract says.

The embedded verification result keeps `verdict`, `findings` and `warnings`, the keys `verify` reports. Other keys, new finding codes and new document or reason names may appear; a reader counts the entries of the two arrays and does not interpret them.

*Alternative considered:* freeze the whole serialized result. Rejected: the findings are the part of ADR 0004 that is meant to grow with the research on `bw`, and readers of version 1 do not interpret them.

*Alternative considered:* allow new optional entries, ignored by readers. Rejected: `archive.Read` and `verify` refuse an entry that the format does not define, which is a safety rule of ADR 0005 against an archive that carries foreign content. A new entry therefore needs a new version.

### D3: The layout test holds the whole layout in one place, in the words of the spec

`TestFormatVersion1Layout` in `internal/archive` writes the archive of the organization fixture with two attachments and compares, with literal expectations in the test code:

- the entry names and their order,
- for every entry the tar type, mode, owner and group numbers, owner and group names and modification time,
- the top-level keys of the manifest, in order, with `format` and `format_version`,
- the keys `verdict`, `findings` and `warnings` of the embedded result.

A second case writes an archive without an organization and checks that no entry lies under `documents/organizations/`. Every failure message names the part and ends with "a change of this part needs a new format version (ADR 0005)". The expectations are literal rather than read from the reference generation, so that a person who reviews a change sees the layout in the diff and the test does not grow with the code it guards.

*Alternative considered:* a golden text file. Rejected: a second file that a developer regenerates with a flag when the test fails, which is how a layout would change by accident. Literal expectations in code have no update flag.

*Review of 20 December 2026:* the scenario "Layout that differs from version 1" had only the five temporary edits of the code as evidence, so a weakened check would have gone unnoticed. The checks now report through an interface, and `TestFormatVersion1LayoutNamesTheDifference` feeds them changed attributes and manifest keys and expects one difference that names the part and ends with the sentence about a new format version (finding C3). The finding that `TestRewordedRecoveryInstructions` reads the archive without the `verify` command (C7) was rejected: `verify` checks the archive only through `archive.Read`, and `offline.TestReferenceGenerationVerifies` runs `verify` on the reference, whose recovery text is the candidate's and differs from the current one.

### D4: The reference generation is a plaintext tar stream written by `v0.1.0-rc.1`

`internal/archive/testdata/format-v1/generation.tar` is the tar stream, the content that age encrypts, of an archive built with the code of the tag `v0.1.0-rc.1`: the organization fixture, the creation time of the fixtures, an embedded result from the fixture, and the tool version `v0.1.0-rc.1`. It holds synthetic data only. The test encrypts it with `age.Encrypt` to a key made at test time and then:

1. reads it with `archive.Read` and compares every document and attachment with the SHA-256 of its manifest entry and with literal expected values for the counts, the organization and the verdict,
2. verifies it through the code of `verify` with the matching identity and expects the output and exit status of the stored verdict, with the note about a pre-release,
3. decrypts it with the age command and unpacks it with the tar command where both exist, as `TestRecoveryWithStandardTools` does.

A `README.md` next to the file says what it is, that it was written by the candidate, that it is never regenerated and that a failing test means the code broke version 1. There is no flag and no generator in the repository.

The file is produced once, in this change, by a throwaway test in a checkout of the tag `v0.1.0-rc.1` (a git worktree outside the repository directory); the commands are in `tasks.md`. This makes the file evidence for the criterion "a generation of the candidate stays readable", not a product of the code that it guards.

*Alternative considered:* write the reference with the current code. Rejected: it would prove only that the code reads what it writes, and a later change of the writer could regenerate it.

*Alternative considered:* an encrypted file with a committed test identity. Rejected: the repository commits no key, and `repocheck` would have to learn an exception.

*Alternative considered:* a binary tar in a Go test as a byte slice. Rejected: a file with a README is easier to review and to find.

If the tag cannot be built or the fixtures of the tag differ so much that the throwaway test does not work, the fallback is to write the file with the current code, to say so in `README.md` and in the record of the test strategy, and to compare the sources of the layout with the tag by `git diff`, which is the evidence for the claim in the proposal.

*Review of 20 December 2026 and maintainer decision of 20 December 2026:* the first file written by the candidate held the three generated P-256 passkey keys of the fixture in PKCS#8, which the key search did not report because `git grep -I` skips binary files. The file was written again by the candidate's code, with each plaintext passkey key value replaced by `sentinel-passkey-key-value-<n>` before the writer stored the documents, so the repository holds no key. The embedded verification result is the one of the unchanged fixture. `TestReferenceGenerationOfFormatVersion1` now also checks the tar attributes of the reference's entries (finding C5). The design's claim that `mise run lint` covers the reference was corrected in the risks (findings S1 and C6).

### D5: Names and markers get a test in `internal/publish`

`generation-publishing` already specifies the directory name with its markers. A table test with a fixed clock and random source checks the three names of the scenarios and the file name `vault.tar.age`, and that `namePattern` accepts exactly these forms and refuses another marker, a lowercase `t` or `z`, uppercase hex digits and a random part of another length. The package may already have such a test; the task maps the scenarios to the existing tests first and adds only what is missing.

### D6: The tests stop the change if they disagree with ADR 0005

The layout test is written from ADR 0005 and the specs, not from the code. If it fails on the current code, the code or the ADR is wrong, and the freeze would fix the wrong one. The apply session stops at that point and gives the maintainer the difference, with options: change the ADR text to the code, or change the code and take a new format version only if the difference has shipped in a candidate. That is the same rule as the proposal.

### D7: The documents move from "planned" to "fixed"

ADR 0005 is accepted by the maintainer's decision of 19 December 2026, recorded in the ADR with the date of this change's archive. [releases](../../../../docs/development/releases.md) marks the criterion done and keeps ADR 0008 as the open ADR for the release notes. [limitations](../../../../docs/user/limitations.md#pre-releases) says that a candidate's backups of format version 1 stay readable, and that `rc.1` has the layout of version 1; the sentence that a later version may not open them stays for development builds and for later candidates. The [architecture](../../../../docs/development/architecture.md) page names the format as fixed from `v0.1.0`. The user text in [recovery](../../../../docs/user/recovery.md) needs no change, since the recovery steps do not depend on the freeze; the task checks this.

*Review of 20 December 2026:* the `Note:` line that the report and `verify` print for every pre-release still says that the format may change, also for a backup of `v0.1.0-rc.1`, and so does a sentence of the accepted ADR 0012 (finding C1). Changing the note is a change of program code and of the spec tool-version, beyond this change. The limitations page now says that the note is the same for `v0.1.0-rc.1` and that its part about the format no longer applies there. The maintainer decided on 20 December 2026 that the note and ADR 0012 are changed in a later change before `v0.1.0`, and accepted ADR 0005.

## Risks / Trade-offs

- [The freeze fixes a layout with a flaw that nobody has seen] → The review of the layout before the freeze is the proposal, the specs and the review of this change, and the list of known weaknesses in ADR 0005's consequences is read again in the task for the ADR. A flaw found later costs a format version 2 with a reader of version 1, as ADR 0005 already says.
- [The reference generation holds data that looks like a secret] → It holds the synthetic values of `capturetest` only, which carry the word `sentinel` where they stand for secrets. A key is made at test time and never written to a file of the repository. The key search of `repocheck` uses `git grep -I` and skips binary files, so it does not cover the reference; the file was searched once with `grep -a` for every pattern of the search instead (review of 20 December 2026, see D4).
- [A binary file in the repository] → About the size of the fixture archive, a few kilobytes, with a README. It is the only way to hold an archive that was written by another version of the code.
- [`TestFormatVersion1Layout` and the reference file break when the fixtures of `capturetest` change] → The layout test builds its archive from the fixture, so a changed fixture can change counts but not names, attributes or keys, which the test compares. The reference file does not use the fixture at test time; its expected values are literal.
- [The layout test looks like a wall that blocks a good change] → That is its purpose. The message tells a developer what to do: a new format version with a reader for version 1 and a superseding or amending ADR.
- [The rc.1 build fails because its dependencies are gone] → The module proxy keeps them, and `go.sum` at the tag pins them; the fallback in D4 applies otherwise.

## Migration Plan

None for users: the program writes the same layout before and after. The change adds tests and data and edits documents. No rollback is needed beyond reverting the commit.

## Open Questions

None that change the specs or the tasks. Whether `v0.1.0` ships a Windows archive stays with the maintainer and does not depend on this change.
