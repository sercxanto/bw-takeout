# Spec Delta

## MODIFIED Requirements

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
