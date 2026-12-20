# Proposal

## Why

The logout after a login has six result values, a class mapping inside `bwcli.Logout`, two causes that tell a limit from a skip, three state flags that let a second interrupt skip the logout only at the right moment, a test hook, and a field that nothing reads. The login retry carries a grace of 200 ms after the end of input whose only reason is that a second interrupt would skip the logout, and a rule (`endedAtAPrompt`) that tells `bw` 2026.10.1 and 2026.11.1 apart to decide whether a login failure ends the call. Decisions B5 and B6 of [the consolidation design](../../../docs/superpowers/specs/2026-12-20-consolidation-design.md) fold this into one question and one rule. They change exit statuses and the call over several accounts, which scripts will rely on, so they land before `v0.1.0`.

## What Changes

- **One question after the logout (B5).** After every logout the run asks: is `bw` logged out? Yes when the logout succeeded, or when `bw status` without the session key reports unauthenticated. Yes keeps the profile, no removes it. The status query runs in `internal/run` within the same limit of 10 seconds; `bwcli.Logout` no longer maps a failed logout to a class.
- **One report line.** `Logout:` reads `ok (<duration>)`, `not needed` (no login was started), `not needed (<duration>)` (`bw` held no login), or `failed (<reason>) (<duration>)` with the reason as text: stopped at the limit, stopped by the second interrupt, still logged in, or the status query failed.
- **A second Ctrl-C ends the logout like the limit.** The first interrupt ends the run; the second stops a logout that runs or has yet to start, with the reason "stopped by the second interrupt". The first interrupt that arrives during teardown no longer skips the logout. The message of the first interrupt says that another Ctrl-C stops the logout.
- **BREAKING: exit status 4 only for a profile that could not be removed.** A published generation with a failed logout and a removed profile now ends with the status of its verdict, 0 or 3, instead of 4. The call summary loses the note `, logout failed`; `, profile not removed` stays.
- **Login retry without its timing rule (B6).** The question `Login failed. Try again? [Y/n]` stays, with at most three attempts on the same profile. The grace of 200 ms after the end of input goes: the end of input is a no at once. The logout before the next attempt follows the question of B5.
- **BREAKING: one rule ends the call.** A login that `bw` refused with an exit code is offered again, and after the last attempt or a no the call goes on with the next account. Every other login failure (no terminal, an end by a signal, exit code 0 without a session key, a stray file, a `bw` that cannot start, …) ends the whole call after the teardown of that account; later accounts are not started. The distinction between `bw` 2026.10.1 and 2026.11.1 goes.
- **Removed:** the six `LogoutResult` values, the class mapping in `bwcli.Logout`, `errLogoutLimit` and `errLogoutSkipped` as separate results, the state `inTeardown`, `logoutDone` and `logoutSkipped`, the hook `logoutReturned`, `Logout.SessionForgotten`, `endedAtAPrompt`, `endOfInputGrace`, and the `bw-invocation` requirement "A failed logout is classified by the status".
- **Visible:** lines under `Changed` in the changelog for the exit status, the logout line, the second Ctrl-C and the end of a call.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `backup-run`: "Logout after every login attempt" states the one question, with the status query in the run; "Logout is bounded" counts the status query in the limit; "Interrupts end the run and keep teardown" and "An interrupt during teardown ends the logout" state that the second interrupt stops the logout like the limit; "Report shows how the run ended" and its scenario "Logout without a login" name the new logout lines; "Exit status of a backup" gives 4 only for a profile that could not be removed; "A refused login can be tried again" and "Answers that end the login" lose the timing of the end of input; "Accounts are backed up one after the other" and "An interrupt ends the remaining accounts" state the one rule for a login failure that ends the call; "A summary closes a call over several accounts" and "Exit status of a call over several accounts" follow the new status 4.
- `bw-invocation`: removes "A failed logout is classified by the status".
- `bw-profile`: "Teardown keeps a logged-out profile" states the one question and the reasons of a failed logout.

## Impact

- **Code:** `internal/run/run.go` (`signal`, `login`, `logoutRefused`, `teardown`, `logoutResult`, the causes and state flags, `logoutReturned`), `internal/run/types.go` (`LogoutResult`, `Logout`, `Interrupt`, `TeardownComplete`), `internal/run/call.go` (`endedAtAPrompt`, the stop of the call), `internal/run/question.go` (`endOfInputGrace`), `internal/bwcli/ops.go` (`Logout`), `internal/report/report.go`, `call.go` and `progress.go` (logout line, exit status, summary note, interrupt messages). `internal/tools/cloudcheck` reads the `Logout:` line by its prefix and needs no change beyond its tests, if any.
- **Tests:** `internal/run` (`teardown_test.go`, `logout_status_test.go`, `interrupt_test.go`, `retry_test.go`, `retry_unix_test.go`, `question_test.go`, `call_test.go`, `call_unix_test.go`, `reviewfix_test.go` and the helpers in `export_test.go`), `internal/bwcli` (`ops_test.go`, `core_test.go` for the logout class), `internal/report` (`report_test.go`, `call_test.go`), and the Vaultwarden suite (`internal/e2e/login_failure_test.go` expects the new `not needed` line).
- **Documentation:** [usage](../../../docs/user/usage.md) (logout lines, exit status 4, summary note), [limitations](../../../docs/user/limitations.md#interrupting-a-backup) (Ctrl-C, the logout limit, the refused logout, Ctrl-C at a prompt and the end of the call), [security](../../../docs/user/security.md) (after a logout that did not succeed), [testing](../../../docs/development/testing.md) (the Vaultwarden rows that name the logout line), and [CHANGELOG](../../../CHANGELOG.md). No ADR changes: no boundary moves.
- **Unchanged:** the logout after every login attempt, the limit of 10 seconds, the report of a failed logout, removing the profile after a failed logout, the question and its answers, three attempts on one profile, the number of attempts in the report, an interrupt that ends the call, the archive format, publishing and offline verification.
- **Open evidence:** that `bw` refuses `bw logout` with exit code 1 and reports unauthenticated after a login the server refused is observed on Vaultwarden with `bw` 2026.11.1 and 2026.11.2 only ([run of 19 December 2026](../../../docs/research/vaultwarden-runs-2026-12-19.md)); the Vaultwarden suite checks it again with the new line. How `bw` ends at Ctrl-C at a prompt on Windows is not observed; under the one rule an exit code 1 there is offered again, as today.
