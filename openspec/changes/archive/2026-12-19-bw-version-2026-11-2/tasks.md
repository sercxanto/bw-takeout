# Tasks

## Recommended apply setup

Model Opus, effort high. The change starts with code reading of a large upstream diff with stop points (logout, list, decryption path, standard error), and it changes the passkey rule that decides between verified and failed, where a wrong curve check would pass a broken key without any test noticing.

## 1. Assumption register for bw 2026.11.2

- [x] 1.1 Fetch `bitwarden/clients` at `cli-v2026.11.1` and `cli-v2026.11.2` into `.local/bw-src/` (shallow, `apps/cli/` and `libs/` without test files), and install `@bitwarden/cli@2026.11.2` with npm into `.local/bw-2026.11.2/`. Record the hash of `build/bw.js`, the line count, the SDK version and its WebAssembly builds, and the Node engine range. Verify: the tag resolves to `18917c0e7b189e7231d073c6b28e4a3de3d212cb` as the GitHub release names it, and `.local/bw-2026.11.2/node_modules/.bin/bw --version` prints `2026.11.2` under the Node of the dev container. If the engine range excludes that Node, stop and ask the maintainer.
- [x] 1.2 Write `docs/research/bw-cli-code-notes-<date>.md` with every row of the register of 24 November 2026 and the added rows of design D2, each with its source, the code that depends on it, where it was checked in the 2026.11.2 source or bundle, and the result (unchanged, changed, not determinable). Include the literal decryption error marker and premium sentence from the 2026.11.2 bundle, the logout through `LogoutService` against the behavior recorded in logout-when-logged-out, the cached views of `list` and `get`, the deprecation line of `export --organizationid` and how `internal/bwcli` treats an unknown line on standard error, the sync services, the restricted-item policy, the migration permission of PM-39460, and whether Vaultwarden 1.37.4 sets `VFO1Foundation`. Verify: every row has a result and a file reference. If a row reads "changed" in a way that affects the client, stop and ask the maintainer before continuing.
- [x] 1.3 In the same notes, list the keys of every place of design D4 of bw-version-2026-11 for 2026.11.2, and the keys that 2026.11.2 added or removed against 2026.11.1. Record the place of the passkeys in `LoginExport`, the keys of `Fido2CredentialExport`, the key curves of `Fido2CredentialView` and how a new credential stores `keyAlgorithm`, `keyCurve` and `keyValue`. Verify: every place has a list, and the added keys are exactly `login.httpAuthenticationEnabled` or the difference is named and stopped for a decision.
- [x] 1.4 Add a row for the new notes to `docs/research/research-summary.md` with version, method and scope, stating that it is code reading only. Verify: the relative link resolves to the new file (`ls` of the target from `docs/research/`).

## 2. Pin

- [x] 2.1 Change `.devcontainer/package.json` to `@bitwarden/cli` 2026.11.2 and regenerate `.devcontainer/package-lock.json` with `npm install --package-lock-only` in `.devcontainer/`. Verify: the lockfile names `cli-2026.11.2.tgz` with an integrity hash, `@fission-ai/openspec` is unchanged, and `npm ci --dry-run` in a copy of the directory succeeds.
- [x] 2.2 Run `npm audit` against the new lockfile and update the known advisories in `docs/development/integrations.md`. Verify: the paragraph names the date and every advisory that `npm audit` reports for the `@bitwarden/cli` tree, or states that there is none.

## 3. Known key httpAuthenticationEnabled

- [x] 3.1 Add `httpAuthenticationEnabled` to `loginKeys` in `internal/capture/keys.go` (design D3) and name 2026.11.2 as a source in the comment there and in `internal/capture/doc.go`, including the documented form of a login. Verify with a test that a personal plaintext export, a personal encrypted export and an organization encrypted export whose logins carry `"httpAuthenticationEnabled": true` or `false` record no unknown key path, and that a sibling key such as `httpAuthenticationEnabledX` is still reported as `items[].login.httpAuthenticationEnabledX`.
- [x] 3.2 Update `docs/user/limitations.md` ("What a Verdict Can and Cannot Detect"): the keys come from the export models of 2026.10.1, 2026.11.1 and 2026.11.2. Verify: no page under `docs/user` names only 2026.10.1 and 2026.11.1 as the source of the known keys (`grep -rn "2026.11.1" docs/user`).

## 4. P-384 passkeys

- [x] 4.1 Extend `keyPatterns` in `internal/tools/repocheck/main.go` (built from pieces like the existing patterns) and the search command and its sentence in `docs/development/testing.md` by the PKCS#8 prefix of a P-384 key (design D5). Verify: a Go snippet run once in a scratch directory shows that the base64url of `x509.MarshalPKCS8PrivateKey` for a fresh P-384 key starts with the added prefix, a new test in `internal/tools/repocheck/main_test.go` makes `keys` fail on an untracked file holding such a key, and `go run ./internal/tools/repocheck keys` passes on the clean tree.
- [x] 4.2 Add a fresh P-384 passkey generator to `internal/capture/capturetest` and the four variants of design D5 (valid P-384, P-384 with an unparsable key, curve mismatch in both directions, ECDSA on P-521), each with its `Models` text. Verify: `go test ./internal/capture/...` passes, and the variant list test, if any, lists the new names.
- [x] 4.3 Change the passkey key check in `internal/verify` to the known forms of design D4: a table of curve names to Go curves, and a check that the parsed PKCS#8 key is ECDSA on the declared curve. Update the comments that name P-256 only. Verify with tests, one per scenario of the spec delta: `TestValidP384Passkey` (no passkey finding, verified), `TestP384KeyDoesNotParse` (failed, `passkey_key_invalid` with `field=keyValue`), `TestKeyOnAnotherCurveThanDeclared` with both directions as subtests (failed, `passkey_key_invalid`), `TestUnknownCurve` (unverified, `passkey_key_form_unknown`), and a P-384 passkey in an organization export (verified). `TestKeyDoesNotParse`, `TestUnknownKeyForm` and `TestWrongKeyWithReference` pass unchanged. A reference inventory test with a P-384 passkey shows that the fingerprint comparison works for it.
- [x] 4.4 Add the new scenarios to the coverage table of `docs/development/testing.md` ("Verification Tests", row "Passkey structure validation"). Name the known passkey forms in `docs/user/limitations.md`, in the list of what a verdict detects (a passkey with an unparsable key, now "or a key that is not on its declared curve") and with one sentence that passkeys on P-256 and P-384 are checked and any other form is unverified. Verify: every scenario of the spec delta has a row whose test name exists in the code (`grep -n "func Test<name>" internal/verify/*_test.go`).

## 5. Vaultwarden suite against 2026.11.2

- [x] 5.1 Extend the seed of `internal/e2e` as design D6 says: a second login "e2e passkey P-384" in the import file with one P-384 passkey and `"httpAuthenticationEnabled": true`, the counts the seed checks (three items in the default list, one archived, four exported items, two passkeys), the archived item as the fourth item, and the intact scenario requiring both credential IDs. The tampered scenario keeps its target and its expected finding. Update the assertion table and the seed description of the Vaultwarden section in `docs/development/testing.md`. Verify: `go vet -tags vaultwarden ./internal/e2e/` passes, and the suite passes against 2026.11.1 (the `bw` currently in the container) with the new seed before the pin is used.
- [x] 5.2 Run the suite in the dev container against 2026.11.2 with `PATH` starting at `.local/bw-2026.11.2/node_modules/.bin`, then again after the maintainer has rebuilt the dev container from the new pin. Verify: every scenario passes, and `bw --version` in the rebuilt container prints `2026.11.2`. If the login or the seed fails because the server lacks an endpoint, stop and ask the maintainer. If the intact scenario reports an unknown key, record it and ask before adding it to a set. Record whether the encrypted and the plaintext export of Vaultwarden carry `httpAuthenticationEnabled` and the P-384 passkey (key names and counts only, no values).
- [x] 5.3 Record the run in `docs/development/testing.md` (a new test run section with the versions, the hash of `bw.js`, the duration, every finding of each scenario, and the decryption error counts of the tampered scenario next to those of 2026.11.1). Add the rows of design D7 to the tested versions table in `docs/development/integrations.md`, with the end date of the pin of 2026.11.1, the Windows row of the exercise of 19 December 2026 with its caveats, and macOS as not run, and update the sentence on the automated runs and the paragraph on Bitwarden Cloud. Verify: the table has a row for each platform of 2026.11.2, and each row links its evidence.
- [x] 5.4 Update the macOS download instructions of the manual exercises in `docs/development/testing.md` to the pin, with the asset name `bw-bit-macos-arm64-2026.11.2.zip` or the name the release actually lists, and its digest. Leave the records of earlier runs unchanged. Verify: the name and the digest match `gh release view cli-v2026.11.2 -R bitwarden/clients --json assets`.

## 6. Release notes and status

- [x] 6.1 Add two lines under `## [Unreleased]`, `### Fixed` in `CHANGELOG.md`, for a person who runs the program: with `bw` 2026.11.2 a backup no longer shows the warning `export_key_unknown` for `items[].login.httpAuthenticationEnabled`, and passkeys with a P-384 key, which Bitwarden clients create since 2026.11.2 when a site allows it, are checked like P-256 passkeys and no longer make a backup unverified. Verify: `go run ./internal/tools/repocheck changelog` passes.
- [x] 6.2 Update the item "Open, the version of `bw`" of "Status of the Criteria" in `docs/development/releases.md`: done, with the date, links to the new code notes and the tested versions, and the date line of the section. Update `docs/development/architecture.md` where it names the current pin. Verify: `grep -rn "2026.11.1" docs/development docs/user` shows only records of earlier runs and statements of evidence for that version.

## 7. Integration

- [x] 7.1 Run `mise run check` and `go vet -tags vaultwarden ./internal/e2e/`, and `openspec validate bw-version-2026-11-2 --strict`. Verify: every command passes, and the skip report lists no unexpected skip.

## Review fixes

Findings of the independent reviews of 19 December 2026 (code review C1 to C4, security review S1, where S1 and C3 are the same finding).

- [x] 8.1 (S1, C3) Extend `keyPatterns` and the search command in `docs/development/testing.md` by the PKCS#8 prefix of a P-521 key, which the variant `P521Passkey` generates. Verify: a new test `TestKeysFindsP521Key` fails without the pattern and passes with it, the prefix holds for fresh keys of `x509.MarshalPKCS8PrivateKey`, and `go run ./internal/tools/repocheck keys` passes on the clean tree.
- [x] 8.2 (C1) Name `bw` 2026.11.2 next to 2026.11.1 in the evidence of the refused logout in `docs/user/limitations.md`, with a link to the run of 19 December 2026.
- [x] 8.3 (C2) Move `TestP384PasskeyWithReference` and `TestP384PasskeyInOrganizationExport` out of the scenario table of `docs/development/testing.md` into the text above it, because they test no scenario of the spec.
- [x] 8.4 (C4) Record in design D7 that the dev container row of 2026.11.2 is Linux amd64, because the dev container ran on x86_64.
- [x] 8.5 (second round, C1) Name `bw` 2026.11.2 next to 2026.11.1 in the two points on Ctrl-C at a prompt of `bw` in `docs/user/limitations.md`, with a link to the run of 19 December 2026.
- [x] 8.6 (second round, C2) Name the P-521 pattern in the proposal, run the checks again after the review fixes and record that in the run record of 19 December 2026.

## Workflow follow-up

- After the merge, start `vaultwarden.yml` by hand on `main` and record the run on Linux amd64 in the test strategy and the tested versions table, as the earlier changes did. Done on the branch of the change on 19 December 2026 (run 50513717876) and on `main` after the merge (run 50515559898), both recorded.
- Archive the change after the reviews of the apply guidance and a passing `vaultwarden.yml` run.
