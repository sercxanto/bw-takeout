# Proposal

## Why

`bw` 2026.11.2 was released on 10 December 2026 (npm on 11 December), and it is the version that Chocolatey installed for the [Cloud and Windows exercise of 19 December 2026](../../../../docs/development/testing.md#cloud-and-windows-exercise-of-19-december-2026). It has not been checked against its source ([ADR 0007](../../../../docs/decisions/0007-bw-versions.md)) and is not in the [list of tested versions](../../../../docs/development/integrations.md#tested-bw-versions). The exercise showed one `export_key_unknown` warning in every run, for `items[].login.httpAuthenticationEnabled` in the encrypted export. The [status of the release criteria](../../../../docs/development/releases.md#status-of-the-criteria) names this as open for `v0.1.0`.

A first reading during explore (19 December 2026) found the cause and a second effect:

- PM-45265 (bitwarden/clients #24508) adds `httpAuthenticationEnabled` to `LoginExport`. It is the only change in `libs/common/src/models/export/` between `cli-v2026.11.1` and `cli-v2026.11.2`. The key came with `bw`, not with the server: the login domain model already held it in 2026.11.1 ([code notes of 24 November 2026](../../../../docs/research/bw-cli-code-notes-2026-11-24.md)).
- PM-48348 adds P-384 passkeys. `Fido2CredentialView.keyCurve` is now `"P-256" | "P-384"`, and `preferredAlgorithm` in the new `fido2-algorithms.ts` prefers ES384 (P-384) whenever a site allows it. The verification knows only P-256, so every such passkey makes a backup `unverified` with `passkey_key_form_unknown`. Clients of this generation create such passkeys when the server flag `p384-passkeys` is on (default off; found while applying the change, see the [code notes of 19 December 2026](../../../../docs/research/bw-cli-code-notes-2026-12-19.md#passkeys)), and every client of this generation signs with a stored P-384 passkey, whatever the flag says.

The release diff is much larger than the one from 2026.11.0 to 2026.11.1. It touches login, logout, `list`, `get`, `export`, the cipher service, the sync services and the policy for restricted items, so the assumptions the client makes about `bw` need the same check as in the change bw-version-2026-11.

## What Changes

- **Pin `bw` 2026.11.2** in the dev container (`.devcontainer/package.json` and its lockfile). `vaultwarden.yml` installs `bw` from that lockfile through `mise run setup`, so the CI suite follows without a change to the workflow.
- **Check 2026.11.2 against the release source**, from `cli-v2026.11.1` to `cli-v2026.11.2`, with the assumption register of the code notes of 24 November 2026, and record the result as new code notes under `docs/research/`. The rows that the diff touches include the decryption error marker and the count of its lines (SDK 0.2.0-main.1277, `list` and `get` now read cached views), the logout through `LogoutService`, the new deprecation line of `export --organizationid` on standard error under the server flag `VFO1Foundation`, the sync services and the restricted-item policy. A changed assumption that affects the client stops the change for a maintainer decision.
- **Add `httpAuthenticationEnabled` to the known keys of `login`.** The warning of the exercise disappears with this release.
- **Know P-384 passkeys.** A passkey with key type `public-key`, algorithm `ECDSA` and curve `P-384` is a known key form. Its key must parse as a PKCS#8 private key on the curve it declares, as for P-256. A key on another curve than the declared one fails. Other curves and algorithms stay unverified.
- **Run the unit tests and the Vaultwarden suite against 2026.11.2**, in the dev container and through `vaultwarden.yml`. The suite seeds a second passkey with P-384 and sets `httpAuthenticationEnabled` on a login, so the intact scenario tests both against a real export.
- **Extend the key-material search** of `go run ./internal/tools/repocheck keys` and the test strategy by the fixed prefixes of a P-384 and, after the review of 19 December 2026, a P-521 key in PKCS#8, because the fixtures now generate such keys.
- Update the integration notes (tested versions, known npm advisories), the test strategy, the limitations, the code notes index, the status of the release criteria and the changelog.

No command, flag, exit status, reason code or archive entry changes. The manifest format version does not change.

Out of scope: the other open items of the release criteria (limitations and installation page for Windows and the Cloud, the ADR statuses, the freeze of format version 1, the Windows archive), any adaptation of the client to a changed `bw` behavior without a maintainer decision, passkey curves other than P-256 and P-384, a new run against Bitwarden Cloud, and Vaultwarden versions other than 1.37.4.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `capture-verification`: the requirement "Passkey structure validation" names the key forms the verification knows, P-256 and P-384, each with type `public-key` and algorithm `ECDSA`, and requires that the key lies on the declared curve. New scenarios cover a valid P-384 passkey and a key on another curve than the declared one.

## Impact

**Product requirements addressed** ([requirements](../../../../docs/product/requirements.md)): "Personal vault data, passkeys including key material, and attachments belong in the archive", and "Export scope, errors and areas that cannot be verified must stay visible." A warning that every user of `bw` 2026.11.2 sees on every run, and an `unverified` verdict for an ordinary new passkey, both weaken that signal.

**Requirements touched without a delta:**

- `capture-verification` "Export keys unknown to this project are reported": unchanged. The requirement refers to "the keys this project knows". Which keys those are is recorded in design D4 of bw-version-2026-11 and in `internal/capture`, and this change adds one key there.
- `capture-verification` "Organization exports are compared like the personal exports" and "Reference inventory comparison": unchanged. Organization exports get the P-384 rule through the existing requirement. The reference fingerprint is the SHA-256 of the decoded key and does not depend on the curve.
- `bw-invocation` and `backup-run`: unchanged, unless the assumption register finds a changed behavior. Then the change stops for a maintainer decision first.
- `offline-verification`: unchanged. `verify` reads the stored result and does not run the passkey rules again.

**Code:**

- `internal/capture`: `httpAuthenticationEnabled` in the known keys of `login`, the package documentation of the export forms naming 2026.11.2 as a source, and a P-384 passkey generator in `capturetest`.
- `internal/verify`: the known key forms and the key check per curve.
- `internal/e2e`: the seed gets a P-384 passkey and `httpAuthenticationEnabled` on a login, and the assertions that depend on the number of passkeys.
- `.devcontainer/package.json` and `package-lock.json`.
- `internal/tools/repocheck`: the patterns of the key-material search.
- No change to `cmd/bw-takeout`, `internal/bwcli`, `internal/manifest`, `internal/archive` or `internal/report`, unless the assumption register leads to a maintainer decision.

**Dependencies:** `@bitwarden/cli` 2026.11.2 in the dev container, with a changed npm dependency tree, so the known advisories in the integration notes are updated. No Go dependency changes; `crypto/x509` and `crypto/elliptic` already parse P-384.

**Documentation to update:**

- `docs/research/bw-cli-code-notes-<date>.md` (new) and a row in `docs/research/research-summary.md`.
- `docs/development/integrations.md`: rows for 2026.11.2 (dev container, `vaultwarden.yml`, Windows with Chocolatey from the exercise of 19 December 2026, macOS not run), an end date for the pin of 2026.11.1, the sentence on the automated runs, the paragraph on Bitwarden Cloud and the known advisories.
- `docs/development/testing.md`: the coverage table for the new scenarios, the Vaultwarden assertions, a record of the runs, the key-material search, and the macOS download instructions with the new asset.
- `docs/development/releases.md`: the item "Open, the version of `bw`" of the status of the criteria.
- `docs/user/limitations.md`: the known key forms of passkeys, and `bw` 2026.11.2 in the paragraph on unknown keys.
- `CHANGELOG.md`: two lines under `Unreleased`, `Fixed`.

**Existing ADRs:**

- [0001 Official bw CLI](../../../../docs/decisions/0001-official-cli.md), accepted: unchanged.
- [0004 Completeness verdict](../../../../docs/decisions/0004-completeness-verdict.md), proposed: unchanged. P-384 passkeys are judged by the same rules as P-256 passkeys.
- [0006 Secret boundary](../../../../docs/decisions/0006-secret-boundary.md), proposed: unchanged. No new text reaches a result.
- [0007 Handling of bw versions](../../../../docs/decisions/0007-bw-versions.md), proposed: unchanged. This change is the case it describes: a release of this project adds a new key to the known set.
- 0002, 0003, 0005 and 0008 to 0012 are not touched.

**Open evidence:**

- Whether the SDK of 2026.11.2 fills `httpAuthenticationEnabled` in the plaintext export. The exercise showed the key only in the encrypted export, and `LoginView.fromSdkLoginView` maps it if the SDK delivers it. One known set for both forms covers either case.
- Whether Vaultwarden 1.37.4 stores and returns `httpAuthenticationEnabled` and a P-384 passkey. If it drops the key, the suite records that and does not require it.
- Whether `bw` 2026.11.2 works against Vaultwarden 1.37.4 at all. An incompatibility stops the change for a maintainer decision.
- Whether the decryption error lines keep their marker and one line per failure with SDK 0.2.0-main.1277 and the cached views of `list`. The tampered scenario tests it.
- Whether the Windows run of 19 December 2026 started `bw.exe` directly or through a Chocolatey shim. The new row of the tested versions keeps this caveat.
- P-384 passkeys on Bitwarden Cloud were not observed. Every result of this change is Vaultwarden or fixture evidence.
