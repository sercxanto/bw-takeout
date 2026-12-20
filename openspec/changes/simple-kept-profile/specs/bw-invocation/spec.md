# Spec Delta

## MODIFIED Requirements

### Requirement: Output stays in memory
Standard output of a `bw` process SHALL be held in memory only and SHALL NOT be written to a file by this project. Every process SHALL run in an empty working directory of the run. A file that appears there SHALL make the command fail. Output larger than the configured limit SHALL stop the command.

#### Scenario: Export
- **WHEN** an export runs
- **THEN** the document is returned from memory
- **AND** no file exists in the working directory afterwards

#### Scenario: bw writes a file
- **WHEN** a command leaves a file in the working directory
- **THEN** the command is reported as failed

#### Scenario: bw leaves a core file
- **WHEN** a `bw` command during the snapshot leaves a file named `core` in its working directory
- **THEN** the command fails with the class stray file
- **AND** the run ends with the status for no generation
- **AND** the target holds exactly the entries it held before the run
- **AND** the profile directory, with the file, no longer exists after the run

#### Scenario: Output exceeds the limit
- **WHEN** a command writes more to standard output than the limit allows
- **THEN** the process is stopped
- **AND** the command is reported as failed
