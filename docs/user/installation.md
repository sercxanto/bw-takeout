# Installation

> [!WARNING]
> **`v0.1.0-rc.1` is a release candidate for testing.** Its archive format may still change, and a later version may not open its backups, see [pre-releases](limitations.md#pre-releases). Keep your vault in Bitwarden and do not rely on bw-takeout as your only backup.

bw-takeout is one executable. It needs the official Bitwarden CLI `bw` on the system that makes a backup ([ADR 0001](../decisions/0001-official-cli.md)); `bw-takeout verify` needs nothing else. Releases are published on [GitHub](https://github.com/sercxanto/bw-takeout/releases). The changes of each version are in the [changelog](../../CHANGELOG.md).

## Platforms

| Platform | Archive of `v0.1.0-rc.1` | Tested |
|---|---|---|
| Linux on amd64 | `bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz` | automated tests against Vaultwarden, a manual run against Bitwarden Cloud (US) |
| Linux on arm64 | `bw-takeout_0.1.0-rc.1_linux_arm64.tar.gz` | automated tests and a manual backup exercise against Vaultwarden |
| macOS on Apple silicon (arm64) | `bw-takeout_0.1.0-rc.1_darwin_arm64.tar.gz` | automated tests and a manual backup exercise against Vaultwarden |
| Windows | none | automated tests with a stand-in for `bw` only; a Windows archive may follow in `rc.2` after the maintainer's own test |

The tests and their evidence are listed in [testing](../development/testing.md). Each archive holds the executable `bw-takeout`, the [license](../../LICENSE) and the [notices of third-party code](../../THIRD_PARTY_NOTICES.md). There is no archive for Intel Macs; `go install` below builds one.

## With mise

[mise](https://mise.jdx.dev) downloads the archive for your platform from the release:

```sh
mise use -g github:sercxanto/bw-takeout@0.1.0-rc.1
bw-takeout --version
```

The version line starts with `bw-takeout v0.1.0-rc.1`. Whether mise also checks the build provenance of the archive is not known yet and will be recorded here after the first install from the release.

## From a Downloaded Archive

Download the files of the release into an empty directory with the [GitHub CLI](https://cli.github.com):

```sh
gh release download v0.1.0-rc.1 --repo sercxanto/bw-takeout
```

or download the archive for your platform and `SHA256SUMS` from the [release page](https://github.com/sercxanto/bw-takeout/releases/tag/v0.1.0-rc.1) into one directory. Check that the download is not damaged:

```sh
sha256sum --check SHA256SUMS
```

Each archive must be reported as `OK`. Add `--ignore-missing` when you downloaded only your archive. On macOS use `shasum -a 256 --check SHA256SUMS`.

Check where the archive comes from, with the GitHub CLI and a GitHub login:

```sh
gh attestation verify bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz --repo sercxanto/bw-takeout \
  --signer-workflow sercxanto/bw-takeout/.github/workflows/release.yml \
  --source-ref refs/tags/v0.1.0-rc.1 --deny-self-hosted-runners
```

Name the archive you downloaded. The command must succeed. `--signer-workflow` and `--source-ref` make it accept only an attestation of the release workflow for this tag; with `--repo` alone, any workflow of the repository would do. See [security](security.md#checking-a-download) for what each check proves.

Then unpack the archive and put `bw-takeout` in a directory on your program search path, for example:

```sh
tar -xzf bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz
install -m 0755 bw-takeout ~/.local/bin/bw-takeout
bw-takeout --version
```

### macOS

The macOS executable is not signed with an Apple developer certificate and not notarized. Go signs it ad hoc, which macOS needs to run it at all. A file downloaded with a web browser carries a quarantine mark, and Gatekeeper may then refuse to open it. After the checks above, remove the mark:

```sh
xattr -d com.apple.quarantine bw-takeout
```

A file written by mise, `curl`, `gh release download` or `go install` carries no such mark. What happened on the first macOS install from the release will be recorded here.

## With Go

With Go 1.27.3 or later, `go install` builds the program from the source of the tag:

```sh
go install github.com/sercxanto/bw-takeout/cmd/bw-takeout@v0.1.0-rc.1
bw-takeout --version
```

The program lands in `$(go env GOPATH)/bin`, or in `GOBIN` when it is set. Its version line names `v0.1.0-rc.1` and `commit unknown`, because a build from the module cache records no commit. This is also the way on Windows until a Windows archive exists, untested there so far.

## Checking the Version

`bw-takeout --version` prints the version, the commit, the Go version and the platform, see [usage](usage.md#version-of-the-program). Every report of a backup and the output of `verify` name the version as well.
