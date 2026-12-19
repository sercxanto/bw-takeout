# Code Notes: Assumptions about bw Checked against 2026.11.2

Date: code reading and one unauthenticated run on 19 December 2026 (UTC). These notes collect the findings that the change `bw-version-2026-11-2` builds on: every assumption of the [code notes of 24 November 2026](bw-cli-code-notes-2026-11-24.md), checked again against the release source and the installed bundle of 2026.11.2, the rows the release diff adds, and the keys of the export models in 2026.11.1 and 2026.11.2. No account, no server of the project and no secret was involved.

## Versions and artifacts

| Component | Value |
|---|---|
| Release source, old | `bitwarden/clients` at tag `cli-v2026.11.1`, commit `44e7e9727ca78de9ca3e9a7ecea1f187165c8ce1` |
| Release source, new | `bitwarden/clients` at tag `cli-v2026.11.2`, commit `18917c0e7b189e7231d073c6b28e4a3de3d212cb` (the tag and the commit the GitHub release names; published on 10 December 2026) |
| Bundle, old | `build/bw.js` of npm `@bitwarden/cli` 2026.11.1 in `.local/bw-2026.11.1/`, 104580 lines, SHA-256 `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3` |
| Bundle, new | `build/bw.js` of npm `@bitwarden/cli` 2026.11.2, installed into `.local/bw-2026.11.2/`, 106430 lines, SHA-256 `26d951e4a6d121269c433cb3ee0d13f4437738e3fba013d76725dcb3cb58ebf1` |
| SDK, new | `@bitwarden/sdk-internal` 0.2.0-main.1277 (2026.11.1: 0.2.0-main.1214). Two WebAssembly builds: SIMD `fecb33a9d662e8b37c1d.module.wasm` (SHA-256 `0c4c3696…56a9`, chunk `685.js`), loaded when the runtime runs SIMD, and MVP `2ab5583c90fa0fe8267a.module.wasm` (SHA-256 `458310fa…5219`, chunk `916.js`) otherwise (`importSdkWasm`, bundle 103671) |
| Node engine range | `"node": ">=22"`, `"npm": ">=10"` in the `package.json` of 2026.11.2, as in 2026.11.1 |
| Vaultwarden | 1.37.4, the same two source files as in the earlier notes (`src/api/core/mod.rs`, `src/config.rs`) |
| Host | Dev container, Debian 12.15, Linux 7.0 x86_64 (amd64), Node 26.14.0 |

`bw --version` of the new bundle printed `2026.11.2` with exit code 0 under Node 26.14.0, the `node` of the dev container, with an empty `BITWARDENCLI_APPDATA_DIR`. It wrote the known "Could not find data file" line to standard error, as the earlier versions do.

## Method

The two release trees were fetched shallowly, limited to `apps/cli/` and `libs/` without test files, and compared with `diff -r`: 350 files differ, and 56 files or directories exist in only one tree. Every file the rows below name was compared, and each changed file among them was read in full in both versions. The installed bundle of 2026.11.2 was searched with `grep -n` for the literal texts and for the compiled form of each changed function. Line numbers in the column "Checked" refer to the 2026.11.2 source (`file:line`) or to its `bw.js` ("bundle"). The WebAssembly modules were searched with `grep -a`.

Code reading shows what the code would do. It does not show what happens at run time, which server flags apply, or what the bundled SDK does inside a decryption.

## Assumption register

Results: **unchanged** (the code the assumption rests on is the same), **changed** (the code changed; the column says whether the client is affected), **not determinable** (code reading cannot settle it).

| # | Assumption | Source of the assumption | Depends on it | Checked in 2026.11.2 | Result |
|---|---|---|---|---|---|
| 1 | Any non-empty `BW_CLEANEXIT` turns a failure into exit code 0, and `BW_NOINTERACTION=true` stops the prompts | [code notes 15 Nov](bw-cli-code-notes-2026-11-15.md), findings 2 and 4 | `bwcli` environment | `apps/cli/src/base-program.ts:33` and `:167`; the only change in the file passes `logoutService` to the unlock command (`:186`); bundle 35333, 35461 | unchanged |
| 2 | Prompts go to standard error. `login --raw` prints only the session key | code notes 15 Nov, finding 4; [live probe](vaultwarden-live-probe-2026-11-14.md) | `bwcli.Login` | `login.command.ts` changed only in its logout calls and the arguments of the Key Connector domain confirmation (see [Logout](#logout)); prompts at `:128`, `:151`, `:290` with `output: process.stderr`, session key at `:481`; bundle 41249 to 41513, 41658 | unchanged |
| 3 | The status document and its three states | `bwcli/status.go` | `bwcli/status.go` | `apps/cli/src/commands/status.command.ts:67` to `:71`, file unchanged; bundle 42080 | unchanged |
| 4 | A decryption error line contains `ERROR bitwarden_crypto::` and goes to standard error, one line per failure | live probe, result 6; `bwcli/stream.go` | `bwcli/stream.go`, decryption findings | See [Decryption error lines](#decryption-error-lines). Format string `%cERROR%c %s`, the targets `bitwarden_crypto::store::context` and `bitwarden_crypto::traits::decryptable` and the text `The decryption operation failed` are in both builds; `__wbg_error_4167aec8b2f9a946` still passes four values to `console.error` (bundle 11858) | form unchanged; one line per failure not determinable |
| 5 | The premium sentence of the attachment download is "Premium status is required to use this feature." | code notes 15 Nov, findings 5 and 9; `bwcli/stream.go` | `bwcli/stream.go` | `apps/cli/src/commands/get.command.ts:421`, `getAttachment` (`:375`) unchanged; bundle 61241 | unchanged |
| 6 | `list items` leaves out deleted and archived items, `--archived` returns only archived items, and for an account without premium from any source `--archived` is dropped | [code notes 16 Nov](bw-cli-code-notes-2026-11-16.md), findings 1 to 4 | `collect`, `archive_filter_not_applied` | `list.command.ts:85` and `:331` unchanged; the list now reads the cached views first (`:92`, bundle 61589). See [Item list](#item-list) | changed; the client is not affected |
| 7 | `list`, `export` and `get attachment` start no sync; every `fullSync` call lies in login, unlock, `sync`, import, the organization API service and the migrations | [code notes 17 Nov](bw-cli-code-notes-2026-11-17.md) | the freshness rule of `collect` | Both bundles have 17 occurrences of `fullSync(` and none in the chunks: login success handler, `login.command.ts`, `sync.command.ts`, `import.command.ts` (2), `organization-api.service.ts` (6), the migrations (5), and the definition in `default-sync.service.ts` (bundle 82423). `syncUpsertCipher(` occurs once, `setInterval(` five times, as in 2026.11.1. The sync services changed only in the Send paths (flag `pm-30110-sdk-sends-api` removed) | unchanged |
| 8 | Export forms, the blob marker `"format_version"`, and the export filters (deleted, partial, restricted item types, organization) | package documentation of `capture` | `capture`, `verify` | `individual-vault-export.service.ts`, `org-vault-export.service.ts`, `vault-export.service.ts` and `bitwarden-json-export-types.ts` byte-identical; marker in `cipher.export.ts` (unchanged), bundle 58907; filters at `individual-vault-export.service.ts:212` and `:259`. See [Restricted items](#restricted-gated-items) | unchanged |
| 9 | The organization export reads from the server on every call, exports the whole organization and checks no permission in the client | [organization spike](organization-export-spike-2026-11-21.md) | `organization-export` | export services byte-identical; `onlyManagedCollections = false` (bundle 61974). `export.command.ts` now takes the organization from `--vaultid` or `--organizationid` when the server flag `vfo1-foundation` is on, and from `--organizationid` otherwise (`:45`). See [Export command](#export-command) | unchanged |
| 10 | `get attachment` writes the decrypted bytes and turns a status other than 200 into an error | package documentation of `capture` | `collect` | `download.command.ts` unchanged; bundle 61261 | unchanged |
| 11 | The download path of `get attachment`, its premium sentence, failure texts and decryption error lines | code notes 24 Nov, row 11 | `bwcli` download classes, `attachment_decryption_errors` | `getAttachment` and `download.command.ts` unchanged. `get attachment` looks the item up by its ID with `--itemid`, which takes the unchanged GUID branch of `getCipherView`, not the new search (see [get](#get)) | unchanged |
| 12 | The exit after a command flushes standard output before it exits | code notes 24 Nov, row 12 | `bwcli` output reading | `apps/cli/src/exit-after-command.ts` and `bw.ts` unchanged; bundle 14344, 106422 | unchanged |
| 13 | The key sets of the export models | design D4 of bw-version-2026-11 | `capture` | See [Export keys](#export-keys) | changed: `login` gains `httpAuthenticationEnabled`; the client is affected through `export_key_unknown`, which this change fixes (design D3) |
| 14 | `bw list items` and the plaintext personal export read the decrypted views, which leave out every item that fails to decrypt as a whole | package documentation of `capture` | `item_missing_from_plaintext_export` | `cipher.service.ts:141`, `:351`, `:362`, `:403`; bundle 87100, 87133. See [Decryption path](#decryption-path) | changed; the client is not affected |
| 15 | The export command writes the document after it collected the export event | code notes 24 Nov, row 15 | none | `export.command.ts:100`; bundle 63236 | unchanged |
| 16 | The object names the client passes (`items`, `organizations`, `attachment`) keep their meaning | `bwcli/commands.go` | `bwcli` commands | `list.command.ts:56` to `:65`, `get.command.ts:109` to `:118`; the help texts of `import` and `export` name `--vaultid` when `vfo1-foundation` is on (`vault.program.ts`) | unchanged |
| 17 | `logout` succeeds when logged in, and when logged out it refuses with "You are not logged in." and exit code 1, as recorded in the change logout-when-logged-out | [code notes 6 Dec](bw-cli-code-notes-2026-12-06.md) | `bwcli` logout, `run` | `program.ts:203`, `exitIfNotAuthed` unchanged (`base-program.ts:126`); `logout.command.ts:16`; `apps/cli/src/auth/logout/cli-logout.service.ts`; bundle 48229, 41866, 102257. See [Logout](#logout) | changed; the client is not affected |
| 18 | A decryption failure writes one line with the marker to standard error, also through the cached views and `getAllDecryptedForIds` | design D2 of this change | decryption findings | `cipher.service.ts:141`, `:482`. See [Decryption error lines](#decryption-error-lines) | form unchanged; number of lines not determinable; the client is not affected |
| 19 | Standard error carries no line that the client takes for a failure or a document, also the new deprecation line of `export --organizationid` | design D2 of this change | `bwcli` stream reading | `export.command.ts:38`, `CliUtils.writeLn(…, false, true)` writes to standard error (bundle 34798, 63203). See [Export command](#export-command) | changed; the client is not affected |
| 20 | Restricted items are filtered as recorded | design D2 of this change | `capture`, limitations | `restricted-cipher-policy.ts` changed only in the actions a revealed item allows (delete and restore) and a new `allowsOnReveal`; `CipherViewLikeUtils.isRestricted` unchanged (`cipher-view-like-utils.ts:424`, bundle 85425) | unchanged |
| 21 | No new prompt in the non-interactive commands, also from the migration permission of PM-39460 | design D2 of this change | `BW_NOINTERACTION` | `v2-key-rotation-migration.ts:49`; `service-container.ts`, `program.ts`. See [Migration permission](#migration-permission) | unchanged |
| 22 | Vaultwarden 1.37.4 does not set `vfo1-foundation` | design D2 of this change | row 19 | `SUPPORTED_FEATURE_FLAGS` in `src/config.rs`. See [Feature flags of Vaultwarden](#feature-flags-of-vaultwarden-1374) | Vaultwarden cannot set it |

No row reads "changed" in a way that affects the client, apart from row 13, which this change addresses.

## Details

### Decryption error lines

The SDK log binding, the format string and the target names are unchanged (row 4), so a decryption error line keeps the form `ERROR bitwarden_crypto::<target>: <fields>` that the client counts. `CliSdkLoadService`, which sets the log level to `Error`, is byte-identical.

Whether the SDK of 0.2.0-main.1277 logs once per failing field, and at the same places, is decided inside the WebAssembly code and cannot be read from the bundle.

The number of lines per command can also differ for a reason outside the SDK. `list items` now subscribes to `cipherViews$`, which decrypts the vault inside a `switchMap` over the encrypted ciphers, the local data and the decryption keys (`cipherViewsIncludingRestricted$`, `cipher.service.ts:117`). If one of these sources emits again while a decryption runs, the running decryption is not stopped, its result is dropped, and a second decryption starts. Its failures would then be logged twice. Whether a source emits twice in a one-shot CLI process is a run-time question. The client judges only whether the count is greater than zero (`internal/verify`, `decryptionErrors`); the count itself is reported as a number in the finding. A doubled count would therefore change the number shown, not the verdict. The tampered scenario of the Vaultwarden suite records the counts.

`getAllDecryptedForIds`, which `get` now uses for a search (see [get](#get)), decrypts with `decryptManyLegacy` and logs `Failed to decrypt <n> requested ciphers.` as a warning. The client never runs that path.

### Item list

`list items` without `--url` now reads `firstValueFrom(cipherService.cipherViews$(userId))` and falls back to `getAllDecrypted` when the views are `null` (`list.command.ts:92`). `cipherViews$` is the in-memory cache of the decrypted views without restricted items (`cipher.service.ts:141`). It emits once the encrypted ciphers and the keys are loaded and decrypts with the same `getAllDecryptedIncludingRestricted` as `getAllDecrypted`. In a one-shot CLI process the cache starts empty, so the first value is a fresh decryption of the local snapshot. The filters that follow are unchanged: deleted and archived items, the archive option for an account that may not archive, and `--search`.

The item list therefore holds the same items as before: every item of the snapshot that decrypts and is not restricted, deleted or archived.

### Decryption path

2026.11.2 removes the decrypted-cipher state (`DECRYPTED_CIPHERS`). `getAllDecryptedIncludingRestricted` no longer reads or fills a cache in state and decrypts on every call (`cipher.service.ts:362`), still one cipher at a time through `temporary_get_all_decrypted` (`:403`). A cipher that fails to decrypt as a whole goes to the failure list and is left out of the views, as in 2026.11.1. The plaintext personal export reads `getAllDecrypted` (export services unchanged), so an item that fails as a whole is still missing from the plaintext export and present in the encrypted export, which the verification reports as `item_missing_from_plaintext_export`.

### get

`get item <query>` with a query that is not a GUID now searches the list views and decrypts only the matches (`get.command.ts:157`, `searchCiphers`). A GUID takes the unchanged branch that reads the cipher by its ID (`getCipherView`, `:134`); `getAttachment` resolves `--itemid` through `getCipherView` (`:387`). The client calls `get` only for `get attachment <id> --itemid <item ID>`, which takes the GUID branch.

### Export command

When the server flag `vfo1-foundation` is on and `BW_QUIET` is not `true`, `export --organizationid` writes "--organizationid is deprecated and will be removed in a future CLI release. Use --vaultid instead" to standard error before the export (`export.command.ts:38`). `--organizationid` keeps working: the organization is `--vaultid` or, without it, `--organizationid`. `import` writes the same line under the same condition.

The client reads standard error only through `stderrScanner` (`internal/bwcli/stream.go`): it counts lines with the decryption marker and remembers whether a line is exactly the premium sentence. Every other line is cleared once it is judged and has no effect. The document is read from standard output, and the exit code is unchanged. So the line changes neither the document, nor the class of a failure, nor a count. The client sets no `BW_QUIET`.

### Logout

The logout now goes through `CliLogoutService` (`apps/cli/src/auth/logout/cli-logout.service.ts`), with the user ID that `exitIfNotAuthed` returns (`program.ts:203`). `exitIfNotAuthed` is unchanged, so without an active account or without an access token `bw logout` still answers "You are not logged in." with exit code 1 before the logout runs, as the change logout-when-logged-out records. When logged in, `CliLogoutService.logout` does what `ServiceContainer.logout` did in 2026.11.1: log out of the auth service, upload the events, clear keys, ciphers and folders, run the logout state events, clean the state, tokens and account, and switch to no account. Two steps are new: it first disposes the SDK client of the user, and it deletes `BW_SESSION` from the process environment instead of setting it to `undefined`. It logs the reason at level info, which the CLI filters unless `BITWARDENCLI_DEBUG` is `true`. `LogoutCommand` still answers "You have logged out." with exit code 0. No server call for the device was added.

`lock.command.ts` changes in the same way only: it deletes `BW_SESSION` instead of setting it to `undefined`. The client never runs `bw lock`. `exitIfLocked` (`base-program.ts:139`), which decides for every vault command whether the vault is locked, is unchanged; the only change near it passes `logoutService` to the unlock command it may start.

### Migration permission

PM-39460 adds a check to the v2 key rotation migration: before the migration syncs and prompts, `userHasPermissionToMigrate` asks the SDK (`request_permission_to_migrate_to_v2`), which arms a grace period on its first call and answers `Wait` until it has passed (`v2-key-rotation-migration.ts:49`). `Wait` makes the migration report "no migration needed". The check comes after the flag `ForceUpgradeV2Encryption` and the test for a v1 user key, so it only skips a migration and adds no prompt. The migrations run from login and unlock as before.

### Restricted ("gated") items

`isRestricted` is unchanged, and every filter of the personal and organization exports and of `list items` uses it as in 2026.11.1. The policy change concerns only what a user may do with a revealed restricted item in the web and app clients. Gated items stay in no captured document.

### Passkeys

`Fido2CredentialView.keyCurve` is now `"P-256" | "P-384"` (`libs/common/src/vault/models/view/fido2-credential.view.ts:14`). `keyType` stays `"public-key"` and `keyAlgorithm` stays `"ECDSA"`. The new `libs/common/src/platform/services/fido2/fido2-algorithms.ts` knows two algorithms, ES256 on P-256 and ES384 on P-384, and `preferredAlgorithm` prefers ES384 when a site offers both.

Creating a P-384 passkey is behind the server flag `p384-passkeys` (`FeatureFlag.P384Passkeys`, default false): without it, `makeCredential` drops ES384 from the offered algorithms (`fido2-authenticator.service.ts:96`, comment "ES384 creation is behind a feature flag. Signing with existing P-384 keys is not."). A new credential stores `keyAlgorithm = "ECDSA"`, `keyCurve` = the curve of the chosen algorithm, and `keyValue` = the WebCrypto PKCS#8 export of the private key, base64url-encoded with `Fido2Utils.arrayToString` (`createKeyView`, `:575` to `:577`). Signing with a stored credential picks the algorithm from its curve (`algorithmByCurve`), so a P-384 passkey that reaches a vault through another client or an import works with this `bw` whatever the flag says.

Whether Bitwarden Cloud sets `p384-passkeys`, and for whom, is not in the source.

### Feature flags of Vaultwarden 1.37.4

`SUPPORTED_FEATURE_FLAGS` (`src/config.rs`) holds `pm-5594-safari-account-switching`, `pm-32413-multi-client-password-management`, `undetermined-cipher-scenario-logic`, `enable-basic-auth-response`, `ssh-agent-v2`, `windows-native-credential-sync`, `pm-34171-card-scanner`, `pm-30529-webauthn-related-origins` and `pm-32009-new-item-types`, and the config endpoint adds `pm-19148-innovation-archive` (`src/api/core/mod.rs`). Neither `vfo1-foundation` nor `p384-passkeys` can be set. So against Vaultwarden 1.37.4 the export writes no deprecation line, and the Vaultwarden suite cannot show row 19 at run time; the result rests on the code reading above.

## Export keys

Each place of design D4 of bw-version-2026-11 with the keys that the export model classes and the document types write. The model classes are `libs/common/src/models/export/*.export.ts`; the document types are `libs/tools/export-vault-core/src/types/bitwarden-json-export-types.ts` and the `jsonDoc` literals of `individual-vault-export.service.ts` and `org-vault-export.service.ts`. In `libs/common/src/models/export/` only `login.export.ts` differs between the two tags, and the document types and export services are byte-identical.

| Place | 2026.11.1 | 2026.11.2 |
|---|---|---|
| Personal plaintext export, document | `encrypted`, `folders`, `items` | same |
| Personal encrypted export, document | `encrypted`, `encKeyValidation_DO_NOT_EDIT`, `folders`, `items` | same |
| Organization plaintext export, document | `encrypted`, `collections`, `items` | same |
| Organization encrypted export, document | `encrypted`, `encKeyValidation_DO_NOT_EDIT`, `collections`, `items` | same |
| Element of `folders` (`FolderWithIdExport`) | `id`, `name` | same |
| Element of `collections` (`CollectionWithIdExport`) | `id`, `organizationId`, `name`, `externalId` | same |
| Item (`CipherWithIdExport`) | `id`, `collectionIds`, `type`, `folderId`, `organizationId`, `name`, `notes`, `favorite`, `fields`, `login`, `secureNote`, `card`, `identity`, `sshKey`, `bankAccount`, `driversLicense`, `passport`, `reprompt`, `passwordHistory`, `revisionDate`, `creationDate`, `deletedDate`, `archivedDate`, `key`, `data` | same |
| `login` (`LoginExport`) | `uris`, `username`, `password`, `totp`, `fido2Credentials` | `uris`, `username`, `password`, `totp`, `httpAuthenticationEnabled`, `fido2Credentials` |
| `secureNote` | `type` | same |
| `card` | `cardholderName`, `brand`, `number`, `expMonth`, `expYear`, `code` | same |
| `identity` | `title`, `firstName`, `middleName`, `lastName`, `address1`, `address2`, `address3`, `city`, `state`, `postalCode`, `country`, `company`, `email`, `phone`, `ssn`, `username`, `passportNumber`, `licenseNumber` | same |
| `sshKey` | `privateKey`, `publicKey`, `keyFingerprint` | same |
| `bankAccount` | `bankName`, `nameOnAccount`, `accountType`, `accountNumber`, `routingNumber`, `branchNumber`, `pin`, `swiftCode`, `iban`, `bankContactPhone` | same |
| `driversLicense` | `firstName`, `middleName`, `lastName`, `dateOfBirth`, `licenseNumber`, `issuingCountry`, `issuingState`, `issueDate`, `expirationDate`, `issuingAuthority`, `licenseClass` | same |
| `passport` | `surname`, `givenName`, `dateOfBirth`, `sex`, `birthPlace`, `nationality`, `issuingCountry`, `passportNumber`, `passportType`, `nationalIdentificationNumber`, `issuingAuthority`, `issueDate`, `expirationDate` | same |
| Element of `login.uris` (`LoginUriExport`) | `uri`, `uriChecksum`, `match` | same |
| Element of `login.fido2Credentials` (`Fido2CredentialExport`) | `credentialId`, `keyType`, `keyAlgorithm`, `keyCurve`, `keyValue`, `rpId`, `userHandle`, `userName`, `counter`, `rpName`, `userDisplayName`, `discoverable`, `creationDate` | same |
| Element of `fields` (`FieldExport`) | `name`, `value`, `type`, `linkedId` | same |
| Element of `passwordHistory` (`PasswordHistoryExport`) | `password`, `lastUsedDate` | same |

Added in 2026.11.2: `login.httpAuthenticationEnabled`. Removed in 2026.11.2: none.

`LoginExport` writes `httpAuthenticationEnabled` from the login view (plaintext export) or the login domain (encrypted export) unchanged. The comment says it is not encrypted in the account-encrypted export, "matching how legacy-format ciphers store it", so its value is a plain boolean in both forms. When the view or domain holds no value, the property is `undefined` and `JSON.stringify` leaves it out. `LoginView.fromSdkLoginView` maps the field from the SDK (`login.view.ts:128`), and the field name occurs in both WebAssembly builds of 2026.11.1 and 2026.11.2; whether the SDK fills it on decryption is not determinable from the bundle. The CLI item list (`CipherResponse`) is built from the export classes as well, but the client checks keys only in the exports.

The passkeys stay under `login.fido2Credentials`, and `fido2-credential.export.ts` is byte-identical. See [Passkeys](#passkeys) for the curves.

## Scope

- The findings hold for these two release trees and the one installed bundle. A later `bw` version can change any of them.
- The commercial single-file builds were not read. They are built from the same tree with the Bitwarden-licensed additions.
- The Vaultwarden findings come from reading two source files at the tag, not from a running server.

## Not tested

- Any authenticated run of 2026.11.2. The Vaultwarden suite of the change covers it.
- What the SDK of 0.2.0-main.1277 logs for a field that fails to decrypt, and whether `cipherViews$` decrypts twice in one process (rows 4 and 18).
- The deprecation line of `export --organizationid` at run time, which needs a server that sets `vfo1-foundation`.
- Whether Bitwarden Cloud sets `p384-passkeys`, and a P-384 passkey created by a Bitwarden client.
- Gated items, which neither Vaultwarden nor a test account of this project can produce.
