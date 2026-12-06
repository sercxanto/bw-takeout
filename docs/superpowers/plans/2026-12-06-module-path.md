# Module Path Plan

Infrastructure change, no OpenSpec change: the command, its output and its formats stay the same.

**Goal:** The Go module is named `github.com/sercxanto/bw-takeout` instead of `bw-takeout`, so that `go install github.com/sercxanto/bw-takeout/cmd/bw-takeout@<ref>` works for a tag, a branch or a commit, directly or through the `go:` backend of mise. A tester can then install an unreleased branch on another machine without a checkout.

**Background:** The change `capture-verification` created the module as `bitwarden-backup` "until a hosting location is settled" and listed the final module path as an open question (design D12 of the archived change). The rename to `bw-takeout` on 15 November 2026 changed the name but kept the short form. The repository is now hosted at `github.com/sercxanto/bw-takeout`, which answers the open question. A module path without a domain builds and tests fine, but `go install` with a version cannot fetch it, because the path does not match the repository.

**Constraints**
- Mechanical change only: no change to product code beyond import paths, to tests or to behavior.
- `go.sum` and the dependency versions stay the same; `go mod tidy -diff` stays empty.
- `.github/expected-skips.txt` names packages by import path and changes with them, otherwise the skip report fails.
- Archived OpenSpec changes and the research reports keep the old names as history.
- The main specs under `openspec/specs/` stay unchanged: none names the module path. The manifest requirement in `backup-archive` asks for "the tool version" without fixing its form, and it still holds when an installed binary reports a pseudo-version instead of `(devel)`.
- Not in scope: release binaries, a release workflow, an install section for users. The README keeps saying that there is no installable application.

**Steps**
1. In `go.mod`, set `module github.com/sercxanto/bw-takeout`.
2. Rewrite every import `"bw-takeout/...` to `"github.com/sercxanto/bw-takeout/...` in all Go files, test files and files behind the build tag `vaultwarden` included; then `gofmt -l .` must stay empty (import grouping may move).
3. Replace the package column of `.github/expected-skips.txt`, keeping the column alignment.
4. Search for the old path outside Go files (`grep -rn '"bw-takeout/\|bw-takeout/internal\|bw-takeout/cmd'`, excluding `openspec/changes/archive/` and `docs/research/`) and fix what is left, such as documentation that names a package by import path.
5. `mise run check` and `mise run build`; `go vet -tags vaultwarden ./...` is part of `lint`.
6. Check the install path from the pushed branch on a clean `GOPATH`: `GOPATH=$(mktemp -d) GOFLAGS=-modcacherw go install github.com/sercxanto/bw-takeout/cmd/bw-takeout@<commit>`, once with the commit hash and once with the branch name. The repository is public, so Go fetches through `proxy.golang.org` and checks `sum.golang.org`. The proxy may answer a branch name with an older commit for a while after a push; the commit hash is unambiguous. The binary must start, and the tool version it writes into the manifest (`toolVersion` in `internal/run`) must be the pseudo-version of the commit instead of `(devel)`; check it with a backup against the fake `bw` or by reading the build info with `go version -m`. Record the result in the pull request.
7. Documentation: in `docs/development/getting-started.md`, add how a tester installs a branch with `go install ...@<branch>` or `mise use go:github.com/sercxanto/bw-takeout/cmd/bw-takeout@<ref>`, with the note to prefer a commit hash over a branch name right after a push, and that `bw` must be installed separately. Try the mise form in step 6 as well and document only what worked.
8. Pull request with CI; `CI` runs because Go files and `go.mod` change.
