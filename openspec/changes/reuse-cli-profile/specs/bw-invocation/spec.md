# Spec Delta

## MODIFIED Requirements

### Requirement: Every process uses the run's data directory
Every `bw` process, including the version query, SHALL be started with the CLI data directory of the run. Before a login is started, the invocation SHALL confirm that `bw` uses this directory, and SHALL stop with an error when it does not. For a kept profile, the confirmation SHALL also require that the status query reports the server address of the run, compared in normalized form.

#### Scenario: Version query
- **WHEN** the version of `bw` is queried
- **THEN** the process is started with the data directory of the run

#### Scenario: bw uses another data directory
- **WHEN** `bw` runs and leaves the given data directory empty
- **THEN** an error is reported
- **AND** no login is started

#### Scenario: Kept profile reports another server
- **WHEN** the profile was kept from an earlier run and the status query reports a server address other than that of the run
- **THEN** an error with the class profile not used is reported
- **AND** no login is started

#### Scenario: Kept profile reports the server in another form
- **WHEN** the profile was kept from an earlier run and the status query reports the server address of the run with a trailing slash
- **THEN** the confirmation passes
