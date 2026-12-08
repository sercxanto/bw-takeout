# Spec Delta

## ADDED Requirements

### Requirement: The account flag replaces the input flags
The backup command SHALL take its inputs either from the account flag, which names an account of the configuration file, or from the input flags. The account flag SHALL be given at most once; a second one SHALL be a usage error. With the account flag, only the configuration flag SHALL be accepted next to it; any input flag, including the email flag, SHALL be a usage error that names that flag. The configuration flag without the account flag SHALL be a usage error.

#### Scenario: Account flag alone
- **WHEN** the backup command runs with the account flag naming an account of the file
- **THEN** the run takes the server, the target, the recipients file, the email address, `bw`, the certificate authority file and the organizations from the file

#### Scenario: Account flag with a target flag
- **WHEN** the backup command runs with the account flag and the target flag
- **THEN** it exits with the usage status and the message names the target flag
- **AND** no `bw` process was started and no profile was created

#### Scenario: Account flag twice
- **WHEN** the backup command runs with the account flag twice
- **THEN** it exits with the usage status and says that the flag may be given once
- **AND** no `bw` process was started and no profile was created

#### Scenario: Configuration flag without an account
- **WHEN** the backup command runs with the configuration flag and the server, target and recipients flags
- **THEN** it exits with the usage status before any `bw` process starts

### Requirement: The email flag names the login address
Without the account flag, the backup command SHALL accept an optional email flag. An address from this flag or from the file SHALL be a usage error, reported before any `bw` process starts, unless it contains an `@` that is neither its first nor its last character, does not start with `-`, holds no white space and no control character, and is at most 256 bytes long.

#### Scenario: Address without an at sign
- **WHEN** the email flag is `alice.example.org`
- **THEN** the command exits with the usage status
- **AND** no `bw` process was started and no profile was created

#### Scenario: Address that reads as an option
- **WHEN** the email flag is `--apikey@example.org`
- **THEN** the command exits with the usage status before any `bw` process starts

#### Scenario: Valid address
- **WHEN** the email flag is `alice@example.org`
- **THEN** the run passes the address to the login

#### Scenario: Flags without an email address
- **WHEN** the backup command runs with the server, target and recipients flags and without the email flag
- **THEN** the run passes no address to the login, and `bw` prompts for it
- **AND** the account is not checked after the sync

### Requirement: An address that the Windows shell would read ends the run
On Windows, when the server address or an email address of the run holds `&`, `|`, `<`, `>`, `^`, `"` or `%` and the `bw` executable is not an `.exe` file, the run SHALL end before the first `bw` process, without a generation, and the report SHALL say why.

#### Scenario: Batch file and an address with an ampersand
- **WHEN** the run on Windows uses `bw.cmd` and the address `a&b@example.org`
- **THEN** no `bw` process was started and no profile was created
- **AND** the report names the checks and the characters

#### Scenario: Batch file and a server address with an ampersand
- **WHEN** the run on Windows uses `bw.cmd` and the server address `https://vault.example.org/a&b`
- **THEN** no `bw` process was started and no profile was created
- **AND** the report names the checks and the characters

#### Scenario: Executable file
- **WHEN** the run on Windows uses `bw.exe` and the address `a&b@example.org`
- **THEN** the run passes the address to the login

### Requirement: Report names a failed check of a run with a configuration file
When a run with a configuration file ends in the checks before the first `bw` process, the report SHALL name the path of the file and the name of the account and, when the failed check concerns a file or directory whose path is known, that path.

#### Scenario: Missing target named by the file
- **WHEN** the target of the chosen account is `~/backup` and that directory does not exist
- **THEN** the report names the file, the account and the resolved path of the target

#### Scenario: Missing target given by flag
- **WHEN** the run takes its inputs from the flags and the target does not exist
- **THEN** the report names no configuration file, no account and no path

### Requirement: Report names the certificate authority file of the configuration file
When the run uses a configuration file that sets a certificate authority file, the setup lines SHALL name its resolved path.

#### Scenario: Certificate authority file from the configuration file
- **WHEN** the chosen account or `[defaults]` sets `ca`
- **THEN** the setup lines name the resolved path of that file

### Requirement: Report names a failed account check
When the account check ends the run, the report SHALL name the phase, the expected address and the address the status reported, or that the status reported none.

#### Scenario: Another account logged in
- **WHEN** the run ends because the status reports `bob@example.org` and the expected address is `alice@example.org`
- **THEN** the report names the phase, both addresses and that the account differs
- **AND** the exit status is the status for no generation

#### Scenario: Status without an address
- **WHEN** the run ends because the status reports no address and the expected address is `alice@example.org`
- **THEN** the report names the expected address and that the status reported none

## MODIFIED Requirements

### Requirement: Backup inputs are flags
Without the account flag, the backup command SHALL require a server address, a target directory and a recipients file, and SHALL accept an optional `bw` executable path and an optional certificate authority file. A missing required flag, an unknown flag, an extra argument, a server address that is not an HTTPS URL with a host and without user information, or a server address that normalizes to `https://bitwarden.com` SHALL be a usage error, reported before any `bw` process starts.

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

### Requirement: Report shows the setup and the leftovers
Before the login, the report SHALL name the `bw` executable with its version and SHA-256, the server, the target, the number of recipients and the ID of each chosen organization. When the run uses a configuration file, the report SHALL also name the path of the file and the name of the account. It SHALL list leftover profiles of other runs and leftover partial generations in the target, each with its path and age, and SHALL NOT modify or remove them.

#### Scenario: Leftovers present
- **WHEN** the profile location holds a profile of another run and the target holds a partial generation
- **THEN** the report lists both with their paths and ages
- **AND** both are unchanged after the run

#### Scenario: Chosen organizations
- **WHEN** the run has two chosen organizations
- **THEN** the setup lines name both organization IDs in the order given

#### Scenario: Run with a configuration file
- **WHEN** the run uses the account `home` of the file `/home/alice/.config/bw-takeout/config.toml`
- **THEN** the setup lines name the path of the file and the account `home`
- **AND** the target and the recipients file are named with their resolved paths

#### Scenario: Run with flags only
- **WHEN** the run takes its inputs from the flags
- **THEN** the setup lines name no configuration file and no account

### Requirement: Report shows how the run ended
The report SHALL name the published generation by its path, or state that none was published. It SHALL name a failure that ended the run by phase, `bw` operation, class, the IDs of a failed download, and the organization ID of a failed organization export or check, with the reason of the check. It SHALL state the result of the logout and of the profile removal, and the profile path when the removal failed. When the status names no server address, it SHALL name the address the run was given.

#### Scenario: Profile not removed
- **WHEN** the profile directory cannot be removed
- **THEN** the report names its path

#### Scenario: Status without server address
- **WHEN** the status reports no server address
- **THEN** the report names the server address the run was given

#### Scenario: Organization check failed
- **WHEN** the run ends because the account is not a member of a chosen organization
- **THEN** the report names the phase, the organization ID and that the account is not a member

#### Scenario: Organization export failed
- **WHEN** the run ends because the plaintext export of a chosen organization failed
- **THEN** the report names the phase, the operation, its class and the organization ID

#### Scenario: Logout without a login
- **WHEN** the logout counts as not needed because `bw` reported no login
- **THEN** the report line of the logout states that it was not needed because `bw` reported no login, with its duration
- **AND** the report line does not state that the logout failed
- **AND** it differs from the line of a run that started no login

### Requirement: Organizations are chosen by flag
Without the account flag, the backup command SHALL accept the organization flag any number of times, each naming one organization ID to back up. With the account flag, the chosen organizations SHALL be those of the list of the account. An ID that does not have the UUID form, or an ID given twice, SHALL be a usage error, reported before any `bw` process starts. A run without a chosen organization SHALL back up the personal vault only.

#### Scenario: Two organizations
- **WHEN** the backup command runs with the organization flag twice and two different IDs of UUID form
- **THEN** both organizations are chosen in the order given

#### Scenario: Organization ID not a UUID
- **WHEN** the organization flag is given the value `../x`
- **THEN** the command exits with the usage status
- **AND** no `bw` process was started and no profile was created

#### Scenario: Same organization twice
- **WHEN** the organization flag is given the same ID twice
- **THEN** the command exits with the usage status before any `bw` process starts

#### Scenario: No organization flag
- **WHEN** the backup command runs without the organization flag and without a list of organizations from a configuration file
- **THEN** no organization is chosen
- **AND** the organization list is not read
