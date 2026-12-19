## MODIFIED Requirements

### Requirement: Recipients come from a file
The recipients file SHALL hold one age recipient per line: a native X25519 recipient (`age1...`) or a hybrid post-quantum recipient (`age1pq1...`), all of one kind. Empty lines and lines starting with `#` SHALL be skipped. A file without any recipient, with a line that is neither a recipient nor skipped, or with both kinds SHALL be refused. The refusal SHALL name the line number or numbers and never the content of a line.

#### Scenario: Two recipients with a comment
- **WHEN** the recipients file holds a comment line, an empty line and two recipients
- **THEN** the archive is encrypted to both recipients

#### Scenario: Hybrid recipients
- **WHEN** the recipients file holds two hybrid post-quantum recipients
- **THEN** the archive is encrypted to both recipients
- **AND** the identity of either recipient alone opens it

#### Scenario: Invalid line
- **WHEN** the third line of the recipients file is not a recipient
- **THEN** the run refuses the file, names line 3 and does not print the line

#### Scenario: Both kinds in one file
- **WHEN** the recipients file holds a native X25519 recipient on line 2 and a hybrid post-quantum recipient on line 4
- **THEN** the run refuses the file, names lines 2 and 4 and prints neither line
- **AND** the run ends with the status for no generation, before any `bw` process is started and before a profile is created, locked or changed

### Requirement: Inputs are checked before the first bw process
Before it starts any `bw` process, the run SHALL check that the target is an existing directory, that the recipients file yields at least one recipient under the rules of "Recipients come from a file", all of one kind, that the `bw` executable exists, given or found on the program search path, and that a given certificate authority file is a readable file. A failed check SHALL end the run with no generation, without starting `bw` and without creating, locking or changing a profile.

#### Scenario: Target missing
- **WHEN** the target directory does not exist
- **THEN** the run ends with the status for no generation
- **AND** no `bw` process was started and no profile was created, locked or changed

#### Scenario: bw not found
- **WHEN** no `bw` path is given and the program search path holds no `bw`
- **THEN** the run ends with the status for no generation before any profile is created, locked or changed
