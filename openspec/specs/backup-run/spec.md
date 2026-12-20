# backup-run Specification

## Purpose

Runs the interactive backup of one or more accounts from the command line, one account after the other: for each account it checks the inputs, logs in at the terminal, collects and verifies a capture, publishes a generation by its verdict, tears down on every path and reports the outcome without vault content. A call over several accounts ends with a summary and one exit status.

## Requirements

### Requirement: Backup inputs are flags
The standalone backup command SHALL require a server address, a target directory and a recipients file, and SHALL accept an optional `bw` executable path and an optional certificate authority file. A missing required flag, an unknown flag, an argument, a server address that is not an HTTPS URL with a host and without user information, or a server address that normalizes to `https://bitwarden.com` SHALL be a usage error, reported before any `bw` process starts.

#### Scenario: Server flag missing
- **WHEN** the standalone backup command runs without a server address
- **THEN** it exits with the usage status
- **AND** no `bw` process was started and no profile was created

#### Scenario: Server address not HTTPS
- **WHEN** the server address is `http://vault.example.org`
- **THEN** it exits with the usage status before any `bw` process starts

#### Scenario: Address of the Cloud without a host
- **WHEN** the server address is `https://bitwarden.com`
- **THEN** it exits with the usage status before any `bw` process starts
- **AND** the usage text names `https://vault.bitwarden.com`

### Requirement: Recipients come from a file
The recipients file SHALL hold one age recipient per line: a native X25519 recipient (`age1...`) or a hybrid post-quantum recipient (`age1pq1...`), all of one kind. Empty lines and lines starting with `#` SHALL be skipped. A file without any recipient, with a line that is neither a recipient nor skipped, or with both kinds SHALL be refused. The refusal SHALL name the line number or numbers and never the content of a line.

#### Scenario: Two recipients with a comment
- **WHEN** the recipients file holds a comment line, an empty line and two recipients
- **THEN** the archive is encrypted to both recipients

#### Scenario: Invalid line
- **WHEN** the third line of the recipients file is not a recipient
- **THEN** the run refuses the file, names line 3 and does not print the line

#### Scenario: Hybrid recipients
- **WHEN** the recipients file holds two hybrid post-quantum recipients
- **THEN** the archive is encrypted to both recipients
- **AND** the identity of either recipient alone opens it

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

### Requirement: The target is untouched until the snapshot is complete
The run SHALL NOT create anything in the target before the forced sync, the freshness check, the check of the chosen organizations, the four documents and the documents of the chosen organizations have succeeded. A run that ends before that point SHALL leave the target as it was.

#### Scenario: Stale snapshot
- **WHEN** the snapshot is not fresh
- **THEN** the run ends with the status for no generation
- **AND** the target holds exactly the entries it held before the run

#### Scenario: Chosen organization without the role
- **WHEN** the account has the role user in a chosen organization
- **THEN** the run ends with the status for no generation
- **AND** the target holds exactly the entries it held before the run

#### Scenario: Organization export fails
- **WHEN** the encrypted export of a chosen organization fails
- **THEN** the run ends with the status for no generation
- **AND** the target holds exactly the entries it held before the run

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

### Requirement: The run decides on interrupts itself
The run SHALL record that it was interrupted and SHALL report an interrupted run as interrupted, whatever class the failure of the last `bw` command has. On Unix, the interrupt, quit, terminate and hangup signals SHALL count as interrupts.

#### Scenario: bw ends on its own after the interrupt
- **WHEN** an interrupt arrives and the running `bw` command ends with a non-zero exit code before the run stops it
- **THEN** the report states that the run was interrupted

#### Scenario: Terminate signal
- **WHEN** the run receives the terminate signal on Unix
- **THEN** it ends the run and tears down as for an interrupt

### Requirement: Plaintext stays in memory
The run SHALL NOT write any document, attachment or other vault content to a file. It SHALL overwrite the captured documents, the four documents and those of the chosen organizations, in memory once the capture is parsed, and on every path that ends the run after the snapshot.

#### Scenario: No temporary files
- **WHEN** a run publishes a generation with attachments while the temporary directory of the process is an empty directory
- **THEN** that directory is still empty after the run

#### Scenario: No temporary files with an organization
- **WHEN** a run with a chosen organization publishes a generation while the temporary directory of the process is an empty directory
- **THEN** that directory is still empty after the run

### Requirement: Report shows the setup and the leftovers
Before the login, the report SHALL name the `bw` executable with its version and SHA-256, the server, the target, the number of recipients and the ID of each chosen organization. When the run uses a configuration file, the report SHALL also name the path of the file and the name of the account. It SHALL list leftover partial generations in the target, each with its path and age, and SHALL NOT modify or remove them.

#### Scenario: Leftovers present
- **WHEN** the target holds a partial generation
- **THEN** the report lists it with its path and age
- **AND** it is unchanged after the run

#### Scenario: Chosen organizations
- **WHEN** the run has two chosen organizations
- **THEN** the setup lines name both organization IDs in the order given

#### Scenario: Run with a configuration file
- **WHEN** the run uses the account `home` of the file `/home/alice/.config/bw-takeout/config.toml`
- **THEN** the setup lines name the path of the file and the account `home`
- **AND** the target and the recipients file are named with their resolved paths

#### Scenario: Run with flags only
- **WHEN** the run takes its inputs from the flags
- **THEN** the setup lines name no configuration file and no account

### Requirement: Report shows progress per attachment
The report SHALL show each attachment download in order with its position and its result. It SHALL name the item ID, the attachment ID and the error class for a failed download only, and SHALL NOT name attachment file names.

#### Scenario: One download fails
- **WHEN** the second of three attachments fails after its last attempt
- **THEN** the report shows three results in order
- **AND** only the second names its item ID, attachment ID and error class

### Requirement: Report shows the verdict in full
The report SHALL show the verdict, the scope statement, the standing limits, every finding and every warning, one per line with severity, reason and IDs. It SHALL do so for every verdict, also when no generation is published.

#### Scenario: Failed verdict
- **WHEN** the verification result is failed with two findings
- **THEN** the report shows the verdict, the scope, the limits and both findings
- **AND** states that no generation was published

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

### Requirement: Report holds no vault content and no bw text
The report SHALL NOT contain item names, user names, passwords, notes, field values, key material, attachment file names, organization names, the session key or text that `bw` wrote. Characters that are not printable SHALL be replaced in every value it prints. The prompts of `bw` during the login reach the terminal directly and are not part of the report.

#### Scenario: Sentinels in the vault and in bw output
- **WHEN** the vault holds sentinel values in names, notes, passwords and file names, and every `bw` command other than the login writes a sentinel to standard error
- **THEN** no sentinel appears in the report on standard output or in the messages of the run on standard error

#### Scenario: Sentinel in an organization name
- **WHEN** a chosen organization has a sentinel value as its name and the run publishes a generation
- **THEN** no sentinel appears in the report on standard output or in the messages of the run on standard error

#### Scenario: Control characters in the account address
- **WHEN** the status reports an account address with a terminal escape sequence
- **THEN** the report prints it with the control characters replaced

#### Scenario: Key path of an unknown export key
- **WHEN** an item of the plaintext export carries a key that this project does not know, with a sentinel as its name and another as its value
- **THEN** no sentinel appears in the report on standard output or in the messages of the run on standard error
- **AND** the report holds no warning about the key, and the verdict is the one the other checks set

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

### Requirement: Core dumps are limited before the first bw process
On Linux and macOS, before it starts any `bw` process and before it creates or locks a profile, the run SHALL set the soft and the hard core file size limit of its process to zero and SHALL confirm both by reading them back. Every `bw` process the run starts SHALL inherit both limits.

#### Scenario: bw inherits the limit
- **WHEN** a run on Linux or macOS starts a `bw` process
- **THEN** that process sees a soft and a hard core file size limit of zero

#### Scenario: Limit set before the first bw process
- **WHEN** a run on Linux or macOS fails a later check, such as a missing target
- **THEN** the soft and the hard core file size limit of the process are zero when the run ends

### Requirement: The run process is not dumpable on Linux
On Linux, before it starts any `bw` process and before it creates or locks a profile, the run SHALL mark its own process as not dumpable and SHALL confirm the mark by reading it back. The mark SHALL NOT be required of the `bw` processes, because starting a program resets it.

#### Scenario: Run process not dumpable
- **WHEN** a run on Linux has passed the checks
- **THEN** its process is marked as not dumpable

### Requirement: A run that cannot limit crash dumps does not start bw
On Linux and macOS, a run whose core file size limit or, on Linux, whose not-dumpable mark cannot be set or does not read back as set SHALL end in the checks phase with no generation, without creating, locking or changing a profile and without starting `bw`. The failure SHALL name which of the two failed and SHALL hold no other detail.

#### Scenario: Core limit cannot be set
- **WHEN** setting the core file size limit fails
- **THEN** the run ends with the status for no generation
- **AND** the report names the checks phase and the core limit
- **AND** no `bw` process was started and no profile was created, locked or changed

#### Scenario: Core limit does not read back as zero
- **WHEN** the core file size limit reads back as a value other than zero after it was set
- **THEN** the run ends with the status for no generation before any profile is created, locked or changed

#### Scenario: Not-dumpable mark cannot be set on Linux
- **WHEN** marking the process as not dumpable fails on Linux
- **THEN** the run ends with the status for no generation
- **AND** the report names the checks phase and the dumpable mark
- **AND** no `bw` process was started and no profile was created, locked or changed

### Requirement: Windows runs state that crash dumps are not limited
On Windows, the run SHALL NOT change any crash dump setting, of its process or of the system, and SHALL continue. The report SHALL state that crash dumps are not limited on this platform.

#### Scenario: Run on Windows
- **WHEN** a run on Windows has passed the checks
- **THEN** the report states that crash dumps are not limited on this platform
- **AND** the run goes on to open or create its profile

### Requirement: Report names the crash dump protection
With the setup lines, the report SHALL name the crash dump protection of the run: on Linux the core limit and the not-dumpable mark, on macOS the core limit, and on Windows that crash dumps are not limited.

#### Scenario: Run on Linux
- **WHEN** a run on Linux has passed the checks
- **THEN** the setup lines state that the core limit is zero and that the process is not dumpable

#### Scenario: Run on macOS
- **WHEN** a run on macOS has passed the checks
- **THEN** the setup lines state that the core limit is zero

### Requirement: Organizations are chosen by flag
The standalone backup command SHALL accept the organization flag any number of times, each naming one organization ID to back up. The run of an account of the configuration file SHALL choose the organizations of the list of the account. An ID that does not have the UUID form, or an ID given twice, SHALL be a usage error, reported before any `bw` process starts. A run without a chosen organization SHALL back up the personal vault only.

#### Scenario: Two organizations
- **WHEN** the standalone backup command runs with the organization flag twice and two different IDs of UUID form
- **THEN** both organizations are chosen in the order given

#### Scenario: Organization ID not a UUID
- **WHEN** the organization flag is given the value `../x`
- **THEN** the command exits with the usage status
- **AND** no `bw` process was started and no profile was created

#### Scenario: Same organization twice
- **WHEN** the organization flag is given the same ID twice
- **THEN** the command exits with the usage status before any `bw` process starts

#### Scenario: No organization flag
- **WHEN** the standalone backup command runs without the organization flag
- **THEN** no organization is chosen
- **AND** the organization list is not read

#### Scenario: Account without organizations
- **WHEN** the backup command backs up an account whose section has no list of organizations
- **THEN** no organization is chosen for its run
- **AND** the organization list is not read

### Requirement: A run against a server in use ends before bw
When another run holds the lock of the profile of the same server, the run SHALL end with no generation before it starts any `bw` process. The report SHALL name the server and state that another run is using its profile.

#### Scenario: Two runs against one server
- **WHEN** a run starts while another run against the same server is running
- **THEN** the second run ends with the status for no generation
- **AND** it started no `bw` process
- **AND** its report names the server and states that another run is using the profile
- **AND** the first run goes on unchanged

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

### Requirement: The email flag names the login address
The standalone backup command SHALL accept an optional email flag. An address from this flag or from the file SHALL be a usage error, reported before any `bw` process starts, unless it contains an `@` that is neither its first nor its last character, does not start with `-`, holds no white space and no control character, and is at most 256 bytes long.

#### Scenario: Address without an at sign
- **WHEN** the email flag is `alice.example.org`
- **THEN** the command exits with the usage status
- **AND** no `bw` process was started and no profile was created

#### Scenario: Address that reads as an option
- **WHEN** the email flag is `--apikey@example.org`
- **THEN** the command exits with the usage status before any `bw` process starts

#### Scenario: Valid address
- **WHEN** the email flag is `alice@example.org`
- **THEN** the run passes the address to the login

#### Scenario: Flags without an email address
- **WHEN** the standalone backup command runs with the server, target and recipients flags and without the email flag
- **THEN** the run passes no address to the login, and `bw` prompts for it
- **AND** the account is not checked after the sync

### Requirement: An address that the Windows shell would read ends the run
On Windows, when the server address or an email address of the run holds `&`, `|`, `<`, `>`, `^`, `"` or `%` and the `bw` executable is not an `.exe` file, the run SHALL end before the first `bw` process, without a generation, and the report SHALL say why.

#### Scenario: Batch file and an address with an ampersand
- **WHEN** the run on Windows uses `bw.cmd` and the address `a&b@example.org`
- **THEN** no `bw` process was started and no profile was created
- **AND** the report names the checks and the characters

#### Scenario: Batch file and a server address with an ampersand
- **WHEN** the run on Windows uses `bw.cmd` and the server address `https://vault.example.org/a&b`
- **THEN** no `bw` process was started and no profile was created
- **AND** the report names the checks and the characters

#### Scenario: Executable file
- **WHEN** the run on Windows uses `bw.exe` and the address `a&b@example.org`
- **THEN** the run passes the address to the login

### Requirement: Report names a failed check of a run with a configuration file
When a run with a configuration file ends in the checks before the first `bw` process, the report SHALL name the path of the file and the name of the account and, when the failed check concerns a file or directory whose path is known, that path.

#### Scenario: Missing target named by the file
- **WHEN** the target of the chosen account is `~/backup` and that directory does not exist
- **THEN** the report names the file, the account and the resolved path of the target

#### Scenario: Missing target given by flag
- **WHEN** the run takes its inputs from the flags and the target does not exist
- **THEN** the report names no configuration file, no account and no path

### Requirement: Report names the certificate authority file of the configuration file
When the run uses a configuration file that sets a certificate authority file, the setup lines SHALL name its resolved path.

#### Scenario: Certificate authority file from the configuration file
- **WHEN** the chosen account or `[defaults]` sets `ca`
- **THEN** the setup lines name the resolved path of that file

### Requirement: Report names a failed account check
When the account check ends the run, the report SHALL name the phase, the expected address and the address the status reported, or that the status reported none.

#### Scenario: Another account logged in
- **WHEN** the run ends because the status reports `bob@example.org` and the expected address is `alice@example.org`
- **THEN** the report names the phase, both addresses and that the account differs
- **AND** the exit status is the status for no generation

#### Scenario: Status without an address
- **WHEN** the run ends because the status reports no address and the expected address is `alice@example.org`
- **THEN** the report names the expected address and that the status reported none

### Requirement: Backup commands take their inputs from one source
The backup command SHALL take its inputs from the configuration file only, and the standalone backup command from its flags only. An input flag given to the backup command, including the email and the organization flag, SHALL be a usage error that names the flag and the standalone backup command. An argument or the configuration flag given to the standalone backup command SHALL be a usage error.

#### Scenario: Input flag given to the backup command
- **WHEN** the backup command runs with the server flag
- **THEN** it exits with the usage status
- **AND** the message names the server flag and the standalone backup command
- **AND** no `bw` process was started and no profile was created

#### Scenario: Account name given to the standalone command
- **WHEN** the standalone backup command runs with the server, target and recipients flags and the argument `home`
- **THEN** it exits with the usage status
- **AND** the message names the backup command for accounts of the configuration file

#### Scenario: Configuration flag given to the standalone command
- **WHEN** the standalone backup command runs with the server, target and recipients flags and the configuration flag
- **THEN** it exits with the usage status before any `bw` process starts

### Requirement: Accounts of a call are named as arguments
The backup command SHALL accept any number of account names as arguments after its flags and SHALL back up the named accounts in the order given, each in a run of its own. A name given twice SHALL be a usage error, reported before any `bw` process starts. The standalone backup command SHALL back up exactly one account in one run.

#### Scenario: Two names
- **WHEN** the backup command runs with the arguments `club` and `home`
- **THEN** the run of `club` comes first and the run of `home` second

#### Scenario: Name given twice
- **WHEN** the backup command runs with the arguments `home` and `home`
- **THEN** it exits with the usage status and names the account
- **AND** no `bw` process was started and no profile was created

#### Scenario: Flag after a name
- **WHEN** the backup command runs with the argument `home` followed by the configuration flag
- **THEN** it exits with the usage status
- **AND** no `bw` process was started and no profile was created

### Requirement: Every account is checked before the first bw process
Before the first `bw` process of a call, the backup command SHALL run the checks of "Inputs are checked before the first bw process" for every account of the call. An account that fails a check SHALL be skipped: its run SHALL start no `bw` process and SHALL create, lock or change no profile. The report SHALL name each skipped account with its failed check before the first login of the call. The other accounts SHALL be backed up.

#### Scenario: Target of one account missing
- **WHEN** the backup command backs up three accounts and the target of the second does not exist
- **THEN** the report names the second account and its target before the first login starts
- **AND** no `bw` process was started for the second account
- **AND** the first and the third account are backed up

#### Scenario: Every account fails its checks
- **WHEN** the backup command backs up two accounts and neither target exists
- **THEN** no `bw` process was started and no profile was created
- **AND** the exit status is the status for no generation

#### Scenario: Target removed after the first checks
- **WHEN** the target of the second of two accounts exists when the call starts and is removed while the first account is backed up
- **THEN** the run of the second account fails its checks before its first `bw` process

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

### Requirement: A header names each account before its login
Before the setup lines of each account it backs up, the backup command SHALL print a header with the position of the account in the call, the number of accounts of the call, the account name, its login address and its server. The header SHALL be part of the report and SHALL also be written to standard error when standard output is not a terminal. The standalone backup command SHALL print no header.

#### Scenario: Second of three accounts
- **WHEN** the backup command backs up three accounts and the second is `club` with the address `alice@club.example.org` on `https://vault.bitwarden.com`
- **THEN** before the login of `club` the report holds `Account 2 of 3: club, alice@club.example.org on https://vault.bitwarden.com`

#### Scenario: Report redirected to a file
- **WHEN** standard output of the backup command is a file
- **THEN** each header is written to standard error before the login of its account

#### Scenario: Standalone command
- **WHEN** the standalone backup command runs
- **THEN** neither the report nor standard error holds a header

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
