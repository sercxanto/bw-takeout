## ADDED Requirements

### Requirement: Setup lines name the crash dump protection, the profile and a certificate authority file
With the setup lines, the report SHALL name the crash dump protection of the run: on Linux the core limit and the not-dumpable mark, on macOS the core limit, and on Windows that crash dumps are not limited. It SHALL name the profile path and whether the profile is new, reused or replaced, for a replaced profile that the kept profile could not be used and that the server will list a new device, and the resolved path of a certificate authority file that the configuration file sets.

#### Scenario: Run on Linux
- **WHEN** a run on Linux has passed the checks
- **THEN** the setup lines state that the core limit is zero and that the process is not dumpable

#### Scenario: Run on macOS
- **WHEN** a run on macOS has passed the checks
- **THEN** the setup lines state that the core limit is zero

#### Scenario: Reused profile
- **WHEN** a run uses the kept, logged-out profile of its server
- **THEN** the setup lines name the profile path and state that it is reused

#### Scenario: New profile
- **WHEN** a run creates the profile of its server
- **THEN** the setup lines name the profile path and state that it is new

#### Scenario: Replaced profile
- **WHEN** a run replaces the kept profile because its status query reported locked
- **THEN** the setup lines state `replaced, the kept profile could not be used, the server will list a new device`

#### Scenario: Certificate authority file from the configuration file
- **WHEN** the chosen account or `[defaults]` sets `ca`
- **THEN** the setup lines name the resolved path of that file

### Requirement: Report names a failed check
When a run with a configuration file ends in the checks before the first `bw` process, the report SHALL name the path of the file and the name of the account and, when the failed check concerns a file or directory whose path is known, that path. When the account check ends the run, the report SHALL name the phase, the expected address and the address the status reported, or that the status reported none.

#### Scenario: Missing target named by the file
- **WHEN** the target of the chosen account is `~/backup` and that directory does not exist
- **THEN** the report names the file, the account and the resolved path of the target

#### Scenario: Missing target given by flag
- **WHEN** the run takes its inputs from the flags and the target does not exist
- **THEN** the report names no configuration file, no account and no path

#### Scenario: Another account logged in
- **WHEN** the run ends because the status reports `bob@example.org` and the expected address is `alice@example.org`
- **THEN** the report names the phase, both addresses and that the account differs
- **AND** the exit status is the status for no generation

#### Scenario: Status without an address
- **WHEN** the run ends because the status reports no address and the expected address is `alice@example.org`
- **THEN** the report names the expected address and that the status reported none

### Requirement: Last lines name the login attempts and the profile
The report SHALL state the number of login attempts of a run that made more than one, and SHALL hold no statement about login attempts for a run with one. It SHALL NOT contain the answers to the question. At the end, it SHALL state whether the profile was kept or removed.

#### Scenario: Two attempts
- **WHEN** the run logs in at the second attempt
- **THEN** the report states that the login took two attempts

#### Scenario: Three failed attempts
- **WHEN** three logins exit with code 1
- **THEN** the report states three login attempts
- **AND** names the login failure by phase, operation and class

#### Scenario: One attempt
- **WHEN** the run logs in at the first attempt
- **THEN** the report holds no statement about login attempts

#### Scenario: Profile kept
- **WHEN** the logout succeeds
- **THEN** the last lines of the report state that the profile was kept

#### Scenario: Profile removed
- **WHEN** the logout fails and the profile is removed
- **THEN** the last lines of the report state that the profile was removed

### Requirement: The email flag is checked before the first bw process
The standalone backup command SHALL accept an optional email flag. An address from this flag or from the file SHALL be a usage error, reported before any `bw` process starts, unless it contains an `@` that is neither its first nor its last character, does not start with `-`, holds no white space and no control character, and is at most 256 bytes long.

#### Scenario: Address without an at sign
- **WHEN** the email flag is `alice.example.org`
- **THEN** the command exits with the usage status
- **AND** no `bw` process was started and no profile was created

#### Scenario: Address that reads as an option
- **WHEN** the email flag is `--apikey@example.org`
- **THEN** the command exits with the usage status before any `bw` process starts

#### Scenario: Flags without an email address
- **WHEN** the standalone backup command runs with the server, target and recipients flags and without the email flag
- **THEN** the run passes no address to the login, and `bw` prompts for it
- **AND** the account is not checked after the sync

## REMOVED Requirements

### Requirement: Report names the crash dump protection
**Reason**: Merged with the other setup lines of the report into "Setup lines name the crash dump protection, the profile and a certificate authority file" (consolidation D5). No behavior changes.
**Migration**: The text and the scenarios "Run on Linux" and "Run on macOS" continue unchanged in the merged requirement.

### Requirement: Report names the state of the profile
**Reason**: Split between the setup lines and the last lines of the report: "Setup lines name the crash dump protection, the profile and a certificate authority file" and "Last lines name the login attempts and the profile" (consolidation D5). No behavior changes.
**Migration**: The scenarios "Reused profile", "New profile" and "Replaced profile" continue in the first, "Profile kept" and "Profile removed" in the second, each unchanged.

### Requirement: Report names the login attempts
**Reason**: Merged with the last line of the profile into "Last lines name the login attempts and the profile" (consolidation D5). The sentence that a run with one attempt reports "the login as before" now states what its scenario requires: no statement about login attempts. No behavior changes.
**Migration**: The scenarios "Two attempts", "Three failed attempts" and "One attempt" continue unchanged in the merged requirement.

### Requirement: Report names a failed check of a run with a configuration file
**Reason**: Merged with the failed account check into "Report names a failed check" (consolidation D5). No behavior changes.
**Migration**: The text and the scenarios "Missing target named by the file" and "Missing target given by flag" continue unchanged in the merged requirement.

### Requirement: Report names the certificate authority file of the configuration file
**Reason**: Merged with the other setup lines of the report into "Setup lines name the crash dump protection, the profile and a certificate authority file" (consolidation D5). No behavior changes.
**Migration**: The text and the scenario "Certificate authority file from the configuration file" continue unchanged in the merged requirement.

### Requirement: Report names a failed account check
**Reason**: Merged with the failed check of a run with a configuration file into "Report names a failed check" (consolidation D5). No behavior changes.
**Migration**: The text and the scenarios "Another account logged in" and "Status without an address" continue unchanged in the merged requirement.

### Requirement: The email flag names the login address
**Reason**: Its scenario "Valid address" repeats "Login with an address" of `bw-invocation`, which states the exact argument as well (consolidation D5). A delta cannot drop one scenario from a requirement it modifies, so the requirement continues under a new name. No behavior changes.
**Migration**: "The email flag is checked before the first bw process" holds the same text and the scenarios "Address without an at sign", "Address that reads as an option" and "Flags without an email address". That a valid address reaches the login is stated by "Login with an address" of `bw-invocation`.
