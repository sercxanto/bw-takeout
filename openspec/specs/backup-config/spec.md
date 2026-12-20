# backup-config Specification

## Purpose

Lets a user name each backed-up account once in a configuration file, with its server, target, recipients and login address, so that a backup runs by account name and the same file works on systems that are set up alike.

## Requirements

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

### Requirement: The file is TOML and read strictly
The configuration file SHALL be read as TOML. A file that does not parse, a key or section that this specification does not define, a key in a section where it is not allowed, a duplicate key or section and a value of the wrong type SHALL each be a usage error, reported before any `bw` process starts. The message SHALL name the file, the key or section and, where known, the line, and SHALL NOT repeat the value.

#### Scenario: Unknown key
- **WHEN** the section of the chosen account holds the key `tagret`
- **THEN** the command exits with the usage status
- **AND** the message names the file and the key `tagret`

#### Scenario: Duplicate section
- **WHEN** the file holds the section `[account.home]` twice
- **THEN** the command exits with the usage status before any `bw` process starts

#### Scenario: Wrong type
- **WHEN** the key `organizations` of an account holds a string instead of a list
- **THEN** the command exits with the usage status and names the key

#### Scenario: Error in an account that is not chosen
- **WHEN** the section of another account than the chosen one holds an unknown key
- **THEN** the command exits with the usage status

### Requirement: No key gets a second value
A key given a second value in any spelling, and a section that is a list at any point of the file, SHALL be a usage error, reported before any `bw` process starts. Two spellings that TOML forbids MAY be accepted as one section: a section written partly with dotted keys and partly with its header, and an inline table that later dotted keys extend.

#### Scenario: Key twice in two spellings
- **WHEN** the section `[account.home]` holds `email` and a later line `home.email` under `[account]` gives it again
- **THEN** the command exits with the usage status before any `bw` process starts

#### Scenario: Section written as a list
- **WHEN** the file holds `defaults = []` and then `defaults.server`
- **THEN** the command exits with the usage status and names `defaults`

### Requirement: Accounts are sections with restricted names
Each account SHALL be one section `[account.<name>]`. A name SHALL consist of one to 64 ASCII letters, digits, `-` and `_`, SHALL start with a letter or a digit, and SHALL be compared with regard to case. An account name given as an argument of the backup command that does not have this form, or that names no section of the file, SHALL be a usage error, reported before any account is checked.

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

#### Scenario: Name that starts with a hyphen or an underscore
- **WHEN** the file holds the section `[account.-x]` or `[account._x]`
- **THEN** the command exits with the usage status and names the section
- **AND** no `bw` process was started

#### Scenario: Name argument that starts with a hyphen
- **WHEN** the backup command runs with the argument `-x`
- **THEN** it exits with the usage status
- **AND** the message does not repeat the argument
- **AND** no `bw` process was started and no profile was created

### Requirement: An account names its address, server, target and recipients
An account section SHALL accept the keys `email`, `server`, `target`, `recipients-file`, `bw`, `ca` and `organizations`. `email` and `target` SHALL be required in the account section. `server` and `recipients-file` SHALL be required in the account section or in `[defaults]`. Each value SHALL be checked as the corresponding flag is checked, and a value that fails SHALL be a usage error naming the account and the key.

#### Scenario: Complete account
- **WHEN** an account section holds `email`, `server`, `target` and `recipients-file`
- **THEN** the run uses these values as it would use the corresponding flags

#### Scenario: Missing email
- **WHEN** the chosen account section holds no `email`
- **THEN** the command exits with the usage status and names the account and the key `email`

#### Scenario: Server not HTTPS
- **WHEN** the key `server` of the chosen account is `http://vault.example.org`
- **THEN** the command exits with the usage status before any `bw` process starts

#### Scenario: Organization ID given twice
- **WHEN** the list `organizations` of the chosen account holds the same ID twice
- **THEN** the command exits with the usage status before any `bw` process starts

#### Scenario: Organizations in the order of the list
- **WHEN** the list `organizations` of the chosen account holds two different IDs
- **THEN** both organizations are chosen in the order of the list

### Requirement: Defaults complete an account
The section `[defaults]` SHALL accept the keys `server`, `recipients-file`, `bw` and `ca`, and no others. A key missing from the account section SHALL take its value from `[defaults]`. A key present in the account section SHALL replace the value of `[defaults]`. The file MAY have no `[defaults]` section.

#### Scenario: Recipients from the defaults
- **WHEN** `[defaults]` holds `recipients-file` and the chosen account section does not
- **THEN** the run uses the recipients file of `[defaults]`

#### Scenario: Account value replaces the default
- **WHEN** `[defaults]` and the chosen account section both hold `server` with different addresses
- **THEN** the run uses the address of the account section

#### Scenario: Target in the defaults
- **WHEN** `[defaults]` holds the key `target`
- **THEN** the command exits with the usage status and names the key

### Requirement: Paths in the file are portable
The values of `target`, `recipients-file`, `bw` and `ca` SHALL be resolved as follows: `~` alone or followed by a path separator SHALL stand for the home directory; `xdg:documents`, `xdg:downloads` and `xdg:desktop`, alone or followed by a path separator, SHALL stand for that user directory of the platform; any other relative path SHALL refer to the directory of the configuration file. No environment variable SHALL be expanded in a value.

#### Scenario: Home directory
- **WHEN** the target is `~/backup/home` and the home directory is `/home/alice`
- **THEN** the run uses the target `/home/alice/backup/home`

#### Scenario: Relative path
- **WHEN** the configuration file is `/home/alice/.config/bw-takeout/config.toml` and the recipients file is `recipients.txt`
- **THEN** the run uses `/home/alice/.config/bw-takeout/recipients.txt`, whatever the working directory is

#### Scenario: Documents directory
- **WHEN** the target is `xdg:documents/bw/home`
- **THEN** the run uses the directory `bw/home` inside the documents directory of the user

#### Scenario: Environment variable not expanded
- **WHEN** the target is `$HOME/backup`
- **THEN** the run uses the directory `$HOME/backup` inside the directory of the configuration file

#### Scenario: Unsupported prefixes
- **WHEN** a path value is `~bob/backup` or `xdg:music/backup`
- **THEN** the command exits with the usage status and names the account and the key

### Requirement: Flags keep their meaning without a file
The standalone backup command SHALL NOT read any configuration file, also when one exists at the default location, and SHALL take its inputs from the flags alone, with relative paths referring to the working directory.

#### Scenario: File present, flags given
- **WHEN** a configuration file with `[defaults]` exists at the default location and the standalone backup command runs with the server, target and recipients flags only
- **THEN** the run uses the values of the flags and does not read the file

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
