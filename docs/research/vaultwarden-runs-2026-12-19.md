# Vaultwarden Runs with bw 2026.11.2, 19 December 2026

Moved unchanged from the test strategy when the test strategy was cut to the strategy alone ([consolidation design](../superpowers/specs/2026-12-20-consolidation-design.md), D1).

## Vaultwarden Test Run of 19 December 2026, bw-version-2026-11-2

In the dev container on Debian 12.15, Linux 7.0 x86_64, with Go 1.27.3, the Node 26.14.0 that the shell finds first, and Vaultwarden 1.37.4 for linux/amd64 (binary SHA-256 `392bc9afa7de1821e372a6d93369c87c1070644c68e26057017a2bf1b9cac3be`), `go test -count=1 -tags vaultwarden -v ./internal/e2e/` ran with the seed of design D6 of the change: a second imported login "e2e passkey P-384" with one P-384 passkey and `"httpAuthenticationEnabled": true`, so four items and two passkeys.

1. **`bw` 2026.11.1**, the `bw` of the container before the pin moved (npm layout, SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`): all 46 tests passed in 155 seconds.
2. **`bw` 2026.11.2** from `.local/bw-2026.11.2/`, with `PATH` starting at its `node_modules/.bin` (npm layout, SHA-256 of `bw.js` `26d951e4a6d121269c433cb3ee0d13f4437738e3fba013d76725dcb3cb58ebf1`): all 46 tests passed in 163 seconds.
3. **`bw` 2026.11.2 of the rebuilt image**, after the maintainer had rebuilt the dev container from the new pin: `bw --version` printed `2026.11.2`, `bw` resolved to `.devcontainer/node_modules/@bitwarden/cli/build/bw.js` with the same SHA-256 as in run 2, and all 46 tests passed in 160 seconds.

What Vaultwarden returned of the seed, by key names and counts only (the seed logs it on every seeding): both exports held 4 items and 2 passkeys in every run. The plaintext export declared `P-384` on 1 passkey; the encrypted export holds the curve encrypted. With 2026.11.1 no login of either export carried `httpAuthenticationEnabled`, because its import and its export model do not know the key. With 2026.11.2, in runs 2 and 3, one login of the plaintext and one of the encrypted export carried it, so Vaultwarden 1.37.4 stores and returns the key and the P-384 passkey.

Findings of each scenario, the same in all three runs:

- Seed: 3 items in `list items`, 1 in `list items --archived`, 4 items with 2 passkeys in the plaintext export.
- Intact vault, with two-step login: exit status 0, `verified`, 0 findings, 0 warnings, 2 of 2 attachments ok, both credential IDs in the plaintext export, and no warning about an unknown export key or item type. With 2026.11.2 this is the first export that holds `httpAuthenticationEnabled` and passes the known set.
- Tampered passkey: exit status 1, `failed`, four findings: `failed passkey_count_mismatch` for the P-256 passkey item with `expected=1 found=0`, and `unverified document_decryption_errors` with `count=3` for the plaintext export, the item list and the archived item list. The counts of 2026.11.2 equal those of 2026.11.1 in this run and in the [run of 24 November 2026](vaultwarden-runs-2026-11-24.md#vaultwarden-test-run-of-24-november-2026-bw-version-2026-11), so the cached views of `list items` and SDK 0.2.0-main.1277 write the same lines with the marker, and the second decryption that row 18 of the [code notes of 19 December 2026](bw-cli-code-notes-2026-12-19.md#decryption-error-lines) allows did not happen here. The intact P-384 login added no finding. 0 warnings.
- Organization backup as admin: exit status 0, `verified`, 0 findings, 0 warnings.
- Organization backup as user: exit status 1, `Failed:      snapshot: organization <id>: the account is neither owner nor admin`.
- Wrong master password and wrong two-step code: exit status 1, `Failed:      login: bw login failed: exit, exit code 1`, `Logout:      not needed, bw reported no login`, `Profile:     kept`. Ctrl-C at a prompt: `Failed:      login: bw login failed: exit`. So the logout of 2026.11.2 through its new `LogoutService` still refuses without a login, as the change logout-when-logged-out expects.

The log check found none of the 93 recorded values in any run.

Durations with 2026.11.1 and 2026.11.2: seeding 6.3 and 6.7 seconds, the intact test 12.5 and 13.3 seconds, the tampered test 12.2 and 13.9 seconds, the organization backup test 12.4 and 13.6 seconds, a logout 0.4 seconds in both.

The regular checks of the same day, with Go 1.27.3: `mise run check` passed (lint with `gofmt`, `go vet` for Linux, macOS and Windows, the key-material search with the P-384 pattern, the changelog and notices checks; `go test -count=1 -json ./... | go run ./internal/tools/skipreport` with only expected skips; `go test -race ./...`), `go vet -tags vaultwarden ./internal/e2e/` passed, and `openspec validate bw-version-2026-11-2 --strict` passed. The change added no skip. With the curve comparison of the passkey key check removed on purpose, `TestKeyOnAnotherCurveThanDeclared` failed; the change was reverted. After the review fixes of the same day, which added the P-521 pattern to the key-material search with `TestKeysFindsP521Key` (it failed before the pattern was added), `mise run check`, `go vet -tags vaultwarden ./internal/e2e/` and `openspec validate bw-version-2026-11-2 --strict` passed again, with the same expected skips.


Not run here: Linux amd64 through `vaultwarden.yml`, which the [CI run of the same day](#vaultwarden-ci-run-of-19-december-2026-bw-version-2026-11-2) covered, Linux arm64, macOS, Windows and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

## Vaultwarden CI Run of 19 December 2026, bw-version-2026-11-2

With the permission of the maintainer, the workflow `vaultwarden.yml` was started by hand on the branch `bw-version-2026-11-2`, on the commit `1af9880` ([run 50513717876](https://github.com/sercxanto/bw-takeout/actions/runs/50513717876), ubuntu-24.04, Linux amd64, Go 1.27.3, Node 24.23.0 of `mise.toml`, `bw` 2026.11.2 from the lockfile of the pin with the SHA-256 of `bw.js` `26d951e4a6d121269c433cb3ee0d13f4437738e3fba013d76725dcb3cb58ebf1`). The run succeeded in 5 minutes 2 seconds, all 46 tests of `internal/e2e` passed in 265 seconds, none skipped, and the log check found none of the 93 recorded values. The commit holds the code of the change and the fixes of its two review rounds.

The findings equal those of the [runs in the dev container](#vaultwarden-test-run-of-19-december-2026-bw-version-2026-11-2): six verified backups without warnings, among them the intact vault with both seeded passkeys, and the tampered passkey with `failed passkey_count_mismatch item=<passkey item> expected=1 found=0` and `unverified document_decryption_errors` with `count=3` for the plaintext export, the item list and the archived item list. Every seeding logged 4 items and 2 passkeys in both exports, 1 login with `httpAuthenticationEnabled` in each, and 1 passkey that declares P-384 in the plaintext export.

## Vaultwarden CI Run of 19 December 2026 on main, bw-version-2026-11-2

After the merge of the change ([PR #25](https://github.com/sercxanto/bw-takeout/pull/25)), the workflow `vaultwarden.yml` was started by hand on `main`, on the merge commit `1d16899` ([run 50515559898](https://github.com/sercxanto/bw-takeout/actions/runs/50515559898), ubuntu-24.04, Linux amd64, Go 1.27.3, Node 24.23.0, `bw` 2026.11.2 with the SHA-256 of `bw.js` `26d951e4a6d121269c433cb3ee0d13f4437738e3fba013d76725dcb3cb58ebf1`). The run succeeded in 4 minutes 11 seconds, all 46 tests of `internal/e2e` passed in 221 seconds, none skipped, and the log check found none of the 93 recorded values. The findings and the seed counts equal those of the [run on the branch](#vaultwarden-ci-run-of-19-december-2026-bw-version-2026-11-2), with `count=3` for each document of the tampered scenario. The report of `TestOrganizationRoleIsRefused` names another SHA-256, that of the recording shim the test puts in front of `bw`.
