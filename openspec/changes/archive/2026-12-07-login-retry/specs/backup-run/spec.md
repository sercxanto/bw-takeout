# Spec Delta

## ADDED Requirements

### Requirement: A refused login can be tried again
When a login fails with the class exit and an exit code of `bw`, and fewer than three attempts were made, the run SHALL ask on standard error whether to try again and read the answer from the terminal. On yes it SHALL log out within the logout limit and, if that logout succeeded or counts as not needed, log in again with the same profile. A run SHALL make at most three attempts. Any other login failure SHALL end the run without the question.

#### Scenario: Login at the second attempt
- **WHEN** the first login exits with code 1, the answer is yes, the logout counts as not needed and the second login succeeds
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
An answer of no, or the end of input, SHALL end the run with no generation and the failure of the last login attempt. An answer that is neither yes nor no SHALL repeat the question without starting a login. An empty answer SHALL count as yes. An interrupt while the question waits SHALL end the run as interrupted. Each of these SHALL tear down as any other run that ends after a login attempt.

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

### Requirement: Report names the login attempts
The report SHALL state the number of login attempts of a run that made more than one. It SHALL NOT contain the answers to the question. A run with one login attempt SHALL report the login as before.

#### Scenario: Two attempts
- **WHEN** the run logs in at the second attempt
- **THEN** the report states that the login took two attempts

#### Scenario: Three failed attempts
- **WHEN** three logins exit with code 1
- **THEN** the report states three login attempts
- **AND** names the login failure by phase, operation and class

#### Scenario: One attempt
- **WHEN** the run logs in at the first attempt
- **THEN** the report holds no statement about login attempts

## MODIFIED Requirements

### Requirement: Logout after every login attempt
Once the login was started, teardown SHALL call the logout, also when the login failed, because `bw` can be logged in although its session key was refused. A logout whose failure has the class not logged in SHALL count as not needed, because `bw` reported that no account was logged in. Teardown SHALL keep the profile after a logout that succeeded or counts as not needed, and SHALL remove it after any other logout, on every path of the run, including failures, a failed verdict and interrupts.

#### Scenario: Login refused
- **WHEN** the login ends with an output that is not a session key and the logout succeeds
- **THEN** the logout is called
- **AND** the profile directory still exists
- **AND** the run ends with the status for no generation

#### Scenario: Login refused by the server
- **WHEN** the login exits with code 1, the answer to the question is no, the logout exits with code 1 and the status afterwards reports unauthenticated
- **THEN** the logout is called once
- **AND** the logout counts as not needed because `bw` reported no login
- **AND** the profile directory still exists
- **AND** the run ends with the status for no generation

#### Scenario: Login refused twice
- **WHEN** two logins exit with code 1, the first answer is yes, the second is no, and each logout counts as not needed
- **THEN** the logout is called twice, once before the second login and once in teardown
- **AND** the profile directory still exists

#### Scenario: bw logged itself out during the run
- **WHEN** the login succeeded, a later command fails, `bw` is no longer logged in, the logout exits with code 1 and the status afterwards reports unauthenticated
- **THEN** the logout counts as not needed because `bw` reported no login
- **AND** the profile directory still exists

#### Scenario: Logout refused while bw stays logged in
- **WHEN** the logout exits with code 1 and the status afterwards reports locked
- **THEN** the logout counts as failed with the class locked
- **AND** the profile directory no longer exists

#### Scenario: Failure before the login
- **WHEN** the version query fails with a new profile
- **THEN** no login and no logout are started
- **AND** the run ends with the status for no generation
