# Design

## Context

See [proposal.md](proposal.md) for the motivation and scope. This is the state the design builds on:

- **`bw logout` in 2026.11.1.** The command handler calls `exitIfNotAuthed()` before `LogoutCommand` (`build/bw.js`, about line 46462 of the npm package in the dev container). Without an active account or without an access token it prints "You are not logged in." and exits with code 1. `LogoutCommand` itself always answers "You have logged out." with exit code 0. `bw logout` calls no server endpoint for the device ([code notes of 15 November 2026](../../../docs/research/bw-cli-code-notes-2026-11-15.md), finding 10).
- **The client.** `bwcli.Client.Logout` runs `bw logout` through `runDiscard` and forgets the session key in a `defer`, whatever the outcome. `run` classifies a non-zero exit code through `classifyExit` only for commands marked `vault`. The logout is not one, so every non-zero exit code of the logout has the class `exit`. `cmdStatus` passes the session key while the client holds one, and none after the logout.
- **Teardown.** `run.teardown` calls the logout inside `profile.Teardown`, under a context with the logout limit of 10 seconds and the causes `errLogoutLimit` and `errLogoutSkipped`. `logoutResult` decides by the cause first (design D6 of `interactive-backup-run`, review fix 9.4), then gives `LogoutOK` or `LogoutFailed` with the class. `Outcome.TeardownComplete` accepts `LogoutNotNeeded` and `LogoutOK`, and the exit status 4 follows from it.
- **The fake.** `internal/bwcli/fakebw` answers like `bw` without a session once a behavior with `LogOut` ran: `status` with `StatusUnauthenticated`, every other command except `--version` and the login with `NotLoggedInLine` and exit code 1. This covers the logout. Without `LogOut`, the fake answers `status` from the scenario, also after the logout. Existing tests of a failed logout configure `status` as unlocked.
- **The rule on classes.** The design of `bw-process-adapter` records the maintainer decision of 15 November 2026: a class refines a report and never improves a result, and no class may lead to a more favorable outcome than `exit`. The spec carries the first half in "Failures carry a class and no CLI text".

## Goals / Non-Goals

**Goals:**

- The report states a failed logout only when `bw` may still hold a login.
- The evidence for "no login" comes from the status document, not from the path of the run or from text of `bw`.
- Teardown keeps every guarantee it has: a logout after every login attempt, the removal of the profile on every path, the limit and the interrupt rules.

**Non-Goals:**

- Skipping the logout in any case.
- A status query before the logout.
- A change of the order or the number of `bw` processes outside teardown.

## Decisions

### D1: The client classifies the failed logout

`Client.Logout` runs `bw logout`, forgets the session key, and, when the logout ended with the class `exit`, queries the status with the same context and replaces the class: unauthenticated gives `not_logged_in`, locked gives `locked`, any other state and a failed query keep `exit`, and a context that ended during the query gives `cancelled`. Other classes of the logout (timeout, cancelled, start, stray file) start no query. `classifyExit` can be reused once the session key is forgotten before it runs, or a small function next to it does the same mapping.

*Alternatives considered:*

- **The run queries the status after the logout.** Rejected: only `internal/bwcli` knows `bw` (architecture, rule 1), and the classes not logged in and locked come from the status document inside that package for every other command.
- **Recognizing the text "You are not logged in."** Rejected: the spec lets text select a class only for premium required, `bw` has no error codes, and a changed sentence in a later `bw` would silently restore the false report ([ADR 0007](../../../docs/decisions/0007-bw-versions.md)).
- **A status query before the logout, and no logout when unauthenticated.** Rejected: it contradicts "Logout after every login attempt", and a state can change between the query and the logout. The query after the logout looks at the state the logout left.
- **Rewording the line after a failed login only.** Rejected: the report would claim that no account was logged in without evidence, and the case of a `bw` that logged itself out during the run would keep the false line.

### D2: The query runs without the session key

The session key is forgotten before the query, so `bw status` runs without `BW_SESSION`. Without a key, `bw` reports a logged-in account as locked and an account without an access token as unauthenticated, so unauthenticated is the only state that shows that no login is left. Unlocked cannot come from a profile without a key; if it does, the class stays `exit`. The query follows the existing scenario "Command after logout" of `bw-invocation`.

### D3: An exception to "no class improves a result"

The run counts a logout with the class `not_logged_in` as not needed, which is more favorable than `exit`: a published generation then ends with 0 or 3 instead of 4. This is a deliberate exception to the maintainer decision of 15 November 2026, limited to this one class of this one operation. The maintainer confirmed the exception on 6 December 2026. It holds because:

- The purpose of the logout is that no login stays in the profile. Unauthenticated means that `bw` holds no access token, which is what the logout would have produced.
- The logout has no effect on the server ([code notes of 15 November 2026](../../../docs/research/bw-cli-code-notes-2026-11-15.md), finding 10), so nothing on the server is left undone.
- The profile is removed afterwards on every path. If a wrong status hid a token that is still on disk, the removal deletes it. A removal that fails makes the teardown incomplete and the exit status 4, as before.

The `bw-invocation` spec stays unchanged on this point: at that level the logout remains a failed command with a class, and only `backup-run` decides that this class counts as not needed. The rule against more favorable outcomes keeps applying to every other class, in particular to `premium_required`.

### D4: A new logout result

`run.LogoutResult` gains `LogoutNotLoggedIn` with the value `not_logged_in`. `logoutResult` decides in this order: no error gives `LogoutOK`; the cause `errLogoutSkipped` gives `LogoutSkipped`; the cause `errLogoutLimit` gives `LogoutLimit`; the class `not_logged_in` gives `LogoutNotLoggedIn`; anything else `LogoutFailed` with the class. The cause keeps priority, so an interrupt or the limit during the query is reported as it is today. `TeardownComplete` accepts `LogoutNotLoggedIn`. `Logout.Duration` covers the logout and the query.

*Alternative considered:* reusing `LogoutNotNeeded`. Rejected, because the report must tell a run that started no login from one in which `bw` reported no login, and a logout process did run.

### D5: The report line

The report prints `Logout:      not needed, bw reported no login (<duration>)`. "bw reported" names the source of the statement, it fits both a refused login and a `bw` that logged itself out, and it holds no text of `bw`. The line `not needed, no login was started` stays unchanged and carries no duration, as now.

### D6: The limit is shared

The query runs under the context of the logout, so the logout and the query together end within 10 seconds, and a second interrupt stops either of them. The client also applies the short command timeout to the query, as to every status query. The Vaultwarden runs showed a failed logout after 0.3 to 0.6 seconds, so the query has most of the limit. On a slow system the query can reach the limit, and the report then says `stopped at the limit` instead of `failed (exit)`; both are teardown failures, so the exit status does not change.

### D7: Tests

- `internal/bwcli`: a logout with exit code 1 followed by an unauthenticated, a locked, an unlocked and a failing status; a logout with exit code 0 starts no status query; the query receives no session key; a context cancelled during the query gives `cancelled`.
- `internal/run`: the refused login against the fake that answers like `bw` (a login behavior with `LogOut`, or an equivalent scenario), the organization export with `LogOut` that ends in `LogoutNotLoggedIn`, a published generation whose logout reports no login with exit status 0, a locked status after a failed logout that stays `LogoutFailed` with `locked`, the limit and an interrupt during the query, and `LogoutResultOf` with the new class. Existing tests of a failed logout keep their unlocked status and their expectations.
- `internal/report`: the new line, in the table of every logout result.
- `internal/e2e`: both login failure scenarios require the line `not needed, bw reported no login`. The run of `vaultwarden.yml` on the release commit of this change records it.

### ADR check

No ADR. The decision is easy to reverse, changes no integration boundary and no security assumption: the session key stays out of the query, and the profile is removed as before. D3 records the exception to the maintainer decision of 15 November 2026, confirmed by the maintainer on 6 December 2026, here; [ADR 0006](../../../docs/decisions/0006-secret-boundary.md) does not state that rule and is not touched.

## Risks / Trade-offs

- [A later `bw` reports unauthenticated while a token is still stored] → The profile is removed on every path, and a failed removal keeps the exit status 4. The Vaultwarden suite pins the line and fails if the status after a refused login changes.
- [One more `bw` process at the end of a failed path] → It runs only after a failed logout, within the existing limit. A successful logout starts no query.
- [The query reaches the limit on a slow system] → Reported as `stopped at the limit`, which is a teardown failure like `failed`, so no result becomes more favorable by it.
- [The class `locked` after a logout is new in the report] → It is accurate: `bw` still holds a login. Users see `failed (locked)` instead of `failed (exit)`.
- [The status after a refused login was not observed] → The Vaultwarden run of this change observes it. If it is not unauthenticated, the line stays `failed`, the suite fails, and the change stops for a maintainer decision.

## Migration Plan

None. The report is text for people and has no machine-readable form yet. Archives, the manifest and the verify command are not touched.

## Review of 6 December 2026

The independent code and security reviews ran after task 5.2, on the commit `0b2a188`. The security review had no findings. It did not check whether `bw` on macOS or Windows stores tokens outside the profile directory, which would weaken the argument of D3 that the removal of the profile covers a wrong status. All results of this change are Vaultwarden evidence on Linux, and the platforms stay untested, as the proposal says.

- **C1 (low, confirmed, fixed):** the roadmap said "archived" before the archive. Reworded in `docs/development/architecture.md` (tasks.md 6.1).
- **C2 (low, confirmed, fixed):** a "see below" in the record of the local run of 6 December 2026 pointed to a record of `vaultwarden.yml` that does not exist before task 4.3. Reworded in `docs/development/testing.md` (tasks.md 6.2).

No finding changed code, the specified behavior or a decision above. The code review checked the scenarios of both deltas against tests by name, the research note against the bundle (SHA-256 and sampled line numbers) and repeated the logout and interrupt tests five times under the race detector without a flake.
