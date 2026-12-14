# Releases

The license is settled: MIT, with Georg Lutz as copyright holder, see [LICENSE](../../LICENSE).

Versions, tags and the names of the release files are decided in [ADR 0012](../decisions/0012-versions-and-releases.md), proposed. A release is made by pushing a tag `v<semantic version>` on a commit of `main`; the workflow [`release.yml`](../../.github/workflows/release.yml) does the rest, see [integrations](integrations.md#continuous-integration). A tag with a pre-release part, such as `v0.1.0-rc.1`, makes a GitHub pre-release. The archive format is fixed from `v0.1.0` on ([ADR 0005](../decisions/0005-archive-format.md)); backups of candidates are test backups.

## Making a Release

1. Check the [criteria](#criteria-for-v010) for a final version, or for a candidate that the change behind it is merged and its open evidence is recorded.
2. Start the workflow `Vaultwarden` ([`vaultwarden.yml`](../../.github/workflows/vaultwarden.yml)) by hand on the release commit of `main` and require it to pass. It runs the [Vaultwarden tests](testing.md#vaultwarden-tests) against a live server on Linux amd64. Record the run in the test strategy with the commit, the duration and the scenarios. The workflow never runs on its own, so a passing `CI` and `Checks` do not cover it.
3. In one commit on `main`, through a pull request: rename `## [Unreleased]` in [CHANGELOG.md](../../CHANGELOG.md) to `## [<version>] - <YYYY-MM-DD>`, with the version without `v` and the date of the day the tag is pushed, and add a new empty `## [Unreleased]` above it. `mise run lint` checks the form, and `go run ./internal/tools/repocheck release-notes <version>` prints the release text.
4. After the merge: `git switch main && git pull --ff-only`, then `git tag -a v<version> -m "v<version>"` and `git push origin v<version>`. The tag is annotated, because an annotated tag carries a message and a date. It is not signed: the attestation of the archives ties them to the workflow and the tagged commit, which a signature on the tag would not add for a user who downloads a file.
5. Watch the run with `gh run watch <run-id> --exit-status`. The job `check` stops a tag that is not a semantic version, a commit that is not on `main`, an existing release and a missing changelog section; the job `build` stops a binary that does not carry the tag.
6. Check the release: `gh release view v<version> --json isPrerelease,assets`, then in an empty directory `gh release download v<version> --repo sercxanto/bw-takeout`, `sha256sum --check SHA256SUMS` and `gh attestation verify <archive> --repo sercxanto/bw-takeout --signer-workflow sercxanto/bw-takeout/.github/workflows/release.yml --source-ref refs/tags/v<version> --deny-self-hosted-runners`. Install it with `mise use -g -v` as the [installation page](../user/installation.md) says, from a directory outside the checkout, whose `mise.toml` refuses every tool that `mise.lock` does not pin, and record the results in the test strategy and under [published releases](#published-releases).

A published tag is never moved or deleted, and a published release is never replaced: the Go module proxy keeps the first content of a version for everyone, so a moved tag would give two programs under one version. When a step fails after the tag was pushed, the tag stays, the fix goes to `main`, and the next candidate or patch version ships it. A GitHub tag ruleset blocks updates and deletions of the tags `v*`, see [repository settings](#repository-settings).

## Sections of the Changelog

Each change that users can see adds its line under `Unreleased` in the change itself, as a task of its `tasks.md` (rule in `openspec/config.yaml`). A section of a candidate lists what changed since the previous tag. The section of `0.1.0` summarizes the whole first version again; the sections of the candidates stay as history. The section of `0.1.0-rc.1` is one summary of what the program does and does not do, instead of one line per earlier change.

## Criteria for v0.1.0

`v0.1.0` freezes format version 1 of the archive. Before it is tagged:

- a backup run against Bitwarden Cloud with a release candidate, recorded in the test strategy; the [Cloud and Windows exercise](testing.md#cloud-and-windows-exercise) makes it,
- a test on Windows by the maintainer with the real `bw`, the same exercise on Windows, and either a Windows archive or the decision to ship `v0.1.0` without one,
- an offline read test of a generation on a second system, with `bw-takeout verify` and with the [recovery](../user/recovery.md) steps,
- the `bw` version the release was tested with recorded in the [list of tested versions](integrations.md#tested-bw-versions), and the known limitations up to date,
- each proposed ADR either accepted or named as open in the release notes,
- a change that states the freeze of format version 1 in ADR 0005 and in the specs.

## Deferred

Not planned for the candidates of `0.1.0`, each a later change: Windows archives (after the maintainer's Windows test, possibly in `rc.2`), a Homebrew tap, signed tags, signed binaries and notarization on macOS. See the [installation page](../user/installation.md#macos) for what the missing notarization means.

## Repository Settings

Two tag rulesets protect the tags `v*`. Workflows cannot set them; they are settings of the repository.

- `release tags` restricts updates and deletions and has an empty bypass list, so nobody can move or delete a published tag. Created through the GitHub API on 10 December 2026 (ruleset ID 29233988, enforcement active).
- `release tag creation` restricts the creation of tags `v*`, with the repository role admin as the only bypass, so only the maintainer can create a release tag. It is a ruleset of its own because a bypass applies to every rule of its ruleset: in `release tags` it would allow the admin to move tags too. Created through the GitHub API on 13 December 2026 (ruleset ID 29420820, enforcement active).

The rule "only commits on `main`" is a step of the `release.yml` that the tagged commit brings along, so it holds against everybody who cannot create a tag `v*`. A person with the admin role could still tag a commit on another branch whose workflow leaves the step out. Give that role to nobody else unless you trust them with releases.

## Third-Party Notices

Every binary contains the Go standard library and runtime and the modules it links, each under its own license. [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md) holds the name, the version and the full license text of each: the Go standard library (three-clause BSD license of the Go authors), age (`filippo.io/age`), `filippo.io/hpke`, `github.com/BurntSushi/toml`, `github.com/adrg/xdg`, `golang.org/x/crypto`, `golang.org/x/sys` and `golang.org/x/term`. The Go standard library and the five `filippo.io` and `golang.org/x` modules are under three-clause BSD licenses, `github.com/BurntSushi/toml` and `github.com/adrg/xdg` under the MIT license. `filippo.io/hpke` came with age 1.3. `golang.org/x/term` is a direct dependency for terminal detection and for restoring the terminal state around the login. `github.com/BurntSushi/toml` reads the configuration file, and `github.com/adrg/xdg` finds the user directories of the platform.

The file is generated, never edited: `mise run notices` writes it from the modules that `go list -deps` names for the command on `linux/amd64`, `linux/arm64`, `darwin/arm64` and `windows/amd64`, and the Go license from the toolchain that builds. `mise run notices-check`, part of `mise run lint`, fails and names the module when a linked module is missing, its version differs from `go.mod` or its license text differs. A pull request that changes a dependency, also one of Dependabot, therefore fails the `Checks` workflow until `mise run notices` ran and its result was committed. Every release archive ships the file next to the executable and [LICENSE](../../LICENSE).

## Published Releases

| Version | Date | Commit | Run | Results |
|---|---|---|---|---|
| `v0.1.0-rc.1`, pre-release | 11 December 2026 | `2c72b48b09f9` | [48877835002](https://github.com/sercxanto/bw-takeout/actions/runs/48877835002), 2 min 3 s | checks, release text, checksums and attestation passed; installed with mise and `go install` on Linux amd64, with mise and from a browser download on macOS arm64 |

The records are in the test strategy: [release](testing.md#release-of-v010-rc1-11-december-2026), [install on Linux](testing.md#install-from-the-release-11-december-2026) and [macOS](testing.md#macos-check-of-v010-rc1-13-december-2026). Findings of `v0.1.0-rc.1`:

- mise gets the release data, with the digest GitHub lists for each archive, and the build provenance through `mise-versions.jdx.dev`, a service of the mise project, and checks the archive against both (seen on Linux amd64; the macOS output was not kept). Its log names no repository, workflow or ref that it requires, so `gh attestation verify` with `--signer-workflow` and `--source-ref` stays the stricter check, and the [security page](../user/security.md#checking-a-download) says so.
- On macOS, an archive downloaded with a browser passes its quarantine mark to the unpacked executable, and Gatekeeper stops it until `xattr -d com.apple.quarantine` removes the mark. mise sets no mark. The [installation page](../user/installation.md#macos) says so.
- `mise use` inside a checkout of this repository fails for any tool that `mise.lock` does not pin, because the project's `mise.toml` sets `locked = true`. Install the release from another directory.
