# Spec Delta

## ADDED Requirements

### Requirement: Profile directories are readable by the owner only
On systems with POSIX permissions, the profile directory and the directories inside it SHALL be created so that only the owner can read or enter them. A run that reuses a kept profile SHALL set these directories back to this mode before its first `bw` process. A run that cannot set the mode SHALL end before any `bw` process and name the path.

#### Scenario: Permissions on Linux and macOS
- **WHEN** a profile is created on Linux or macOS
- **THEN** the profile directory and its subdirectories have mode 0700

#### Scenario: Reused profile with a wider mode
- **WHEN** a run on Linux or macOS reuses a kept profile whose data directory has mode 0777
- **THEN** the profile directory and its subdirectories have mode 0700 before the first `bw` process

## MODIFIED Requirements

### Requirement: Teardown keeps a logged-out profile
Teardown SHALL attempt the logout once a login was started. It SHALL keep the profile directory when the logout succeeded or counted as not needed and the working directory is empty, and SHALL remove it with everything in it otherwise. The directory SHALL be removed also when the logout fails, ends at its limit or is skipped. A failed logout and a failed removal SHALL each be reported, and a failed removal SHALL name the directory.

#### Scenario: Teardown after a successful run
- **WHEN** teardown runs after a login and the logout succeeds
- **THEN** the logout is attempted
- **AND** the profile directory still exists
- **AND** `bw status` with the profile reports unauthenticated

#### Scenario: Logout fails
- **WHEN** the logout fails during teardown
- **THEN** the profile directory no longer exists
- **AND** the failed logout is reported

#### Scenario: File in the working directory at teardown
- **WHEN** teardown runs after a logout that succeeded and the working directory holds a file
- **THEN** the profile directory, with the file, no longer exists

#### Scenario: Removal fails
- **WHEN** the profile directory must be removed and cannot be
- **THEN** the failure is reported with the path of the directory

#### Scenario: Teardown without login
- **WHEN** teardown runs for a profile in which no login was started
- **THEN** no logout is attempted
- **AND** the profile directory still exists

### Requirement: A kept profile that cannot be used is replaced
A run SHALL use a kept profile only when both of its directories exist, its working directory is empty, the version query succeeds with it and the status query reports unauthenticated for the server of the run. In every other case the run SHALL remove the profile directory and create a new, empty one for the same server while the lock is held, once per run and before the login. An interrupt SHALL end the run instead.

#### Scenario: File left in the working directory
- **WHEN** a run finds a file in the working directory of the kept profile
- **THEN** the profile is replaced before the first `bw` process
- **AND** the file no longer exists

#### Scenario: Version query fails with the kept profile
- **WHEN** the version query fails with the kept profile and succeeds with a new one
- **THEN** the run continues with the new profile

#### Scenario: Profile left logged in by a killed run
- **WHEN** the status query of the kept profile reports locked
- **THEN** the profile is replaced before the login
- **AND** no logout is started before the login
- **AND** the run logs in with the new profile

#### Scenario: Kept profile names another server
- **WHEN** the status query of the kept profile reports a server address other than that of the run
- **THEN** the profile is replaced before the login
- **AND** the run continues with the new profile

#### Scenario: The new profile fails as well
- **WHEN** the version query fails with the kept profile and with the new profile
- **THEN** the run ends without a third profile
- **AND** no login is started

#### Scenario: Removal fails
- **WHEN** the kept profile must be replaced and cannot be removed
- **THEN** the failure is reported with the path of the directory
- **AND** no login is started

#### Scenario: Interrupt during the status query of the kept profile
- **WHEN** an interrupt arrives while the status query of the kept profile runs
- **THEN** the run ends as interrupted
- **AND** the profile is not replaced

## REMOVED Requirements

### Requirement: Profile is readable by the owner only
**Reason**: Decision B4 of the consolidation removes the check that every entry of a reused profile is owned by the user and is a directory or a regular file with one hard link. The mode rule stays, unchanged, as "Profile directories are readable by the owner only"; a delta cannot drop one scenario from a modified requirement, so the requirement continues under that name.
**Migration**: None. A kept profile with such an entry is used after its mode is reset; remove a profile by hand if you suspect another user placed a file in it.
