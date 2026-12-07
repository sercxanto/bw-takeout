# Proposal

## Why

A mistyped master password or two-step code ends `bw-takeout backup` today: `bw` does not ask again, the run reports a failed login, and exit status 1 follows. A user who backs up several accounts with a script loses the whole script run to one typo and starts again from the first account, typing every login once more. The maintainer named this the most annoying part of the current use (explore session of 7 December 2026).

The same session ordered the path to regular use with several accounts: first this change, then a configuration file with named accounts, then one run over several accounts. A login retry does not need either of them, and it helps every single-account run and every existing script at once.

## What Changes

- **A refused login can be tried again.** When the login fails with the class `exit`, the run asks on standard error `Login failed. Try again? [Y/n]` and reads the answer from the terminal. On yes it logs out, and when that logout succeeded or counts as not needed, it starts a new login with the same profile. A run makes at most three login attempts; after the third failed one it asks no more.
- **Only a login that `bw` ended with an exit code is retried**, the class `exit`. A wrong master password and a wrong two-step code gave this class with exit code 1 against Vaultwarden. Ctrl-C at a prompt of `bw` 2026.11.1 gives the class `exit` without an exit code, because `bw` ends itself with a signal, and still ends the run, as every other class does.
- **A logout after every login attempt.** Between two attempts the run logs out after a yes. Every path that ends the run leaves the logout to teardown, as today. When the logout after a yes is not clean, the run starts no further login, and teardown logs out once more and removes the profile unless that logout is clean.
- **No, end of input and an interrupt at the question end the run** with no generation and exit status 1. An interrupt there counts as an interrupt of the run.
- **The report names the login attempts**: how many were made, and for a run that ended in the login, that the last one failed.
- **Unchanged:** the exit statuses, every failure class, the login itself, the logout limit, the profile and its device entry. A retry uses the same profile, so it adds no device entry on the server.

Out of scope: a configuration file, several accounts in one run, a configurable number of attempts, a retry after any failure other than the login, and passing the email address to `bw login`. These are the next two changes of the roadmap.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `backup-run`: the new requirement "A refused login can be tried again" with its question, its limit of three attempts and the answers that end the run. "Logout after every login attempt" gains scenarios for a refused login that is declined, at the first or the second attempt. The new requirement "Report names the login attempts" adds the number of attempts to the report.

## Impact

**Product requirements addressed** ([requirements](../../../docs/product/requirements.md)): the first prototype handles one account interactively, and several accounts are the expansion goal. A typo that costs every earlier account of a script makes that expansion unpleasant to use.

**Requirements touched without a delta:**

- `bw-invocation` "Session key form decides the login result" and "Interrupted login leaves a usable terminal": each attempt is one login as specified there. The terminal state is restored after each attempt, before the question is printed.
- `bw-invocation` "No interaction outside the login": the question is asked by this program, not by `bw`. Every other `bw` command keeps an empty standard input.
- `backup-run` "Interrupts end the run and keep teardown" and "The run decides on interrupts itself": an interrupt while the question waits is an interrupt of the run.
- `backup-run` "Report holds no vault content and no bw text": the answer is not printed in the report.
- `backup-run` "Exit status of a backup": unchanged. A run that logs in at the second or third attempt ends as any other run.

**Code:**

- `internal/run`: a loop around the login in `session`, the logout between attempts, the question, and the number of attempts in the outcome. Teardown is unchanged.
- `internal/report`: the line of the login attempts.
- `internal/bwcli/fakebw` and `internal/bwcli/bwclitest`: a scenario whose login fails a given number of times before it succeeds, if the fake cannot do this yet.
- `internal/e2e`: the two login failure scenarios answer the question, and a new scenario logs in at the second attempt.
- No change to `internal/bwcli` outside the fake, `internal/collect`, `internal/verify`, `internal/archive`, `internal/publish` or `cmd/bw-takeout`.

**Dependencies:** none.

**Documentation to update:**

- `docs/user/usage.md`: the login section, the question and its answers, and the report line.
- `docs/user/limitations.md`: "Interrupting a Backup", where it describes Ctrl-C at a prompt of `bw`.
- `docs/development/testing.md`: the spec coverage, the login failure scenarios and the new scenario of the Vaultwarden suite, and a record of the run of `vaultwarden.yml`.
- `docs/development/architecture.md`: roadmap item 5, with the order of the next three changes, and the stale note "Waiting for the archive" of `reuse-cli-profile`, which was archived on 6 December 2026.

**Existing ADRs:** [0006 Secret boundary](../../../docs/decisions/0006-secret-boundary.md), proposed: unchanged, the answer to the question is no secret and is not stored. 0001 to 0005, 0007 and 0008 are not touched. No new ADR: the retry is easy to reverse and changes no integration boundary or security assumption.

**Open evidence:**

- The class of a refused login on Bitwarden Cloud. Against Vaultwarden 1.37.4 a wrong password and a wrong two-step code both gave `exit` with exit code 1. A wrong emailed code of the new device verification was never observed.
- Whether Bitwarden Cloud limits failed logins or asks for a captcha after a few. The [Cloud spike](../../../docs/research/bitwarden-cloud-spike-2026-12-06.md) saw no limit for three successful logins in 13 minutes. Three attempts per run stay well below any limit that would lock an account, but this is not tested.
- How `bw` ends at Ctrl-C at one of its prompts on Windows, and with `bw` 2026.11.1 on macOS. An exit code there would lead to the question.
- How an interrupt at the question behaves on Windows, where the console delivers Ctrl-C also to a blocked read of standard input.
