# Versions and Releases

Status: accepted

Accepted by the maintainer on 19 December 2026.

## Context

bw-takeout had no release: the only way to run it was `go install` of a commit. Testers on other systems need ready-made binaries that say plainly that they are not final, and later versions need a way for a user to see which version wrote a backup. Once a version is out, its tag, the names of its files and the rule for how a mistake is corrected are hard to change: the Go module proxy keeps the first answer for a version permanently, mise and the scripts of users look up archives by name, and a user who verified a download relies on the file not changing under the same version. That makes the scheme a lasting decision at an integration boundary, which meets the criteria of [CONTRIBUTING](../../CONTRIBUTING.md): hard to reverse once users have a version, and it fixes the boundary with mise, the Go module proxy and GitHub releases.

## Decision

- **Tags are `v` plus a semantic version 2.0.0 without build metadata.** Release candidates carry a dotted pre-release part, `v0.1.0-rc.1`, `v0.1.0-rc.2`, so that `rc.10` sorts after `rc.2`. A tag with a pre-release part makes a GitHub pre-release; a tag without one makes a release. The first release version is `v0.1.0`; from it on, the archive format is fixed, see [ADR 0005](0005-archive-format.md).
- **The version string comes from Go's build information, nothing else.** The program names the module version that Go recorded in the binary in `--version`, in the report of a run, in the manifest as `tool.version` and in the output of `verify`. A build from a clean checkout of a tag records the tag. No `-ldflags` and no version file. Every version that is not a plain `v<major>.<minor>.<patch>` counts as test software, and the report and `verify` say so.
- **One archive per platform, with fixed names.** `bw-takeout_<version>_<os>_<arch>.tar.gz`, with the version without its `v`, `<os>` `linux` or `darwin`, `<arch>` `amd64` or `arm64`, holding `bw-takeout`, `LICENSE` and `THIRD_PARTY_NOTICES.md` at the top level, and a file `SHA256SUMS` in the format of `sha256sum`. These names are what `mise use github:sercxanto/bw-takeout@<version>` finds. A new platform adds an archive by a change; a name is never changed for an existing platform.
- **A tag on `main` is the only manual step.** The workflow `release.yml` checks the tag, that its commit is on `main`, that no release exists and that `CHANGELOG.md` has a section for the version, builds and packs on one Linux runner, attests the archives with GitHub's build provenance and publishes the release with the changelog section as its text. Only its publishing job has write rights.
- **A published tag is never moved or deleted, and a release is never replaced.** A mistake in a published version is corrected by the next version. A GitHub tag ruleset blocks updates and deletions of the tags `v*`.
- **The attestation ties an archive to the workflow and the tagged commit.** `gh attestation verify <archive> --repo sercxanto/bw-takeout --signer-workflow sercxanto/bw-takeout/.github/workflows/release.yml --source-ref refs/tags/<tag> --deny-self-hosted-runners` proves that the archive was built on a GitHub-hosted runner by a workflow at `.github/workflows/release.yml` of this repository from the commit of that tag. It does not prove that the commit is on `main`: GitHub runs the workflow of the tagged commit, so the check for `main` holds only against tags whose `release.yml` has it. A tag ruleset therefore lets only the repository role admin, today only the maintainer, create tags `v*`. Nor does it prove that the source is free of mistakes. The checksum file lives next to the archives and proves only that a download is not damaged.

The details are in the design of the change [first-release-candidate](../../openspec/changes/archive/2026-12-13-first-release-candidate/design.md), decisions D1, D4, D5 and D8; after the change is archived, in its archived design under `openspec/changes/archive/`.

## Alternatives

- **`-ldflags "-X …"` with the tag, or a version file in the repository.** A second source next to the build information that `go install` and `go version -m` read, and the two could differ; a version file would also need a commit before every tag.
- **GoReleaser.** A tool that `mise.lock` does not pin yet, a larger configuration than the shell the workflow needs, and a second place that decides the archive names. Revisit when Windows zips, Homebrew and signing make the workflow longer.
- **A matrix of native runners for the build.** The program is pure Go with `CGO_ENABLED=0`, `ci.yml` already tests every platform natively, and one toolchain on one runner makes the archives comparable.
- **A draft release, published by hand.** One more step; a candidate is a pre-release anyway, and the tag is public from the push.
- **Pre-release parts without a dot, `rc1`.** Semantic versioning compares `rc10` before `rc2`.
- **Archive names with the `v`, or with `x86_64` and `aarch64`.** Go's names for the platforms are the ones the program prints and the ones mise matches; the version without `v` is the form of the changelog headings.

## Consequences

- A mistake in a published version costs a version number: the fix ships as the next candidate or patch version, never under the same tag.
- The names of the archives are a promise to users, their scripts and their mise configurations.
- The version without a pre-release part, `v0.1.0`, is the moment the archive format freezes. Backups of candidates are test backups, and a later version may not open them.
- Every change that users can see brings its line under `Unreleased` in `CHANGELOG.md`, because the release text is taken from there.
- A user can check the origin of a download only with `gh attestation verify`, which needs a GitHub login; without it, only the checksum is available.
- Windows has no archive in `v0.1.0-rc.1`. Adding one, Homebrew and signing are later changes that keep these names.
