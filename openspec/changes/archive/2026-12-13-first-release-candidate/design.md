# Design

## Context

See [proposal.md](proposal.md) for the motivation and scope and the specs of this change for the agreed behavior. The decisions below were taken with the maintainer in the explore session of 10 December 2026 unless a decision says otherwise. This is the state the design builds on:

- **The version today.** `internal/run` has `toolVersion()`, which returns `debug.ReadBuildInfo().Main.Version` or `(devel)`. The manifest stores it as `tool.version`. The report names the `bw` version but not the version of the program. `verify` prints the creation time, source, counts and verdict but not the tool version.
- **What Go records.** Tried on 10 December 2026 with Go 1.27.3 in a throwaway clone: a build from a clean checkout of an annotated tag `v0.1.0-rc.1` records `mod github.com/sercxanto/bw-takeout v0.1.0-rc.1` and `vcs.revision`, `vcs.modified=false`. One commit after the tag the same build records the pseudo-version `v0.1.0-rc.1.0.20261210213011-361ec08299f0`. A build with `CGO_ENABLED=0 -trimpath` for `linux/arm64`, `darwin/arm64` and `windows/amd64` works from the Linux runner of the project. A binary installed with `go install …@<tag>` records the tag but no `vcs.*` entries.
- **The repository.** Public on GitHub, no tag, no release. `ci.yml` tests on Linux, macOS and Windows; `checks.yml` runs `mise run lint`; `vaultwarden.yml` runs by hand. Every workflow pins actions by commit and tools by `mise.toml` and `mise.lock`, and `mise.lock` already pins `linux-x64`, `linux-arm64`, `macos-arm64` and `windows-x64`. `internal/tools/repocheck` holds the repository checks and is called through mise tasks.
- **ADR 0005** says "From the first release on, every layout change needs a new format version" and that format version 1 was redefined twice before any release.
- **`releases.md`** says "A binary release must ship the license notices of all of them. Collecting them is a release task". The Go standard library and runtime, which are in every binary under a three-clause BSD license of the Go authors, are not on its list.

## Goals / Non-Goals

**Goals:**

- A tag on `main` is the only manual step of a release, and what the workflow publishes can be checked by a user with a checksum, an attestation and the changelog.
- The same version string appears in `--version`, the manifest, the report and the output of `verify`, from one source.
- A pre-release is visibly a pre-release, to the person who runs it and to the person who later opens its backup.
- Small: no release tool beyond what the project already pins.

**Non-Goals:**

- Windows archives, Homebrew, signed tags, signed or notarized binaries, reproducible builds that two machines compare, and the criteria work of `v0.1.0` beyond a list in `releases.md`.
- A guarantee that a later version opens a backup of a pre-release. The documentation says the opposite.

## Decisions

### D1: The version comes from Go's build information, nothing else

`internal/version` (new, standard library only) holds `Tool() string` (the module version, `(devel)` when the build records none), `Commit() (rev string, modified bool, ok bool)` from `vcs.revision` and `vcs.modified`, `Line()` for `--version` and `IsRelease(v string) bool`. `run.toolVersion` is replaced by `version.Tool`, so the manifest and the report use the one function.

`Line()` reads `bw-takeout v0.1.0-rc.1 (commit 02d25bca7983, go1.27.3, linux/amd64)`. The commit is the first 12 characters, with `+dirty` after it when `vcs.modified` is true, and `commit unknown` for a build that recorded none, such as `go install …@<tag>`.

`IsRelease` accepts `^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$` and nothing else. A pseudo-version, `+dirty`, `(devel)`, a pre-release part and an empty string all fail it, so every build that is not an exact release tag counts as test software. That is deliberate: a user who installs from a commit hash gets the note too.

*Alternatives considered:*

- **`-ldflags "-X …"` with the tag.** Rejected: it adds a second source next to the build information that `go install` and `go version -m` already read, and the two could differ.
- **A version file in the repository.** Rejected for the same reason, and because it would need a commit before every tag.

### D2: The command is a flag, and it is read first

`dispatch` checks `args[0] == "--version"` before the subcommands. With extra arguments it is a usage error. There is no `version` subcommand, because one way is enough and `--version` is what scripts and mise try. The usage text lists it. The command prints to standard output, starts nothing and reads no file.

### D3: Where the version appears

- **Report of a run.** Two setup lines before the login: `Version:     <version>` and, when `IsRelease` is false, `Note:        pre-release or development build; the archive format may still change, so this is a test backup. Make a new backup after an update.` The wording is fixed by a test, so that the note cannot be dropped by accident. `run.Setup` gains the version, and the existing line-by-line report tests gain two lines.
- **`verify`.** One line `Tool:        bw-takeout <version>` from the manifest through `printable.Clean`, and, when `IsRelease` is false, `Note:        written by a pre-release or development build; its format may still change and a later version may not open it`. The package `internal/offline` keeps its dependency test: it may import `internal/version`, which needs no process, no network and no other project package.
- **Manifest.** Unchanged: `tool.name` and `tool.version`.

The exit status never depends on the version, so a script that tests for 0 and 3 behaves as before.

### D4: The release workflow

One file, `.github/workflows/release.yml`, with three jobs. Everything is pinned as in `ci.yml`: actions by commit with the version in a comment, tools through `mise.toml` and `mise.lock`, runner by versioned label.

```text
 tag push v*                                  workflow_dispatch (dry run)
     |                                                 |
     v                                                 v
 +-------+    +-------+    +---------+           check + build only,
 | check |--->| build |--->| publish |           archives as workflow
 +-------+    +-------+    +---------+           artifacts, no release
 read-only    read-only    contents:write
                           attestations:write
                           id-token:write
```

1. **check** (Linux, read access): `repocheck release-tag <tag>` (valid semver, no build metadata), `git merge-base --is-ancestor <tag commit> origin/main`, `gh release view <tag>` must fail (nothing exists yet), `repocheck release-notes <version>` must print a non-empty section, `mise run lint` (which holds the notices check and the changelog check) and `mise run test`. It writes the notes file and passes it on as a workflow artifact.
2. **build** (Linux, read access): checkout with `fetch-depth: 0` and tags, so that Go can name the tag. For each of `linux/amd64`, `linux/arm64` and `darwin/arm64`: `CGO_ENABLED=0 GOOS=… GOARCH=… go build -trimpath -o <dir>/bw-takeout ./cmd/bw-takeout`. For a tag run, `go version -m` of each binary must name the module version equal to the tag and `vcs.modified=false`, else the job fails. The job runs the `linux/amd64` binary with `--version` once. Each archive is a `.tar.gz` made with sorted names, owner 0, a fixed modification time from the commit and `gzip -n`, holding `bw-takeout`, `LICENSE` and `THIRD_PARTY_NOTICES.md` at the top level, so that the same source gives the same bytes on a rerun with the same toolchain.
3. **publish** (only for a tag, the only job with write rights): `sha256sum` over the archives into `SHA256SUMS`, build provenance attestation of the archives, then `gh release create <tag> --verify-tag --notes-file <notes> [--prerelease] <files>`. `--prerelease` is set when the version has a pre-release part. `gh release create` fails for an existing release and so never replaces one. The job uses `GITHUB_TOKEN`, no other secret.

A concurrency group per tag without cancelling keeps two runs for the same tag from racing. The dry run by `workflow_dispatch` lets the maintainer check names, contents and the notes from any branch before the first tag; it cannot check the tag-dependent version assertion, which only a tag run exercises.

*Apply of 10 and 11 December 2026:* GitHub starts a workflow by hand only when its file is on the default branch, so `workflow_dispatch` cannot run `release.yml` before the merge: the dry run of task 4.3 was refused with HTTP 404. With the maintainer's decision of 11 December 2026, a temporary copy `release-dry-run.yml` with a push trigger for the branch ran the dry run and was removed in the next commit. Since then a run is a release run only when it is the push of a tag (`RELEASE` in the jobs `check` and `build`); any other run, also a branch push, is a dry run, and a dry run without a version input names its archives `0.0.0-dry-run`. After the merge, `workflow_dispatch` on `main` is the dry run before a tag.

*Alternatives considered:*

- **GoReleaser.** Rejected: a tool that `mise.lock` does not pin yet, a configuration file larger than the 60 lines of shell this needs, and a second place that decides archive names. Revisit when Windows zips, Homebrew and signing make the shell longer.
- **A matrix of native runners.** Rejected: the program is pure Go with `CGO_ENABLED=0`, `ci.yml` already tests every platform natively, and one toolchain on one runner makes the archives comparable.
- **Draft release, published by hand.** Rejected as one more step; an `rc` is a pre-release anyway, and the tag is public from the push.

### D5: Names that mise and users depend on

Archives are `bw-takeout_<version>_<os>_<arch>.tar.gz` with `<version>` without the `v`, `<os>` `linux` or `darwin` and `<arch>` `amd64` or `arm64`, the pattern that mise's `github` backend recognizes. The executable sits at the top level so that mise finds it without options. `SHA256SUMS` has the format of `sha256sum`. These names are part of ADR 0012, because the documentation, scripts and mise configurations of users depend on them.

The tag is `v` + semantic version, as Go modules require. The pre-release part is dotted, `rc.1`, `rc.2`, `rc.10`, because semantic versioning compares the dotted parts as numbers: `rc1` would sort `rc10` before `rc2`. The changelog headings and the file names write the version without the `v`; the program, the manifest and the tag write it with it. The workflow strips the `v` when it looks for the changelog section.

### D6: The changelog and its tool

`CHANGELOG.md` follows [Keep a Changelog](https://keepachangelog.com): `## [Unreleased]`, then `## [0.1.0-rc.1] - 2026-12-12` and so on, with the six headings the spec names. It is English, written for the user: what a person who runs the program sees. Link references at the bottom are left out: the headings carry the versions and nothing else needs them.

`repocheck changelog` checks the form of the spec. `repocheck release-notes <version>` prints the lines below one version's heading up to the next `## `, and fails for a missing or empty section. A section that holds only entry headings counts as empty (review of 11 December 2026, fix R4). The release text is that output, byte for byte. `mise run lint` runs the first; `release.yml` runs both.

**Who writes the lines.** Each OpenSpec change that users can see brings its own line under `Unreleased`, as a task in its `tasks.md` (decision of 10 December 2026): the line is written when the decision is fresh. The rule is added to the `tasks` rules of `openspec/config.yaml`; the apply session of this change does that with the maintainer's confirmation, because the file is workflow configuration. This change itself adds no line: the first section is written for `rc.1` as one summary.

**Sections of release candidates.** A section for `rc.N` lists what changed since the previous tag. The section of `v0.1.0` summarizes the whole first version again; the sections of the candidates stay as history. For `rc.1`, the section replaces 17 archived changes with a short account of what the program does and does not do, and points to [limitations](../../../../docs/user/limitations.md). Making a release is one commit before the tag: rename `Unreleased` to the version with the date, add a new empty `Unreleased`, push, tag.

### D7: Third-party notices

`THIRD_PARTY_NOTICES.md` is generated, not written. `repocheck notices` writes it and `repocheck notices -check` compares and fails on a difference. The generator asks `go list -deps -json ./cmd/bw-takeout` for each of `linux/amd64`, `linux/arm64`, `darwin/arm64` and `windows/amd64`, takes the union of the modules (the `x/sys` files differ per system, and a later Windows archive needs the same file), reads the license file at the root of each module directory in the module cache (`LICENSE`, `LICENSE.md`, `LICENSE.txt`, `COPYING`, `COPYING.md` or `COPYING.txt`, the first that exists; a module without one fails the run. *Apply of 10 December 2026:* the design named `LICENSE` only, but `github.com/BurntSushi/toml` ships `COPYING`), and adds the Go standard library with `$GOROOT/LICENSE`. The output is sorted by module path and holds the path, the version and the verbatim text.

The Go license is in the file because the standard library and runtime are compiled into every binary under its three-clause BSD license, which asks for the notice with binary distributions. The earlier note in `releases.md` lists only modules and is corrected.

The check needs the module cache; `mise run lint` already runs `go vet` and `go mod tidy -diff`, which fill it. A dependency update by Dependabot changes `go.mod`, so the check fails in the pull request until `mise run notices` ran. That is the point.

*Alternative considered:* ship `go-licenses` output or the `vendor/` licenses. Rejected: another tool and a different file layout; the repository already has a checks tool and 7 modules.

### D8: Which commits and tags are allowed

The workflow refuses any tag that is not on `main`, because the CI of a pull request does not run the release steps and `main` is where checks and review happen. It does not require an annotated or signed tag. The maintainer's checklist in `releases.md` uses `git tag -a`, because an annotated tag carries a message and a date, and says signing is not planned: the attestation of the archives ties them to the workflow and the tagged commit, which a signature on the tag would not add for a user who only downloads a file.

A published tag is never moved or deleted: the Go module proxy keeps its first answer for a version permanently, so a moved tag would give two different programs under one version. A GitHub tag ruleset for `v*` blocks updates and deletions; no workflow can set it, so task 6.1 creates it through the API with the maintainer's approval, and names the web steps as the fallback.

*Review of 11 December 2026 (S1, C4, fix R1):* GitHub runs the `release.yml` of the tagged commit, so the check for `main` is a step of the workflow that the tag brings along. Someone who can push tags could tag a commit on another branch whose workflow leaves the step out, and its archives would pass `gh attestation verify --repo`. The ruleset restricts updates and deletions only, not the creation of tags. The documentation now says that the rule holds as long as only the maintainer can push tags (the maintainer is the only collaborator), and gives the stricter attestation check with `--signer-workflow` and `--source-ref`, which still cannot tell a branch from `main`. Restricting the creation of `v*` tags in the ruleset would make the rule hold against other writers; it is open as a maintainer decision.

### D9: Installation paths and what they prove

Documented in `docs/user/installation.md`, in this order:

1. **mise:** `mise use -g github:sercxanto/bw-takeout@0.1.0-rc.1`. mise takes the archive for the platform from the release; whether it also checks the attestation is not known and is recorded after the first install (open evidence of the proposal). *Task 8.2 of 11 December 2026:* it checks the checksum and the attestation, see Open Questions.
2. **A downloaded archive:** download the archive and `SHA256SUMS`, run `sha256sum --check` (or `shasum -a 256 --check` on macOS), and for the origin run `gh attestation verify <archive> --repo sercxanto/bw-takeout --signer-workflow sercxanto/bw-takeout/.github/workflows/release.yml --source-ref refs/tags/<tag> --deny-self-hosted-runners` (review of 11 December 2026, fix R1: with `--repo` alone any workflow and ref of the repository passes). The checksum file proves that the download is not damaged, not where it came from, because it lives next to the archive; only the attestation ties the archive to the workflow.
3. **`go install github.com/sercxanto/bw-takeout/cmd/bw-takeout@v0.1.0-rc.1`**, which builds from source with Go 1.27.3 or later.

The binary for macOS is unsigned and not notarized. Go signs it ad hoc, which the system needs to run it. A file from a browser carries a quarantine mark and Gatekeeper may stop it (*task 8.3 of 13 December 2026:* it did, for the executable unpacked with `tar` from a browser download, and the binary ran after `xattr -d`; the install with mise was not stopped); the page names `xattr -d com.apple.quarantine` and that mise, `curl` and `go install` do not set the mark. There is no archive for Windows; the page says `rc.2` follows the maintainer's own test and names `go install` as the way on Windows until then, untested.

### D10: ADR 0012 and ADR 0005

The criteria of [CONTRIBUTING](../../../../CONTRIBUTING.md) hold for the tag scheme, the file names and the rule that a tag is never moved: hard to reverse once users have a version, and they fix an integration boundary with mise and the Go proxy. ADR 0012 "Versions and releases" is written as **proposed**, with the decisions D1, D4, D5 and D8, the alternatives named there, and the consequence list: a mistake in a published version is fixed by the next one, the names of the archives are a promise, and a version without a pre-release part is the moment the format freezes.

ADR 0005 changes in place, as earlier changes did: "From the first release on" becomes "From the first release version on, that is, the first version without a pre-release part (`v0.1.0`)", and a line says that pre-releases may still change the format and that their backups are test backups. The decision is the maintainer's of 10 December 2026.

## Risks / Trade-offs

- [The release workflow cannot be tried completely before the first tag] → The dry run by `workflow_dispatch` covers checks, builds, archives and notes. The tag-dependent steps (version assertion, attestation, release creation) run for the first time with `v0.1.0-rc.1`. If one fails before the release exists, the tag stays and the workflow is fixed through a new tag `rc.2`, never a moved tag (D8). The cost is a skipped number, which is what a candidate is for.
- [mise may not find a pre-release or pick the wrong archive] → Names follow the pattern mise documents; the first install from the real release is task 8: the apply session runs the Linux part after the maintainer's tag, and the maintainer sends back the macOS result. A failure ships as `rc.2` and the installation page names `go install` and the manual download meanwhile.
- [A user takes a pre-release for a finished backup tool] → README, SECURITY, installation and limitations say that `rc.1` is for testing, every report and `verify` repeat it, and the format promise starts with `v0.1.0`.
- [A backup made by `rc.1` cannot be opened by a later version] → Accepted (maintainer decision of 10 December 2026) and documented. The vault stays in Bitwarden; the backup is a copy. `verify` of a later version fails on an unknown format version as the spec of `offline-verification` already requires, or, when a candidate changed the layout without a new format version, on entries that do not match the format (review of 11 December 2026, fix R3); the user keeps the version that wrote the backup, whose name is in the output.
- [An attestation proves where a file was built, not that the source is safe] → Documented as what it is. The source is public and reviewed by the apply process, and the workflow refuses tags whose commit is not on `main`; that check is part of the tagged commit's own workflow, so it holds as long as only the maintainer can push tags (review of 11 December 2026, fix R1).
- [The workflow has write rights and a supply chain of actions] → Only the publishing job writes; it uses `GITHUB_TOKEN`; every action is pinned by commit and bumped by Dependabot, as the other workflows. The independent security review of the apply process reads `release.yml` first.
- [A dependency update breaks the notices check in a Dependabot pull request] → Intended, see D7; the pull request needs `mise run notices` and a commit.
- [The Go license text differs between Go versions] → The generator reads the license of the Go that builds. The release job runs the check with the same Go as the build, through `go.mod` and mise.
- [Gatekeeper stops a downloaded binary on macOS] → Documented with the command to lift the mark. Notarization costs an Apple developer account and is not planned.
- [The Windows gap] → `rc.1` says it plainly, and the maintainer's Windows test before `rc.2` decides whether a zip is added by a later change.

## Migration Plan

No release exists, so nothing migrates. Order of work in this change: the version package and command and report lines first, because the workflow's build step asserts them; then the changelog and notices checks, the workflow, and the texts; then a dry run of the workflow on the runner, the tag ruleset, the `rc.1` section of the changelog and the pull request (tasks 4.3 to 7.3); then the maintainer merges and tags, and the apply session checks the release (task 8). The change is archived after the first install from the real release succeeded or its failure is recorded, as `vaultwarden-totp-login` and others were archived after a passing live run. Rollback before the tag is reverting the change; after the tag it is a new version, never a deleted tag.

## Open Questions

- Whether mise verifies the attestation of the `github` backend. *Answered by task 8.2 on 11 December 2026:* yes. mise 2026.12.3 on Linux amd64 fetched the release data, with the asset digest, and the attestation through `mise-versions.jdx.dev`, compared the archive with the digest and logged `✓ GitHub artifact attestations verified`. Its log names no repository, workflow or ref that it requires, so the installation and security pages keep `gh attestation verify` with `--signer-workflow` and `--source-ref` as the stricter check (review of 13 December 2026, S1 and C4).
- Whether the tag ruleset should also restrict the creation of `v*` tags to the maintainer, so that the rule "only commits on `main`" holds against other people with write access (review of 11 December 2026, see D8). *Decided by the maintainer on 13 December 2026:* yes. A second ruleset `release tag creation` (ID 29420820) restricts the creation of `v*` tags, with the repository role admin as the only bypass; it is separate so that the ruleset against updates and deletions keeps an empty bypass list.
- Whether to add `v0.1.0`'s criteria as a checklist file for the later change that freezes the format. `releases.md` lists them now; a spec is not needed yet.

## Review of 11 December 2026

Independent code and security review before the merge, at the maintainer's request (the apply guidance places it after the last task; tasks 8.1 to 8.4 wait for the tag). No finding of high or medium severity.

- **S1 (security) and C4 (code), low, confirmed:** the documentation claimed more for the attestation and for the rule "only commits on `main`" than GitHub enforces. Fixed in the documentation (R1), see D8. The restriction of tag creation is open as a maintainer decision.
- **C1, low, confirmed:** `PreReleaseNote` stood between the doc comment of `Writer.Setup` and the method. Fixed (R2); a comment only, so no regression test.
- **C2, low, confirmed:** the limitations page said a later version fails on an unknown format, which contradicts the rule that candidates may change the layout without a new format version. Fixed (R3), see Risks.
- **C3, low, confirmed:** a changelog section with only entry headings passed the form check and became a release text. Fixed (R4) with `TestChangelogSectionWithOnlyHeadings`, which failed before the fix, see D6.
- **C5, low, confirmed:** the navigator did not name `CHANGELOG.md` and the notices. Fixed (R5).

No finding was rejected.

Second round, with fresh reviewers: R2, R4 and R5 held. Three low findings, all confirmed and fixed in the documentation: the attestation command of the security page and ADR 0012 lacked `--deny-self-hosted-runners` (security S1 and code C1, fix R6); `releases.md` did not say that the rule "only commits on `main`" depends on who can push tags, and the open ruleset decision was not among the open questions (C2, fix R7); the wording of R3 claimed that a failing `verify` means an older candidate and prints the writing version (C3, fix R8). No third round, as the apply guidance says.

## Review of 13 December 2026

Independent code and security review after task 8.4, of the records of the release and the installs. No finding of high or medium severity; five low findings, all confirmed and fixed in the documentation and the records, none rejected.

- **S1 (security), low, confirmed:** the pages said that mise compares the archive with "the checksum GitHub lists", but the log of task 8.2 shows that mise fetched the release data, with that digest, and the attestation only from `mise-versions.jdx.dev`. Fixed (R9), see the open question on mise.
- **C1, low, confirmed:** on the installation page the step against the quarantine mark came after the unpack, copy and run block that it must precede. Fixed with a pointer before the block (R10), see D9.
- **C2, low, confirmed:** the macOS record did not name the outputs that were not reported and claimed a version line that was not reported; the mise check was stated for all platforms on Linux evidence. Fixed (R11).
- **C3, low, confirmed:** task 8.2 checked the mise install with `mise exec` instead of `bw-takeout` on the program search path. Run again as the task says, with the same result, and recorded (R12).
- **C4, low, confirmed:** the security page did not say what the check of mise covers. Fixed (R13).

Second round, with fresh reviewers: R9 to R13 held, and the security review found nothing. Four low findings, all confirmed and fixed in the documentation and the records: "Neither" on the security page after a third check (security note and C1, fix R14), step 6 of the release checklist without the hint to install outside the checkout, whose `mise.toml` sets `locked = true` (C2, fix R15), the macOS version missing from the macOS record, since recorded as 27.2.1 (C3, fix R16), and `MISE_GLOBAL_CONFIG_FILE` described as a directory (C4, fix R17). No third round, as the apply guidance says.
