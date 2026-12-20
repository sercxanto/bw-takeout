# Design

## Context

This is session 5 of the [consolidation](../../../docs/superpowers/specs/2026-12-20-consolidation-design.md). The decisions B5 and B6 are taken there; this design names what each removes and how, and does not reopen them. A decision that turns out not to hold during implementation goes back to the maintainer. See proposal.md for the motivation and the specs of this change for the behavior.

What the code does today:

- `bwcli.Client.Logout` runs `bw logout`, forgets the session key and, after a non-zero exit code, queries the status without the key and turns the failure into `ClassNotLoggedIn`, `ClassLocked`, `ClassExit` or `ClassCancelled`.
- `run.logoutResult` maps the error and the cause of the context to six `LogoutResult` values: `not_needed`, `ok`, `not_logged_in`, `failed` (with the class), `stopped_at_limit` (cause `errLogoutLimit`) and `skipped` (cause `errLogoutSkipped`). `loggedOut()` is true for `ok` and `not_logged_in`. `TeardownComplete` is true for `not_needed`, `ok` and `not_logged_in` without a removal error, and `report.ExitStatus` gives 4 for a published generation without a complete teardown.
- `runner.signal` uses `inTeardown`, `logoutDone` and `logoutSkipped` so that a second signal, or a first one in teardown, cancels `teardownBase` with `errLogoutSkipped` only while a logout can still be skipped. `logoutReturned` is a test hook between the end of the logout and the removal; `Logout.SessionForgotten` is set from `client.LoggedIn()` and read by one test only.
- `run.login` retries a login that `refusedByBW` (class exit, exit code > 0) after `askRetry` and `logoutRefused`, which runs under `r.ctx` within the limit. `askRetry` waits `endOfInputGrace` (200 ms) after the end of input, so that the interrupt that goes with it is recorded before teardown.
- `RunAll` ends the call after a run that was interrupted, or whose login `endedAtAPrompt`: class exit without an exit code (`bw` 2026.11.1 at Ctrl-C) or class output with exit code 0 (`bw` 2026.10.1). The switchboard handles that stop as an interrupt between two runs and prints `Interrupted.`.

## Goals / Non-Goals

**Goals:**

- One function in `internal/run` decides whether `bw` is logged out after a logout, for teardown and for the logout before the next login attempt.
- Signals counted, not tracked by state: the first ends the run, the second ends the logout.
- One rule decides whether a login failure ends the call.
- Remove the code, tests, spec text and document passages B5 and B6 name, so that no dead value, cause, flag, hook or field stays behind.

**Non-Goals:**

- The question, its answers, `readAnswer`, the limit of three attempts and the number of attempts in the report stay as they are.
- `bwcli.statusClass` and `classifyExit` stay: vault commands still take their class from a status query.
- `bwcli.Client.LoggedIn` stays; `internal/tools/loginprobe` reads it until session 6 removes the tool.
- Renaming test files after behavior (`reviewfix_test.go`, `logout_status_test.go`), which is session 8 (D4).

## Decisions

### D1. The one question after a logout (B5)

`bwcli.Client.Logout` runs `bw logout`, forgets the session key whatever the outcome, and returns the error of the command unchanged. Its comment says that the caller decides with a status query whether `bw` is logged out.

`internal/run` gets one function, `logOut(ctx, client) Logout`, which every logout uses:

1. `err := client.Logout(ctx)`. Without an error the result is `ok`.
2. Otherwise, when `ctx` has not ended, `client.Status(ctx)`; the client no longer holds a key. A status `unauthenticated` gives `not needed`.
3. Otherwise the result is `failed` with a reason, taken from the cause of the end of `ctx` first, because on Windows the console also sends the interrupt to `bw`, which can end on its own before the context ends: `errSecondInterrupt` gives "stopped by the second interrupt", `errLogoutLimit` gives "stopped at the limit", a failed status query gives "the status query failed", and any other state gives "bw is still logged in".

`Logout` holds `Result` with three values (`LogoutNotNeeded`, `LogoutOK`, `LogoutFailed`), `Reason` (a string constant of the four above, empty unless failed) and `Duration`. `LoggedOut()` is `Result != LogoutFailed`. Teardown passes `func() bool { r.o.Logout = r.logOut(ctx, client); return r.o.Logout.LoggedOut() }` to `p.Teardown`; without a login started, `r.o.Logout.Result` is `LogoutNotNeeded` and the duration is zero. The report tells the two kinds of `not needed` apart by `LoginAttempts`: with a login it prints the duration.

`logoutRefused` becomes `r.logOut(ctx, client).LoggedOut()` with `ctx` from `r.ctx` within the limit, as today; an interrupt during it ends the retries, and its reason is not reported.

Removed: the class mapping in `bwcli.Logout`, the six values and `loggedOut()` on them, `logoutResult`, `errLogoutSkipped` (replaced by `errSecondInterrupt`, which is only a cause for the reason text), `Logout.Class`, `Logout.SessionForgotten`, `logoutReturned` and `TeardownComplete`.

*Alternative: keep the class of a failed logout in the report.* Rejected by B5: the class only ever said "locked" or "exit", which the reasons "bw is still logged in" and "the status query failed" say in words.

### D2. Signals counted (B5)

`runner` keeps `interrupted` and `interruptedIn` and replaces `inTeardown`, `logoutDone` and `logoutSkipped` with a counter `signals`. In `signal`: the first records the phase, cancels the run and sends `Interrupt{LogoutLimit}`; the second cancels `teardownBase` with `errSecondInterrupt` and sends `Interrupt{Again: true}`; later ones change nothing. `Interrupt.LogoutSkipped` becomes `Again`.

Consequences, as the specs of this change state them:

- A second signal before teardown makes the logout of teardown end without a `bw` process, as today, because the teardown context has ended before it starts.
- A first signal during teardown no longer stops the logout; it cancels only the run context, which teardown does not use. The message of the first signal says that another Ctrl-C stops the logout, which is then true in every phase.
- A second signal after the logout returned changes nothing: the result is computed when `client.Logout` and the status query return, so the cancelled context does not reach it. The message `Interrupted again. Stopping the logout.` is still printed; that the message then comes late is accepted as a theoretical case.

Messages: `Interrupted. Logging out, at most 10 s. Press Ctrl-C again to stop the logout.` and `Interrupted again. Stopping the logout.`

### D3. Exit status and summary (B5)

`report.ExitStatus` gives 4 only when a generation is published and `o.RemoveErr != nil`; otherwise the verdict decides. The call summary appends `, profile not removed` when `o.RemoveErr != nil` and no note for a failed logout. The comment of `ExitIncompleteTeardown` says "the profile could not be removed"; the constant keeps its name, because session 8 renames identifiers with the comments. The ranking 1 before 4 before 3 before 0 is unchanged.

### D4. Report lines (B5)

`report.Writer.teardown` prints `Logout:      ok (<d>)`, `Logout:      not needed` (no login), `Logout:      not needed (<d>)` (a logout ran and `bw` held no login), or `Logout:      failed (<reason>) (<d>)`. The reason is one of the four constants of D1 and passes through `clean` like every other value.

### D5. Login retry without its timing rule (B6)

`askRetry` loses `endOfInputGrace`: at the end of input it ends the line of the question and returns no at once. The grace existed so that the signal of a closed terminal or of Ctrl-C at the Windows console was recorded before teardown, where it would have skipped the logout; under D2 a first signal never stops the logout, so a signal that arrives in teardown just marks the run as interrupted.

### D6. One rule that ends the call (B6)

`RunAll` calls `b.end(signals, o.Interrupted, endsTheCall(o))`. `endsTheCall` is true when the failure of the run is in `PhaseLogin` and `!refusedByBW(f.Err)`. A refused login after the last attempt, after a no, or after a failed logout before the next attempt carries the error of the refused login, so the call goes on. Every other login failure ends the call: an end by a signal, exit code 0 without a session key, no terminal, a stray file, a `bw` that cannot start, a profile `bw` did not use.

The switchboard records a stop as the end of the call without calling `out.Interrupted()`: `Interrupted.` is printed only for a signal between two runs. The field `interrupted` of the switchboard becomes `ended`, because it now also holds a stop. A person who pressed Ctrl-C at a prompt of `bw` sees the failed login in the report of that account and `not started` for the later ones in the summary.

Removed: `endedAtAPrompt` and its comment on `bw` 2026.10.1 and 2026.11.1. `refusedByBW` keeps its comment on why an end by a signal is not retried, without the version history.

*Alternative: keep printing `Interrupted.` for every stop.* Rejected: for a login without a terminal or a `bw` that cannot start the message is wrong, and a second rule for when to print it would bring back the distinction B6 removes.

### D7. Vaultwarden suite

No new test. The suite checks B5 and B6 with the real `bw`:

- `internal/e2e/login_failure_test.go`: `loginRefusedLogout` becomes `not needed (`, so the refused logout after a login the server refused must reach `not needed` through the status query of D1, and the profile is kept.
- `TestCtrlCAtAPromptEndsTheCall` (`internal/e2e/calls_test.go`) already expects the second account `not started`; it gains the check that standard error holds no line `Interrupted.`, which shows D6 with the end of `bw` 2026.11.x at Ctrl-C.
- The rows of these tests in [testing](../../../docs/development/testing.md) name the new line.

### D8. Documents

- [usage](../../../docs/user/usage.md): the logout lines (four forms), exit status 4 and the sentence on a complete teardown, the summary note.
- [limitations](../../../docs/user/limitations.md#interrupting-a-backup): the first and the second Ctrl-C with the new messages; the logout limit with the status query and the reasons; the refused logout with the line `not needed`; Ctrl-C at a prompt of `bw` and the end of the call under the one rule, without the version distinction and without `Interrupted.`.
- [security](../../../docs/user/security.md): "After a logout that did not succeed" names the stop by a second Ctrl-C instead of a skip.
- [CHANGELOG](../../../CHANGELOG.md): lines under `### Changed` of `## [Unreleased]`.
- No ADR: the logout after every login attempt and the removal of a profile after a failed one ([ADR 0006](../../../docs/decisions/0006-secret-boundary.md)) do not change.

## Risks / Trade-offs

- A script that read exit status 4 as "the logout failed" no longer sees it after a failed logout with a removed profile → the profile with its tokens is gone, which is what status 4 guarded; the report still names the failed logout. Listed under `Changed` before `v0.1.0`. Likelihood: plausible; only the release candidate `v0.1.0-rc.1` had the old meaning.
- A first Ctrl-C during teardown no longer skips the logout, so a person who wants out at once must press it twice → the logout ends within 10 seconds anyway, and the message says so. Likelihood: plausible.
- A call over several accounts now ends after a login failure that is not a refusal, also where the next account could have worked, for example a stray file in the profile of one server → the summary names the later accounts `not started`; the person runs them again. Likelihood: plausible, rare.
- At Ctrl-C at a prompt of `bw`, the call ends without `Interrupted.` → the failed login and the summary show what happened.
- On Windows, where `bw` is expected to end with exit code 1 at Ctrl-C at a prompt, the question follows as today. Not observed; unchanged by this change.

## Migration Plan

None. Nothing on disk changes form. Scripts that read exit status 4 or the `Logout:` line follow the changelog.

## Review

Code review and security review in fresh contexts, base f6ada40.

- C1 (low, plausible): confirmed. On Windows `ownProcessGroup` does nothing, so a first Ctrl-C during the logout also reaches `bw logout`; the outcome is safe (the status query decides, the profile is removed when `bw` is not logged out). Fixed in the documents (R1); the spec scenario holds for the run itself and stays.
- C2 (low): confirmed. Scenario-named tests added (R2).
- C3 (low, simplification): confirmed. Fixture updated (R3).
- C4 (low, cosmetic): confirmed. Fixed (R4).
- Security review: no observed or plausible findings. Its theoretical cases (a partial logout of `bw` that keeps a refresh token while the status reads unauthenticated; the same through a Ctrl-C on Windows; scripts that no longer see exit status 4 after a failed logout) are rejected as theoretical: nothing shows `bw` clearing its tokens in parts, and the exit status change is decision B5, listed in the changelog.
- Theoretical cases of the code review (a Ctrl-C at the question on Windows that arrives after teardown without the removed grace; the late message of a second Ctrl-C after the logout; the unreported reason of the logout before the next attempt) are rejected as theoretical or accepted by D2.
- Second round, code review and security review of the section "Review fixes" only: no findings and no theoretical cases. The code reviewer noted that the `RunAll` comment cites design D6 although it states the reason itself; kept, because citing the design decision is the convention of the package comments.
