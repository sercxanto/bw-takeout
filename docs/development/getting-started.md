# Getting Started with Explore

1. Open the repository folder containing the top-level README in VS Code. Docker must be running and the Dev Containers extension installed. Without a dev container, see [setup outside the dev container](#setup-outside-the-dev-container).
2. Choose **Dev Containers: Reopen in Container**. The first build needs network access. The personal VS Code feature provides Claude Code.
3. In the container terminal, inside the repository, run `go version`, `bw --version`, `age --version`, `openspec --version` and `openspec list`.
4. Start `claude`. Input: `/openspec-explore Read docs/development/first-explore-prompt.md and work on the brief.`
5. Review the results and choose a scope. Only then run, for example, `/openspec-propose Plan a synthetic regression test for attachments with the same name but different IDs.` Review the proposal, design, spec delta and tasks under openspec/changes/. Run `openspec validate <change-name> --strict` before the next step.

## Setup outside the dev container

The tools are the same on Linux, macOS and Windows. Install [mise](https://mise.jdx.dev/) at version 2026.12.3 or later, then run these commands in the repository root:

```sh
mise install
mise run setup
mise run check
```

`mise install` installs Go, Node and age from `mise.toml` and `mise.lock`, and fails when a checksum does not match. `mise run setup` installs `bw` and OpenSpec from `.devcontainer/package-lock.json` into `.devcontainer/node_modules`; mise puts that directory on the `PATH` of its tasks. Run `mise tasks` for the list: `setup`, `build`, `fmt`, `vet`, `lint`, `test`, `race`, `vaultwarden` and `check`. Only the continuous integration runs on macOS and Windows runners; the setup on these systems has not been tried by hand.

## Dev container start and offline work

The image holds the system packages, among them git, the SSH client that pushes with the keys of the host agent and Python 3, and the mise binary. Go, Node, age, `bw` and OpenSpec are installed when the container starts, by `.devcontainer/setup.sh`, into the Docker volume `bw-takeout-tools` and into `.devcontainer/node_modules`. The first start needs network access. Later starts and rebuilds of the container find the tools in the volume and need none. If the volume is removed, for example by `docker volume prune`, or on another machine, the next start downloads the tools again. If the start failed because the network was missing, run `bash .devcontainer/setup.sh` in the container terminal when it is back. The checkout is shared between the container and the host, so `.devcontainer/node_modules` holds the packages of the last system that ran the setup; `setup.sh` repeats the installation when the system changed.

## Checking the Go code

Run this command in the terminal at the repository root. It runs `lint`, `test` and `race`:

```sh
mise run check
```

The tasks run these commands, which you can also run directly:

```sh
gofmt -l .
go vet ./...
go test ./...
```

`gofmt -l .` prints the files that need formatting and prints nothing when all files are formatted. The tests need no network, no login and no `bw` installation. A few tests start the built command, the `age` and `tar` commands, a helper copy of the test binary or a fake `bw` that the tests build from this repository. Run `go test -race ./...` (`mise run race`) as well before a review. The [test strategy](testing.md) describes the fixtures and their evidence level.

### Tests with the real bw

The tests `TestRealBW…` start the installed `bw` without a login. They report a skip unless `BW_TAKEOUT_REAL_BW` is set:

```sh
BW_TAKEOUT_REAL_BW="$(command -v bw)" go test -count=1 -run TestRealBW -v ./internal/bwcli/
```

Each of them contacts Bitwarden Cloud once with an anonymous configuration request, so run them only when that is acceptable. See [bw process and profile tests](testing.md#bw-process-and-profile-tests).

### Tests against Vaultwarden

The end-to-end tests in `internal/e2e` run the built command against a local Vaultwarden server with a synthetic account, with no person at the terminal. They are behind the build tag `vaultwarden` and run on Linux only:

```sh
go test -count=1 -tags vaultwarden -v ./internal/e2e/
```

A run takes about four minutes. It fetches the pinned Vaultwarden image from Docker Hub into `.local/vaultwarden-cache/` and contacts Bitwarden Cloud once for each fresh `bw` profile. See [Vaultwarden tests](testing.md#vaultwarden-tests).

## CI results

Once the repository is on GitHub, the workflow `CI` runs the tests on Linux amd64, macOS arm64 and Windows amd64 for a pull request and a push to `main`, but only when Go code, `go.mod`, `go.sum`, `.github/expected-skips.txt` or the workflow itself changed. The race tests run on the Linux runner only. The workflow `Checks` runs formatting, `go vet -tags vaultwarden ./...` for the [Vaultwarden tests](#tests-against-vaultwarden), module tidiness and the key-material search on one Linux runner for every pull request and push to `main`, whatever changed. To test a branch without a pull request, start `CI` by hand with **Run workflow**, which ignores the path filter. Open the run under the **Actions** tab. The job `test` has one run per platform. Its summary lists every skipped test with its reason, and the run fails on a skip that is not expected for that platform, see the [skip report](testing.md#skip-report) and the [test strategy](testing.md). The pins of the workflow are in [integrations](integrations.md#continuous-integration).

The workflow `Vaultwarden` runs the tests against Vaultwarden on Linux amd64. It never starts on its own: open **Actions**, choose **Vaultwarden** and start it with **Run workflow** on the branch or the release commit. It is required before a release, see [releases](releases.md).

## Building and running the command

```sh
go build -o .local/bin/bw-takeout ./cmd/bw-takeout
.local/bin/bw-takeout backup [--config <file>] [<account>...]
.local/bin/bw-takeout backup-standalone --server <https-url> --target <dir> --recipients-file <file>
.local/bin/bw-takeout verify --identity <identity-file> <generation-directory>
```

The command has three subcommands, the interactive backup of the accounts of a [configuration file](../user/configuration.md), the interactive backup of one account given by flags and the offline check of a backup generation, described in [usage](../user/usage.md). A backup needs a server with an account; the [manual backup exercise](testing.md#manual-backup-exercise) sets up a local Vaultwarden instance. `.local/` is ignored by git. A synthetic generation to try it on can be left by an opt-in test, see [testing](testing.md#archive-and-publishing-tests).

### Installing an unreleased commit on another machine

To try a branch on a machine without a checkout, install the command from GitHub with Go, at present Go 1.27.3 or later, as `go.mod` names it:

```sh
go install github.com/sercxanto/bw-takeout/cmd/bw-takeout@<commit-hash>
```

Go puts the binary into `$(go env GOBIN)`, or `$(go env GOPATH)/bin` when `GOBIN` is empty. A branch name works in place of the hash, but right after a push the Go module proxy may still resolve it to an older commit; the hash is unambiguous. The binary records the module version, a pseudo-version such as `v0.0.0-20261206153350-d506a90a90df` that ends in the commit, and writes it into the manifest as the tool version; `go version -m <binary>` shows it. A build from a checkout records `(devel)` instead.

With mise, which then also provides Go, the same works through its Go backend:

```sh
mise use -g go@1.27.3
mise use -g go:github.com/sercxanto/bw-takeout/cmd/bw-takeout@<commit-hash>
```

mise keeps each version in a directory named after the given string. With a branch name it does not notice later commits on that branch; `mise install --force` fetches again. If mise reports that resolving the version list timed out, set `MISE_FETCH_REMOTE_VERSIONS_TIMEOUT=60s` and repeat. Either way, the command still needs the `bw` version of `.devcontainer/package.json`, installed separately, see [ADR 0007](../decisions/0007-bw-versions.md). Tested on Linux with Go 1.27.3 and mise 2026.12.3.

## OpenSpec setup

OpenSpec was initialized with `openspec init --tools claude,agents`. The generated skills are checked in. Further clients can be connected as needed following the [official CLI reference](https://github.com/Fission-AI/OpenSpec/blob/v2.3.0/docs/cli.md).
