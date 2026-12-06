## MODIFIED Requirements

### Requirement: Logout after every login attempt
Once the login was started, teardown SHALL call the logout, also when the login failed, because `bw` can be logged in although its session key was refused. A logout whose failure has the class not logged in SHALL count as not needed, because `bw` reported that no account was logged in. Teardown SHALL remove the profile on every path of the run, including failures, a failed verdict and interrupts.

#### Scenario: Login refused
- **WHEN** the login ends with an output that is not a session key
- **THEN** the logout is called
- **AND** the profile directory no longer exists
- **AND** the run ends with the status for no generation

#### Scenario: Login refused by the server
- **WHEN** the login exits with code 1, the logout exits with code 1 and the status afterwards reports unauthenticated
- **THEN** the logout is called once
- **AND** the logout counts as not needed because `bw` reported no login
- **AND** the profile directory no longer exists
- **AND** the run ends with the status for no generation

#### Scenario: bw logged itself out during the run
- **WHEN** the login succeeded, a later command fails, `bw` is no longer logged in, the logout exits with code 1 and the status afterwards reports unauthenticated
- **THEN** the logout counts as not needed because `bw` reported no login
- **AND** the profile directory no longer exists

#### Scenario: Logout refused while bw stays logged in
- **WHEN** the logout exits with code 1 and the status afterwards reports locked
- **THEN** the logout counts as failed with the class locked
- **AND** the profile directory no longer exists

#### Scenario: Failure before the login
- **WHEN** the version query fails
- **THEN** no login and no logout are started
- **AND** the profile directory no longer exists

### Requirement: Report shows how the run ended
The report SHALL name the published generation by its path, or state that none was published. It SHALL name a failure that ended the run by phase, `bw` operation, class, the IDs of a failed download, and the organization ID of a failed organization export or check, with the reason of the check. It SHALL state the result of the logout and of the profile removal, and the profile path when the removal failed. When the status names no server address, it SHALL name the address the run was given.

#### Scenario: Profile not removed
- **WHEN** the profile directory cannot be removed
- **THEN** the report names its path

#### Scenario: Status without server address
- **WHEN** the status reports no server address
- **THEN** the report names the server address from the flags

#### Scenario: Organization check failed
- **WHEN** the run ends because the account is not a member of a chosen organization
- **THEN** the report names the phase, the organization ID and that the account is not a member

#### Scenario: Organization export failed
- **WHEN** the run ends because the plaintext export of a chosen organization failed
- **THEN** the report names the phase, the operation, its class and the organization ID

#### Scenario: Logout without a login
- **WHEN** the logout counts as not needed because `bw` reported no login
- **THEN** the report line of the logout states that it was not needed because `bw` reported no login, with its duration
- **AND** the report line does not state that the logout failed
- **AND** it differs from the line of a run that started no login

### Requirement: Exit status of a backup
The exit status SHALL be 0 for a published generation with a verified capture and a complete teardown, 3 for a published generation with an unverified capture and a complete teardown, and 4 for a published generation whose logout was not successful or whose profile was not removed. A logout that counts as not needed SHALL count as successful. It SHALL be 1 when no generation is published, and 2 for a usage error.

#### Scenario: Verified backup
- **WHEN** the capture is verified, the generation is published, the logout succeeds and the profile is removed
- **THEN** the exit status is 0

#### Scenario: Verified backup, bw reported no login at the logout
- **WHEN** the capture is verified, the generation is published, the logout counts as not needed because `bw` reported no login, and the profile is removed
- **THEN** the exit status is 0

#### Scenario: Unverified backup
- **WHEN** the capture is unverified and the generation is published with the unverified marker
- **THEN** the exit status is 3

#### Scenario: Published generation, logout failed
- **WHEN** the generation is published and the logout fails
- **THEN** the exit status is 4
- **AND** the report names the published generation

#### Scenario: Failed verdict
- **WHEN** the verification result is failed
- **THEN** the exit status is 1

#### Scenario: No generation and profile not removed
- **WHEN** the snapshot fails and the profile cannot be removed
- **THEN** the exit status is 1
