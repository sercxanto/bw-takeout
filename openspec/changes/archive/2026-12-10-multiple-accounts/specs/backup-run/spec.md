# Spec Delta

## ADDED Requirements

### Requirement: Two backup commands
The backup command SHALL take its inputs from the configuration file only, and the standalone backup command from its flags only. An input flag given to the backup command, including the email and the organization flag, SHALL be a usage error that names the flag and the standalone backup command. The former account flag SHALL be a usage error that shows the account name as an argument. An argument or the configuration flag given to the standalone backup command SHALL be a usage error.

#### Scenario: Input flag given to the backup command
- **WHEN** the backup command runs with the server flag
- **THEN** it exits with the usage status
- **AND** the message names the server flag and the standalone backup command
- **AND** no `bw` process was started and no profile was created

#### Scenario: Former account flag
- **WHEN** the backup command runs with `--account home`
- **THEN** it exits with the usage status
- **AND** the message shows `bw-takeout backup home`

#### Scenario: Account name given to the standalone command
- **WHEN** the standalone backup command runs with the server, target and recipients flags and the argument `home`
- **THEN** it exits with the usage status
- **AND** the message names the backup command for accounts of the configuration file

#### Scenario: Configuration flag given to the standalone command
- **WHEN** the standalone backup command runs with the server, target and recipients flags and the configuration flag
- **THEN** it exits with the usage status before any `bw` process starts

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
- **AND** the message says that flags come before the account names

### Requirement: Every account is checked before the first bw process
Before the first `bw` process of a call, the backup command SHALL run the checks of "Inputs are checked before the first bw process" for every account of the call. An account that fails a check SHALL be skipped: its run SHALL start no `bw` process and SHALL create, lock or change no profile. The report SHALL name each skipped account with its failed check before the first login of the call. The other accounts SHALL be backed up.

#### Scenario: Target of one account missing
- **WHEN** the backup command backs up three accounts and the target of the second does not exist
- **THEN** the report names the second account and its target before the first login starts
- **AND** no `bw` process was started for the second account
- **AND** the first and the third account are backed up

#### Scenario: Every account fails its checks
- **WHEN** the backup command backs up two accounts and neither target exists
- **THEN** no `bw` process was started and no profile was created
- **AND** the exit status is the status for no generation

#### Scenario: Target removed after the first checks
- **WHEN** the target of the second of two accounts exists when the call starts and is removed while the first account is backed up
- **THEN** the run of the second account fails its checks before its first `bw` process

### Requirement: Accounts are backed up one after the other
The backup command SHALL start the run of an account only after the run of the account before it has torn down. A run that ends without a generation for any reason other than an interrupt, a login that `bw` ended by a signal, or a login that `bw` ended with exit code 0 and without a session key SHALL NOT keep the next account from being backed up.

#### Scenario: Login of the first account declined
- **WHEN** the first login of the first of two accounts exits with code 1 and the answer to the question is no
- **THEN** the run of the first account tears down
- **AND** the run of the second account starts its login

#### Scenario: Failed verdict of the first account
- **WHEN** the capture of the first of two accounts is judged failed
- **THEN** the second account is backed up

#### Scenario: Two accounts on one server
- **WHEN** the backup command backs up two accounts of the same server and the logout of the first succeeds
- **THEN** the setup lines of the second account state that the profile is reused

### Requirement: An interrupt ends the remaining accounts
An interrupt SHALL end the run of the current account as "Interrupts end the run and keep teardown" requires, and the backup command SHALL start no later account, also when the interrupt arrives between two runs. A login that `bw` ended by a signal, or with exit code 0 and without a session key, SHALL end the call in the same way after the teardown of that account, and the interrupt SHALL be reported on standard error.

#### Scenario: Interrupt during the first of two accounts
- **WHEN** an interrupt arrives during the snapshot of the first of two accounts
- **THEN** the run of the first account tears down
- **AND** no `bw` process was started for the second account
- **AND** the exit status is the status for no generation

#### Scenario: Interrupt at the question after a refused login
- **WHEN** the first login of the first of two accounts exits with code 1 and an interrupt arrives while the question waits
- **THEN** no `bw` process was started for the second account

#### Scenario: Ctrl-C at a prompt of bw
- **WHEN** an interrupt signal ends `bw` during the first login of the first of two accounts, so that it has no exit code
- **THEN** the question is not asked
- **AND** the run of the first account tears down
- **AND** no `bw` process was started for the second account
- **AND** the summary names the second account as not started

#### Scenario: Login without a session key
- **WHEN** the first login of the first of two accounts exits with code 0 without a session key
- **THEN** the question is not asked
- **AND** no `bw` process was started for the second account

### Requirement: A header names each account before its login
Before the setup lines of each account it backs up, the backup command SHALL print a header with the position of the account in the call, the number of accounts of the call, the account name, its login address and its server. The header SHALL be part of the report and SHALL also be written to standard error when standard output is not a terminal. The standalone backup command SHALL print no header.

#### Scenario: Second of three accounts
- **WHEN** the backup command backs up three accounts and the second is `club` with the address `alice@club.example.org` on `https://vault.bitwarden.com`
- **THEN** before the login of `club` the report holds `Account 2 of 3: club, alice@club.example.org on https://vault.bitwarden.com`

#### Scenario: Report redirected to a file
- **WHEN** standard output of the backup command is a file
- **THEN** each header is written to standard error before the login of its account

#### Scenario: Standalone command
- **WHEN** the standalone backup command runs
- **THEN** neither the report nor standard error holds a header

### Requirement: A summary closes a call over several accounts
After the last run of a call over more than one account, the report SHALL show a summary with one line per account of the call in its order: the account name and its result, which is verified or unverified with the generation, with a note when the logout or the profile removal failed, failed with the failure that ended its run, skipped with its failed check, or not started. A call over one account SHALL show no summary.

#### Scenario: Mixed results
- **WHEN** of three accounts the first is verified, the second is skipped because its target is missing and the third is unverified
- **THEN** the summary names the first as verified and the third as unverified, each with its generation, and the second as skipped with its target

#### Scenario: Account not started after an interrupt
- **WHEN** an interrupt ends the first of two accounts
- **THEN** the summary names the first as failed because it was interrupted and the second as not started

#### Scenario: One account
- **WHEN** the backup command backs up one account
- **THEN** the report shows no summary

### Requirement: Exit status of a call over several accounts
The run of each account SHALL have the status that "Exit status of a backup" defines. The exit status of the backup command SHALL be the highest ranked status of its runs, ranked 1 before 4 before 3 before 0. A skipped account and an account not started SHALL count as 1. A usage error SHALL give 2 and SHALL start no run.

#### Scenario: Verified and unverified
- **WHEN** one account is verified and another unverified, each with a complete teardown
- **THEN** the exit status is 3

#### Scenario: Verified and failed
- **WHEN** one account is verified and another has no generation
- **THEN** the exit status is 1

#### Scenario: Unverified and a failed logout
- **WHEN** one account is unverified with a complete teardown and another is verified with a failed logout
- **THEN** the exit status is 4

#### Scenario: Every account verified
- **WHEN** every account is verified with a complete teardown
- **THEN** the exit status is 0

## MODIFIED Requirements

### Requirement: Backup inputs are flags
The standalone backup command SHALL require a server address, a target directory and a recipients file, and SHALL accept an optional `bw` executable path and an optional certificate authority file. A missing required flag, an unknown flag, an argument, a server address that is not an HTTPS URL with a host and without user information, or a server address that normalizes to `https://bitwarden.com` SHALL be a usage error, reported before any `bw` process starts.

#### Scenario: Server flag missing
- **WHEN** the standalone backup command runs without a server address
- **THEN** it exits with the usage status
- **AND** no `bw` process was started and no profile was created

#### Scenario: Server address not HTTPS
- **WHEN** the server address is `http://vault.example.org`
- **THEN** it exits with the usage status before any `bw` process starts

#### Scenario: Address of the Cloud without a host
- **WHEN** the server address is `https://bitwarden.com`
- **THEN** it exits with the usage status before any `bw` process starts
- **AND** the usage text names `https://vault.bitwarden.com`

### Requirement: Organizations are chosen by flag
The standalone backup command SHALL accept the organization flag any number of times, each naming one organization ID to back up. The run of an account of the configuration file SHALL choose the organizations of the list of the account. An ID that does not have the UUID form, or an ID given twice, SHALL be a usage error, reported before any `bw` process starts. A run without a chosen organization SHALL back up the personal vault only.

#### Scenario: Two organizations
- **WHEN** the standalone backup command runs with the organization flag twice and two different IDs of UUID form
- **THEN** both organizations are chosen in the order given

#### Scenario: Organization ID not a UUID
- **WHEN** the organization flag is given the value `../x`
- **THEN** the command exits with the usage status
- **AND** no `bw` process was started and no profile was created

#### Scenario: Same organization twice
- **WHEN** the organization flag is given the same ID twice
- **THEN** the command exits with the usage status before any `bw` process starts

#### Scenario: No organization flag
- **WHEN** the standalone backup command runs without the organization flag
- **THEN** no organization is chosen
- **AND** the organization list is not read

#### Scenario: Account without organizations
- **WHEN** the backup command backs up an account whose section has no list of organizations
- **THEN** no organization is chosen for its run
- **AND** the organization list is not read

### Requirement: The email flag names the login address
The standalone backup command SHALL accept an optional email flag. An address from this flag or from the file SHALL be a usage error, reported before any `bw` process starts, unless it contains an `@` that is neither its first nor its last character, does not start with `-`, holds no white space and no control character, and is at most 256 bytes long.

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
- **WHEN** the standalone backup command runs with the server, target and recipients flags and without the email flag
- **THEN** the run passes no address to the login, and `bw` prompts for it
- **AND** the account is not checked after the sync

## REMOVED Requirements

### Requirement: The account flag replaces the input flags
**Reason**: The flag-only way and the configuration file are now two commands, and the backup command takes account names as arguments, any number of them, instead of one account flag.
**Migration**: `bw-takeout backup --account home` becomes `bw-takeout backup home`. A backup with the server, target and recipients flags becomes `bw-takeout backup-standalone` with the same flags. See "Two backup commands" and "Accounts of a call are named as arguments".
