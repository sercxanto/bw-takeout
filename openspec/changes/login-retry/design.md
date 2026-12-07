# Design

## Context

See [proposal.md](proposal.md) for the motivation and scope. This is the state the design builds on:

- **The login.** `bwcli.Client.Login` starts `bw login --raw` with standard input and standard error on the terminal and reads standard output through a pipe. It saves the terminal state before and restores it after the process. A non-zero exit code gives the class `exit`, an exit code 0 without a session key the class `output`, an interrupt the class `cancelled`. It checks the working directory for stray files after the process.
- **The evidence on classes.** A wrong master password gave `exit` with exit code 1 in the [login exercise of 15 November 2026](../../../docs/research/login-exercise-2026-11-15.md) and in the Vaultwarden suite. A wrong two-step code gave `exit` with exit code 1 in the Vaultwarden suite ([testing](../../../docs/development/testing.md#vaultwarden-tests)). Ctrl-C at the password prompt reached `bw` 2026.10.1 as a character, and it ended with exit code 0 and no session key, the class `output`, on Linux and macOS. `bw` 2026.11.1 on Linux instead ends itself with an interrupt signal at Ctrl-C at the email, password and two-step prompts, which gives the class `exit` without an exit code (review of 7 December 2026, finding C1). In every case `bw` did not ask again.
- **The run.** `run.session` sets the server, calls the login once and calls `fail(PhaseLogin, err)` on any error. `teardown` logs out once when a login was started, under the logout limit of 10 seconds with the causes `errLogoutLimit` and `errLogoutSkipped`, and keeps or removes the profile by `logoutResult`. `logoutLeft` already logs out before the login, bounded by the limit and under the run context, for a login that a killed run left behind.
- **Interrupts.** The run records an interrupt itself and cancels its context. The first interrupt lets teardown log out, a second one skips the logout.
- **The fake.** `internal/bwcli/fakebw` gives one command one fixed answer (testing, "A retry with a later success is covered at unit level only").

## Goals / Non-Goals

**Goals:**

- A typo at a prompt of `bw` costs one more login, not the run.
- Every guarantee of teardown stays as it is: a logout after every login attempt, the removal of a profile whose logout was not clean, the limit and the interrupt rules.
- A user who wants to stop, at a prompt of `bw` or at the question, stops with one key.

**Non-Goals:**

- Telling a typo from a server or network failure. The run cannot see the text of `bw` (the prompts and errors go to the terminal), and must not read it ([ADR 0007](../../../docs/decisions/0007-bw-versions.md)).
- A limit on the time the question waits.
- Asking for anything else than the retry, such as the email address.

## Decisions

### D1: Only the class `exit` with an exit code is retried

A wrong password and a wrong two-step code gave `exit` with exit code 1. A `bw` that a signal ended also has the class `exit`, but no exit code. That is what Ctrl-C at a prompt of `bw` 2026.11.1 does, so the run asks only for `exit` with an exit code (review of 7 December 2026, finding C1, maintainer decision). Every other class stands for something a second attempt does not fix (`no_terminal`, `profile_not_used`, `start`, `stray_file`), for a decision of the user to stop (`cancelled`, and `output` after Ctrl-C at a prompt of `bw` 2026.10.1), or for output that broke the contract (`output` beyond the limit). That these end the run is what makes the question safe: one Ctrl-C at any prompt of `bw` still stops.

*Alternatives considered:*

- **Retry every failed login.** Rejected: Ctrl-C at a prompt of `bw` would lead to the question instead of the end of the run, and a profile that `bw` does not use would be tried three times.
- **Retry `exit` and `output`.** Rejected for the same reason: `output` was the class of Ctrl-C at a prompt of `bw` 2026.10.1.
- **Classify an end by an interrupt signal as `cancelled` in `internal/bwcli`.** Rejected by the maintainer on 7 December 2026: the report would be more precise, but it changes `bw-invocation` and reaches every `bw` command for a question that only the login asks.
- **Keep the question and document that a second Ctrl-C stops.** Rejected by the maintainer: with a default of yes, one Enter would start the login the user just left.

### D2: Ask first, log out on yes

After a failed attempt with the class `exit` and fewer than three attempts, the run asks the question at once. On yes it logs out, and only when that logout succeeded or counts as not needed it starts the next login. On no, end of input or an interrupt, the run ends through `fail(PhaseLogin, err)` with the error of the last attempt, and teardown logs out as today.

The logout before the next attempt is bounded by the logout limit and runs under the run context, as `logoutLeft` does. Its result is judged by `logoutResult`. A logout that is not clean ends the run with the error of the last login attempt; teardown then logs out once more and removes the profile unless that second logout is clean. The extra logout costs a start of `bw` on a rare path and keeps teardown unchanged.

A `bw login` that fails after the server accepted it can leave `bw` logged in, for example when a key migration fails: `bw` 2026.11.1 then returns the error without a logout (code reading, not observed). Such a login stays while the question waits (review of 7 December 2026, finding S1). The maintainer kept the order; the risk below and the user documentation state it.

*Alternatives considered:*

- **Log out first, then ask.** This was the order sketched in the explore session of 7 December 2026. Rejected while writing the design, and again by the maintainer for finding S1: on no, end of input and an interrupt, the attempt would already be logged out, so teardown would need a flag to skip its logout and a second place to judge the logout and keep or remove the profile. Asking first leaves every ending path to teardown as it is. For the user the difference shows when the logout after a yes is not clean, which after a refused login has not been observed, and after a login that failed behind the authentication, where `bw` stays logged in while the question waits (above; review of 7 December 2026, second round, finding C2).
- **No logout between attempts.** Rejected: "Logout after every login attempt" exists because `bw` can be logged in although its session key was refused. A second `bw login` on a profile that is still logged in is untested.

### D3: The question

The run prints `Login failed. Try again? [Y/n] ` on standard error, on a line of its own, and reads one line from standard input. Standard input is a terminal, because the login required one.

- An empty line, `y` and `yes` mean yes; `n` and `no` mean no; case and surrounding white space are ignored.
- Any other line repeats the question. It does not count as an attempt.
- The end of input means no.
- The line is read one byte at a time up to the line ending, so that nothing typed after it is taken from the next `bw login`. A line longer than 64 bytes counts as an unknown answer; the rest of it is read and dropped.
- The answer is never printed or stored.
- The read runs in its own goroutine, and the run waits for the line or for the end of its context. An interrupt therefore ends the wait at once. The goroutine may stay blocked on the read until the process ends; no later reader of standard input exists after an interrupt, because every command in teardown runs with an empty standard input.

*Alternatives considered:*

- **A default of no.** Rejected: the user who typed a wrong code wants to try again, and Enter is the quickest answer. Stopping stays one key away, `n` or Ctrl-C.
- **Reading the answer in raw mode, one key without Enter.** Rejected: it needs a second change of the terminal state outside the login, and Ctrl-C would arrive as a character as it does at the prompts of `bw`.
- **A buffered reader over standard input.** Rejected: it could keep input that the next `bw login` should read.

### D4: Three attempts, fixed

The limit is a constant of the run. Three attempts cover a typo in the password and one in the code; more attempts mostly add failed logins on the server. A configurable limit belongs to the configuration file of the next change.

### D5: Report line

A run with more than one login attempt prints `Login:       <n> attempts` among the closing lines, before `Generation:`. A run with one attempt prints no such line, so its report is unchanged. The `Failed:` line of a run that ended in the login is unchanged and names the class of the last attempt.

The question is not part of the report on standard output. It goes to standard error with the prompts of `bw`.

### D6: Interrupts and Windows

An interrupt at the question is recorded by the run and ends it through its context (D3), so the report states an interrupt whatever the read returns. On Windows the console may also end the blocked read with an error or the end of input; the run decides by its own record (`backup-run` "The run decides on interrupts itself"). This is not observed on Windows and is listed as a risk.

The record can come after the end of the read. Taken at once as a no, the input would end the login, and the signal would arrive in teardown, where it skips the logout and removes the profile. So after the end of input, or a read that failed, the question waits 200 ms for the end of the run context before it takes it as a no (review of 7 December 2026, findings C2 and S2). The case is real on Linux: a terminal closed at the question ends the read and sends SIGHUP, and in a probe the logout was skipped in 14 of 25 runs without the wait and in none of 25 with it. The wait is a margin, not a guarantee: a signal recorded later than that still counts as one during teardown.

### D7: Tests

- **Unit and run tests against the fake.** `fakebw` gets a login behavior that fails a given number of times before it succeeds, or a list of answers per call of the login, whichever fits its scenario format. The run tests give the answers through a pipe as standard input and a fake terminal, and cover every scenario of the delta.
- **Vaultwarden suite.** The two login failure scenarios answer the question with `n` and assert that it appeared once. A scenario presses Ctrl-C at each of the three prompts of `bw` and asserts that no question follows (review of 7 December 2026, finding C1). A new scenario types a wrong master password, answers the question with Enter, then types the right password and code, and expects a verified generation, `Login:       2 attempts`, one device entry and a kept profile. A wrong password is used instead of a wrong code, so that the TOTP replay rule of the server cannot interfere.
- No manual task: the suite drives the real `bw` through a pseudo-terminal and answers prompts by name, which also answers the question.

## Risks / Trade-offs

- [A failure of class `exit` that is no typo, such as an unreachable server, leads to the question] → The user decides; at most two questions follow. The `Failed:` line names the class as before.
- [`bw` can be logged in while the question waits, after a login that failed behind the authentication (D2)] → Not after a wrong password or two-step code, where `bw` holds no token. Every answer and interrupt is followed by a logout. A run killed at the question leaves the profile logged in until the next run logs it out, as any killed run does. Documented for users.
- [Ctrl-C at a prompt of `bw` gives an exit code, on Windows or behind a wrapper script] → The run cannot tell it from a wrong password and asks, with a default of yes; `n` or Ctrl-C ends the run. On Windows this is the expected case, not only a possible one: the prompt library of `bw` ends it with `process.kill(process.pid, 'SIGINT')`, which libuv implements there as a termination with exit code 1. The goal of stopping with one key is then not met on Windows. From code reading, not observed (review of 7 December 2026, second round, finding C1).
- [A `bw` that crashes during the login] → On Linux and macOS it ends by a signal: no question, and the run ends as before this change. On Windows a crash has an exit code, so the run asks, within the three attempts.
- [Bitwarden Cloud may count failed logins or ask for a captcha] → At most three attempts per run. Not tested; recorded as open evidence in the proposal.
- [The question waits without a limit and holds the lock of the profile] → A second run against the same server ends at once with a clear message, as today.
- [Ctrl-C at the question on Windows] → The run decides by its own record (D6). The real `bw` on Windows is untested anyway ([limitations](../../../docs/user/limitations.md#interrupting-a-backup)).
- [Scripts that relied on a quick exit after a failed login now wait for an answer] → The login always needed a terminal and a person at it; the exit statuses do not change.

## Migration Plan

None. Flags, exit statuses, the archive and the profile layout are unchanged. Rolling back removes the question and the report line.
