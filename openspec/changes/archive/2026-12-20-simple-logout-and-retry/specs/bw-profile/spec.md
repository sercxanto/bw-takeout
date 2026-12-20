# Spec Delta

## MODIFIED Requirements

### Requirement: Teardown keeps a logged-out profile
Teardown SHALL attempt the logout once a login was started. It SHALL keep the profile directory when `bw` is logged out afterwards and the working directory is empty, and SHALL remove it with everything in it otherwise, also when the logout stopped at its limit or by a second interrupt. A failed logout and a failed removal SHALL each be reported, and a failed removal SHALL name the directory.

#### Scenario: Teardown after a successful run
- **WHEN** teardown runs after a login and the logout succeeds
- **THEN** the logout is attempted
- **AND** the profile directory still exists
- **AND** `bw status` with the profile reports unauthenticated

#### Scenario: Logout fails
- **WHEN** the logout fails during teardown and the status afterwards reports locked
- **THEN** the profile directory no longer exists
- **AND** the failed logout is reported with its reason

#### Scenario: File in the working directory at teardown
- **WHEN** teardown runs after a logout that succeeded and the working directory holds a file
- **THEN** the profile directory, with the file, no longer exists

#### Scenario: Removal fails
- **WHEN** the profile directory must be removed and cannot be
- **THEN** the failure is reported with the path of the directory

#### Scenario: Teardown without login
- **WHEN** teardown runs for a profile in which no login was started
- **THEN** no logout is attempted
- **AND** the profile directory still exists
