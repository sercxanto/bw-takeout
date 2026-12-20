# Spec Delta

## MODIFIED Requirements

### Requirement: Logout after every login attempt
Once the login was started, teardown SHALL call the logout, also when the login failed, because `bw` can be logged in although its session key was refused. `bw` SHALL count as logged out when the logout succeeded, or when a status query without the session key after a failed logout reports unauthenticated. Teardown SHALL keep the profile when `bw` is logged out and SHALL remove it otherwise, on every path of the run.

#### Scenario: Login refused
- **WHEN** the login ends with an output that is not a session key and the logout succeeds
- **THEN** the logout is called
- **AND** the profile directory still exists
- **AND** the run ends with the status for no generation

#### Scenario: Login refused by the server
- **WHEN** the login exits with code 1, the answer to the question is no, the logout exits with code 1 and the status afterwards reports unauthenticated
- **THEN** the logout is called once
- **AND** `bw` counts as logged out and the logout as not needed
- **AND** the profile directory still exists
- **AND** the run ends with the status for no generation

#### Scenario: Login refused twice
- **WHEN** two logins exit with code 1, the first answer is yes, the second is no, and after each logout the status reports unauthenticated
- **THEN** the logout is called twice, once before the second login and once in teardown
- **AND** the profile directory still exists

#### Scenario: bw logged itself out during the run
- **WHEN** the login succeeded, a later command fails, `bw` is no longer logged in, the logout exits with code 1 and the status afterwards reports unauthenticated
- **THEN** `bw` counts as logged out and the logout as not needed
- **AND** the profile directory still exists

#### Scenario: Logout refused while bw stays logged in
- **WHEN** the logout exits with code 1 and the status afterwards reports locked
- **THEN** the logout counts as failed because `bw` is still logged in
- **AND** the profile directory no longer exists

#### Scenario: Status query after a failed logout fails
- **WHEN** the logout exits with code 1 and the status query that follows fails as well
- **THEN** the logout counts as failed because the status query failed
- **AND** the profile directory no longer exists

#### Scenario: Successful logout
- **WHEN** the logout exits with code 0
- **THEN** no status query follows it
- **AND** the profile directory still exists

#### Scenario: Failure before the login
- **WHEN** the version query fails with a new profile
- **THEN** no login and no logout are started
- **AND** the run ends with the status for no generation

### Requirement: Logout is bounded
The logout SHALL end after at most 10 seconds, the status query that follows a failed logout included. A logout that has not ended by then SHALL be stopped and counted as failed because it stopped at the limit. The profile SHALL then be removed as after any other failed logout.

#### Scenario: Logout hangs
- **WHEN** the logout does not end within 10 seconds
- **THEN** it is stopped and reported as failed because it stopped at the limit
- **AND** the profile directory no longer exists

#### Scenario: Status query after the logout hangs
- **WHEN** the logout exits with code 1 and the status query that follows does not end before the 10 seconds are over
- **THEN** the status query is stopped and the logout is reported as failed because it stopped at the limit
- **AND** the profile directory no longer exists

### Requirement: Interrupts end the run and keep teardown
The first interrupt SHALL end the run. A generation that is not committed yet SHALL be aborted, so that nothing of it stays in the target. The run SHALL print a message on standard error that the logout follows within the limit and that another interrupt stops it. It SHALL then tear down. A first interrupt that arrives during teardown SHALL NOT stop the logout.

#### Scenario: Interrupt during the attachments
- **WHEN** an interrupt arrives while an attachment is downloaded and the logout then succeeds
- **THEN** no generation and no partial directory of this run are in the target
- **AND** `Interrupted. Logging out, at most 10 s. Press Ctrl-C again to stop the logout.` is printed on standard error
- **AND** the logout is called and the profile directory still exists
- **AND** the run ends with the status for no generation

#### Scenario: Interrupt before the target is touched
- **WHEN** an interrupt arrives during the snapshot
- **THEN** the target holds exactly the entries it held before the run

#### Scenario: First interrupt during the logout
- **WHEN** the first interrupt arrives while the logout of teardown runs and the logout then succeeds
- **THEN** the logout is not stopped
- **AND** the profile directory still exists
- **AND** the report states that the run was interrupted

### Requirement: An interrupt during teardown ends the logout
The second interrupt SHALL stop the logout, and the status query that follows it, as the limit does, and SHALL count the logout as failed because the second interrupt stopped it. Removing the profile SHALL NOT be interrupted. A second interrupt that arrives before the logout starts SHALL make the logout end without starting a `bw` process. The run SHALL print a message on standard error that the logout stops.

#### Scenario: Second interrupt during the logout
- **WHEN** a second interrupt arrives while the logout runs
- **THEN** the logout is stopped
- **AND** `Interrupted again. Stopping the logout.` is printed on standard error
- **AND** the profile directory no longer exists
- **AND** the report states that the logout failed because the second interrupt stopped it

#### Scenario: Second interrupt before the logout
- **WHEN** two interrupts arrive during the snapshot
- **THEN** no logout process is started
- **AND** the profile directory no longer exists

### Requirement: Report shows how the run ended
The report SHALL name the published generation by its path, or state that none was published. It SHALL name a failure that ended the run by phase, `bw` operation, class, the IDs of a failed download, and the organization ID of a failed organization export or check, with the reason of the check. It SHALL state the result of the logout and of the profile removal, and the profile path when the removal failed. When the status names no server address, it SHALL name the address the run was given.

#### Scenario: Profile not removed
- **WHEN** the profile directory cannot be removed
- **THEN** the report names its path

#### Scenario: Status without server address
- **WHEN** the status reports no server address
- **THEN** the report names the server address the run was given

#### Scenario: Organization check failed
- **WHEN** the run ends because the account is not a member of a chosen organization
- **THEN** the report names the phase, the organization ID and that the account is not a member

#### Scenario: Organization export failed
- **WHEN** the run ends because the plaintext export of a chosen organization failed
- **THEN** the report names the phase, the operation, its class and the organization ID

#### Scenario: Logout without a login
- **WHEN** the logout exits with code 1 and the status afterwards reports unauthenticated
- **THEN** the report line of the logout is `Logout:      not needed` followed by its duration
- **AND** the report line does not state that the logout failed

#### Scenario: Logout lines
- **WHEN** the logout succeeded, no login was started, or the logout failed because `bw` is still logged in, because the status query failed, because it stopped at the limit or because the second interrupt stopped it
- **THEN** the report line of the logout is `ok` with its duration, `not needed`, or `failed (bw is still logged in)`, `failed (the status query failed)`, `failed (stopped at the limit)` or `failed (stopped by the second interrupt)`, each failed line with its duration

### Requirement: Exit status of a backup
The exit status SHALL be 0 for a published generation with a verified capture, 3 for a published generation with an unverified capture, and 4 for a published generation whose profile had to be removed and could not be. A failed logout whose profile was removed SHALL NOT change the exit status. It SHALL be 1 when no generation is published, and 2 for a usage error.

#### Scenario: Verified backup
- **WHEN** the capture is verified, the generation is published, the logout succeeds and the profile is kept
- **THEN** the exit status is 0

#### Scenario: Verified backup, bw reported no login at the logout
- **WHEN** the capture is verified, the generation is published, the logout exits with code 1, the status afterwards reports unauthenticated, and the profile is kept
- **THEN** the exit status is 0

#### Scenario: Unverified backup
- **WHEN** the capture is unverified and the generation is published with the unverified marker
- **THEN** the exit status is 3

#### Scenario: Published generation, logout failed
- **WHEN** the capture is verified, the generation is published, the logout fails and the profile is removed
- **THEN** the exit status is 0
- **AND** the report names the published generation and the failed logout
- **AND** the profile directory no longer exists

#### Scenario: Published generation, profile not removed
- **WHEN** the generation is published, the logout fails and the profile cannot be removed
- **THEN** the exit status is 4
- **AND** the report names the published generation and the path of the profile

#### Scenario: Failed verdict
- **WHEN** the verification result is failed
- **THEN** the exit status is 1

#### Scenario: No generation and profile not removed
- **WHEN** the snapshot fails, the logout fails and the profile cannot be removed
- **THEN** the exit status is 1

### Requirement: A refused login can be tried again
When a login fails with the class exit and an exit code of `bw`, and fewer than three attempts were made, the run SHALL ask on standard error whether to try again and read the answer from the terminal. On yes it SHALL log out within the logout limit and, if `bw` is logged out afterwards as "Logout after every login attempt" decides, log in again with the same profile. A run SHALL make at most three attempts. Any other login failure SHALL end the run without the question.

#### Scenario: Login at the second attempt
- **WHEN** the first login exits with code 1, the answer is yes, the logout exits with code 1 while the status reports unauthenticated, and the second login succeeds
- **THEN** the run goes on with the snapshot as after a first successful login
- **AND** both logins used the same profile directory
- **AND** a verified capture ends with exit status 0 and the profile kept

#### Scenario: Three refused logins
- **WHEN** three logins exit with code 1 and both answers are yes
- **THEN** the question is asked twice
- **AND** no fourth login is started
- **AND** the run ends with the status for no generation

#### Scenario: Interrupt at a prompt of bw
- **WHEN** an interrupt signal ends `bw` during the login, so that it has no exit code
- **THEN** the question is not asked
- **AND** the run ends with the status for no generation

#### Scenario: No session key
- **WHEN** the login exits with code 0 without a session key
- **THEN** the question is not asked
- **AND** the run ends with the status for no generation

#### Scenario: Logout before the next attempt fails
- **WHEN** the first login exits with code 1, the answer is yes, and every logout exits with code 1 while the status reports locked
- **THEN** no further login is started
- **AND** teardown calls the logout
- **AND** the run ends with the status for no generation
- **AND** the profile directory no longer exists

### Requirement: Answers that end the login
An answer of no, or the end of input, SHALL end the run with no generation and the failure of the last login attempt. The end of input SHALL count as no at once. An answer that is neither yes nor no SHALL repeat the question without starting a login. An empty answer SHALL count as yes. An interrupt while the question waits SHALL end the run as interrupted. Each of these SHALL tear down as any other run that ends after a login attempt.

#### Scenario: Answer no
- **WHEN** the first login exits with code 1 and the answer is `n`
- **THEN** no further login is started
- **AND** the logout is called once
- **AND** the run ends with the status for no generation

#### Scenario: End of input at the question
- **WHEN** the first login exits with code 1 and standard input ends before an answer
- **THEN** no further login is started
- **AND** the run ends with the status for no generation

#### Scenario: Unknown answer
- **WHEN** the first login exits with code 1, the first answer is `x` and the second is empty
- **THEN** the question is asked again after `x`
- **AND** a second login is started after the empty answer

#### Scenario: Interrupt at the question
- **WHEN** the first login exits with code 1 and an interrupt arrives while the question waits
- **THEN** no further login is started
- **AND** the report states that the run was interrupted
- **AND** the logout is called and the run ends with the status for no generation

### Requirement: Accounts are backed up one after the other
The backup command SHALL start the run of an account only after the run of the account before it has torn down. A run that ends without a generation SHALL NOT keep the next account from being backed up, unless it was interrupted or its login failed in a way other than a refusal by `bw` with an exit code.

#### Scenario: Login of the first account declined
- **WHEN** the first login of the first of two accounts exits with code 1 and the answer to the question is no
- **THEN** the run of the first account tears down
- **AND** the run of the second account starts its login

#### Scenario: Three refused logins of the first account
- **WHEN** three logins of the first of two accounts exit with code 1 and both answers are yes
- **THEN** the run of the second account starts its login

#### Scenario: Failed verdict of the first account
- **WHEN** the capture of the first of two accounts is judged failed
- **THEN** the second account is backed up

#### Scenario: Two accounts on one server
- **WHEN** the backup command backs up two accounts of the same server and the logout of the first succeeds
- **THEN** the setup lines of the second account state that the profile is reused

### Requirement: An interrupt ends the remaining accounts
An interrupt SHALL end the run of the current account as "Interrupts end the run and keep teardown" requires, and the backup command SHALL start no later account, also when the interrupt arrives between two runs; an interrupt between two runs SHALL be reported on standard error. A login failure other than a refusal by `bw` with an exit code SHALL end the call in the same way after the teardown of that account, without a message of an interrupt.

#### Scenario: Interrupt during the first of two accounts
- **WHEN** an interrupt arrives during the snapshot of the first of two accounts
- **THEN** the run of the first account tears down
- **AND** no `bw` process was started for the second account
- **AND** the exit status is the status for no generation

#### Scenario: Interrupt at the question after a refused login
- **WHEN** the first login of the first of two accounts exits with code 1 and an interrupt arrives while the question waits
- **THEN** no `bw` process was started for the second account

#### Scenario: Ctrl-C at a prompt of bw
- **WHEN** an interrupt signal ends `bw` during the first login of the first of two accounts, so that it has no exit code
- **THEN** the question is not asked
- **AND** the run of the first account tears down
- **AND** no `bw` process was started for the second account
- **AND** the summary names the second account as not started

#### Scenario: Login without a session key
- **WHEN** the first login of the first of two accounts exits with code 0 without a session key
- **THEN** the question is not asked
- **AND** no `bw` process was started for the second account

#### Scenario: Login without a terminal
- **WHEN** the first of two accounts cannot log in because standard input is not a terminal
- **THEN** no `bw` process was started for the second account
- **AND** the summary names the second account as not started
- **AND** standard error holds no message of an interrupt

### Requirement: A summary closes a call over several accounts
After the last run of a call over more than one account, the report SHALL show a summary with one line per account of the call in its order: the account name and its result, which is verified or unverified with the generation, with a note when the profile could not be removed, failed with the failure that ended its run, skipped with its failed check, or not started. A call over one account SHALL show no summary.

#### Scenario: Mixed results
- **WHEN** of three accounts the first is verified, the second is skipped because its target is missing and the third is unverified
- **THEN** the summary names the first as verified and the third as unverified, each with its generation, and the second as skipped with its target

#### Scenario: Account not started after an interrupt
- **WHEN** an interrupt ends the first of two accounts
- **THEN** the summary names the first as failed because it was interrupted and the second as not started

#### Scenario: Verified with a failed logout
- **WHEN** an account is verified, its logout fails and its profile is removed
- **THEN** its summary line names it as verified with its generation and no note

#### Scenario: One account
- **WHEN** the backup command backs up one account
- **THEN** the report shows no summary

### Requirement: Exit status of a call over several accounts
The run of each account SHALL have the status that "Exit status of a backup" defines. The exit status of the backup command SHALL be the highest ranked status of its runs, ranked 1 before 4 before 3 before 0. A skipped account and an account not started SHALL count as 1. A usage error SHALL give 2 and SHALL start no run.

#### Scenario: Verified and unverified
- **WHEN** one account is verified and another unverified, each with its profile kept or removed
- **THEN** the exit status is 3

#### Scenario: Verified and failed
- **WHEN** one account is verified and another has no generation
- **THEN** the exit status is 1

#### Scenario: Unverified and a failed logout
- **WHEN** one account is unverified with its profile kept and another is verified with a failed logout and its profile removed
- **THEN** the exit status is 3

#### Scenario: Unverified and a profile not removed
- **WHEN** one account is unverified with its profile kept and another is verified with a profile that could not be removed
- **THEN** the exit status is 4

#### Scenario: Every account verified
- **WHEN** every account is verified, each with its profile kept or removed
- **THEN** the exit status is 0
