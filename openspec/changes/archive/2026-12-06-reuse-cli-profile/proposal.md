# Proposal

## Why

On Bitwarden Cloud, every run of `bw-takeout backup` adds a device entry named "CLI - Linux" to the account and sends the email "New Device Logged In From Linux CLI". The web vault offers no way to remove such an entry, and entries from 2019 are still listed ([Cloud spike of 6 December 2026](../../../docs/research/bitwarden-cloud-spike-2026-12-06.md)). A daily backup would add 365 permanent entries and 365 emails a year, and would teach users to ignore an email that is meant as a security signal. The cause is the fresh CLI profile of every run: the device that `bw` reports at login is the ID `global_applicationId_appId` in the profile's `data.json`, created once per profile.

In the addendum of the same spike, a second login from a kept, logged-out profile added no device entry and sent no email on the Cloud, and on Vaultwarden 1.37.4 the server listed one device for two logins of one profile. After `bw logout` the profile held no token, no key material and no vault cache. [ADR 0006](../../../docs/decisions/0006-secret-boundary.md) already names the fresh profile per run as a choice of the prototype that the maintainer wants to revisit, and the roadmap (architecture, item 5) lists reusing a profile as a follow-up.

## What Changes

- **One kept profile per server.** A run uses the profile of its server, created by the first run against that server and kept, logged out, for later runs. The profile is keyed by the server URL alone, because the account is known only after the login. Several accounts on one server share the profile, and each account sees one device. The user's own `bw` profile stays untouched, as today.
- **Logged out between runs.** Teardown still logs out after every login attempt. It no longer removes the profile when the logout succeeded or counted as not needed. **BREAKING** for the spec `bw-profile`, whose requirement "Fresh profile for every run" and whose teardown rule are replaced.
- **No secret left behind after a failed logout.** When the logout did not succeed, ended at its limit or was skipped by an interrupt, teardown removes the profile as today. The next run against that server creates a new profile and so a new device.
- **One run per profile at a time.** A run holds an exclusive lock on its profile from before the first `bw` process until teardown. A second run against the same server ends before the login with no generation and a report that names the reason.
- **A profile left logged in is logged out first.** A profile can stay logged in when a run was killed. A run that holds the lock and finds the profile not unauthenticated reports this and logs out before its own login. If that logout fails, the run removes the profile and continues with a new one.
- **A profile that `bw` cannot use is replaced.** When `bw` cannot start with the kept profile, for example after a downgrade of `bw`, the run replaces it with a new profile and reports that a new device follows.
- **Report.** The report states whether the profile was new, reused, logged out first or replaced, and at the end whether it was kept or removed.
- **Location.** Kept profiles move from the cache directory to a state directory of the user, because a cache cleaner that removes a profile costs a new device entry.
- **Leftovers.** Profile directories in the old per-run form are still listed and never removed. A kept profile is not a leftover.

Out of scope: keeping the profile logged in or locked between runs (the tokens would stay on disk; this belongs to the discussion of batch operation), writing to `data.json` of `bw`, a command that removes kept profiles, the EU region and the real `bw` on Windows.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `bw-invocation`: "Every process uses the run's data directory" additionally requires, for a kept profile, that the status query reports the server address of the run, because `data.json` exists before the version query and no longer proves on its own that `bw` uses the directory (design D6).
- `bw-profile`: "Fresh profile for every run" is replaced by a kept profile per server, created when missing. "Teardown removes the profile" becomes "Teardown keeps a logged-out profile" with removal after a logout that did not succeed. New requirements for the profile lock, for a profile found logged in and for a profile that `bw` cannot use. "Leftover profiles are reported and never removed" is narrowed to the per-run form. "Profile is readable by the owner only" and "Separate data and working directories" apply to the kept profile; whether the working directory is emptied before each run is a question of the design.
- `backup-run`: "Logout after every login attempt", "Logout is bounded" and "Interrupts end the run and keep teardown" keep or remove the profile depending on the result of the logout instead of removing it always. "Exit status of a backup" treats a kept profile after a complete teardown like today's removed profile. "Inputs are checked before the first bw process", the three crash dump requirements and "Windows runs state that crash dumps are not limited" also exclude locking or changing a kept profile. New requirements: "A run against a server in use ends before bw", "A profile left logged in is logged out before the login" and "Report names the state of the profile".

## Impact

**Product requirements addressed** ([requirements](../../../docs/product/requirements.md)): the first prototype handles one account interactively; this change makes repeated interactive runs against Bitwarden Cloud usable without a growing device list and an email per run. The [vision](../../../docs/product/vision.md) asks for a local copy the user can rely on, which needs regular runs.

**Requirements touched without a delta, to be checked in the specs phase:**

- `backup-run` "Report shows the setup and the leftovers" and "Report shows how the run ended": unchanged; their leftovers are now per-run profiles of earlier versions, and the profile removal they report happens only after a logout that was not successful. The state of the profile has its own requirement.
- `backup-run` "An interrupt during teardown ends the logout" and "A core file left by bw ends the run": unchanged, both still end with the profile removed.
- `bw-profile` "Profile is readable by the owner only" and "Separate data and working directories": unchanged; they apply when the kept profile is created.
- `backup-run` "Report holds no vault content and no bw text": the new report lines hold paths and states only.

**Code:**

- `internal/profile`: kept profile per server, lock, location, leftovers of the old form.
- `internal/bwcli`: no new command expected; the status query before the login exists.
- `internal/run`: order of lock, status check, logout first, login and teardown; replacement of an unusable profile.
- `internal/report`: the profile lines.
- `internal/bwcli/bwclitest`: the fake keeps its state in the data directory across runs, if it does not yet.
- `internal/e2e`: a scenario with two backup runs against one server and one device entry.

**Dependencies:** none expected. A file lock on Windows may need `golang.org/x/sys/windows`, which is already a dependency.

**Documentation to update:**

- `docs/user/security.md`: "The CLI Profile of a Run" and the leftovers: what stays on disk between runs, the lock, the new location.
- `docs/user/limitations.md`: "One device entry per run" and "Interrupting a Backup".
- `docs/user/usage.md`: the report lines.
- `docs/development/architecture.md`: roadmap item 5.
- `docs/development/testing.md`: spec coverage and the new scenario.

**Existing ADRs:**

- [0006 Secret boundary](../../../docs/decisions/0006-secret-boundary.md), proposed: its statement on the profile lifetime is revisited, as it announces. Whether this needs a new ADR or an update in place is checked in the design against the ADR criteria.
- [0001 Official bw CLI](../../../docs/decisions/0001-official-cli.md), accepted: unchanged. The run uses only public commands and does not read or write `data.json`.
- 0002 to 0005, 0007 and 0008 are not touched.

**Open evidence:**

- Observed on one Cloud account with two-step login and two logins only. Whether the Cloud forgets a device after some time, and whether an account without two-step login behaves the same, is unknown.
- How a kept profile behaves across updates and downgrades of `bw`. `stateVersion` suggests migrations on update; a downgrade was not tried.
- Whether `bw logout` clears the same keys after a refused login, a killed run or a run with organizations. The measurement covered successful personal runs only.
