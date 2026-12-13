# release-distribution Specification

## Purpose

Defines when a release is made and what it consists of: the tags that start it, the archives per platform with checksums, build provenance and the notices of third-party code, the release text taken from the changelog, and the form of the changelog, so that a user can install a version, check where it came from and read what changed.

## Requirements

### Requirement: Only a valid version tag starts a release
The release workflow SHALL run for a pushed tag that starts with `v`. It SHALL stop before building when the tag is not `v` followed by a semantic version 2.0.0 without build metadata, or when the tagged commit is not reachable from `main`. A stopped run SHALL publish nothing.

#### Scenario: Release candidate tag
- **WHEN** the tag `v0.1.0-rc.1` is pushed on a commit of `main`
- **THEN** the workflow goes on to build

#### Scenario: Final version tag
- **WHEN** the tag `v0.1.0` is pushed on a commit of `main`
- **THEN** the workflow goes on to build

#### Scenario: Not a semantic version
- **WHEN** a tag `v0.1`, `v01.2.3` or `v0.1.0+build5` is pushed
- **THEN** the workflow stops with a message that names the rule
- **AND** no release exists afterwards

#### Scenario: Commit outside main
- **WHEN** the tag `v0.1.0-rc.1` is pushed on a commit that is not reachable from `main`
- **THEN** the workflow stops and publishes nothing

### Requirement: A release is made once and never replaced
The workflow SHALL NOT replace, add to or delete the files of an existing release, and SHALL NOT move or delete a tag. When a release for the tag exists, the run SHALL fail. A mistake in a published version SHALL be corrected by a new version.

#### Scenario: Release exists
- **WHEN** the workflow runs for a tag whose release already exists
- **THEN** it fails and changes nothing in that release

### Requirement: A pre-release tag makes a pre-release
A release SHALL be marked as a pre-release when the tag has a pre-release part after the patch number, and SHALL NOT be marked otherwise.

#### Scenario: Pre-release
- **WHEN** a release is made for `v0.1.0-rc.1`
- **THEN** GitHub shows it as a pre-release and not as the latest release

#### Scenario: Final release
- **WHEN** a release is made for `v0.1.0`
- **THEN** GitHub shows it as a release and not as a pre-release

### Requirement: One archive per supported platform
A release SHALL hold one archive for each of the platforms Linux on amd64, Linux on arm64 and macOS on arm64, named `bw-takeout_<version>_<os>_<arch>.tar.gz`, where `<version>` is the tag without its `v`, `<os>` is `linux` or `darwin` and `<arch>` is `amd64` or `arm64`. Each archive SHALL hold, at its top level, the executable `bw-takeout`, the file `LICENSE` and the file `THIRD_PARTY_NOTICES.md`. A release SHALL hold no archive for another platform until a change adds it.

#### Scenario: Files of a release
- **WHEN** the release for `v0.1.0-rc.1` is listed
- **THEN** it holds `bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz`, `bw-takeout_0.1.0-rc.1_linux_arm64.tar.gz` and `bw-takeout_0.1.0-rc.1_darwin_arm64.tar.gz`
- **AND** it holds the file `SHA256SUMS`
- **AND** it holds no archive for Windows

#### Scenario: Content of an archive
- **WHEN** one of the archives is unpacked
- **THEN** the directory holds `bw-takeout`, `LICENSE` and `THIRD_PARTY_NOTICES.md` and nothing else

### Requirement: Every binary carries the tag as its version
The workflow SHALL build each executable from a clean checkout of the tag, and SHALL fail when the version recorded in an executable is not the tag or when the build recorded a modified tree.

#### Scenario: Version of the binaries
- **WHEN** the three executables of a release for `v0.1.0-rc.1` are inspected with `go version -m`
- **THEN** each names the version `v0.1.0-rc.1` for the module `github.com/sercxanto/bw-takeout`
- **AND** none records a modified tree

### Requirement: Checksums and build provenance
A release SHALL hold a file `SHA256SUMS` with one line per archive in the format of `sha256sum`, and the workflow SHALL attest every archive with GitHub's build provenance for this repository. The release files SHALL be published only after all archives are built and attested.

#### Scenario: Checksums match
- **WHEN** the archives of a release are downloaded into one directory with `SHA256SUMS` and `sha256sum --check` runs
- **THEN** every archive is reported as OK

#### Scenario: Provenance
- **WHEN** `gh attestation verify` runs on a downloaded archive with this repository named
- **THEN** it succeeds and names the workflow `release.yml`

### Requirement: The release text is the changelog section
The text of a release SHALL be the lines of the section of `CHANGELOG.md` for its version, below the heading of the section. The workflow SHALL fail before building when `CHANGELOG.md` has no section for the version or the section has no content.

#### Scenario: Text of the release
- **WHEN** `CHANGELOG.md` holds a section `## [0.1.0-rc.1] - 2026-12-12` with entries and the release is made for `v0.1.0-rc.1`
- **THEN** the text of the release equals the lines below that heading up to the next section

#### Scenario: Section missing
- **WHEN** the tag `v0.1.0-rc.2` is pushed and `CHANGELOG.md` has no section for `0.1.0-rc.2`
- **THEN** the workflow fails and no release exists afterwards

### Requirement: The changelog keeps one form
`CHANGELOG.md` SHALL start with a section `## [Unreleased]`, followed by one section `## [<version>] - <date>` per released version in descending version order, with the date as `YYYY-MM-DD`. A version SHALL appear once. Entries SHALL be listed under the headings `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` or `Security`. A repository check SHALL fail on any other form.

#### Scenario: Well-formed file
- **WHEN** the file holds `Unreleased`, then `0.1.0-rc.2`, then `0.1.0-rc.1`, each dated and with entries under `Added`
- **THEN** the check passes

#### Scenario: Versions out of order
- **WHEN** the section `0.1.0-rc.1` stands above `0.1.0-rc.2`
- **THEN** the check fails and names the two versions

#### Scenario: Unknown heading
- **WHEN** a section holds entries under the heading `Misc`
- **THEN** the check fails and names the heading

#### Scenario: Version twice
- **WHEN** two sections carry the version `0.1.0-rc.1`
- **THEN** the check fails and names the version

### Requirement: Notices of third-party code ship with every binary
`THIRD_PARTY_NOTICES.md` SHALL list, for the Go standard library and for every module linked into the executable on any supported platform, its name, its version and the full text of its license. A repository check SHALL fail when a linked module is missing, when a version differs from the one the build uses, or when a license text differs from the one in the module.

#### Scenario: Up to date
- **WHEN** the notices were generated from the current `go.mod`
- **THEN** the check passes

#### Scenario: Dependency raised
- **WHEN** `go.mod` raises the version of a linked module and the notices file is unchanged
- **THEN** the check fails and names the module

#### Scenario: New dependency
- **WHEN** a module is added that the executable links and the notices file does not name it
- **THEN** the check fails and names the module

#### Scenario: Standard library
- **WHEN** the file is read
- **THEN** it names the Go standard library with its license text

### Requirement: The workflow holds no more rights than it needs
The jobs that build and check SHALL have read access to the repository only. Only the job that attests and publishes SHALL write a release and an attestation, and it SHALL use the token of the run and no other credential. Every action the workflow uses SHALL be pinned by commit.

#### Scenario: Permissions
- **WHEN** the workflow file is read
- **THEN** the build job declares no write permission
- **AND** the publishing job declares the permissions for contents, attestations and the identity token and no others
- **AND** every `uses` line names a full commit

### Requirement: Installable with mise
The archives of a release SHALL be named and packed so that `mise use github:sercxanto/bw-takeout@<version>` installs the executable for Linux on amd64, Linux on arm64 and macOS on arm64 without further options.

#### Scenario: Install on Linux
- **WHEN** `mise use -g github:sercxanto/bw-takeout@0.1.0-rc.1` runs on Linux on amd64 and then `bw-takeout --version` runs
- **THEN** the line starts with `bw-takeout v0.1.0-rc.1`
