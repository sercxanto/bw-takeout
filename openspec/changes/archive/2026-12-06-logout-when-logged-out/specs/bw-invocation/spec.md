## ADDED Requirements

### Requirement: A failed logout is classified by the status
When the logout ends with a non-zero exit code, the invocation SHALL forget the session key and then query the status without it, within the time the caller gave the logout. Unauthenticated SHALL give the class not logged in and locked the class locked. Any other state and a failed status query SHALL give the general class for a failed command, and an end of the caller's time during the query the class cancelled. A logout that fails in any other way SHALL start no status query.

#### Scenario: Logout without a login
- **WHEN** the logout exits with code 1 and the status afterwards reports unauthenticated
- **THEN** the failure has the class not logged in
- **AND** the status query receives no session key

#### Scenario: Logout of an account that stays logged in
- **WHEN** the logout exits with code 1 and the status afterwards reports locked
- **THEN** the failure has the class locked

#### Scenario: Status query after a failed logout fails
- **WHEN** the logout exits with code 1 and the status query that follows fails as well
- **THEN** the failure has the general class for a failed command

#### Scenario: Logout cancelled
- **WHEN** the caller cancels while the logout or the status query after it runs
- **THEN** the failure has the class cancelled
- **AND** a running process is stopped

#### Scenario: Successful logout
- **WHEN** the logout exits with code 0
- **THEN** no status query is started
