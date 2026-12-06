# Proposal

## Why

After a login that the server refused, the report of `bw-takeout backup` reads `Logout:      failed (exit)`. Every recorded run of both login failure scenarios of the Vaultwarden suite showed this line ([testing](../../../docs/development/testing.md#vaultwarden-tests)). It tells the user about a second error that did not happen: `bw` 2026.11.1 refuses `bw logout` with "You are not logged in." and exit code 1 when no account holds an access token (`exitIfNotAuthed` before `LogoutCommand`), and after a refused login none does. The roadmap records this as a follow-up of the change `vaultwarden-totp-login` (architecture, item 5).

The same line appears whenever `bw` logged itself out during the run, as it did after a refused organization export in the [organization export spike](../../../docs/research/organization-export-spike-2026-11-21.md). The logout then had nothing left to do, but the report calls it a failure.

## What Changes

- **A failed logout is classified by a status query**, as a failed vault command already is. When `bw logout` ends with a non-zero exit code, the client forgets the session key and then queries `bw status` without it. Unauthenticated gives the class not logged in, locked gives the class locked, anything else, including a failed status query, the general class. The query shares the logout limit of 10 seconds.
- **New logout result for teardown.** A logout whose failure has the class not logged in counts as not needed. The report prints `Logout:      not needed, bw reported no login (<duration>)`. The line `not needed, no login was started` stays for runs that never started a login.
- **The rule depends on the state, not on the way there.** It applies after a refused login and after any other logout, also when a login succeeded and `bw` logged itself out later.
- **Exit status.** A logout for which `bw` reported no login counts as successful for the exit status. A published generation with such a logout and a removed profile ends with 0 or 3, not 4. After a refused login no generation exists, so the exit status there stays 1.
- **Unchanged:** a logout is still started after every login attempt. A logout that ends at the limit or is skipped by an interrupt is reported as before, also when the status query was running. Any other failed logout is still reported as failed, with its class.
- **Vaultwarden suite:** both login failure scenarios require the new `Logout:` line. The maintainer left that line unpinned on 21 November 2026 until this follow-up decided what it should say.

Out of scope: Bitwarden Cloud and the real `bw` on Windows, the exit status that would tell an aborted run from a failed verdict, a machine-readable report, and reusing one profile across runs. Each is a separate item of the roadmap.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `bw-invocation`: the new requirement "A failed logout is classified by the status" classifies a failed logout through a status query, which runs without the session key. The logout stays a failed command at this level. "Failures carry a class and no CLI text" is unchanged: the class still comes from the status document.
- `backup-run`: "Logout after every login attempt" adds the result for a logout that `bw` refused because no account was logged in, and its "Login refused" scenario requires it. "Report shows how the run ended" names the new report line. "Exit status of a backup" counts this logout as successful.

## Impact

**Product requirements addressed** ([requirements](../../../docs/product/requirements.md)): "Export scope, errors and areas that cannot be verified must stay visible." A report that names an error that did not happen hides the real ones among false ones.

**Requirements touched without a delta:**

- `bw-invocation` "Failures carry a class and no CLI text": the logout classes come from the status document, as the requirement already demands. Its last sentence, that no class makes a result more favorable than a general failure, comes from the maintainer decision of 15 November 2026 (design of `bw-process-adapter`), which also bound the backup run. `backup-run` now treats the class not logged in of a logout more favorably. This is a deliberate, narrow exception to that decision, confirmed by the maintainer on 6 December 2026, see design D3.
- `bw-invocation` "Session key stays in the child environment": its scenario "Command after logout" already requires that the status query after the logout receives no session key. The new query follows it.
- `backup-run` "Logout is bounded", "An interrupt during teardown ends the logout" and "The run decides on interrupts itself": the status query runs inside the logout and its limit, so a hanging query is stopped at the limit and a second interrupt skips it. Their wording is unchanged.
- `backup-run` "Report holds no vault content and no bw text": the new line holds no text of `bw`.

**Code:**

- `internal/bwcli`: `Logout` classifies a non-zero exit code by a status query after forgetting the session key.
- `internal/run`: a new logout result, its mapping in `logoutResult`, and `TeardownComplete`.
- `internal/report`: the new line.
- `internal/bwcli/bwclitest`: the fake answers a logout without a login as `bw` does, if it does not yet.
- `internal/e2e`: the two login failure scenarios assert the new line.
- No change to `cmd/bw-takeout`, `internal/manifest`, `internal/archive`, `internal/publish` or the workflows.

**Dependencies:** none.

**Documentation to update:**

- `docs/user/usage.md`: the report lines and the exit status 4, where they describe the logout.
- `docs/user/limitations.md`: the logout in "Interrupting a Backup", if a statement there changes.
- `docs/development/testing.md`: the spec coverage, the asserted `Logout:` line of the login failure scenarios, and a record of the run of `vaultwarden.yml`.
- `docs/development/architecture.md`: roadmap item 5, with this follow-up done.
- `docs/research/bw-cli-code-notes-<date>.md` or an existing code note: the guard of `bw logout` in 2026.11.1, with the line it was read from.

**Existing ADRs:**

- [0006 Secret boundary](../../../docs/decisions/0006-secret-boundary.md), proposed: unchanged. The status query runs without the session key, and no text of `bw` is copied.
- [0007 Handling of bw versions](../../../docs/decisions/0007-bw-versions.md), proposed: unchanged. The class comes from the status document, not from the text "You are not logged in.", so a changed sentence in a later `bw` does not change the result.
- 0001 to 0005 and 0008 are not touched.

**Open evidence:**

- The status that `bw` 2026.11.1 reports after a refused login, without a session key. From the code it is unauthenticated, because no access token was stored. It was not observed; the Vaultwarden run of this change will show it.
- How long the status query takes after the logout on a slow system. A start of `bw` took a few seconds under Node in the Vaultwarden runs, and the logout and the query share 10 seconds.
- Bitwarden Cloud remains untested. All results of this change are Vaultwarden evidence.
