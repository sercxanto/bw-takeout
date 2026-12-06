# Design

## Context

See [proposal.md](proposal.md) for the motivation and scope. This is the state the design builds on:

- **The device of a login.** `bw` 2026.11.1 sends a `DeviceRequest` with every login whose identifier is the value `global_applicationId_appId` of `data.json` (`AppIdService.getAppId`, created once when missing; `build/bw.js` lines 36869, 37576 and 77904 of the npm package in the dev container). The server keeps one device entry per account and identifier.
- **What a logged-out profile holds.** Measured on 6 December 2026 on Vaultwarden 1.37.4 and on Bitwarden Cloud (US), key names and types only ([Cloud spike, addendum](../../../docs/research/bitwarden-cloud-spike-2026-12-06.md#addendum-of-the-same-day-reusing-one-profile)): the device ID, the server configuration and environment, the state version, the lists of keys to clear, the account ID with an empty address, two vault timeout strings, and null for tokens, key material and the vault cache. `bw status` then reports unauthenticated together with the server URL. A second login from the profile kept the device and, on the Cloud, sent no email.
- **The profile today.** `internal/profile` creates `profile-<time>-<random>` under `os.UserCacheDir()/bw-takeout/profiles` with a data directory and an empty working directory, mode 0700 on Unix. `Profile.Teardown` runs the logout and then removes the whole directory. `Creator.Leftovers` lists other profile directories and never removes them.
- **Proof that `bw` uses the profile.** `bwcli.Client.Version` runs `bw --version` and then requires `data.json` in the data directory; the login refuses to start until this passed (design D5 of `bw-process-adapter`). With a kept profile the file exists before the query, so this check alone proves nothing.
- **Teardown and exit status.** `run.teardown` calls the logout inside `profile.Teardown` with the limit of 10 seconds. `Outcome.TeardownComplete` requires a successful or not needed logout and a removed profile; otherwise a published generation ends with exit status 4.
- **The rule of [ADR 0006](../../../docs/decisions/0006-secret-boundary.md).** The session key exists only in the environment of a child between login and logout. The ADR names the fresh profile per run as a choice of the prototype that the maintainer wants to revisit.

## Goals / Non-Goals

**Goals:**

- One device entry per account and server, across all runs, as long as the logout succeeds.
- No token, no key material and no vault cache on disk between runs that ended with a successful logout, as today.
- A run never shares a profile with another running run, and a profile left logged in by a killed run is logged out by the next run.
- Every new device is visible in the report.

**Non-Goals:**

- Fewer prompts per run. The user still types the master password and the two-step code every time.
- Reading or writing `data.json` (decision of 6 December 2026 for approach A, see D1).
- Removing device entries on the server.
- Moving or adopting the per-run profiles of earlier versions.

## Decisions

The maintainer chose the approach of D1 on 6 December 2026. D2 to D10 are proposals of the explore session that the maintainer reviews with the specs.

### D1: Keep a logged-out profile per server

The run keeps its profile after a successful logout and uses it again in the next run against the same server.

*Alternatives considered:*

- **Keep only the device ID** and write it into the `data.json` of a fresh profile after the first start of `bw`. It keeps every guarantee of the fresh profile and leaves only one GUID on disk. Rejected by the maintainer: the product would write into the data file of `bw`, a boundary the project has kept so far (the [login exercise](../../../docs/research/login-exercise-2026-11-15.md) reads it for research only), and it would depend on an internal key that a migration already moved once (`bw.js` line 15244).
- **Keep the profile logged in or locked.** It would also save the two-step code, but the access and refresh token and the encrypted vault cache would stay on disk between runs. Out of scope; it belongs to batch operation.
- **Keep the fresh profile per run** and document the device entries. Rejected by the Cloud spike: the entries cannot be removed and every run sends an email.

### D2: A profile directory per server URL

The run normalizes the server URL (scheme, lowercase host, port without the default 443, path without a trailing slash; new, because `bwcli.ValidServerAddress` only validates the flag today) and names the profile directory `<host>-<hash>`, where `<hash>` is the first 16 hexadecimal digits of the SHA-256 of the normalized URL. The host keeps the name readable in a listing and in the report; the hash separates two servers on one host with different ports or paths. The account is not part of the key: it is known only after the login, and the server keeps devices per account, so several accounts on one server each see one device of the shared profile.

*Alternatives considered:* the host alone (collides for ports and paths), the hash alone (unreadable for a user who looks for the profile of a server), a profile per account (the account is unknown before the login).

### D3: The profiles move to a state directory

Kept profiles live under `$XDG_STATE_HOME/bw-takeout/profiles`, by default `~/.local/state/bw-takeout/profiles`, on Linux, under `~/Library/Application Support/bw-takeout/profiles` on macOS and under `%LocalAppData%\bw-takeout\profiles` on Windows. Go offers no state directory, so `internal/profile` resolves it itself. A cache cleaner may remove the cache directory at any time, which would cost a new device each time.

The old location under the cache directory is still searched for profiles of the per-run form and lists them as leftovers, as today.

*Alternative considered:* keeping the cache directory. Simpler, but a profile that is meant to last does not belong into a cache.

### D4: An exclusive, non-blocking lock per profile

Beside each profile directory lies a lock file `<name>.lock`. The run takes an exclusive lock on it with `flock` on Linux and macOS and with `LockFileEx` on Windows, without waiting. A lock held by another run ends the run before any `bw` process, with no generation and a report that names the server and the reason. The run holds the lock until teardown has ended. The operating system releases it when a run is killed, so a lock is never stale.

*Alternatives considered:* a lock directory or a file with a PID (stale after a kill, and a PID check is not portable), waiting for the lock (a second interactive run would sit without telling the user why).

### D5: Order before the login

1. The checks before the first `bw` process and the crash dump limits, unchanged.
2. Open or create the profile directory of the server, take the lock (D4).
3. List leftovers.
4. `bw --version` with the profile, and the proof of D6.
5. For a kept profile: `bw status`. Unauthenticated continues. Locked or unlocked, which only a run that was killed after its login leaves behind, is reported, and the run calls the logout with its limit and classes. If a following status is not unauthenticated, the run removes the profile and continues with a new one (D8).
6. `bw config server`, the login and the rest of the run, unchanged.

A working directory that is not empty in a kept profile, for example a core file of a killed run, makes the run replace the profile (D8) before step 4.

*Apply of 6 December 2026:* the status query and the logout of a login left behind run in a phase of their own, `profile_status`, which a failure line names. An interrupt that ends this logout ends the run before the login, and teardown then removes the profile, because the login of the earlier run may still be in it. A lock held by another run ends the run before the setup lines, so the report shows only the `Failed:` line with the server.

### D6: Proof that `bw` uses a kept profile

For a new profile the proof stays as it is: `data.json` must exist after `bw --version`. For a kept profile the run additionally requires that the `bw status` of step 5 reports the server URL of the run. A `bw` that read another data directory would report another server or none. The comparison uses the normalized URL of D2 on both sides, because `bw` may store the address in another form than the flag; in the measurement of 6 December 2026 it reported the address as it was set. On a mismatch the run ends before the login with the class profile not used, as today when `data.json` is missing. A status that names no server is not a mismatch but a failed status query of the class output, which D8 answers with a replacement: a new profile is kept also when its run ended after `bw --version` and before `bw config server`, and it reports `"serverUrl":null` ([code notes, finding 13](../../../docs/research/bw-cli-code-notes-2026-11-15.md)). Treated as a mismatch, it would end every later run until the user removed it by hand. Replacing it loses no device, because no login ran in it (maintainer decision of 6 December 2026, during apply).

*Alternatives considered:* the modification time of `data.json` (whether `bw --version` writes the file is an internal detail), reading `data.json` (excluded by D1).

### D7: Teardown keeps the profile only after a clean logout

After a logout that succeeded or counted as not needed, teardown keeps the profile and releases the lock. After a logout that failed, ended at its limit or was skipped by an interrupt, and after a stray file in the working directory, teardown removes the profile as today. A login that never started leaves the profile as it found it.

`TeardownComplete` holds when the logout succeeded or was not needed and the profile was kept, or when the profile was removed after such a logout. A failed logout still gives exit status 4 for a published generation, also when the profile was removed.

*Apply of 6 December 2026:* teardown checks the working directory itself and removes the profile when it is not empty, also after a clean logout and also when no login was started, so that a stray file never stays in a kept profile. `Outcome.ProfileKept` records the result for the report.

### D8: Replacing a profile

The run replaces a kept profile when `bw --version` or the status query of step 5 fails with the profile, including a status that names no server (D6), when the logout of step 5 does not leave it unauthenticated, or when its working directory is not empty. Replacing removes the directory and creates a new one under the same name, while the lock is held; the lock file stays. A failed removal ends the run with no generation and names the path. The report states the reason and that the server will list a new device. A new profile that fails as well ends the run as today; there is no second replacement.

*Apply of 6 December 2026:* a kept profile whose directory lacks its data or working directory, or is not a directory, is replaced as well, with the reason `the profile directory was incomplete`. The reasons in the report are `the working directory was not empty`, `the profile directory was incomplete`, `the version query failed with it`, `the status query failed with it` and `it stayed logged in after the logout`. A run that was interrupted or whose command was cancelled does not replace.

*Review of 6 December 2026:* a reused profile is set back to mode 0700 on Linux and macOS before the first `bw` process (finding S1, maintainer decision). A failure of the class `start` does not replace either, because `bw` never read the profile and a new one would fail the same way (finding C3). A profile whose replacement could not be removed is removed again at teardown and never kept, so the report does not call a profile in an unknown state kept (observation of the security review).

### D9: Report

Before the login, a line `Profile:` states `new`, `reused`, `reused, logged out first` or `replaced (<reason>)`, with the path. At the end, `Profile:` states `kept`, `removed` or, as today, the failed removal with the path. The exact wording is fixed in the delta of `backup-run`. The lines hold paths and states only.

*Apply of 6 December 2026:* the setup line reads `Profile:     <path> (<state>)` and follows the crash dump line. A new profile is reported as `new, the server will list a new device`, so that every new device is named, as the goals ask, not only a replacement. The last line is `Profile:     kept`, `Profile:     removed` or `Profile:     not removed, remove <path> by hand`.

### D10: ADR 0006 is updated in place

The decision changes what stays on disk between runs, an essential security assumption, and so meets the ADR criteria of CONTRIBUTING. ADR 0006 already owns the profile lifetime and announces its revision, and it is proposed. Its paragraph on the profile lifetime is replaced by the rule of D1 and D7, with the measured content of a logged-out profile and the alternatives of D1. Earlier changes updated proposed ADRs in place the same way. No new ADR.

### D11: Tests

- `internal/profile`: naming, location per platform, lock held and released, a second lock refused, replacement, leftovers of the old form, mode 0700.
- `internal/bwcli/bwclitest`: the fake keeps its login state in the data directory, so that a run can find a profile logged in or logged out from a previous run.
- `internal/run`: every path of D5, D7 and D8 against the fake, including a killed run that left the profile logged in, a second concurrent run, and a server mismatch in D6.
- `internal/e2e`: a scenario with two backup runs against one Vaultwarden server, in which the device list of the account shows one device of the profile.

*Apply of 6 December 2026:* the development tool `internal/tools/loginprobe` creates a fresh profile of its own in the temporary directory, because it researches a single login and must not touch the kept profile of a server. `profile.Store` has two fields for tests, `RemoveAll` and `Created`: the run tests keep the records of the fake across a removal and write its scenario into a new or replaced profile with them.

## Risks / Trade-offs

- [A killed run leaves tokens and the vault cache on disk until the next run against that server] → The next run logs it out first (D5). Today such a profile stays until the user removes it. The [security page](../../../docs/user/security.md) states the case.
- [A logged-out profile holds the account ID of every account that used it, the server URL and the device ID] → None of them unlocks anything. The directory stays mode 0700 on Unix. Documented.
- [`bw logout` might not clear the same keys after a refused login, a run with organizations or a later version of `bw`] → The measurement covered successful personal runs. The Vaultwarden scenario of D11 can read key names after its runs, as the scratch test did, for the record; the product does not read `data.json`.
- [A downgrade of `bw` meets a profile with a newer `stateVersion`] → D8 replaces a profile with which `bw` fails. A downgrade that does not fail but misreads the profile is not covered.
- [`flock` on a network file system may not lock across machines] → Profiles live in the home directory of one machine. Documented as untested.
- [The Cloud may drop a device after some time, or treat an account without two-step login differently] → Observed with one account and two logins. The limitation stays documented.
- [The proof of D6 is weaker than a fresh `data.json`] → A `bw` that ignores the data directory and still reports the same server would have to read a profile with exactly this server. Accepted. Its consequence (security review of 6 December 2026, finding S3): if a later `bw` ignored `BITWARDENCLI_APPDATA_DIR` and the user's own `bw` profile was set to the same server and logged in, the run would log out the user's own profile in step 5, log in to it and log out again at its end. A run with a new profile would still stop, because `data.json` would not appear. A stronger check, `bw --version` with an empty temporary data directory in every run, would cost one more process and a configuration request to `api.bitwarden.com` per run; it was not added.
- [The state directory is copied by ordinary home backups, unlike the cache directory (security review of 6 December 2026, finding S2)] → A logged-out profile holds nothing that unlocks the vault. During a run and after a killed run the tokens and the vault cache are in it, so a backup at that moment can hold them. Documented on the security page; no exclusion marker is set.

## Review of 6 December 2026

The first round of the independent code and security reviews. Fixed findings are listed in the section "Review fixes" of [tasks.md](tasks.md) and noted under D8 and in the risks above.

Rejected:

- Teardown trusts a `bw logout` with exit code 0 without a status query (observation of the security review). The `bw-invocation` spec takes exit code 0 of the logout as success, and a login that stays anyway is found and logged out by the next run before its login (D5). A status query after every successful logout would cost a process per run for a case that was never observed.

Decided by the maintainer on 6 December 2026:

- C1: `bw config server` stores `https://bitwarden.com` as no address (bundle of 2026.11.1, line 40485), so a kept profile of that address would report no server and be replaced in every run. Such an address, in any written form, is a usage error, and the usage text names `https://vault.bitwarden.com`, which the Cloud spike used. Accepting a missing server for this address was rejected, because it would weaken the proof of D6 for Cloud users.
- S1: a reused profile is set back to mode 0700 on Linux and macOS before the first `bw` process, without a report line and without a new device. A mode that cannot be set ends the run before `bw` with the path. Replacing such a profile was rejected, because it costs a device and an email.

## Review of 6 December 2026, second round

Both reviewers confirmed R1 to R8. The findings of the second round were fixed on the maintainer's request without a third round (R9 to R12 in [tasks.md](tasks.md)):

- S1: R8 set only the mode of the three directories. A file that another user placed in the data directory while its mode was wide, for example a hard link to a file of that user, would have received the tokens, because `bw` writes an existing `data.json` in place. The maintainer chose to require that every entry of a reused profile is the user's own, a directory or a regular file with one hard link, and to end the run before `bw` with the path otherwise; replacing such a profile or only documenting it was rejected.
- C3: a host whose first label is a reserved device name of Windows gets a leading underscore in the profile name (D2), because older versions of Windows treat `con.<anything>` as the device. The hash keeps the names unique.
- C1, C2: the usage page.
- Observation: a run killed with SIGKILL cannot stop its `bw` processes, which can go on after the lock is free. Documented on the security page; passing the lock to the `bw` processes was not done.

## Migration Plan

The first run after the update creates a new profile in the state directory, so the server lists one more device, once per server. Per-run profiles of earlier versions in the cache directory are listed as leftovers and stay until the user removes them. Rolling back to an earlier version leaves the state directory unused; the user can remove it.

## Open Questions

- `bw-takeout` itself has not been run twice against Bitwarden Cloud. The maintainer dropped task 6.1 on 6 December 2026: the Cloud spike observed the mechanism with `bw` by hand, and the Vaultwarden suite observed the product with one device for two runs. The first regular Cloud runs will show it in their report lines `Profile:`.

- The default state directory on macOS: `~/Library/Application Support` is the documented place for application data that is not a cache; whether a user expects it there can be settled while writing the documentation.
