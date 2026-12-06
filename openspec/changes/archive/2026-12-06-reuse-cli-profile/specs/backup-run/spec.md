# Spec Delta

## ADDED Requirements

### Requirement: A run against a server in use ends before bw
When another run holds the lock of the profile of the same server, the run SHALL end with no generation before it starts any `bw` process. The report SHALL name the server and state that another run is using its profile.

#### Scenario: Two runs against one server
- **WHEN** a run starts while another run against the same server is running
- **THEN** the second run ends with the status for no generation
- **AND** it started no `bw` process
- **AND** its report names the server and states that another run is using the profile
- **AND** the first run goes on unchanged

### Requirement: A profile left logged in is logged out before the login
Before its own login, a run with a kept profile SHALL query the status. When the status is not unauthenticated, the run SHALL report this and call the logout with the limit and the classes of the logout in teardown. When the profile is still not unauthenticated afterwards, the run SHALL replace the profile. The session key of the earlier run is not known and SHALL NOT be needed.

#### Scenario: Profile left locked by a killed run
- **WHEN** the kept profile reports locked before the login
- **THEN** the report states that the profile was found logged in
- **AND** the logout is called before the login
- **AND** the run logs in with the same profile when the status afterwards reports unauthenticated

#### Scenario: Logout before the login fails
- **WHEN** the kept profile reports locked before the login and still reports locked after the logout
- **THEN** the profile is replaced before the login
- **AND** the report states that a new profile is used and that the server will list a new device

#### Scenario: Profile logged out
- **WHEN** the kept profile reports unauthenticated before the login
- **THEN** no logout is called before the login

### Requirement: Report names the state of the profile
Before the login, the report SHALL name the profile path and state whether the profile is new, reused, reused after a logout of a login left behind, or replaced, and for a replacement its reason and that the server will list a new device. At the end, it SHALL state whether the profile was kept or removed.

#### Scenario: Reused profile
- **WHEN** a run uses the kept, logged-out profile of its server
- **THEN** the setup lines name the profile path and state that it is reused

#### Scenario: New profile
- **WHEN** a run creates the profile of its server
- **THEN** the setup lines name the profile path and state that it is new

#### Scenario: Replaced profile
- **WHEN** a run replaces the kept profile because its working directory was not empty
- **THEN** the setup lines state the replacement, its reason and that the server will list a new device

#### Scenario: Profile kept
- **WHEN** the logout succeeds
- **THEN** the last lines of the report state that the profile was kept

#### Scenario: Profile removed
- **WHEN** the logout fails and the profile is removed
- **THEN** the last lines of the report state that the profile was removed

## MODIFIED Requirements

### Requirement: Backup inputs are flags
The backup command SHALL require a server address, a target directory and a recipients file, and SHALL accept an optional `bw` executable path and an optional certificate authority file. A missing required flag, an unknown flag, an extra argument, a server address that is not an HTTPS URL with a host and without user information, or a server address that normalizes to `https://bitwarden.com` SHALL be a usage error, reported before any `bw` process starts.

#### Scenario: Server flag missing
- **WHEN** the backup command runs without a server address
- **THEN** it exits with the usage status
- **AND** no `bw` process was started and no profile was created

#### Scenario: Server address not HTTPS
- **WHEN** the server address is `http://vault.example.org`
- **THEN** it exits with the usage status before any `bw` process starts

#### Scenario: Address of the Cloud without a host
- **WHEN** the server address is `https://bitwarden.com`
- **THEN** it exits with the usage status before any `bw` process starts
- **AND** the usage text names `https://vault.bitwarden.com`

### Requirement: Inputs are checked before the first bw process
Before it starts any `bw` process, the run SHALL check that the target is an existing directory, that the recipients file yields at least one recipient, that the `bw` executable exists, given or found on the program search path, and that a given certificate authority file is a readable file. A failed check SHALL end the run with no generation, without starting `bw` and without creating, locking or changing a profile.

#### Scenario: Target missing
- **WHEN** the target directory does not exist
- **THEN** the run ends with the status for no generation
- **AND** no `bw` process was started and no profile was created, locked or changed

#### Scenario: bw not found
- **WHEN** no `bw` path is given and the program search path holds no `bw`
- **THEN** the run ends with the status for no generation before any profile is created, locked or changed

### Requirement: Logout after every login attempt
Once the login was started, teardown SHALL call the logout, also when the login failed, because `bw` can be logged in although its session key was refused. A logout whose failure has the class not logged in SHALL count as not needed, because `bw` reported that no account was logged in. Teardown SHALL keep the profile after a logout that succeeded or counts as not needed, and SHALL remove it after any other logout, on every path of the run, including failures, a failed verdict and interrupts.

#### Scenario: Login refused
- **WHEN** the login ends with an output that is not a session key and the logout succeeds
- **THEN** the logout is called
- **AND** the profile directory still exists
- **AND** the run ends with the status for no generation

#### Scenario: Login refused by the server
- **WHEN** the login exits with code 1, the logout exits with code 1 and the status afterwards reports unauthenticated
- **THEN** the logout is called once
- **AND** the logout counts as not needed because `bw` reported no login
- **AND** the profile directory still exists
- **AND** the run ends with the status for no generation

#### Scenario: bw logged itself out during the run
- **WHEN** the login succeeded, a later command fails, `bw` is no longer logged in, the logout exits with code 1 and the status afterwards reports unauthenticated
- **THEN** the logout counts as not needed because `bw` reported no login
- **AND** the profile directory still exists

#### Scenario: Logout refused while bw stays logged in
- **WHEN** the logout exits with code 1 and the status afterwards reports locked
- **THEN** the logout counts as failed with the class locked
- **AND** the profile directory no longer exists

#### Scenario: Failure before the login
- **WHEN** the version query fails with a new profile
- **THEN** no login and no logout are started
- **AND** the run ends with the status for no generation

### Requirement: Logout is bounded
The logout SHALL end after at most 10 seconds. A logout that has not ended by then SHALL be stopped and counted as not successful. The profile SHALL then be removed as after any other logout that was not successful.

#### Scenario: Logout hangs
- **WHEN** the logout does not end within 10 seconds
- **THEN** it is stopped and reported as not successful
- **AND** the profile directory no longer exists

### Requirement: Interrupts end the run and keep teardown
The first interrupt SHALL end the run. A generation that is not committed yet SHALL be aborted, so that nothing of it stays in the target. The run SHALL print a message on standard error that the logout follows within the limit and that another interrupt skips it. It SHALL then tear down.

#### Scenario: Interrupt during the attachments
- **WHEN** an interrupt arrives while an attachment is downloaded and the logout then succeeds
- **THEN** no generation and no partial directory of this run are in the target
- **AND** the message about the logout is printed on standard error
- **AND** the logout is called and the profile directory still exists
- **AND** the run ends with the status for no generation

#### Scenario: Interrupt before the target is touched
- **WHEN** an interrupt arrives during the snapshot
- **THEN** the target holds exactly the entries it held before the run

### Requirement: Exit status of a backup
The exit status SHALL be 0 for a published generation with a verified capture and a complete teardown, 3 for a published generation with an unverified capture and a complete teardown, and 4 for a published generation whose logout was not successful or whose profile could not be removed. A logout that counts as not needed SHALL count as successful. A complete teardown keeps the profile after such a logout. It SHALL be 1 when no generation is published, and 2 for a usage error.

#### Scenario: Verified backup
- **WHEN** the capture is verified, the generation is published, the logout succeeds and the profile is kept
- **THEN** the exit status is 0

#### Scenario: Verified backup, bw reported no login at the logout
- **WHEN** the capture is verified, the generation is published, the logout counts as not needed because `bw` reported no login, and the profile is kept
- **THEN** the exit status is 0

#### Scenario: Unverified backup
- **WHEN** the capture is unverified and the generation is published with the unverified marker
- **THEN** the exit status is 3

#### Scenario: Published generation, logout failed
- **WHEN** the generation is published and the logout fails
- **THEN** the exit status is 4
- **AND** the report names the published generation
- **AND** the profile directory no longer exists

#### Scenario: Failed verdict
- **WHEN** the verification result is failed
- **THEN** the exit status is 1

#### Scenario: No generation and profile not removed
- **WHEN** the snapshot fails, the logout fails and the profile cannot be removed
- **THEN** the exit status is 1

### Requirement: Core dumps are limited before the first bw process
On Linux and macOS, before it starts any `bw` process and before it creates or locks a profile, the run SHALL set the soft and the hard core file size limit of its process to zero and SHALL confirm both by reading them back. Every `bw` process the run starts SHALL inherit both limits.

#### Scenario: bw inherits the limit
- **WHEN** a run on Linux or macOS starts a `bw` process
- **THEN** that process sees a soft and a hard core file size limit of zero

#### Scenario: Limit set before the first bw process
- **WHEN** a run on Linux or macOS fails a later check, such as a missing target
- **THEN** the soft and the hard core file size limit of the process are zero when the run ends

### Requirement: The run process is not dumpable on Linux
On Linux, before it starts any `bw` process and before it creates or locks a profile, the run SHALL mark its own process as not dumpable and SHALL confirm the mark by reading it back. The mark SHALL NOT be required of the `bw` processes, because starting a program resets it.

#### Scenario: Run process not dumpable
- **WHEN** a run on Linux has passed the checks
- **THEN** its process is marked as not dumpable

### Requirement: A run that cannot limit crash dumps does not start bw
On Linux and macOS, a run whose core file size limit or, on Linux, whose not-dumpable mark cannot be set or does not read back as set SHALL end in the checks phase with no generation, without creating, locking or changing a profile and without starting `bw`. The failure SHALL name which of the two failed and SHALL hold no other detail.

#### Scenario: Core limit cannot be set
- **WHEN** setting the core file size limit fails
- **THEN** the run ends with the status for no generation
- **AND** the report names the checks phase and the core limit
- **AND** no `bw` process was started and no profile was created, locked or changed

#### Scenario: Core limit does not read back as zero
- **WHEN** the core file size limit reads back as a value other than zero after it was set
- **THEN** the run ends with the status for no generation before any profile is created, locked or changed

#### Scenario: Not-dumpable mark cannot be set on Linux
- **WHEN** marking the process as not dumpable fails on Linux
- **THEN** the run ends with the status for no generation
- **AND** the report names the checks phase and the dumpable mark
- **AND** no `bw` process was started and no profile was created, locked or changed

### Requirement: Windows runs state that crash dumps are not limited
On Windows, the run SHALL NOT change any crash dump setting, of its process or of the system, and SHALL continue. The report SHALL state that crash dumps are not limited on this platform.

#### Scenario: Run on Windows
- **WHEN** a run on Windows has passed the checks
- **THEN** the report states that crash dumps are not limited on this platform
- **AND** the run goes on to open or create its profile
