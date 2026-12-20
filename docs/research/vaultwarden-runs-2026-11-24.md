# Vaultwarden Runs with bw 2026.11.1, 24 November 2026

Moved unchanged from the test strategy when the test strategy was cut to the strategy alone ([consolidation design](../superpowers/specs/2026-12-20-consolidation-design.md), D1).

## Vaultwarden Test Run of 24 November 2026, bw-version-2026-11

In the dev container on Debian 12.15, Linux 6.8 aarch64, with Go 1.27.3 and Vaultwarden 1.37.4 for linux/arm64 (binary SHA-256 `ae658947f85964e934d7673d9cab4c0edbce8e6167422d6ff3b10008e125421d`), `go test -count=1 -tags vaultwarden -v ./internal/e2e/` ran three times with the stricter assertions of design D3 and the new check for unknown export keys. All three runs used the Node 24.22.3 of the image (`PATH` starting with `/usr/local/bin`), not the Node 26 that the shell of the dev container finds first.

1. **`bw` 2026.10.1**, the `bw` of the image (npm layout, SHA-256 of `bw.js` `8a443d1190643330826e8cc0b27381fba5af5a06c6c3d7c7254033913a51ee9b`): all 38 tests passed in 438 seconds.
2. **`bw` 2026.11.1** from `.local/bw-2026.11.1/`, with `PATH` starting at its `node_modules/.bin` (npm layout, SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`): all 38 tests passed in 107 seconds.
3. **`bw` 2026.11.1 of the rebuilt image**, after the maintainer had rebuilt the dev container from the new pin: `bw --version` printed `2026.11.1`, `/usr/local/bin/bw` resolved to `/opt/bootstrap/node_modules/@bitwarden/cli/build/bw.js` with the same SHA-256 as in run 2, and all 38 tests passed in 66 seconds.

Findings of each scenario, the same in all three runs:

- Intact vault, with two-step login: exit status 0, `verified`, 0 findings, 0 warnings, 2 of 2 attachments ok, and no warning about an unknown export key or item type. The seed through `bw` worked unchanged, also with 2026.11.1, whose `create item` and `create attachment` now always take the SDK path (see the [code notes of 24 November 2026](bw-cli-code-notes-2026-11-24.md#attachment-download)).
- Tampered passkey: exit status 1, `failed`, four findings: `failed passkey_count_mismatch` for the passkey item with `expected=1 found=0`, and `unverified document_decryption_errors` with `count=3` for the plaintext export, the item list and the archived item list. The decryption error counts of 2026.11.1 equal those of 2026.10.1 in this run and in the [run of 21 November 2026](https://github.com/sercxanto/bw-takeout/blob/10c1877/docs/development/testing.md#vaultwarden-test-run-of-21-november-2026), so the per-item decryption of 2026.11.1 writes the same lines with the marker. Run 3 showed the same counts. 0 warnings.
- Organization backup as admin: exit status 0, `verified`, 0 findings, 0 warnings, both organization documents with the two seeded items, both attachments ok.
- Organization backup as user: exit status 1, `Failed:      snapshot: organization <id>: the account is neither owner nor admin`, no organization export started.
- Wrong master password and wrong two-step code: exit status 1, `Failed:      login: bw login failed: exit, exit code 1`, `Logout:      failed (exit)`, `Profile:     removed`.

The log check found none of the 60 recorded values in any run.

Durations with 2026.10.1 and 2026.11.1: seeding 45.8 and 9.4 seconds, the intact backup 37.7 and 9.4 seconds, the tampered backup 36.6 and 9.0 seconds, the organization backup 50.4 and 11.4 seconds, a logout 2.6 and 0.6 seconds. The difference matches the new exit after a command (PM-45308): 2026.10.1 waited for timers left behind, about two seconds per `bw` process, and 2026.11.1 exits as soon as its output is flushed.

The regular checks of the same day, with Go 1.27.3 and OpenSpec 2.0.0: `gofmt -l .` printed nothing, `go mod tidy -diff` showed no change, `go vet ./...`, `GOOS=darwin go vet ./...`, `GOOS=windows go vet ./...` and `go vet -tags vaultwarden ./internal/e2e/` passed, `go test -race ./...` passed, `go test -count=1 -json ./... | go run ./internal/tools/skipreport` passed with only expected skips, the key-material search of `checks.yml` found nothing, and `openspec validate bw-version-2026-11 --strict` passed. The change added no skip. With the identifier rule of design D5 disabled on purpose, `TestKeysThatAreNotIdentifiers`, `TestIdentifierRule`, `TestUnknownKeyThatIsNotAnIdentifier` and `TestFailingCaptureWithSensitiveContent` failed; the change was reverted.

Not run here: Linux amd64, which the [CI run of the same day](#ci-run-of-24-november-2026-bw-version-2026-11) covered, macOS, Windows and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

## CI Run of 24 November 2026, bw-version-2026-11

The workflows ran on [pull request 8](https://github.com/sercxanto/bw-takeout/pull/8) of the branch `bw-version-2026-11` at commit `eedd8b6`, the commit of the change. [Checks](https://github.com/sercxanto/bw-takeout/actions/runs/45490804765) passed in 30 seconds: format, vet with the tag `vaultwarden`, module tidiness and the key-material search. In [CI](https://github.com/sercxanto/bw-takeout/actions/runs/45490804929) the test matrix passed on `ubuntu-24.04`, `macos-26` and `windows-2025`.

`vaultwarden.yml` was started by hand on the branch at the same commit ([run](https://github.com/sercxanto/bw-takeout/actions/runs/45490800218)). It passed on `ubuntu-24.04` (Linux amd64) with the dev container image built from the new pin: `bw` 2026.11.1 with the SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`, the same as on Linux arm64, and the Vaultwarden 1.37.4 binary for linux/amd64 with SHA-256 `392bc9afa7de1821e372a6d93369c87c1070644c68e26057017a2bf1b9cac3be`. The job took 2 minutes 9 seconds: 4 seconds for the checkout, 27 seconds for the build of the image and 1 minute 33 seconds for `go test -count=1 -tags vaultwarden -v ./internal/e2e/`, of which the package took 80.8 seconds. All 38 tests passed. The findings equal those on Linux arm64: the intact and the organization backup verified, and the tampered passkey failed with `passkey_count_mismatch` and `document_decryption_errors` with `count=3` for the plaintext export, the item list and the archived item list. The log check found none of the 60 recorded values. The earlier run of the organization-export change took 7 minutes 27 seconds for the same step with `bw` 2026.10.1.

Evidence level: mock on three platforms for the regular suite, automated end-to-end against Vaultwarden 1.37.4 on Linux amd64 for `internal/e2e`.
