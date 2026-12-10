# Spec Delta

## ADDED Requirements

### Requirement: Without names every account is backed up in the order of the file
When the backup command runs without an account name, it SHALL back up every account of the configuration file in the order in which the account sections appear in the file. A file without an account section SHALL then be a usage error that names the file.

#### Scenario: Two accounts, no name
- **WHEN** the file holds `[account.home]` before `[account.club]` and the backup command runs without an account name
- **THEN** the run of `home` comes first and the run of `club` second

#### Scenario: Order of the file, not of the alphabet
- **WHEN** the file holds `[account.work]` before `[account.club]` and the backup command runs without an account name
- **THEN** the run of `work` comes first

#### Scenario: File without accounts
- **WHEN** the file holds only `[defaults]` and the backup command runs without an account name
- **THEN** it exits with the usage status and names the file
- **AND** no `bw` process was started and no profile was created

## MODIFIED Requirements

### Requirement: The configuration file has a default location
When the backup command runs without the configuration flag, it SHALL read `bw-takeout/config.toml` in the user configuration directory of the platform. With the configuration flag it SHALL read the given file instead; a relative path given there SHALL refer to the working directory. A file that does not exist or cannot be read SHALL be a usage error that names its path and the standalone backup command.

#### Scenario: Default location on Linux
- **WHEN** the backup command runs on Linux and `XDG_CONFIG_HOME` is unset
- **THEN** it reads `~/.config/bw-takeout/config.toml`

#### Scenario: File given by flag
- **WHEN** the backup command runs with the configuration flag naming `/srv/bw/backup.toml`
- **THEN** it reads `/srv/bw/backup.toml` and not the file at the default location

#### Scenario: No file at the default location
- **WHEN** the backup command runs and no file exists at the default location
- **THEN** it exits with the usage status and names the path it looked for and the standalone backup command
- **AND** no `bw` process was started and no profile was created

### Requirement: Accounts are sections with restricted names
Each account SHALL be one section `[account.<name>]`. A name SHALL consist of one to 64 ASCII letters, digits, `-` and `_`, and SHALL be compared with regard to case. An account name given as an argument of the backup command that does not have this form, or that names no section of the file, SHALL be a usage error, reported before any account is checked.

#### Scenario: Chosen account
- **WHEN** the file holds `[account.home]` and `[account.club]` and the backup command runs with the argument `club`
- **THEN** it backs up `club` with the values of `[account.club]` and does not back up `home`

#### Scenario: Unknown account
- **WHEN** the backup command runs with the arguments `home` and `work` and the file holds no section `[account.work]`
- **THEN** the command exits with the usage status and names the account and the file
- **AND** no `bw` process was started, also not for `home`

#### Scenario: Name with a dot
- **WHEN** the file holds the section `[account."home.private"]`
- **THEN** the command exits with the usage status and names the section

### Requirement: Flags keep their meaning without a file
The standalone backup command SHALL NOT read any configuration file, also when one exists at the default location, and SHALL take its inputs from the flags alone, with relative paths referring to the working directory.

#### Scenario: File present, flags given
- **WHEN** a configuration file with `[defaults]` exists at the default location and the standalone backup command runs with the server, target and recipients flags only
- **THEN** the run uses the values of the flags and does not read the file
