# Design

## Context

See [proposal.md](proposal.md) for the motivation and scope. This is the state the design builds on:

- **The pin.** `.devcontainer/package.json` pins `@bitwarden/cli` 2026.11.1. `vaultwarden.yml` runs `mise run setup`, which installs `bw` from the npm lockfile of `.devcontainer`, so one pin decides the `bw` of the dev container and of the CI suite. Test fakes answer `--version` with `2026.10.1` as fixture data (design D1 of bw-version-2026-11).
- **The assumption register.** The [code notes of 24 November 2026](../../../../docs/research/bw-cli-code-notes-2026-11-24.md) hold one row per assumption the client makes about `bw`, checked against `cli-v2026.11.1` (commit `44e7e972`), and the key lists of every place of the export models. Release commit of `cli-v2026.11.2`: `18917c0e7b189e7231d073c6b28e4a3de3d212cb`, as the GitHub release names it.
- **What explore found** (19 December 2026, sparse checkout of both tags in a scratch directory, not committed):
  - In `libs/common/src/models/export/` only `login.export.ts` differs. It adds `httpAuthenticationEnabled?: boolean`, written from the login view or domain, not encrypted in the account-encrypted export, and left out of the JSON when unset (PR #24508).
  - `fido2-credential.export.ts` is byte-identical. `LoginExport` still writes the passkeys under `fido2Credentials`.
  - `Fido2CredentialView.keyCurve` is `"P-256" | "P-384"`. The new `libs/common/src/platform/services/fido2/fido2-algorithms.ts` prefers ES384 over ES256 when a site offers both. Found while applying the change (19 December 2026): `makeCredential` offers ES384 only when the server flag `p384-passkeys` is on, default off; signing with a stored P-384 passkey does not depend on the flag ([code notes of 19 December 2026](../../../../docs/research/bw-cli-code-notes-2026-12-19.md#passkeys)). The rule of D4 is unchanged by this, and the changelog line of D7 names the flag in plain words. A new credential stores `keyAlgorithm = "ECDSA"`, `keyCurve` = the curve, and `keyValue` = the WebCrypto PKCS#8 export in base64url (`fido2-authenticator.service.ts`, `createKeyView`).
  - The CLI diff touches `base-program.ts`, `program.ts`, login, logout (new `apps/cli/src/auth/logout/`), `get.command.ts`, `list.command.ts`, `export.command.ts`, `import.command.ts`, `service-container.ts`, `node-api.service.ts`, and in `libs/common` the cipher service, the sync services, `restricted-cipher-policy.ts`, `flags.ts` and `default-environment.service.ts`. Among them: `list items` now reads the cached `cipherViews$` and falls back to `getAllDecrypted`. `get` searches the list views and decrypts only the matches. `logout` calls `LogoutService.logout(userId, "userInitiated")` with the user ID from `exitIfNotAuthed`. `export` writes "--organizationid is deprecated …" to standard error when the server flag `VFO1Foundation` is on and `BW_QUIET` is not `true`.
- **The passkey rule.** `internal/verify` knows one form, `public-key` / `ECDSA` / `P-256`. Another declared form gives `unverified passkey_key_form_unknown`. A P-256 form whose key does not parse as a PKCS#8 P-256 key gives `failed passkey_key_invalid` with `field=keyValue`. The reference fingerprint is the SHA-256 of the decoded key bytes.
- **The Vaultwarden seed** imports one login with one P-256 passkey through `bw import bitwardenjson`, creates two logins with an attachment, and archives the third item. The tampered scenario replaces the key of the first passkey of the passkey item and expects `failed passkey_count_mismatch item=<passkey item> expected=1 found=0`.

## Goals / Non-Goals

**Goals:**

- The dev container and the CI suite run the `bw` that users get today, and the code notes say which assumptions still hold for it.
- A user of `bw` 2026.11.2 sees no warning for a key this project has read in the source.
- A valid P-384 passkey is judged like a valid P-256 passkey, and a broken one fails like a broken P-256 passkey.

**Non-Goals:**

- Adapting the client to a changed `bw` behavior without a maintainer decision (D2).
- Curves or algorithms that `bw` does not create (P-521, EdDSA, RSA). They stay unverified.
- Switching the organization export to `--vaultid`. The flag exists only when the server enables `VFO1Foundation`, and `--organizationid` keeps working.

## Decisions

### D1: Pin 2026.11.2

The dev container pins `@bitwarden/cli` 2026.11.2, and the lockfile is regenerated with `npm install --package-lock-only` in `.devcontainer/`. `vaultwarden.yml` stays unchanged. Test fakes keep `2026.10.1`.

*Alternative considered:* stay on 2026.11.1 and only add the key. Rejected: npm and Chocolatey hand out 2026.11.2 to every new install, so the tested version would lag behind what users run, and the new key and passkey curve could not be tested against a real export.

### D2: The register, from 2026.11.1 to 2026.11.2

New code notes `docs/research/bw-cli-code-notes-<date>.md` repeat every row of the register of 24 November 2026 and check it against `cli-v2026.11.2`, with `diff -r` of the two trees on `apps/cli/` and `libs/` without test files, and the installed bundle of 2026.11.2 for literal texts. They give the commit, the hash of `build/bw.js`, the SDK version and its WebAssembly builds, and the Node engine range. Rows the diff touches, beyond the existing ones:

| Assumption | Depends on it | What changed in 2026.11.2 |
|---|---|---|
| `logout` succeeds when logged in and its behavior when logged out is as recorded in the change logout-when-logged-out | `bwcli` logout, `run` | `LogoutService`, user ID from `exitIfNotAuthed` |
| `list items` and `list items --archived` filter as recorded, and the item list is complete for the snapshot | `collect`, archive filter warning | cached `cipherViews$` with a fallback |
| A decryption failure writes one line with the marker to standard error, also through the cached views and `getAllDecryptedForIds` | decryption findings | `cipher.service.ts`, SDK 0.2.0-main.1277 |
| Standard error carries no line that the client takes for a failure or a document, also the new deprecation line of `export --organizationid` | `bwcli` stream reading | `export.command.ts`, `VFO1Foundation` |
| `list`, `export` and `get attachment` start no sync | freshness rule of `collect` | `core-sync.service.ts`, `default-sync.service.ts` |
| Restricted items are filtered as recorded | `capture`, limitations | `restricted-cipher-policy.ts`, PAM-644, PAM-738 |
| No new prompt in the non-interactive commands, also from the migration permission of PM-39460 | `BW_NOINTERACTION` | `service-container.ts`, `program.ts` |
| The key sets of the export models, and the place and keys of the passkeys | `capture`, D3 | `login.export.ts` |

The notes also record whether Vaultwarden 1.37.4 sets `VFO1Foundation`, read from its config endpoint in the same source files as in the earlier notes.

If a row reads "changed" in a way that affects the client, the task stops and asks the maintainer, as in bw-version-2026-11.

*Alternative considered:* check only the export models, because the warning is the only observed problem. Rejected: the diff touches logout, list and the decryption path, which the verdict and the profile handling rely on.

### D3: One more known key in `login`

`loginKeys` in `internal/capture/keys.go` gains `httpAuthenticationEnabled`. The set stays the union of all versions read (2026.10.1, 2026.11.1, 2026.11.2) and one set for both forms, so the key passes in the plaintext and the encrypted export alike. The comment and the package documentation in `internal/capture/doc.go` name 2026.11.2 as a source. The value is a boolean, and the parser does not read it, as for every known key whose value no rule judges.

*Alternative considered:* a known set per `bw` version, chosen by the version that `bw --version` prints. Rejected: ADR 0007 rejects any behavior that depends on the version, and an older `bw` never writes the key anyway.

### D4: Known passkey forms by curve

The verification knows two forms: type `public-key`, algorithm `ECDSA`, curve `P-256` or `P-384`. A table maps each known curve name to its Go curve (`elliptic.P256()`, `elliptic.P384()`). The key check parses the decoded key value as PKCS#8 and requires an ECDSA private key on the curve the passkey declares. The rules for missing fields, the counter and the order of the checks stay as they are.

- A known form whose key does not parse, or whose key lies on another curve than declared, gives the existing `failed passkey_key_invalid` with `field=keyValue`. The requirement already calls this a key that does not parse "for its declared algorithm and curve".
- Any other declared form, including ECDSA on P-521, keeps `unverified passkey_key_form_unknown`.
- The reference fingerprint stays the SHA-256 of the decoded key, independent of the curve.

*Alternative considered:* a new reason code for a curve mismatch. Rejected: no tool needs to tell the two failures apart, a new code would change what older readers of a manifest meet, and the existing code names the field that is wrong.

*Alternative considered:* accept every curve that `crypto/x509` parses. Rejected: `bw` creates only P-256 and P-384, and an unverified finding for anything else is the honest signal that the project has not read such a passkey.

### D5: Fixtures for P-384

`capturetest` gets a generator for a fresh P-384 passkey next to `newP256Passkey`, and four variants: a valid P-384 passkey replacing the second passkey of the passkey login, a P-384 passkey with an unparsable key, a P-256 passkey whose key is a P-384 key and a P-384 passkey whose key is a P-256 key, and an ECDSA passkey on P-521. One organization test uses the valid P-384 passkey in an organization export. The intact fixture keeps its two P-256 passkeys, so the existing tests do not change.

The key-material search of `internal/tools/repocheck` (`keyPatterns`, run by `mise run lint` and by `checks.yml` through it) and the command in the test strategy gain the fixed prefix of a P-384 key in PKCS#8, `MIG2AgEAMBAGByqGSM49` followed by `AgEGBSuBBAAiBIGe` (written in two pieces here so that the search does not find this file; computed with `openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-384` and checked in the task with Go's `x509.MarshalPKCS8PrivateKey`). This keeps the guarantee that the repository holds no key material now that tests generate P-384 keys. The variant on P-521 generates real P-521 keys as well, so the search also gained the fixed prefix of a P-521 key in PKCS#8, `MIHuAgEAMBAGByqGSM49` followed by `AgEGBSuBBAAjBIHW`, with the test `TestKeysFindsP521Key` (review of 19 December 2026, findings S1 and C3).

### D6: The Vaultwarden seed gets a fourth item

The import file of the seed holds a second login, "e2e passkey P-384", with one P-384 passkey and `"httpAuthenticationEnabled": true`. The P-256 login stays the first item and stays the target of the tampered scenario, whose expected finding is unchanged. The counts the seed checks become three items in the default list, one in the archived list, four items and two passkeys in the plaintext export, and the archived item is the fourth item. The intact scenario requires both seeded credential IDs in the plaintext export.

The intact and the organization scenario already require that no `export_key_unknown` warning is reported. With the seed above, that tests the known set against an export that holds the key, if Vaultwarden returns it. If the encrypted export of Vaultwarden 1.37.4 does not carry `httpAuthenticationEnabled`, the run records that, and the suite does not require the key.

*Alternative considered:* a second passkey on the existing passkey login. Rejected: the tampered scenario changes the key of the first passkey, and how `bw` treats the other passkey of the same item after a decryption failure is not known, so the expected `expected=1 found=0` could change for reasons unrelated to this change.

### D7: Documentation follows the pin

- `docs/development/integrations.md`: the row of 2026.11.1 reads "the pin from 24 November to <date>". New rows: 2026.11.2 from npm, the pin since <date>, on Linux arm64 in the dev container (review of 19 December 2026: the dev container of this change ran on Linux amd64, x86_64, so the row names Linux amd64); on Linux amd64 through `vaultwarden.yml`; 2026.11.2 from Chocolatey on Windows amd64, with the evidence of the exercise of 19 December 2026 and its caveats (one account, US region, the warning of the run before this change, a possible shim); macOS not run. The paragraph on Bitwarden Cloud names the Windows run. The known advisories follow `npm audit`.
- `docs/development/testing.md`: the coverage rows for the new scenarios (only the four scenarios of the delta; the tests of a P-384 passkey with a reference and in an organization export are named in the text above the table, because their requirements did not change, review of 19 December 2026, finding C2), the Vaultwarden assertions and seed counts, a record of the runs, the key-material search, and the macOS download instructions with the asset of 2026.11.2 and its digest. Records of earlier runs stay unchanged.
- `docs/user/limitations.md`: the passkey forms the verification knows, and 2026.11.2 next to 2026.10.1 and 2026.11.1 in the paragraph on unknown keys. The evidence of the refused logout names 2026.11.2 too, because the run of this change observed it (review of 19 December 2026, finding C1).
- `docs/development/releases.md`: the item "Open, the version of `bw`" becomes done, with a link to the new notes.
- `CHANGELOG.md`, under `Unreleased`, `Fixed`: the warning for `httpAuthenticationEnabled` with `bw` 2026.11.2 no longer appears, and P-384 passkeys are checked and no longer make a backup unverified.

No ADR. The new key is the case ADR 0007 describes, the passkey rule follows the existing requirement, and both are easy to reverse.

## Risks / Trade-offs

- [`bw` 2026.11.2 does not work against Vaultwarden 1.37.4] → The task stops and asks the maintainer. The options are the same as in bw-version-2026-11: wait, pin without e2e evidence, or stay on 2026.11.1.
- [A row of the register reads "changed" and affects the client, for example the logout when logged out] → The change stops for a decision. Adapting the client is not part of this change unless the maintainer decides so.
- [The deprecation line of `export --organizationid` is taken for a failure on a server with `VFO1Foundation`] → Row 4 of D2 checks how `bwcli` reads standard error. The Vaultwarden suite cannot show it if Vaultwarden does not set the flag, so the notes state the result of the code reading.
- [Vaultwarden drops `httpAuthenticationEnabled` or the P-384 key form] → The suite records what came back and tests only that. The P-384 rule is covered by fixtures in any case.
- [A future `bw` adds another curve] → It stays unverified until the project reads it, which is the signal ADR 0007 wants.
- [Generated P-384 keys get committed by mistake] → D5 extends the key-material search before the first P-384 fixture lands.

## Migration Plan

Nothing to migrate. Generations written before this change keep their stored result. A generation made by an older binary with a P-384 passkey stays unverified in its manifest; a new backup judges it again. Older binaries read new manifests, because no reason code and no field is new. Rolling back the pin is a change of `package.json` and its lockfile.

## Open Questions

- The exact results of the register rows of D2. They are answered in task 1. A result that affects the client stops the change, as D2 says.

## Review of 19 December 2026

Two independent reviews, of the code and of security, ran on the working tree after the last task. They reported five low findings, of which S1 and C3 are the same. All were confirmed and fixed within the scope of the change: S1 and C3 under D5, C1, C2 and C4 under D7. No finding was rejected, and none needed a maintainer decision.

A second round with fresh reviewers confirmed the fixes. The security review found nothing new. The code review found two low documentation gaps: the points on Ctrl-C at a prompt of `bw` in the limitations named only 2026.11.1, and the proposal and the run record did not name the P-521 pattern. Both were fixed under D7 (tasks 8.5 and 8.6) without a third round. The security review also named RSA keys that older e2e tests generate and the key-material search does not cover; that gap predates this change and stays out of its scope.
