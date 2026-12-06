# Spec Delta

## ADDED Requirements

### Requirement: One kept profile per server
Each run SHALL use the profile of its server, a directory under the profile location whose name is derived from the normalized server address. A run SHALL create the profile when it does not exist and SHALL use the existing one otherwise. Addresses that differ only in the case of the host, a trailing slash or the default port SHALL name the same profile. The user's own CLI profile SHALL NOT be used.

#### Scenario: First run against a server
- **WHEN** a run starts against a server that has no profile yet
- **THEN** a new profile directory is created under the profile location
- **AND** its data directory and its working directory are empty

#### Scenario: Second run against the same server
- **WHEN** a run starts against a server whose profile exists and is logged out
- **THEN** the run uses that profile directory
- **AND** the files in its data directory are those the previous run left

#### Scenario: Two servers
- **WHEN** runs start against two different server addresses
- **THEN** each server has its own profile directory

#### Scenario: Same server written differently
- **WHEN** one run is given `https://Vault.Example.org/` and another `https://vault.example.org:443`
- **THEN** both runs use the same profile directory

### Requirement: Profiles live in a state directory of the user
The profile location SHALL be a directory for lasting application state of the user, not a cache directory: `$XDG_STATE_HOME/bw-takeout/profiles`, by default `~/.local/state/bw-takeout/profiles`, on Linux, `~/Library/Application Support/bw-takeout/profiles` on macOS and `%LocalAppData%\bw-takeout\profiles` on Windows.

#### Scenario: Default location on Linux
- **WHEN** a run on Linux starts without `XDG_STATE_HOME` set
- **THEN** its profile is under `~/.local/state/bw-takeout/profiles`

#### Scenario: State directory given on Linux
- **WHEN** a run on Linux starts with `XDG_STATE_HOME` set to an absolute path
- **THEN** its profile is under `bw-takeout/profiles` in that path

### Requirement: One run per profile at a time
A run SHALL hold an exclusive lock on its profile from before its first `bw` process until teardown has ended. It SHALL NOT wait for a lock that another run holds. A lock SHALL end with the process that holds it, also when that process is killed.

#### Scenario: Second run against the same server
- **WHEN** a run starts while another run against the same server holds the lock
- **THEN** the second run does not get the lock
- **AND** the profile and its files are unchanged by the second run

#### Scenario: Lock after a killed run
- **WHEN** a run that held the lock was killed
- **THEN** the next run against that server gets the lock

#### Scenario: Runs against different servers
- **WHEN** two runs against different servers start at the same time
- **THEN** both get the lock of their own profile

### Requirement: A kept profile that cannot be used is replaced
A run SHALL replace a kept profile when its working directory is not empty, when the version or status query fails with it, or when it is still logged in after the logout before the login. Replacing SHALL remove the profile directory and create a new, empty one for the same server while the lock is held. A profile SHALL be replaced at most once per run.

#### Scenario: File left in the working directory
- **WHEN** a run finds a file in the working directory of the kept profile
- **THEN** the profile is replaced before the first `bw` process
- **AND** the file no longer exists

#### Scenario: Version query fails with the kept profile
- **WHEN** the version query fails with the kept profile and succeeds with a new one
- **THEN** the run continues with the new profile

#### Scenario: The new profile fails as well
- **WHEN** the version query fails with the kept profile and with the new profile
- **THEN** the run ends without a third profile
- **AND** no login is started

#### Scenario: Removal fails
- **WHEN** the kept profile must be replaced and cannot be removed
- **THEN** the failure is reported with the path of the directory
- **AND** no login is started

## MODIFIED Requirements

### Requirement: Profile is readable by the owner only
On systems with POSIX permissions, the profile directory and the directories inside it SHALL be created so that only the owner can read or enter them. A run that reuses a kept profile SHALL require that every entry in it is owned by the user and is a directory or a regular file with one hard link, and SHALL set the directories back to this mode, before its first `bw` process. A run that finds another entry or cannot set the mode SHALL end before any `bw` process and name the path.

#### Scenario: Permissions on Linux and macOS
- **WHEN** a profile is created on Linux or macOS
- **THEN** the profile directory and its subdirectories have mode 0700

#### Scenario: Reused profile with a wider mode
- **WHEN** a run on Linux or macOS reuses a kept profile whose data directory has mode 0777
- **THEN** the profile directory and its subdirectories have mode 0700 before the first `bw` process

#### Scenario: Reused profile with a file of a second hard link
- **WHEN** a run on Linux or macOS reuses a kept profile whose `data.json` has a second hard link
- **THEN** the run ends before any `bw` process
- **AND** the failure names the path of `data.json`
- **AND** the profile is unchanged

### Requirement: Teardown keeps a logged-out profile
Teardown SHALL attempt the logout once a login was started. It SHALL keep the profile directory when the logout succeeded or counted as not needed, and SHALL remove it with everything in it otherwise. The directory SHALL be removed also when the logout fails, ends at its limit or is skipped. A failed logout and a failed removal SHALL each be reported, and a failed removal SHALL name the directory.

#### Scenario: Teardown after a successful run
- **WHEN** teardown runs after a login and the logout succeeds
- **THEN** the logout is attempted
- **AND** the profile directory still exists
- **AND** `bw status` with the profile reports unauthenticated

#### Scenario: Logout fails
- **WHEN** the logout fails during teardown
- **THEN** the profile directory no longer exists
- **AND** the failed logout is reported

#### Scenario: Removal fails
- **WHEN** the profile directory must be removed and cannot be
- **THEN** the failure is reported with the path of the directory

#### Scenario: Teardown without login
- **WHEN** teardown runs for a profile in which no login was started
- **THEN** no logout is attempted
- **AND** the profile directory still exists

### Requirement: Leftover profiles are reported and never removed
A run SHALL be able to list the profile directories of earlier versions that used one profile per run, in the profile location and in the former location under the user cache directory, each with its name and age. It SHALL NOT modify or remove them. A kept profile of a server SHALL NOT be listed as a leftover.

#### Scenario: Leftover from a killed run
- **WHEN** the profile location or the former location holds a profile directory of the per-run form that a killed run of an earlier version left
- **THEN** the directory is listed with its name and age
- **AND** the directory and its content are unchanged

#### Scenario: Leftover from an earlier version
- **WHEN** the former profile location under the cache directory holds a profile directory of the per-run form
- **THEN** the directory is listed with its name and age
- **AND** the directory and its content are unchanged

#### Scenario: Own profile
- **WHEN** a run lists leftovers while its own kept profile exists
- **THEN** its own profile is not listed

#### Scenario: Kept profiles
- **WHEN** a run lists leftovers while the profile location holds the kept profiles of two servers
- **THEN** neither kept profile is listed

#### Scenario: Unrelated entries in the profile location
- **WHEN** the profile location holds a file or a directory whose name has neither the form of a per-run profile nor that of a kept profile
- **THEN** the entry is not listed
- **AND** it is unchanged

## RENAMED Requirements

- FROM: `### Requirement: Teardown removes the profile`
- TO: `### Requirement: Teardown keeps a logged-out profile`

## REMOVED Requirements

### Requirement: Fresh profile for every run
**Reason**: On Bitwarden Cloud each fresh profile is a new device: every run added a permanent device entry and sent a notification email ([Cloud spike of 6 December 2026](../../../../../docs/research/bitwarden-cloud-spike-2026-12-06.md)).
**Migration**: Replaced by "One kept profile per server". The first run after the update creates the kept profile of its server, once. Per-run profiles of earlier versions are listed by "Leftover profiles are reported and never removed".
