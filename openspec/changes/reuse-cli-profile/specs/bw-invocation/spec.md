# Spec Delta

## MODIFIED Requirements

### Requirement: Server address is checked before use
The server address SHALL be an HTTPS URL with a host and without user information, and SHALL NOT normalize to `https://bitwarden.com`, which `bw` stores as no address. Any other address SHALL be refused before any process is started.

#### Scenario: Address without HTTPS
- **WHEN** a server address with the scheme `http` is configured
- **THEN** the address is refused
- **AND** no `bw` process is started

#### Scenario: HTTPS address
- **WHEN** an HTTPS address is configured in a profile without login
- **THEN** `bw` is given this address
- **AND** the status afterwards reports it as the server

#### Scenario: Address that bw stores as no address
- **WHEN** the server address `https://bitwarden.com/` is configured
- **THEN** the address is refused
- **AND** no `bw` process is started

### Requirement: Every process uses the run's data directory
Every `bw` process, including the version query, SHALL be started with the CLI data directory of the run. Before a login is started, the invocation SHALL confirm that `bw` uses this directory, and SHALL stop with an error when it does not. For a kept profile, the confirmation SHALL also require that the status query reports the server address of the run, compared in normalized form. A status without a server address SHALL fail with the class output.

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

#### Scenario: Kept profile reports no server
- **WHEN** the profile was kept from an earlier run that ended before the server was set, and the status query reports no server address
- **THEN** the status query fails with the class output
- **AND** no error with the class profile not used is reported
- **AND** no login is started with this profile

#### Scenario: Kept profile reports the server in another form
- **WHEN** the profile was kept from an earlier run and the status query reports the server address of the run with a trailing slash
- **THEN** the confirmation passes
