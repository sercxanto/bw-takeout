# Spike: First Backup Runs Against Bitwarden Cloud (US)

Date of the run: 6 December 2026, 16:10 to 16:30 UTC, during an explore session. The spike asked how `bw-takeout backup` behaves against Bitwarden Cloud, which no earlier run had reached, and what a run leaves on the account: device entries, notification emails, a request for new device verification and a rate limit. It also looked for cases that Vaultwarden 1.37.4 cannot produce: items in blob format and the archive filter of an account with premium. The product ran unchanged from `main`. No product code was written.

**Main result.** Both backup runs ended with exit status 0 and the verdict verified for four items and two attachments, and `bw-takeout verify` found the first generation intact. Every login from a fresh CLI profile added one device entry named "CLI - Linux" to the account and sent one email "New Device Logged In From Linux CLI". The web vault offers no way to remove a device entry, and the oldest entries of the account date from 2019. A daily backup would therefore add one permanent device entry and one email per day.

## Versions and artifacts

| Component | Value |
|---|---|
| Server | Bitwarden Cloud, US region, `https://vault.bitwarden.com` |
| Account | One test account of the maintainer, with premium and with two-step login (authenticator app and email). Before the spike it held no items; it held 15 device entries from earlier use. The address and the account ID are not recorded here. |
| Bitwarden CLI | 2026.11.1, npm package from the dev container, `build/bw.js` with SHA-256 `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`, the same file as in the [code notes of 24 November 2026](bw-cli-code-notes-2026-11-24.md), under Node 26.14.0 |
| bw-takeout | Built from commit `bdfe035` with Go 1.27.3 |
| Host | Dev container, Debian 12, Linux amd64 |
| age keys | A key pair created for the spike only, kept in the spike folder outside the repository |

## Method

**Dry run.** Before the spike, the seed script below ran against a fresh Vaultwarden 1.37.4 through a scratch copy of the [Vaultwarden suite](../development/testing.md#vaultwarden-tests), followed by a backup with two-step login. The counts matched and the backup was verified. The scratch test is not part of the repository.

**Step 1, web vault.** The maintainer counted the device entries under Settings → Security → Devices and created one login item, "spike web item", with a user name and no other field, in the web vault.

**Step 2, round 0, seeding (login 1).** In a fresh CLI profile (`BITWARDENCLI_APPDATA_DIR` set to a new temporary directory), `bw config server https://vault.bitwarden.com` and an interactive `bw login --raw` with the master password and a code of the authenticator app. A shell script then ran with `BW_NOINTERACTION=true`, following the seed of the Vaultwarden suite in `internal/e2e/seed_test.go`:

1. `bw import bitwardenjson` of one login item with one passkey, whose key is a new P-256 key in PKCS#8 form, created with `openssl`.
2. `bw create item` of two login items and `bw create attachment` of 4096 random bytes on each.
3. `bw archive item` of the second of those two items.
4. `bw sync`, then the counts of `bw list items`, `bw list items --archived` and the items of `bw export --format json`.

Then `bw logout` and the removal of the profile. The first attempt of the script stopped before any `bw` command, because the variable naming `bw` was not exported to it; the second attempt ran in the same login.

**Steps 3 and 4, rounds 1 and 2 (logins 2 and 3).** `bw-takeout backup --server https://vault.bitwarden.com --target <dir> --recipients-file <file> --bw <npm bw>` at an interactive terminal, the second run started about eight minutes after the first. After round 1, `bw-takeout verify --identity <file> <generation>`.

After each login the maintainer reloaded the device list in the web vault and checked the mailbox of the account.

**Secrets handling.** The maintainer typed the master password and every code at the terminal. Passwords, codes, session keys and the age identity did not leave the dev container and the browser. The maintainer passed on the prompt texts, the counts, the reports of both runs and the output of `verify`, and the subjects and times of the emails. The address of the account is left out here.

## Results

| Statement | Result |
|---|---|
| Prompts of the seed login (`bw login`) | Address, master password, a choice of the two-step method (authenticator app or email), the code. No request for new device verification |
| Seed counts | Default list 3, archived list 1, plaintext export 4, as expected for three seeded items and the web item |
| Prompts of both backup runs | The same as for the seed login. `bw-takeout` passed the choice of the two-step method through, and the authenticator app was chosen |
| Round 1 | Exit status 0, about 55 s including typing. `Sync: fresh`, `Attachments: 2 planned`, both `ok`, `Verdict: verified`, the four standing limits of a run without a reference inventory, 0 findings, 0 warnings, `Logout: ok (0.5 s)`, `Profile: removed`, `Crash dumps: core limit 0, process not dumpable`, `Leftovers: none` |
| Offline verification of round 1 | Exit status 0. `Server: https://vault.bitwarden.com`, 4 items, 2 attachments, `Archive: intact, 7 entries match the manifest`, verdict verified with 0 findings and 0 warnings |
| Round 2 | Exit status 0, about 46 s including typing. The same report as round 1 apart from the generation name and `Logout: ok (0.4 s)` |
| Device entries | 15 before the spike, then 16 after round 0, 17 after round 1 and 18 after round 2. The new entry of round 0 was named "CLI - Linux" |
| Emails | One email "New Device Logged In From Linux CLI" for each of the three logins, at 16:14, 16:19 and 16:27 UTC |
| Removing a device entry | The web vault showed no way to remove an entry. The oldest entries of the account date from 2019 |
| Rate limit | None seen: three logins in 13 minutes, no captcha, no error, no slower run |

## Interpretation

- **The capture works on Bitwarden Cloud for this vault.** Login, forced sync, the four documents, both attachment downloads, the verification, the archive and the logout behaved as against Vaultwarden.
- **No item was in blob format.** A login item in blob format is never verified, because the encrypted export seals its passkey count ([limitations](../user/limitations.md#what-a-verdict-can-and-cannot-detect)). The verdict verified therefore means that neither the item from the web vault nor the items created through `bw` were stored as blobs. Whether other clients or later versions write blobs on the Cloud stays open.
- **The archive filter applied.** The archived item was in the archived list only, no warning about the filter appeared, and its attachment was downloaded. This is the behavior that the [code notes of 16 November 2026](bw-cli-code-notes-2026-11-16.md) expect for an account with premium.
- **No new device verification with two-step login.** The request did not appear in any of the three logins. The [code notes on new device verification](bw-cli-code-notes-2026-12-06-device-verification.md) show that `bw` and `bw-takeout` would let the user answer it; for an account without two-step login it was not tested.
- **Each run is a new, permanent device.** The fresh profile of every run, a decision of the change `bw-process-adapter`, costs one device entry and one notification email per run on Bitwarden Cloud. The entries cannot be removed in the web vault and are kept for years. Users of a regular backup would get used to notification emails that are meant as a security signal. This makes reusing a profile across runs, item 5 of the [roadmap](../development/architecture.md#roadmap), a precondition for regular use on the Cloud.

## Addendum of the same day: reusing one profile

Added on 6 December 2026, about 17:00 UTC, in the explore session of the planned change `reuse-cli-profile`. The question was whether a profile that is kept across logins, logged out in between, avoids the device entry and the email of every run. The device ID that `bw` sends with a login is the value `global_applicationId_appId` in `data.json`, created once per profile (`AppIdService.getEnsuredValue`, `bw.js:77904`; `DeviceRequest`, `bw.js:36869`; bundle of the [code notes of 24 November 2026](bw-cli-code-notes-2026-11-24.md)).

**On Vaultwarden 1.37.4.** A scratch test outside the repository, built on the [Vaultwarden suite](../development/testing.md#vaultwarden-tests), registered a synthetic account, seeded it as the suite does, and then ran twice in one profile: `bw login --passwordenv`, `bw sync`, both item lists, both exports, one attachment download, `bw status`, `bw logout`. It printed the key names, value types and lengths of `data.json`, never values.

| State | Keys | Content |
|---|---|---|
| After `bw config server` | 4 | device ID, server configuration from `https://api.bitwarden.com`, environment, state version |
| Logged in | 38 to 40 | in addition access and refresh token, a protected user key, the wrapped user key with salt and KDF settings, the private key, the encrypted vault cache, organizations, policies, settings |
| After `bw logout`, both rounds | 21, 14160 bytes both times | device ID, server configuration, environment, state version, the lists of keys to clear, the account ID with an empty address, two vault timeout strings, and ten `user_` keys with the value null. No token, no key material, no vault cache |

`bw status` reported unauthenticated after each logout, and the device ID was the same in both rounds. The server listed one device for the two logins of the profile, besides the device of the seed profile and of the API login of the test.

**On Bitwarden Cloud (US).** With the account of the spike and `bw` directly, without `bw-takeout`: a new profile in the spike folder, `bw config server https://vault.bitwarden.com`, then twice `bw login`, `bw status`, `bw logout`, `bw status`, each with a new code of the authenticator app. The status read locked after each login and unauthenticated after each logout.

| Step | Device entries | Emails |
|---|---|---|
| Before | 18 | |
| First login in the new profile | 19 | one "New Device Logged In" |
| Second login in the same profile | 19 | none |

Afterwards the logged-out profile held 22 keys of the same kinds as on Vaultwarden: null for tokens, keys and the vault cache, an empty address in the account entry, and in addition an empty object `global_tokenDiskLocal_emailTwoFactorTokenRecord` and a server configuration for `https://vault.bitwarden.com/api`. Only key names, types and lengths were read.

**Result.** Logging in again from a kept, logged-out profile adds no device entry and sends no email on Bitwarden Cloud, and the profile holds no secret between logins. Observed with one account with two-step login and two logins; whether the Cloud forgets a device after a time, and how a profile ages across versions of `bw`, were not tested.

## What is and is not established

- **Observed on Bitwarden Cloud (US):** a second login from a kept, logged-out profile added no device entry and sent no email (addendum); two verified backup runs with a passkey, two attachments and an archived item, one device entry and one email per login, the choice of the two-step method passed through, no new device verification with two-step login, no rate limit at three logins in 13 minutes, no way to remove a device entry in the web vault.
- **Not tested:** the EU region, an account without two-step login, an account without premium (attachments of personal items, the archive filter), an account with only one two-step method, organizations, items in blob format, decryption error lines, large attachments, more logins in a short time, a device entry removed through the API or another client, `bw` on macOS and Windows, and other versions of `bw`.
- **Not repeated:** each statement rests on one account and one afternoon. Server behavior can change without a new version of `bw`.
