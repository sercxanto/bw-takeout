## ADDED Requirements

### Requirement: Hybrid identities open an archive
The verify command SHALL accept an identity file whose lines are native X25519 identities or hybrid post-quantum identities, in any mix, and SHALL open an archive with the one identity that matches a recipient of the archive. A line that is neither an identity nor skipped SHALL be refused with its line number and never its content.

#### Scenario: Archive written to a hybrid recipient
- **WHEN** a generation encrypted to a hybrid post-quantum recipient is verified with an identity file that holds its hybrid identity
- **THEN** the verification succeeds

#### Scenario: Mixed identity file
- **WHEN** a generation encrypted to a hybrid post-quantum recipient is verified with an identity file that holds a native X25519 identity on line 1 and the matching hybrid identity on line 2
- **THEN** the verification succeeds

#### Scenario: Line that is no identity
- **WHEN** the second line of the identity file is neither an identity, an empty line nor a comment
- **THEN** the verification fails, names line 2 and does not print the line
