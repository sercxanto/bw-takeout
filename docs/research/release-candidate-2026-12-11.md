# Release of v0.1.0-rc.1

Moved unchanged from the test strategy when the test strategy was cut to the strategy alone ([consolidation design](../superpowers/specs/2026-12-20-consolidation-design.md), D1).

## Release of v0.1.0-rc.1, 11 December 2026

The maintainer merged the pull request of first-release-candidate as commit `2c72b48b09f9` and pushed the annotated tag `v0.1.0-rc.1` on it. The push started run [48877835002](https://github.com/sercxanto/bw-takeout/actions/runs/48877835002) on `ubuntu-24.04`, 2 minutes 3 seconds from creation to end: the job `check` passed in 56 seconds with every step run, also "Tagged commit is on main" and "No release exists yet", the job `build` in 45 seconds and the job `publish` in 12 seconds. `gh run watch 48877835002 --exit-status` ended with status 0.

`gh release view v0.1.0-rc.1 --json isPrerelease,assets` showed a pre-release with `bw-takeout_0.1.0-rc.1_darwin_arm64.tar.gz`, `bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz`, `bw-takeout_0.1.0-rc.1_linux_arm64.tar.gz` and `SHA256SUMS`, and no archive for Windows. `gh api repos/sercxanto/bw-takeout/releases/latest` answered HTTP 404: the repository has no latest release, because the only release is a pre-release. The text of the release and the output of `go run ./internal/tools/repocheck release-notes 0.1.0-rc.1` gave no difference under `diff`.

In an empty directory, `gh release download v0.1.0-rc.1 --repo sercxanto/bw-takeout` fetched the four files, and `sha256sum --check SHA256SUMS` printed:

```text
bw-takeout_0.1.0-rc.1_darwin_arm64.tar.gz: OK
bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz: OK
bw-takeout_0.1.0-rc.1_linux_arm64.tar.gz: OK
```

`gh attestation verify bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz --repo sercxanto/bw-takeout --signer-workflow sercxanto/bw-takeout/.github/workflows/release.yml --source-ref refs/tags/v0.1.0-rc.1 --deny-self-hosted-runners` with GitHub CLI 2.106.1 ended with status 0. Without a terminal it prints nothing; in a terminal it printed:

```text
Loaded digest sha256:8554989c568a1b2c0cd7874822c0ab713d905cf08d62d7600f6273ee87107c64 for file://bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz
Loaded 1 attestation from GitHub API

The following policy criteria will be enforced:
- Predicate type must match:..................... https://slsa.dev/provenance/v1
- Source Repository Owner URI must match:........ https://github.com/sercxanto
- Source Repository URI must match:.............. https://github.com/sercxanto/bw-takeout
- Source repo ref must match:.................... refs/tags/v0.1.0-rc.1
- Subject Alternative Name must match regex:..... ^https://github\.com/sercxanto/bw-takeout/\.github/workflows/release\.yml(@(refs/.*|[0-9a-fA-F]+))?$
- OIDC Issuer must match:........................ https://token.actions.githubusercontent.com
- Action workflow Runner Environment must match : github-hosted

✓ Verification succeeded!

The following 1 attestation matched the policy criteria

- Attestation #1
  - Build repo:..... sercxanto/bw-takeout
  - Build workflow:. .github/workflows/release.yml@refs/tags/v0.1.0-rc.1
  - Signer repo:.... sercxanto/bw-takeout
  - Signer workflow: .github/workflows/release.yml@refs/tags/v0.1.0-rc.1
```

With `--format json` the certificate named the source commit `2c72b48b09f93413983e77d6820a02685cea4435`, the trigger `push`, a GitHub-hosted runner and run 48877835002; the one attestation covers all three archives. The same command with `--source-ref refs/tags/v0.1.0-rc.2` failed with status 1 and `expected SourceRepositoryRef to be refs/tags/v0.1.0-rc.2, got refs/tags/v0.1.0-rc.1`. Each archive held exactly `LICENSE` and `THIRD_PARTY_NOTICES.md` with mode 0644 and `bw-takeout` with mode 0755, owner 0, and `go version -m` of each binary named `mod github.com/sercxanto/bw-takeout v0.1.0-rc.1`, `vcs.revision=2c72b48b09f93413983e77d6820a02685cea4435`, `vcs.modified=false` and its platform. Evidence level: the published release.

## Install from the Release, 11 December 2026

On Linux amd64 in the dev container, with mise 2026.12.3, `MISE_DATA_DIR`, `MISE_CONFIG_DIR`, `MISE_CACHE_DIR` and `MISE_STATE_DIR` set to empty directories in the scratchpad and `MISE_GLOBAL_CONFIG_FILE` to a file `config.toml`, not yet present, in the empty `MISE_CONFIG_DIR`, so that the tools of the dev container stayed untouched. `mise use -g -v github:sercxanto/bw-takeout@0.1.0-rc.1` found the release by its exact version, downloaded `bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz` without further options and logged:

```text
DEBUG using GitHub API digest for checksum verification
INFO  github:sercxanto/bw-takeout@0.1.0-rc.1 [2/3] checksum bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz
INFO  github:sercxanto/bw-takeout@0.1.0-rc.1 [2/3] verify GitHub artifact attestations
DEBUG GET https://mise-versions.jdx.dev/api/github/repos/sercxanto/bw-takeout/attestations/sha256:8554989c568a1b2c0cd7874822c0ab713d905cf08d62d7600f6273ee87107c64 200 OK
INFO  github:sercxanto/bw-takeout@0.1.0-rc.1 [2/3] ✓ GitHub artifact attestations verified
INFO  github:sercxanto/bw-takeout@0.1.0-rc.1 ✓ installed
```

mise thus fetched the release data, with the digest GitHub lists for each asset, from `mise-versions.jdx.dev`, a service of the mise project; no request of the log went to `api.github.com`. It compared the archive with that digest and checked a GitHub artifact attestation that it fetched from the same service. `mise settings ls -a` showed the defaults `use_versions_host = true` and `github.github_attestations = true`. The log names neither the repository nor the workflow nor the ref that mise requires of the attestation, so the check of `gh attestation verify` with `--signer-workflow` and `--source-ref` stays the stricter one. With the same directories, `eval "$(mise env -s bash)"` put the global tools on the program search path, as an activated shell does, and `bw-takeout --version` then printed `bw-takeout v0.1.0-rc.1 (commit 2c72b48b09f9, go1.27.3, linux/amd64)` (run on 13 December 2026 after review finding C3; the first check of 11 December 2026 used `mise exec github:sercxanto/bw-takeout@0.1.0-rc.1 -- bw-takeout --version`, with the same line).

`GOBIN=<scratchpad directory> go install github.com/sercxanto/bw-takeout/cmd/bw-takeout@v0.1.0-rc.1` with Go 1.27.3 and the default `GOPROXY` fetched the module from the proxy, and the binary printed `bw-takeout v0.1.0-rc.1 (commit unknown, go1.27.3, linux/amd64)`. `go version -m` named the module sum `h1:qEKZmF3y62wK6s7/fCh8zjMkTCKtw2+z0P1LTC0CB30=` and no `vcs.*` entries. Evidence level: the published release, Linux amd64 only; for macOS see the [next section](#macos-check-of-v010-rc1-13-december-2026).

## macOS Check of v0.1.0-rc.1, 13 December 2026

Run by the maintainer on macOS 27.2.1 arm64 with mise 2026.12.6; the outputs were reported, not copied.

- **mise.** A first `mise use -g github:sercxanto/bw-takeout«0.1.0-rc.1` failed for two reasons that are not defects of the release: a `«` in place of the `@`, typed on a German keyboard, made mise look for a repository `bw-takeout«0.1.0-rc.1` (`HTTP 400 Invalid GitHub release list path` from `mise-versions.jdx.dev`), and the call ran inside a checkout of this repository, whose `mise.toml` sets `locked = true`, so mise refused every tool that `mise.lock` does not pin (`is not in the lockfile`). Run again with `@` in a directory outside the checkout, `mise use -g -v github:sercxanto/bw-takeout@0.1.0-rc.1` installed the release, and `bw-takeout --version` ran without a Gatekeeper stop.
- **Archive downloaded with a browser.** `bw-takeout_0.1.0-rc.1_darwin_arm64.tar.gz`, downloaded with a web browser and unpacked with `tar` in a terminal: `./bw-takeout` did not run, and macOS offered only to move it to the trash. `xattr -d com.apple.quarantine bw-takeout` succeeded, which it does only when the mark is set, and afterwards `./bw-takeout --version` ran. The executable unpacked from a marked archive therefore carries the mark, and Gatekeeper stops the ad hoc signed, not notarized binary also when it is started from a terminal. The [installation page](../user/installation.md#macos) says so.

Not reported: the version lines of both checks, the verbose output of `mise use -v`, so whether mise checked the checksum and the attestation on macOS is not recorded, and the output of `xattr -l bw-takeout`; that the mark was set follows from `xattr -d`, which fails with `No such xattr` when it is not. Evidence level: the published release on the maintainer's Mac, results reported by the maintainer.
