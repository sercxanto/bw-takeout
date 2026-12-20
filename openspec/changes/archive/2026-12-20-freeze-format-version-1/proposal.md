# Proposal

## Why

`v0.1.0` is the first version without a pre-release part, and from it on the layout of a generation is a promise: a backup written today must open with every later version ([ADR 0012](../../../../docs/decisions/0012-versions-and-releases.md), [ADR 0005](../../../../docs/decisions/0005-archive-format.md)). Today that promise is a sentence in two ADRs. Nothing in the specs says which parts of a generation are fixed, and no test fails when a change alters one of them. Format version 1 was redefined twice before the release (`archived-item-list`, `organization-export`), each time knowingly and in a change of its own. After `v0.1.0` the same edit would silently strand every backup that users made before it.

The criteria for `v0.1.0` ask for this change ([releases](../../../../docs/development/releases.md#criteria-for-v010)), and the maintainer decided on 19 December 2026 that ADR 0005 is accepted together with it. The layout has not changed since `v0.1.0-rc.1`: `internal/manifest`, `internal/archive/writer.go`, `internal/archive/reader.go` and `internal/publish` are byte-identical to the tag, so the backups of the candidate are already format version 1 as it will be frozen.

## What Changes

- State in the specs what format version 1 consists of and that it does not change from `v0.1.0` on: the container, the entry names and their order, the attributes of an entry, the format name and version, the required manifest keys, the generation directory name and the markers.
- State which later changes need no new format version (optional additional manifest keys, which readers ignore, and the wording of `RECOVERY.txt`) and which do (anything else about the parts above), and that a program that writes a new version still opens version 1.
- Add a committed reference generation of format version 1, a tar stream with synthetic content and no key, which the tests encrypt to a key made at test time and read with the current reader, `verify` and the age and tar commands. Add a layout test that compares the entry names, their order, the tar attributes and the manifest keys of a freshly written archive with a committed description, so that a change of the layout fails with a message that points to a new format version.
- Accept ADR 0005 and update it, [releases](../../../../docs/development/releases.md), the [limitations](../../../../docs/user/limitations.md) page on pre-releases and the decisions index.
- Add the line for the release notes.
- No change to the program: a backup written after this change is byte-for-byte of the same layout as before. **No BREAKING change.**

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `backup-archive`: a requirement that fixes format version 1 from `v0.1.0` on, with the parts it covers and the rule for later changes.
- `offline-verification`: a requirement that every later version opens and verifies a generation of format version 1, also one written by a release candidate.
- `generation-publishing`: a requirement that the directory name pattern and the two markers are fixed for format version 1.

## Impact

- **Requirements:** the three capabilities above, as added requirements only.
- **Code:** tests and test data only, in `internal/archive` (the reference generation and the layout test) and `internal/publish` (the name pattern and markers). No change to non-test code is planned. If the layout test finds a difference between the code and ADR 0005, the apply session stops and asks, because the freeze would then fix a layout that nobody decided.
- **Documentation:** ADR 0005 (status, the consequences about pre-releases and the freeze), [decisions index](../../../../docs/decisions/README.md), [releases](../../../../docs/development/releases.md) (status of the criteria), [limitations](../../../../docs/user/limitations.md) (pre-releases), the test strategy ([testing](../../../../docs/development/testing.md): coverage rows and the record of this change), [architecture](../../../../docs/development/architecture.md) where it names the format as open, and [CHANGELOG](../../../../CHANGELOG.md).
- **Open evidence:** none manual. The reference generation and the comparison with the tag `v0.1.0-rc.1` are automated or a command with a recorded result. ADR 0003 is already accepted; ADR 0008 stays proposed and goes into the release notes as open.
- **Not in this change:** the Windows archive, the choice of the final release date, and the changelog section `0.1.0`, which the release itself makes.
