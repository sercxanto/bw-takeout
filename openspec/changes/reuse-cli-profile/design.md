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

### D6: Proof that `bw` uses a kept profile

For a new profile the proof stays as it is: `data.json` must exist after `bw --version`. For a kept profile the run additionally requires that the `bw status` of step 5 reports the server URL of the run. A `bw` that read another data directory would report another server or none. The comparison uses the normalized URL of D2 on both sides, because `bw` may store the address in another form than the flag; in the measurement of 6 December 2026 it reported the address as it was set. On a mismatch the run ends before the login with the class profile not used, as today when `data.json` is missing.

*Alternatives considered:* the modification time of `data.json` (whether `bw --version` writes the file is an internal detail), reading `data.json` (excluded by D1).

### D7: Teardown keeps the profile only after a clean logout

After a logout that succeeded or counted as not needed, teardown keeps the profile and releases the lock. After a logout that failed, ended at its limit or was skipped by an interrupt, and after a stray file in the working directory, teardown removes the profile as today. A login that never started leaves the profile as it found it.

`TeardownComplete` holds when the logout succeeded or was not needed and the profile was kept, or when the profile was removed after such a logout. A failed logout still gives exit status 4 for a published generation, also when the profile was removed.

### D8: Replacing a profile

The run replaces a kept profile when `bw --version` or the status query of step 5 fails with the profile, when the logout of step 5 does not leave it unauthenticated, or when its working directory is not empty. Replacing removes the directory and creates a new one under the same name, while the lock is held; the lock file stays. A failed removal ends the run with no generation and names the path. The report states the reason and that the server will list a new device. A new profile that fails as well ends the run as today; there is no second replacement.

### D9: Report

Before the login, a line `Profile:` states `new`, `reused`, `reused, logged out first` or `replaced (<reason>)`, with the path. At the end, `Profile:` states `kept`, `removed` or, as today, the failed removal with the path. The exact wording is fixed in the delta of `backup-run`. The lines hold paths and states only.

### D10: ADR 0006 is updated in place

The decision changes what stays on disk between runs, an essential security assumption, and so meets the ADR criteria of CONTRIBUTING. ADR 0006 already owns the profile lifetime and announces its revision, and it is proposed. Its paragraph on the profile lifetime is replaced by the rule of D1 and D7, with the measured content of a logged-out profile and the alternatives of D1. Earlier changes updated proposed ADRs in place the same way. No new ADR.

### D11: Tests

- `internal/profile`: naming, location per platform, lock held and released, a second lock refused, replacement, leftovers of the old form, mode 0700.
- `internal/bwcli/bwclitest`: the fake keeps its login state in the data directory, so that a run can find a profile logged in or logged out from a previous run.
- `internal/run`: every path of D5, D7 and D8 against the fake, including a killed run that left the profile logged in, a second concurrent run, and a server mismatch in D6.
- `internal/e2e`: a scenario with two backup runs against one Vaultwarden server, in which the device list of the account shows one device of the profile.

## Risks / Trade-offs

- [A killed run leaves tokens and the vault cache on disk until the next run against that server] → The next run logs it out first (D5). Today such a profile stays until the user removes it. The [security page](../../../docs/user/security.md) states the case.
- [A logged-out profile holds the account ID of every account that used it, the server URL and the device ID] → None of them unlocks anything. The directory stays mode 0700 on Unix. Documented.
- [`bw logout` might not clear the same keys after a refused login, a run with organizations or a later version of `bw`] → The measurement covered successful personal runs. The Vaultwarden scenario of D11 can read key names after its runs, as the scratch test did, for the record; the product does not read `data.json`.
- [A downgrade of `bw` meets a profile with a newer `stateVersion`] → D8 replaces a profile with which `bw` fails. A downgrade that does not fail but misreads the profile is not covered.
- [`flock` on a network file system may not lock across machines] → Profiles live in the home directory of one machine. Documented as untested.
- [The Cloud may drop a device after some time, or treat an account without two-step login differently] → Observed with one account and two logins. The limitation stays documented.
- [The proof of D6 is weaker than a fresh `data.json`] → A `bw` that ignores the data directory and still reports the same server would have to read a profile with exactly this server. Accepted.

## Migration Plan

The first run after the update creates a new profile in the state directory, so the server lists one more device, once per server. Per-run profiles of earlier versions in the cache directory are listed as leftovers and stay until the user removes them. Rolling back to an earlier version leaves the state directory unused; the user can remove it.

## Open Questions

- The default state directory on macOS: `~/Library/Application Support` is the documented place for application data that is not a cache; whether a user expects it there can be settled while writing the documentation.
