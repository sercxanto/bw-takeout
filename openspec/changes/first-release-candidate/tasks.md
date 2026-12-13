# Tasks

## Recommended apply setup

Model Opus, effort high. The code is small and fully designed, but the release workflow holds the only write rights of the repository and publishes files that users run on a machine with their vault, so a wrong permission, an unpinned action or a tag check that lets a wrong commit through is easy to miss and costly to undo. Tasks 4 and 8 deserve the most care.

## Maintainer approvals

Given by the maintainer on 10 December 2026 so that the apply session can run without pauses. They hold for this change only and for the actions named here:

- Model Opus and effort high for the apply session. The confirmation that `openspec/config.yaml` asks for before the first task is given.
- Editing `openspec/config.yaml` for the changelog rule (task 2.3).
- Committing to the branch `first-release-candidate`, never to `main`, and pushing that branch to `origin`. This replaces "do not commit" of the apply guidance for this change. Commit messages follow the repository's convention and the attribution lines the session is given.
- Starting the workflow `release.yml` by hand on that branch (task 4.3), and downloading its artifacts.
- Creating the tag ruleset for `v*` through the GitHub API (task 6.1).
- Opening the pull request and watching its checks (task 7.3).
- After the maintainer pushed the tag: reading the release, downloading its files, installing from it on Linux and recording the results (tasks 8.1 to 8.3).

Not approved, and left to the maintainer: merging the pull request, pushing the tag `v0.1.0-rc.1` or any other tag, and the check on macOS. The apply session never does these, also if a step seems to need them.

## 1. Version package, command and report lines

- [x] 1.1 Add `internal/version` as in design D1: `Tool`, `Commit`, `Line` and `IsRelease`, using the standard library only, with the build information injectable for tests. Verify: `go test ./internal/version` passes with a table test for every scenario of "Only a plain version is a release version" (`v0.1.0`, `v0.1.0-rc.1`, a pseudo-version, `v0.1.0+dirty`, `(devel)`, empty, `v01.2.3`, `v1.2`) and for the three forms of the commit part of `Line` (clean, modified, none recorded).
- [x] 1.2 Replace `run.toolVersion` by `version.Tool` so that the manifest and the report read one function. Verify: the existing tests of `internal/run` and `internal/manifest` pass unchanged, and a new test builds a generation through the publishing step with the version injected and asserts that `tool.version` in the manifest equals `version.Tool()` ("One version string everywhere").
- [x] 1.3 Add `--version` to `dispatch` and the usage text as in design D2. Verify: `go test ./cmd/...` passes with tests for "The version command": a tagged build, a development build, a build without a commit, an empty program search path with an empty working directory, and a further argument giving the usage status. The documentation test of `cmd/bw-takeout` (`docs_test.go`) still passes.
- [x] 1.4 Add the lines `Version:` and `Note:` to the setup lines of the report as in design D3, with the version in `run.Setup`. Verify: tests for the three scenarios of "The report names the version and warns about a pre-release", the existing line-by-line tests of `internal/report` and `cmd/bw-takeout` updated with the new lines, and a test that the exit status of the same run is equal for `v0.1.0` and `v0.1.0-rc.1`.
- [x] 1.5 Add the `Tool:` line and the note to the output of `verify` as in design D3. Verify: tests for the three scenarios of "The offline check names the version that wrote a generation", the sentinel test of `offline-verification` (no vault content in the output) still passes, and `internal/offline/deps_test.go` still passes, which shows the new import does not widen what the package may use.
- [x] 1.6 Update `docs/user/usage.md` (`--version`, the two report lines and the `verify` lines), `docs/user/limitations.md` (a section "Pre-releases": a backup of a pre-release is a test backup, the format may change, a later version may not open it) and the spec coverage in `docs/development/testing.md` with one row per scenario of `tool-version`. Verify: every new row names a test that exists (`go test -run <name> -v` finds it), and the pages read against the `tool-version` spec.

## 2. Changelog checks and file

- [x] 2.1 Add `release-tag`, `changelog` and `release-notes` to `internal/tools/repocheck` as in design D6 and D4 step 1. `release-tag <tag>` accepts `v` plus semantic version 2.0.0 without build metadata; `changelog` checks the form of the spec; `release-notes <version>` prints the lines below one heading up to the next section and fails for a missing or empty one. Verify: tests for every scenario of "Only a valid version tag starts a release" that concerns the tag form (`v0.1.0-rc.1`, `v0.1.0`, `v0.1`, `v01.2.3`, `v0.1.0+build5`), for every scenario of "The changelog keeps one form", and for both scenarios of "The release text is the changelog section".
- [x] 2.2 Write `CHANGELOG.md` with its preface and an empty `## [Unreleased]` section, and add `repocheck changelog` to the `lint` task of `mise.toml`. The section for `0.1.0-rc.1` is written at release time (task 8). Verify: `mise run lint` passes, and fails after a test edit that puts `0.1.0-rc.1` above `0.1.0-rc.2` (revert the edit).
- [x] 2.3 Add to the `tasks` rules of `openspec/config.yaml` (approved above): a change that users can see plans one task that adds its line under `## [Unreleased]` in `CHANGELOG.md`, in English, from the point of view of a person who runs the program, under `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` or `Security`. Add one sentence about the changelog line to `CONTRIBUTING.md`. Verify: `openspec instructions tasks --change first-release-candidate --json` lists the new rule, and `openspec validate first-release-candidate --strict` passes.

## 3. Notices of third-party code

- [x] 3.1 Add `notices` and `notices -check` to `internal/tools/repocheck` as in design D7: the union of the modules of `go list -deps` for `linux/amd64`, `linux/arm64`, `darwin/arm64` and `windows/amd64`, their `LICENSE` files, and the license of the Go standard library, sorted by module path. Verify: tests with a fake module cache for every scenario of "Notices of third-party code ship with every binary" (up to date, version raised, module added, standard library named) and for a module without a license file, which fails the run.
- [x] 3.2 Generate `THIRD_PARTY_NOTICES.md`, add the tasks `notices` and the check to `mise.toml`, and let `lint` run the check. Verify: `mise run lint` passes; the file names `filippo.io/age`, `filippo.io/hpke`, `golang.org/x/crypto`, `golang.org/x/sys`, `golang.org/x/term`, `github.com/BurntSushi/toml`, `github.com/adrg/xdg` and the Go standard library, each with a license text; after `go get golang.org/x/term@<older version>` on a scratch copy the check fails and names the module.
- [x] 3.3 Correct the paragraph on third-party notices in `docs/development/releases.md`: the generated file, the Go standard library, the rule that Dependabot pull requests need `mise run notices`, and that every archive ships the file. Verify: the paragraph names the check and the task, and its list of modules equals the list in the generated file.

## 4. Release workflow

- [x] 4.1 Write `.github/workflows/release.yml` as in design D4: trigger on tags `v*` and `workflow_dispatch`, jobs `check`, `build` and `publish`, the archive names of design D5, `SHA256SUMS`, the build provenance attestation and `gh release create --verify-tag --notes-file`, pre-release set from the version. Resolve every action to a commit with `gh api repos/<owner>/<action>/commits/<tag>` and write the tag as a comment, as `ci.yml` does; reuse the pins of `checkout` and `mise-action` from `ci.yml`. Verify: `python3 -c "import yaml,sys; yaml.safe_load(open('.github/workflows/release.yml'))"` parses it, and a local run of the build steps in a scratch clone with the tag `v0.1.0-rc.1` produces three archives whose `go version -m` shows that version and whose content matches "One archive per supported platform".
- [x] 4.2 Extend `TestWorkflowStructure` in `internal/tools/skipreport/workflow_test.go` for `release.yml`: every `uses` names a full commit, the `check` and `build` jobs declare no write permission, the `publish` job declares exactly `contents: write`, `attestations: write` and `id-token: write`, the `publish` job needs the other two, and it runs only for a tag. Verify: `go test ./internal/tools/skipreport` passes, and fails when a scratch copy of the workflow gets `contents: write` in the build job.
- [x] 4.3 Dry run of the workflow on the real runner, which no local run can replace: it adds `fetch-depth` with tags, the pinned actions and the runner's toolchain. Steps: (1) commit the work so far to the branch `first-release-candidate` and `git push origin first-release-candidate`; (2) `gh workflow run release.yml --ref first-release-candidate`; (3) `gh run watch <run-id> --exit-status`, with the run ID from `gh run list --workflow release.yml --limit 1 --json databaseId`; (4) `gh run download <run-id> --dir <empty directory in the scratchpad>`; (5) `tar -tzf` on each archive, and `sha256sum --check SHA256SUMS` if the dry run made the file. Verify: the jobs `check` and `build` pass, `publish` is skipped, the three archives have the names of design D5 and hold exactly `bw-takeout`, `LICENSE` and `THIRD_PARTY_NOTICES.md`. A failure is fixed in the workflow and the dry run repeated, up to three times; then stop and report. Record the run ID, the duration and the file list in `docs/development/testing.md`.
- [x] 4.4 Update `docs/development/integrations.md` with the new workflow, its job structure, permissions and pins, and the sentence on Dependabot for its actions, and add the rows of the scenarios of `release-distribution` to the spec coverage of `docs/development/testing.md`. Verify: every row names a test or a manual task that exists, and the page's pin table lists every action of `release.yml`.

## 5. ADRs and user texts

- [x] 5.1 Write ADR 0012 "Versions and releases" with status proposed (design D10): the tag scheme and `rc.N`, the version string source, the archive names, the rule that a published tag is never moved, the attestation and what it proves, the alternatives of D1, D4 and D5, and the consequences. Add it to `docs/decisions/README.md`. Update ADR 0005 in place as in D10. Verify: both pages link each other and this change's design, and the criteria of `CONTRIBUTING.md` are named in ADR 0012.
- [x] 5.2 Rewrite `docs/user/installation.md` as in design D9 (mise, a downloaded archive with checksum and attestation, `go install`, the platforms of `rc.1`, no Windows archive, the macOS limit). Update `README.md` (status and the warning: a candidate for testing, not the only backup), `SECURITY.md` (supported versions: fixes go to `main` and ship in the next candidate), `docs/user/security.md` (what a checksum and an attestation prove) and `docs/development/releases.md` (the tag checklist of design D6 and D8, the sections of candidates, the criteria for `v0.1.0`: a run on Bitwarden Cloud, a Windows test, an offline read test on a second system, the ADRs accepted or named open; and the deferred list: Windows archives, Homebrew, signing). Update `docs/development/architecture.md` roadmap item 6. Verify: `go test ./cmd/...` (documentation test) passes, every relative link resolves (`git grep -n "](" docs README.md SECURITY.md` checked with the link test of the repository, if present, or by opening each), and the installation page's commands equal the ones task 8 runs.

## 6. Repository setting

- [x] 6.1 Create the tag ruleset (approved above). Without it a tag could be moved after users fetched it, and a workflow cannot set it. Run `gh api --method POST repos/sercxanto/bw-takeout/rulesets --input <file>` with a file in the scratchpad holding `{"name":"release tags","target":"tag","enforcement":"active","conditions":{"ref_name":{"include":["refs/tags/v*"],"exclude":[]}},"rules":[{"type":"update"},{"type":"deletion"}],"bypass_actors":[]}`. It restricts updates and deletions only, so that creating a tag stays possible. Verify: `gh api repos/sercxanto/bw-takeout/rulesets --jq '.[] | select(.name=="release tags") | .enforcement'` prints `active`. Record the date in `docs/development/releases.md`. If the API refuses (for example a 403), stop this task, leave it unchecked and tell the maintainer to create the ruleset in the web interface: Settings, Rules, Rulesets, New tag ruleset, name `release tags`, enforcement Active, target pattern `v*`, rules "Restrict updates" and "Restrict deletions" only, empty bypass list.

## 7. Integration and pull request

- [x] 7.1 Run `mise run check`, `openspec validate first-release-candidate --strict` and `go test -race ./...` in the dev container, and `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...`. Verify: all pass.
- [x] 7.2 Write the section `## [0.1.0-rc.1] - <date>` in `CHANGELOG.md` below an empty `## [Unreleased]`, with a short account of what the program does (backup of one or several accounts, organizations, the completeness verdict, the age archive and `verify`) and of what it does not (no Windows archive, the limits in `docs/user/limitations.md`), in English and from the user's point of view. Use the date of the day of the session and say in the pull request that the date should be the day of the tag. Verify: `mise run lint` passes and `go run ./internal/tools/repocheck release-notes 0.1.0-rc.1` prints the section.
- [x] 7.3 Push the branch, open a pull request with `gh pr create` that names the change, its impact, the tests that ran, the dry run of task 4.3 and the remaining gaps (as `CONTRIBUTING.md` asks), and watch the checks with `gh pr checks --watch`. Do not merge. Verify: every check of the pull request passes, or the failures are fixed and pushed. Then end the session with the report and the maintainer steps listed under "Workflow follow-up".

## 8. First release candidate

These tasks start after the maintainer merged the pull request and pushed the tag `v0.1.0-rc.1`. If `gh release view v0.1.0-rc.1` finds no release, stop and say that the maintainer steps are not done yet. If a step fails, do not move or delete the tag: record what happened, fix it in a new change or a fix on `main`, and tell the maintainer that `v0.1.0-rc.2` follows.

- [x] 8.1 Check the release. Steps: (1) `gh run list --workflow release.yml --limit 1` and `gh run watch <run-id> --exit-status`; (2) `gh release view v0.1.0-rc.1 --json isPrerelease,assets` shows a pre-release with the three archives and `SHA256SUMS`; (3) `gh release view v0.1.0-rc.1 --json body --jq .body | diff - <(go run ./internal/tools/repocheck release-notes 0.1.0-rc.1)` prints nothing; (4) in an empty directory in the scratchpad `gh release download v0.1.0-rc.1 --repo sercxanto/bw-takeout`, then `sha256sum --check SHA256SUMS` and `gh attestation verify bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz --repo sercxanto/bw-takeout --signer-workflow sercxanto/bw-takeout/.github/workflows/release.yml --source-ref refs/tags/v0.1.0-rc.1 --deny-self-hosted-runners` (the command of the installation page since review fix R1). Verify: every step gives the stated result. Record the run ID, the duration and the output of the last two commands in `docs/development/testing.md`.
- [x] 8.2 Install on Linux amd64 from the real release, in an isolated mise data directory in the scratchpad (`MISE_DATA_DIR`, `MISE_CONFIG_DIR`) so that the dev container's tools stay untouched: `mise use -g -v github:sercxanto/bw-takeout@0.1.0-rc.1`, then `bw-takeout --version`; and `GOBIN=<scratchpad directory> go install github.com/sercxanto/bw-takeout/cmd/bw-takeout@v0.1.0-rc.1`, then `<scratchpad directory>/bw-takeout --version`. Verify: both lines start with `bw-takeout v0.1.0-rc.1`, the second names `commit unknown`, and the verbose output of mise says whether it checked an attestation. Correct `docs/user/installation.md` where the result differs from what it says, and record the outputs in `docs/development/testing.md`.
- [x] 8.3 Ask the maintainer for the result of the check on macOS arm64 and record it. The steps for the maintainer, to be given in the message: `mise use -g -v github:sercxanto/bw-takeout@0.1.0-rc.1` and `bw-takeout --version`; then download `bw-takeout_0.1.0-rc.1_darwin_arm64.tar.gz` in a browser, unpack it, run `./bw-takeout --version` and `xattr -l bw-takeout`. What to send back: the output of each command and whether macOS stopped the downloaded file. Verify: the result is recorded in `docs/development/testing.md`, and `docs/user/installation.md` states what happened. If the maintainer says to skip it, record that the macOS check was not run.
- [x] 8.4 Record the release in `docs/development/releases.md` (the date, the tag, the run and the results of 8.1 to 8.3) and answer the open question of the design about the attestation check by mise. Verify: both pages name `v0.1.0-rc.1` and the run ID, and `openspec validate first-release-candidate --strict` passes.

## Review fixes

Review of 11 December 2026, before the merge, see "Review of 11 December 2026" in the design.

- [x] R1 (S1, C4) Say what the attestation and the rule "only commits on `main`" really hold: the installation page, the security page, `releases.md` and ADR 0012 give `gh attestation verify` with `--signer-workflow`, `--source-ref` and `--deny-self-hosted-runners`, and say that the check for `main` is part of the tagged commit's workflow and holds as long as only the maintainer can push tags. Task 8.1 uses the same command. Documentation only.
- [x] R2 (C1) Move `PreReleaseNote` above the doc comment of `Writer.Setup` and name the version line in that comment. A comment only; `go doc ./internal/report Writer.Setup` shows the comment again.
- [x] R3 (C2) Correct the section "Pre-releases" of the limitations page: a later version may fail on an unknown format version or, after a layout change without a new format version, on entries that do not match the format.
- [x] R4 (C3) Count only lines that are neither empty nor entry headings as content, in `repocheck changelog` and `release-notes`. Regression test `TestChangelogSectionWithOnlyHeadings`, which failed before the fix.
- [x] R5 (C5) Name `CHANGELOG.md`, the third-party notices and `releases.md` in the navigator `docs/README.md`.
- [x] R6 (second round, S1 and C1) Add `--deny-self-hosted-runners` to the attestation command of the security page and ADR 0012, as R1 says for every page.
- [x] R7 (second round, C2) Say in "Repository Settings" of `releases.md` that the rule "only commits on `main`" holds only while only the maintainer can push tags, and carry the open ruleset decision to the design's open questions and to "Workflow follow-up".
- [x] R8 (second round, C3) Correct R3: a later `verify` may fail, the message `entries do not match the format or the manifest` can mean an older candidate or a changed archive, and the writing version is in the report's `Version:` line or an earlier `Tool:` line, not in the output of a failing `verify`.

Review of 13 December 2026, after task 8.4, see "Review of 13 December 2026" in the design. Documentation and records only, so no regression test.

- [x] R9 (S1) Say on the installation page, in `releases.md` and in the design that mise gets the release data with the asset digest and the attestation through `mise-versions.jdx.dev`, and that whoever needs proof of origin checks a downloaded archive with `gh attestation verify`.
- [x] R10 (C1) Point to the section on macOS before the unpack step of the installation page, so that the quarantine mark is removed before the copy and the first run.
- [x] R11 (C2) Name in the macOS record what was not reported (the version lines, the verbose mise output, `xattr -l`), drop the version claim that was not reported, say that the mise check was seen on Linux amd64, and point the Linux record to the macOS one.
- [x] R12 (C3) Run `bw-takeout --version` on the program search path of the activated isolated mise environment, as task 8.2 and the scenario "Install on Linux" say, and record it next to the earlier `mise exec` check.
- [x] R13 (C4) Add the check of mise to "Checking a Download" of the security page.

Second round of 13 December 2026: R9 to R13 held. Four low findings, fixed in the documentation and the records without a third round.

- [x] R14 (second round, security note and C1) "None of these checks" instead of "Neither" on the security page, which now lists three checks.
- [x] R15 (second round, C2) Step 6 of "Making a Release" installs with `mise use -g -v` from a directory outside the checkout.
- [x] R16 (second round, C3) Record the macOS version of the check, 27.2.1, which the maintainer gave on request.
- [x] R17 (second round, C4) Say that `MISE_GLOBAL_CONFIG_FILE` named a file in the empty configuration directory.

## Workflow follow-up

Maintainer steps between task 7.3 and task 8.1, which the apply session never does:

- Read the pull request, in particular `release.yml`, `CHANGELOG.md` and the date of the `0.1.0-rc.1` section, and merge it.
- `git switch main && git pull --ff-only`, then `git tag -a v0.1.0-rc.1 -m "v0.1.0-rc.1"` and `git push origin v0.1.0-rc.1`. Change the date in the changelog first if the tag is not pushed on the day the section names.
- Start the apply session again for this change. It continues with task 8.1.

Afterwards:

- Archive the change after task 8.3 is recorded, so that the specs describe a release that worked.
- Before `rc.2`: the maintainer's Windows test, and a change that adds a Windows archive if it passes.
- Later: Homebrew, signing, and the change that freezes format version 1 with `v0.1.0`.
- Decide whether the tag ruleset also restricts the creation of `v*` tags to the maintainer (open question of the design), at the latest before a second person gets write access.
