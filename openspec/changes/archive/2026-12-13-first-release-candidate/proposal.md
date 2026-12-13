# Proposal

## Why

bw-takeout has no release. Its documentation says "do not use with a real vault", `docs/user/installation.md` says "there is no release yet", and the only way to try it is `go install` of a commit hash. The evidence the project still lacks cannot come from the maintainer alone: Bitwarden Cloud has two manual runs, macOS one exercise, Windows none, and other servers and accounts none at all. A pre-release is the way to put the program into other hands and onto other systems while it still says plainly that it is not final.

The explore session of 10 December 2026 settled the shape with the maintainer: a first release candidate `v0.1.0-rc.1` under semantic versioning, with ready-made binaries, installable with mise, a `--version` command, and a `CHANGELOG.md` whose entries are also the text of the GitHub release. Windows is left out of `rc.1` because the maintainer tests it later, before `rc.2`. Homebrew stays out for now. The archive format is not frozen by a release candidate: ADR 0005 says "from the first release on, every layout change needs a new format version", and this change makes "first release" mean the first version without a pre-release part, `v0.1.0`. Until then a backup made by a pre-release is a test backup, and the program and the documentation say so.

## What Changes

- **A `--version` command.** `bw-takeout --version` prints the version, the commit, the Go version and the platform on one line and exits with 0. The version is the one Go records in the binary. A build from a checkout that carries a clean tag reports exactly that tag, which was tried on 10 December 2026 with Go 1.27.3; no build flag is needed.
- **The version is shown where a user reads a result.** The report of `backup` and `backup-standalone` and the output of `verify` name the version of the program, `verify` the one that wrote the generation. When that version is not a release version (a pre-release such as `v0.1.0-rc.1`, a development build, a pseudo-version), a note says that the archive format may still change and that the backup is a test backup. The exit statuses do not change.
- **A release workflow.** Pushing a tag `v<major>.<minor>.<patch>` with an optional pre-release part starts `release.yml`. It refuses a tag that is not valid semantic versioning, a tag whose commit is not on `main`, a tag without a section in `CHANGELOG.md` and a notices file that does not match `go.mod`. It builds the command for Linux amd64, Linux arm64 and macOS arm64, packs each build with `LICENSE` and the third-party notices, writes `SHA256SUMS`, attests the archives with GitHub's build provenance and publishes a GitHub release. A tag with a pre-release part makes a pre-release. The release text is the section of `CHANGELOG.md` for that version. A published tag is never moved or deleted: a mistake is fixed by the next version.
- **Third-party notices.** `THIRD_PARTY_NOTICES.md` holds the license texts of the modules that are linked into the binary and of the Go standard library, which the earlier note in `releases.md` left out. A repository check fails when the file does not match the modules of `go.mod`.
- **A changelog.** `CHANGELOG.md` follows "Keep a Changelog": an `Unreleased` section on top and one section per version. A repository check keeps its form. From now on each OpenSpec change that users can see brings its own line under `Unreleased`, as a task in its `tasks.md`; `rc.1` gets one summary section, not 17 entries.
- **Installation with mise.** The archives are named so that `mise use github:sercxanto/bw-takeout@0.1.0-rc.1` finds the right one. A manual download with a checksum and attestation check, and `go install` with the tag, are documented as well.
- **Texts.** README, SECURITY, `docs/user/installation.md`, `docs/user/limitations.md`, `docs/user/usage.md` and `docs/development/releases.md` say what a pre-release is, which platforms it covers and how to verify a download. A new ADR 0012 records the versioning and the release channel as proposed; ADR 0005 is updated in place.

Not part of this change: Windows binaries (before `rc.2`), a Homebrew tap, signed tags or signed binaries, notarization on macOS, a Cloud or Windows run, the criteria and the work for `v0.1.0` beyond listing them in `releases.md`, and the tag itself. The maintainer merges the pull request and pushes `v0.1.0-rc.1`, and the change is archived after that release worked.

## Capabilities

### New Capabilities

- `tool-version`: how the program names its own version: the `--version` command, the version string in the manifest and in the reports, and the note for a version that is not a release.
- `release-distribution`: what a release consists of and when one is made: the accepted tags, the archives per platform with checksums, provenance and notices, the release text taken from the changelog, and the changelog's form.

### Modified Capabilities

None. The report lines and the output of `verify` gain a line through new requirements; no existing requirement changes its meaning, and the manifest already states the tool version.

## Impact

**Product requirements addressed** ([requirements](../../../../docs/product/requirements.md)): Linux, macOS and Windows are target platforms; `rc.1` covers two of them and says so. Offline readability stays tested through `verify`, which now also names the version that wrote a generation.

**Code:**

- `internal/version` (new): the version of the running program, the commit, the check whether a version is a release version.
- `internal/run`: `toolVersion` moves to the new package; the report writer names the version and the note.
- `internal/offline`: the version of the generation and the note. The dependency test of this package must still pass: the package may import `internal/version` and nothing that starts a process.
- `cmd/bw-takeout`: the `--version` command and the usage text.
- `internal/tools/repocheck`: checks for the changelog and for the notices file, and the extraction of a release text.
- `.github/workflows/release.yml` (new) and `mise.toml` (tasks for the new checks).

**Documentation to update:** `README.md`, `SECURITY.md`, `docs/user/installation.md`, `docs/user/usage.md`, `docs/user/limitations.md`, `docs/user/security.md` (how to verify a download), `docs/development/releases.md`, `docs/development/integrations.md` (the new workflow and its pins), `docs/development/testing.md` (coverage rows and the record of the first release), `docs/development/architecture.md` (roadmap item 6) and `docs/decisions/README.md`.

**Existing ADRs:** [0005 Archive format](../../../../docs/decisions/0005-archive-format.md), proposed: the sentence "From the first release on" is made precise, no other change. [0009 mise](../../../../docs/decisions/0009-mise.md), accepted, is not changed. A new ADR 0012 "Versions and releases" starts as proposed, because the tag scheme, the names of the release files that mise and users depend on, and the rule that a published tag is never moved are hard to reverse once a version is out. 0001 to 0004 and 0006 to 0008, 0010 and 0011 are not touched.

**Open evidence:**

- Whether `mise` finds a pre-release by its exact version and picks the archive by its name on Linux and macOS, and whether it checks the attestation. Only the real release can show it. The workflow's dry run proves the names and contents; the first install from the published release follows the maintainer's tag (task 8), on macOS by the maintainer. If it fails, the fix ships as `rc.2`, which is the purpose of a candidate.
- Whether a binary downloaded with a browser on macOS is stopped by Gatekeeper, since it is unsigned and not notarized. A binary written by `mise`, `curl` or `go install` carries no quarantine mark. The Go linker signs `darwin/arm64` binaries ad hoc, which the system requires to run them. The documentation names the limit, and the macOS check of the first release records what happened.
- The attestation can be verified with `gh attestation verify`, which needs a GitHub login. Without it a user has the checksum file only, which proves no origin. The installation page says so.
