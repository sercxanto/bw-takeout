# Releases

The license is settled: MIT, with Georg Lutz as copyright holder, see [LICENSE](../../LICENSE).

Versions, tags and the names of the release files are decided in [ADR 0012](../decisions/0012-versions-and-releases.md). A release is made by pushing a tag `v<semantic version>` on a commit of `main`; the workflow [`release.yml`](../../.github/workflows/release.yml) does the rest, see [integrations](integrations.md#continuous-integration). A tag with a pre-release part, such as `v0.1.0-rc.1`, makes a GitHub pre-release. The archive format is fixed from `v0.1.0` on ([ADR 0005](../decisions/0005-archive-format.md)); backups of candidates are test backups.

## Making a Release

1. Check the [criteria](#criteria-for-v010) for a final version, or for a candidate that the change behind it is merged and its open evidence is recorded.
2. Start the workflow `Vaultwarden` ([`vaultwarden.yml`](../../.github/workflows/vaultwarden.yml)) by hand on the release commit of `main` and require it to pass. It runs the [Vaultwarden tests](testing.md#vaultwarden-tests) against a live server on Linux amd64. Record the run with its link, the commit, the duration and the scenarios in the release note under `docs/research/`, as the [note of `v0.1.0-rc.1`](../research/release-candidate-2026-12-11.md) does. The workflow never runs on its own, so a passing `CI` and `Checks` do not cover it.
3. In one commit on `main`, through a pull request: rename `## [Unreleased]` in [CHANGELOG.md](../../CHANGELOG.md) to `## [<version>] - <YYYY-MM-DD>`, with the version without `v` and the date of the day the tag is pushed, and add a new empty `## [Unreleased]` above it. `mise run lint` checks the form, and `go run ./internal/tools/repocheck release-notes <version>` prints the release text.
4. After the merge: `git switch main && git pull --ff-only`, then `git tag -a v<version> -m "v<version>"` and `git push origin v<version>`. The tag is annotated, because an annotated tag carries a message and a date. It is not signed: the attestation of the archives ties them to the workflow and the tagged commit, which a signature on the tag would not add for a user who downloads a file.
5. Watch the run with `gh run watch <run-id> --exit-status`. The job `check` stops a tag that is not a semantic version, a commit that is not on `main`, an existing release and a missing changelog section; the job `build` stops a binary that does not carry the tag.
6. Check the release: `gh release view v<version> --json isPrerelease,assets`, then in an empty directory `gh release download v<version> --repo sercxanto/bw-takeout`, `sha256sum --check SHA256SUMS` and `gh attestation verify <archive> --repo sercxanto/bw-takeout --signer-workflow sercxanto/bw-takeout/.github/workflows/release.yml --source-ref refs/tags/v<version> --deny-self-hosted-runners`. Install it with `mise use -g -v` as the [installation page](../user/installation.md) says, from a directory outside the checkout, whose `mise.toml` refuses every tool that `mise.lock` does not pin, and record the results in the release note under `docs/research/` and under [published releases](#published-releases).

A published tag is never moved or deleted, and a published release is never replaced: the Go module proxy keeps the first content of a version for everyone, so a moved tag would give two programs under one version. When a step fails after the tag was pushed, the tag stays, the fix goes to `main`, and the next candidate or patch version ships it. A GitHub tag ruleset blocks updates and deletions of the tags `v*`, see [repository settings](#repository-settings).

## Sections of the Changelog

Each change that users can see adds its line under `Unreleased` in the change itself, as a task of its `tasks.md` (rule in `openspec/config.yaml`). A section of a candidate lists what changed since the previous tag. The section of `0.1.0` summarizes the whole first version again; the sections of the candidates stay as history. The section of `0.1.0-rc.1` is one summary of what the program does and does not do, instead of one line per earlier change.

## Criteria for v0.1.0

`v0.1.0` freezes format version 1 of the archive. Before it is tagged:

- a backup run against Bitwarden Cloud with a release candidate, recorded in a dated note under `docs/research/`; the [Cloud and Windows exercise](testing.md#cloud-and-windows-exercise) makes it,
- a test on Windows by the maintainer with the real `bw`, the same exercise on Windows, and either a Windows archive or the decision to ship `v0.1.0` without one,
- an offline read of a generation, covered by `TestRecoveryWithStandardTools`, which decrypts a current archive with the real `age` and `tar` in CI, and by the [macOS exercise of 15 November 2026](../research/offline-exercise-2026-11-15.md), which followed the [recovery](../user/recovery.md) steps and `bw-takeout verify` on a second operating system; the recovery steps on Windows were not exercised, and `bw-takeout verify` is the way there,
- the `bw` version the release was tested with recorded in the [list of tested versions](integrations.md#tested-bw-versions), and the known limitations up to date,
- each proposed ADR either accepted or named as open in the release notes, see [the status](#status-of-the-criteria),
- a change that states the freeze of format version 1 in ADR 0005 and in the specs; the change `freeze-format-version-1` does it, with a layout test and a reference generation written by `v0.1.0-rc.1` ([testing](testing.md#format-version-1-tests)).

### Status of the Criteria

As of 20 December 2026, after the [Cloud and Windows exercise](../research/cloud-windows-exercise-2026-12-19.md) of `v0.1.0-rc.1` and the changes `bw-version-2026-11-2` and `freeze-format-version-1`.

- **Done:** the backup run against Bitwarden Cloud with a candidate, and the test on Windows with the real `bw`. Both ran in one exercise, with `bw` 2026.11.2 installed with Chocolatey.
- **Done, the version of `bw` (19 December 2026):** the change `bw-version-2026-11-2` checked 2026.11.2 against its release source ([code notes of 19 December 2026](../research/bw-cli-code-notes-2026-12-19.md)), took `items[].login.httpAuthenticationEnabled` into the known keys, so the `export_key_unknown` warning of the exercise no longer appears, made passkeys on P-384 a known form, moved the pin of the dev container to 2026.11.2 and recorded the version in the [list of tested versions](integrations.md#tested-bw-versions). `vaultwarden.yml` passed on Linux amd64 on the branch of the change ([CI run](../research/vaultwarden-runs-2026-12-19.md#vaultwarden-ci-run-of-19-december-2026-bw-version-2026-11-2)).
- **Done, the documents (19 December 2026):** [limitations](../user/limitations.md), the [installation page](../user/installation.md) and the README now state what the exercise showed on Windows and Bitwarden Cloud, including what Ctrl-C does there and that the logout hit its limit of 10 seconds.
- **Done, the ADRs (19 December 2026):** the maintainer accepted the ADRs 0002, 0004, 0006, 0007, 0011 and 0012. Three stay proposed and go into the release notes as open unless something changes first: ADR 0003 (age), until archives could be encrypted to hybrid post-quantum recipients, which the change `hybrid-age-recipients` added on the same day (see the next bullet); ADR 0005 (archive format), to be accepted with the change that states the freeze, which happened on 20 December 2026 (see the bullet on the freeze); and ADR 0008 (organizations), tested on Vaultwarden only.
- **Done, ADR 0003 (age), 19 December 2026:** the change `hybrid-age-recipients` settled its open point on hybrid post-quantum recipients: a recipients file may hold `age1pq1...` recipients, one kind per file, and reading such an archive needs age 1.3.0 or later. The maintainer then accepted the ADR, with its remaining open point, no sender authentication, as a known limit that the [security page](../user/security.md#key-separation) names. Two ADRs stay proposed: 0005 and 0008.
- **Done, the freeze (20 December 2026):** the change `freeze-format-version-1` states in the specs `backup-archive`, `generation-publishing` and `offline-verification` which parts of a generation are fixed from `v0.1.0` on and which additions are compatible, and rewrote the consequences of ADR 0005. `TestFormatVersion1Layout` fails on a change of a fixed part, and the reference generation that `v0.1.0-rc.1` wrote is read by the archive reader, `verify` and the age and tar commands ([testing](testing.md#format-version-1-tests)). The maintainer accepted ADR 0005 on 20 December 2026, after the review of the change. The one ADR still open for the release notes of `v0.1.0` is ADR 0008 (organizations), tested on Vaultwarden only.
- **Open, the Windows archive:** to be decided. It would come in `rc.2`. Checking it needs no Cloud login: download, checksum, attestation and `bw-takeout.exe --version`.
- **Done, the offline read (decided 19 December 2026):** the criterion now names `TestRecoveryWithStandardTools` and the macOS exercise as its evidence and Windows recovery as not exercised. No further manual test is planned for it.
- **Not needed for `v0.1.0`:** further manual runs against the Cloud. Untested cases such as the EU region, an account without two-step login, organizations on the Cloud and a lapsed premium stay named in the limitations.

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

The records are in the [note of `v0.1.0-rc.1`](../research/release-candidate-2026-12-11.md): [release](../research/release-candidate-2026-12-11.md#release-of-v010-rc1-11-december-2026), [install on Linux](../research/release-candidate-2026-12-11.md#install-from-the-release-11-december-2026) and [macOS](../research/release-candidate-2026-12-11.md#macos-check-of-v010-rc1-13-december-2026). Findings of `v0.1.0-rc.1`:

- mise gets the release data, with the digest GitHub lists for each archive, and the build provenance through `mise-versions.jdx.dev`, a service of the mise project, and checks the archive against both (seen on Linux amd64; the macOS output was not kept). Its log names no repository, workflow or ref that it requires, so `gh attestation verify` with `--signer-workflow` and `--source-ref` stays the stricter check, and the [security page](../user/security.md#checking-a-download) says so.
- On macOS, an archive downloaded with a browser passes its quarantine mark to the unpacked executable, and Gatekeeper stops it until `xattr -d com.apple.quarantine` removes the mark. mise sets no mark. The [installation page](../user/installation.md#macos) says so.
- `mise use` inside a checkout of this repository fails for any tool that `mise.lock` does not pin, because the project's `mise.toml` sets `locked = true`. Install the release from another directory.
