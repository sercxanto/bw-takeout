# mise as the single place for tool versions and tasks (design)

Status: draft for approval. Size: a small change, no OpenSpec change (no product behavior is touched).

## Intent

One setup for macOS, Linux and Windows, inside and outside the dev container, locally and in CI. A tool version is maintained once. Contributors outside the dev container get the development dependencies from one command. Build, test and lint are the same calls everywhere.

## Goals

- `mise.toml` pins Go, Node and age and defines the tasks.
- `mise.lock` pins checksums for linux-x64, linux-arm64, macos-arm64 and windows-x64.
- The Dockerfile installs only a pinned mise binary. The tools come at container start through `postCreateCommand` (`mise install --locked`, `mise run setup`) into a named volume. The build context stays `.devcontainer`. The Dockerfile no longer names Go, Node or age versions.
- `ci.yml` and `checks.yml` set up tools through a pinned `jdx/mise-action` and call the tasks.
- `vaultwarden.yml` stops building the image and runs `mise run vaultwarden` on the runner with the same pinned tools.
- Documentation names `mise run <task>` as the way to check the code.

## Non-goals and anti-goals

- No loosening of pins. Every input stays fixed by digest, SHA, lockfile or checksum.
- `bw` and OpenSpec stay on `.devcontainer/package.json` and its lockfile through `npm ci`, run by a mise task `setup`. The integrity values of all transitive packages stay verified ([ADR 0001](../../decisions/0001-official-cli.md), [ADR 0007](../../decisions/0007-bw-versions.md)).
- No change to product code, to the test content or to the behavior of `bw-takeout`.
- No Vaultwarden version handling in mise.

## Constraints

- The tasks call only `go` and `mise` commands, so they run on Windows without bash. The `gofmt -l` check and the key-material search move into small Go programs under `internal/tools/`, next to `skipreport`.
- The Go version should not exist twice. If mise reads `go.mod` (opt-in setting `idiomatic_version_file_enable_tools = ["go"]` in `mise.toml`), `go.mod` stays the source. Otherwise `mise.toml` holds the version and a check in `checks.yml` compares it with `go.mod`.
- A mise lockfile of revision 4 needs mise 2026.11.1 or later. The mise version is pinned in the Dockerfile and in the workflow.
- Dependabot does not read `mise.toml`. Tool versions are updated by hand, as Go and age are today.

## Approaches

- **A, mise for tools and tasks, Dockerfile unchanged:** keeps the image pins, but the versions stay in two places.
- **B, Dockerfile installs mise and reads `mise.toml`:** one place for versions, but the build context must become the repository root.
- **C, B plus `mise.lock`:** B with checksums for every platform. **Chosen**, because current mise releases verify checksums, signatures and attestations and fail closed, and the lockfile can hold entries for every platform used here.

## Decided

- Approach C, in the form used by the project rs-timelog: mise binary in the image, tools at first start in a volume. The first start needs network access; later starts work offline while the volume exists. The lockfile keeps the pin level of the project.
- OpenSpec is for user-facing changes, a design and plan under `docs/superpowers/` for infrastructure. The rule goes into `CONTRIBUTING.md` and `AGENTS.md`, and `docs/superpowers/` is committed.
- The npm packages stay with `npm ci` and the lockfile.
- A branch `mise-setup` and a pull request, with the CI run as evidence. `vaultwarden.yml` is started by hand on the branch.
- A short ADR, status proposed: "mise holds tool versions and tasks". Acceptance is a project decision.

## Left to the implementer

- Task names and exact task bodies, kept close to today's commands in `getting-started.md`, `ci.yml` and `checks.yml`.
- How to fetch mise in the Dockerfile with verification (release checksum or signature), and which mise version to pin. Check the newest release first.
- Whether mise reads the Go version from `go.mod` with `go 1.27.3`. Test it, then choose between the two constraints above.
- The tool set per platform in the lockfile, and a CI check that `mise.lock` matches `mise.toml`.
- Whether `age-keygen` is needed beside `age`. The Dockerfile installs both today.

## Evidence to collect

`ci.yml` and `checks.yml` green on Linux, macOS and Windows on the branch. A green manual `vaultwarden.yml` run. A fresh dev container build and start, a second start without network, and an empty volume without network. A clone setup on a machine outside the container, at least on Linux, with the mise task `setup`. Windows and macOS are covered by CI only, and the PR says so.
