# Spec Delta

## MODIFIED Requirements

### Requirement: Report shows the setup and the leftovers
Before the login, the report SHALL name the `bw` executable with its version and SHA-256, the server, the target, the number of recipients and the ID of each chosen organization. When the run uses a configuration file, the report SHALL also name the path of the file and the name of the account. It SHALL list leftover partial generations in the target, each with its path and age, and SHALL NOT modify or remove them.

#### Scenario: Leftovers present
- **WHEN** the target holds a partial generation
- **THEN** the report lists it with its path and age
- **AND** it is unchanged after the run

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

### Requirement: Accounts of a call are named as arguments
The backup command SHALL accept any number of account names as arguments after its flags and SHALL back up the named accounts in the order given, each in a run of its own. A name given twice SHALL be a usage error, reported before any `bw` process starts. The standalone backup command SHALL back up exactly one account in one run.

#### Scenario: Two names
- **WHEN** the backup command runs with the arguments `club` and `home`
- **THEN** the run of `club` comes first and the run of `home` second

#### Scenario: Name given twice
- **WHEN** the backup command runs with the arguments `home` and `home`
- **THEN** it exits with the usage status and names the account
- **AND** no `bw` process was started and no profile was created

#### Scenario: Flag after a name
- **WHEN** the backup command runs with the argument `home` followed by the configuration flag
- **THEN** it exits with the usage status
- **AND** no `bw` process was started and no profile was created

## ADDED Requirements

### Requirement: Backup commands take their inputs from one source
The backup command SHALL take its inputs from the configuration file only, and the standalone backup command from its flags only. An input flag given to the backup command, including the email and the organization flag, SHALL be a usage error that names the flag and the standalone backup command. An argument or the configuration flag given to the standalone backup command SHALL be a usage error.

#### Scenario: Input flag given to the backup command
- **WHEN** the backup command runs with the server flag
- **THEN** it exits with the usage status
- **AND** the message names the server flag and the standalone backup command
- **AND** no `bw` process was started and no profile was created

#### Scenario: Account name given to the standalone command
- **WHEN** the standalone backup command runs with the server, target and recipients flags and the argument `home`
- **THEN** it exits with the usage status
- **AND** the message names the backup command for accounts of the configuration file

#### Scenario: Configuration flag given to the standalone command
- **WHEN** the standalone backup command runs with the server, target and recipients flags and the configuration flag
- **THEN** it exits with the usage status before any `bw` process starts

## REMOVED Requirements

### Requirement: Two backup commands
**Reason**: The requirement named the former account flag, which no release had. It continues as "Backup commands take their inputs from one source" without that sentence and its scenario.
**Migration**: None. `--account` is an unknown flag of the backup command, like any other flag the command does not define.
