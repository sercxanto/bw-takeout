# Archive Format and Generation Layout

Status: accepted, 20 December 2026, with the change freeze-format-version-1, as the maintainer decided on 19 December 2026

## Context

A backup must be readable years later, offline, with a separately stored key and without this project's software ([requirements](../product/requirements.md)). Each backup gets a new target. Older backups are never overwritten, even with concurrent runs, and an aborted run must not leave a result that looks successful. Plaintext may exist only in process memory and inside the encryption stream ([architecture](../development/architecture.md)). Backup targets include external drives with FAT or exFAT file systems. Users and scripts will rely on the names a generation gets, and every generation written must stay readable by later versions. Changing these choices later is therefore expensive.

## Decision

**Container.** One generation is one tar stream encrypted with age ([ADR 0003](0003-age.md)) in a single file `vault.tar.age`. Every entry is a regular file with mode 0600, owner and group 0 without names, and the creation time of the generation. No local user name, path or host name enters the archive.

**Layout inside the archive.**

```text
RECOVERY.txt
documents/export.json
documents/export.encrypted.json
documents/items.json
documents/items.archived.json
documents/organizations/<org-id>/export.json            (per chosen organization)
documents/organizations/<org-id>/export.encrypted.json  (per chosen organization)
attachments/<item-id>/<attachment-id>
manifest.json
```

The recovery instructions come first and hold no vault data. The four captured documents are stored byte for byte: the plaintext export, the account-bound encrypted export, the default item list and the archived item list. Each of them is required. The two item lists stay separate documents, because a merged list is a document `bw` never wrote. For each organization chosen for the backup, its plaintext and its encrypted organization export follow the four documents, in the order the organizations were chosen, under a directory named by the organization ID; both are required for every organization the manifest lists. Entry names are built from fixed names and validated IDs only, so an organization name never enters a path. Attachments are stored by item ID and attachment ID. Their file names appear only in the manifest, inside the encryption.

**Manifest last.** `manifest.json` is the last entry. It holds the format name `bw-takeout-generation` and version 1, the creation time, the source server and account, the tool and `bw` versions, the item and attachment counts, the list of chosen organizations with ID, name and the item count of their plaintext export, which is empty without one and required, the verification result embedded byte for byte, and size and SHA-256 of every other entry. A reader refuses an unknown format version and ignores unknown additional keys.

**Generation directory.** A generation is a directory `bw-takeout-<YYYYMMDD>T<HHMMSS>Z-<8 hex digits>` in an existing target, with the time in UTC and a random part. It is created with the marker `.partial` and renamed only after the archive is written and flushed. An unverified capture is published with the marker `.unverified`, a failed capture is not published. A directory without `.partial` is complete by construction. No run modifies content that existed before it.

## Alternatives

- **zip instead of tar.** A zip reader needs random access to the directory at the end of the file. A verifier would have to hold the decrypted archive in memory or write it to a plaintext file. tar can be read sequentially from the decryption stream.
- **Manifest first.** The manifest holds the hash of every attachment and the verdict, which are known only after the last attachment. Placing it first forces all attachments into memory at once or a second download.
- **One encrypted file per document and attachment.** Easier partial recovery, but file sizes and counts are visible outside the encryption, and consistency across files needs its own scheme.
- **A flat file per generation with a no-replace rename or a hard link.** Both depend on the file system and are not available on FAT or exFAT. Go's `os.Rename` replaces an existing file on Windows, so it cannot guard a flat file. Creating a directory fails on an existing name on every platform and file system.
- **Markers in a separate status file.** A person listing the target would not see them. A crash between writing the archive and the status file leaves an ambiguous state.

## Consequences

- age and tar alone recover a generation. The recovery test checks this with the age and tar commands.
- Each attachment is held in memory once while it is written, because a tar header states the size before the content. Memory is bounded by the largest attachment.
- Verification reads the whole stream once, with memory bounded by the manifest. Truncation shows only at the end of the stream, so a reader must consume it fully before reporting success.
- Attachment file names, item names and vault content are never visible outside the encryption. The directory name reveals the creation time.
- A crash leaves a `.partial` directory with ciphertext only. It is reported and never removed automatically, because without a lock a dead run cannot be told from a running one.
- Format version 1 is fixed from the first release version on, that is, the first version without a pre-release part (`v0.1.0`) ([ADR 0012](0012-versions-and-releases.md), maintainer decision of 10 December 2026, design D10 of the change [first-release-candidate](../../openspec/changes/archive/2026-12-13-first-release-candidate/design.md)). Fixed are the container and the file name `vault.tar.age`, the entry names and their order, the entry attributes, the format name and version, the ten manifest keys in their order and their meaning, the keys `verdict`, `findings` and `warnings` of the embedded verification result, and the generation directory name with its two markers. The specs state them as requirements: [backup-archive](../../openspec/specs/backup-archive/spec.md), [generation-publishing](../../openspec/specs/generation-publishing/spec.md) and [offline-verification](../../openspec/specs/offline-verification/spec.md) (change freeze-format-version-1).
- Two changes are compatible and need no new format version: an optional additional manifest key, which every reader of version 1 ignores, and other wording of `RECOVERY.txt`, which a reader checks only against its size and hash in the manifest. The embedded verification result may also gain keys, finding codes and names, because readers count its two arrays and do not interpret them. Everything else is a new format version: another entry name or order, a new or removed entry, a key that is removed, renamed, reinterpreted or turned from required into optional or the reverse, another attribute, directory name or marker. A version that writes a new format version still opens version 1, and changing the names or markers needs a superseding ADR.
- Tests hold the fixed parts: `TestFormatVersion1Layout` compares a freshly written archive with literal expectations and names the part that differs, and `TestReferenceGenerationOfFormatVersion1` and the tests next to it read a committed reference generation that `v0.1.0-rc.1` wrote ([testing](../development/testing.md)).
- Format version 1 was redefined once, before any release: the change archived-item-list added `documents/items.archived.json` as a required entry without a new version, because no command wrote a generation yet and the only archives were built inside tests. Archives of the earlier three-document layout are refused.
- Format version 1 was redefined a second time, before any release: the change organization-export added the organization documents under `documents/organizations/<org-id>/` and the required manifest key `organizations` without a new version, because the tool is not in use yet and the only generations come from exercises with synthetic accounts (maintainer decision of 21 November 2026). Manifests of the earlier layout have no organization list and are refused; the key is required rather than read as empty, because reading it as empty would be a compatibility rule for archives nobody relies on.
- `v0.1.0-rc.1` already wrote the layout of format version 1 as it is fixed: the sources of the layout are unchanged since its tag, and a generation it wrote is the reference generation of the tests. Its backups therefore stay readable from `v0.1.0` on. Development builds and later candidates are still test backups: one of them may differ from version 1, and the report and `verify` name every pre-release.
- Directory flushing is not available on Windows, and FAT or exFAT give weak guarantees after a power loss. Offline verification detects the resulting damage but cannot prevent it.

The rules in detail are in the design of the change archive-generation, and for organizations in the design of the change organization-export and [ADR 0008](0008-organization-export.md).
