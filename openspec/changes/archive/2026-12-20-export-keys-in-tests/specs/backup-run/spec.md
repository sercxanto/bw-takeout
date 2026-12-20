# Spec Delta

## MODIFIED Requirements

### Requirement: Report holds no vault content and no bw text
The report SHALL NOT contain item names, user names, passwords, notes, field values, key material, attachment file names, organization names, the session key or text that `bw` wrote. Characters that are not printable SHALL be replaced in every value it prints. The prompts of `bw` during the login reach the terminal directly and are not part of the report.

#### Scenario: Sentinels in the vault and in bw output
- **WHEN** the vault holds sentinel values in names, notes, passwords and file names, and every `bw` command other than the login writes a sentinel to standard error
- **THEN** no sentinel appears in the report on standard output or in the messages of the run on standard error

#### Scenario: Sentinel in an organization name
- **WHEN** a chosen organization has a sentinel value as its name and the run publishes a generation
- **THEN** no sentinel appears in the report on standard output or in the messages of the run on standard error

#### Scenario: Control characters in the account address
- **WHEN** the status reports an account address with a terminal escape sequence
- **THEN** the report prints it with the control characters replaced

#### Scenario: Key path of an unknown export key
- **WHEN** an item of the plaintext export carries a key that this project does not know, with a sentinel as its name and another as its value
- **THEN** no sentinel appears in the report on standard output or in the messages of the run on standard error
- **AND** the report holds no warning about the key, and the verdict is the one the other checks set
