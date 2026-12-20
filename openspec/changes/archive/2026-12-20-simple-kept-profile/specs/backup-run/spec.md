# Spec Delta

## MODIFIED Requirements

### Requirement: Report names the state of the profile
Before the login, the report SHALL name the profile path and state whether the profile is new, reused or replaced, and for a replaced profile that the kept profile could not be used and that the server will list a new device. At the end, it SHALL state whether the profile was kept or removed.

#### Scenario: Reused profile
- **WHEN** a run uses the kept, logged-out profile of its server
- **THEN** the setup lines name the profile path and state that it is reused

#### Scenario: New profile
- **WHEN** a run creates the profile of its server
- **THEN** the setup lines name the profile path and state that it is new

#### Scenario: Replaced profile
- **WHEN** a run replaces the kept profile because its status query reported locked
- **THEN** the setup lines state `replaced, the kept profile could not be used, the server will list a new device`

#### Scenario: Profile kept
- **WHEN** the logout succeeds
- **THEN** the last lines of the report state that the profile was kept

#### Scenario: Profile removed
- **WHEN** the logout fails and the profile is removed
- **THEN** the last lines of the report state that the profile was removed

## REMOVED Requirements

### Requirement: A profile left logged in is logged out before the login
**Reason**: Decision B4 of the consolidation. A kept profile that is not unauthenticated is replaced like any other kept profile that cannot be used ("A kept profile that cannot be used is replaced" in `bw-profile`). `bw logout` clears local state only and calls no server endpoint, so removing the directory has the same effect on the tokens.
**Migration**: None. After a killed run, the next run replaces the profile, and the server lists one new device; the report says so.

### Requirement: A core file left by bw ends the run
**Reason**: Decision B7 of the consolidation. A core file is one case of a file that `bw` leaves in its working directory. The stray file check after every command ("Output stays in memory" in `bw-invocation`) and teardown ("Teardown keeps a logged-out profile" in `bw-profile`) cover it; its scenario moves to `bw-invocation`.
**Migration**: None. The behavior does not change.
