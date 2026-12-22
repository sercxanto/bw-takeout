# Consolidation: fewer special cases, less code, shorter documents (design)

Status: approved in conversation on 20 December 2026. Size: a series of sessions, each with its own OpenSpec change or infrastructure plan. This document holds the decisions and the order. It changes no code itself.

## Intent

Twenty changes added about 51,000 lines of Go and 21,000 lines of Markdown and deleted about 2,600 and 1,000. Each change was reviewed twice, and every confirmed finding was fixed with a regression test, whether or not the case could happen in a real run. The result is a code base of about 16,000 lines of product code and 33,000 lines of tests, specs with 170 requirements and 487 scenarios, and development pages that record the history of every change.

The consolidation removes what no user reaches, folds rare special cases into one rule each, and cuts the documents back to the current state. The archive format, publishing, offline verification and the Vaultwarden suite stay as they are.

## Already done

The review loop changed in the same session, so that the following changes do not add new special cases: reviewers rate every finding as observed, plausible or theoretical, report what can be removed, and a theoretical case gets no code and no test; a second review round runs only after a fix of a high finding or of security-relevant code; the design records one line per finding; test runs go into the PR; code comments state reasons instead of citing review dates and finding IDs ([openspec/config.yaml](../../../openspec/config.yaml), [reviewer instructions](../../../.claude/agents/), [CONTRIBUTING](../../../CONTRIBUTING.md)).

## Decisions

Each decision names what goes and what stays. "Visible" means a line under `## [Unreleased]` in the changelog.

### A. Paths that no user reaches

| ID | Decision | Stays | Visible |
|---|---|---|---|
| A1 | **Remove the reference inventory.** `verify.Verify` loses its `ref` parameter; the reference comparison, its nine reason codes (`reference_*`), the spec requirement "Reference inventory comparison" and the reference part of the test fixtures go. Production always passed `nil`. | The tests that show that a swapped passkey passes without detection, as evidence of the standing limits. The limits `credential_identity_not_checked` and `attachment_content_not_checked`, with wording that no longer mentions a reference inventory in [limitations](../../user/limitations.md). | no |
| A2 | **Remove the listing of per-run profiles of earlier versions.** `profile.Leftovers`, `Leftover`, `ParseName`, `FormerLocation`, `NamePrefix`, `Store.FormerLocation`, `run.Deps.Leftovers`, `Outcome.Leftovers.Profiles` and `ProfilesErr`, the report lines "Leftover profile" and "Leftover profiles: not listed", the spec requirement "Leftover profiles are reported and never removed" and the paragraph in [security](../../user/security.md#leftovers) go. Only development builds between 18 November and 6 December 2026 created such profiles; `v0.1.0-rc.1` already used the kept profile. The maintainer checks the own systems once before. | The listing of `.partial` generations in the target. | no |
| A3 | **Keep the check for Windows shell characters** in the server and email address. Windows will be shipped, and npm installs `bw` as `bw.cmd`, which runs through `cmd.exe`. | All of it. | — |

### B. Rare special cases folded into one rule

| ID | Decision | Stays | Visible |
|---|---|---|---|
| B4 | **Kept profile: one rule.** A kept profile is used only when it is complete, the version query succeeds and `bw status` reports unauthenticated for the same server. In every other case it is removed and created once anew. Gone: the logout of a profile found logged in with its second status query, the report lines "found logged in" and "logged out first", ending the run on another server, the owner and hard link walk (`checkOwned`), the loop in `run.prepare` and the five replacement reasons (one line "replaced, the kept profile could not be used" remains). `bw logout` clears local state only and calls no server endpoint ([code notes of 15 November 2026](../../research/bw-cli-code-notes-2026-11-15.md), item 10), so removing the directory has the same effect on the tokens. The price is one new device entry on the server after a killed run. | The lock per profile, one profile per server, the `data.json` check after the version query (it keeps `bw` off the user's own profile), resetting the mode to 0700, teardown. | yes, Changed |
| B5 | **Logout: logged out or not.** After the logout the run asks one question: is `bw` logged out (the logout succeeded, or `bw status` without the session key reports unauthenticated)? Yes keeps the profile, no removes it. The report line is "ok", "not needed" or "failed (<reason>)", with the reason as text. A second Ctrl-C ends the logout like the limit. Gone: the six `LogoutResult` values, the class mapping in `bwcli.Logout`, the causes `errLogoutLimit` and `errLogoutSkipped` as separate results, the state `inTeardown`, `logoutDone` and `logoutSkipped`, the hook `logoutReturned`, and `Logout.SessionForgotten`, which nothing reads. **Exit status 4 only for a profile that could not be removed**; a failed logout with a removed profile follows the verdict (0 or 3). | The logout after every login attempt, the limit of 10 seconds, the report of the failure, exit status 4 for a profile left on disk. | yes, Changed |
| B6 | **Login retry: keep the question, drop its timing rule.** The question "Login failed. Try again? [Y/n]" stays. The grace of 200 ms after the end of input goes, because its reason, a second interrupt that would skip the logout, goes with B5. The logout before the next attempt follows the rule of B5. **One rule replaces `endedAtAPrompt`:** a login that `bw` refused with an exit code is offered again; every other login failure ends the whole call, also the later accounts. The distinction between `bw` 2026.10.1 and 2026.11.1 goes. | At most three attempts, the same profile across attempts, the number of attempts in the report. | yes, Changed |
| B7 | **Keep the stray file check** after every `bw` command. It guards the plaintext boundary of [ADR 0006](../../decisions/0006-secret-boundary.md): without `--raw`, `bw` writes exports and attachments into its working directory. Gone: the requirement "A core file left by bw ends the run" in `backup-run`, a special case of "bw writes a file" in `bw-invocation` (its test moves there as a scenario), and the separate replacement reason for a non-empty working directory, which B4 covers. | The check, and teardown that does not keep a profile with a file in its working directory. | no |

### C. Maintenance and surface

| ID | Decision | Stays | Visible |
|---|---|---|---|
| C8 | **Unknown export keys: a test only.** The known-key list and its comparison move into the tests: the Vaultwarden suite fails on a key path this project does not know, which shows a new field when the pinned `bw` moves. Gone from the product: the warnings `export_key_unknown`, `export_key_unknown_omitted` and `export_item_type_unknown`, `MaxUnknownKeyPaths`, the `<other>` rule, the three spec requirements, and the narrow exceptions for key paths in "Report holds no vault content and no bw text" (`backup-run`) and "Failures carry a class and no CLI text" (`bw-invocation`). [ADR 0007](../../decisions/0007-bw-versions.md) is updated: export differences are detected when the pin moves, not at run time; a user with a newer `bw` relies on the checks that decide the verdict. The maintainer took this decision on 20 December 2026. | Byte-for-byte storage of every export; items of an unknown type stay unverified through the format check. | yes, Removed |
| C9 | **Keep both backup commands** ([ADR 0011](../../decisions/0011-backup-commands.md) unchanged). Gone: the hint for the former flag `--account` with `formerAccounts`, which no release had (it existed on 9 and 10 December 2026 only). **Account names start with a letter or a digit**; then the handling of `--` and "flags come before the account names" goes, and such a call is an ordinary unknown flag. [ADR 0010](../../decisions/0010-configuration-format.md) gains one sentence. | The hints that name the other command for its flags. | yes, Changed |
| C10 | **Development tools.** Remove `internal/tools/loginprobe` and the section "Manual Login Exercise" of the test strategy; the research notes stay unchanged. Cut `repocheck changelog` to two checks: `## [Unreleased]` comes first, and entries stand under the six headings only (the semantic-version ordering goes). Cut `skipreport/workflow_test.go` to the check that every `uses:` is pinned to a commit SHA and to the permissions of the three jobs of `release.yml`, which the scenario "Permissions" of `release-distribution` requires (maintainer decision of 20 December 2026, when the plan of session 6 was written). Keep `cloudcheck`, with shorter tests; it is run when the maintainer sees a need, not before every release. | `repocheck fmt`, `keys`, `notices`, `release-tag`, `release-notes`; the skip report itself; the permission check of `release.yml`. | no |

### D. Documents and structure

| ID | Decision |
|---|---|
| D1 | **[testing](../../development/testing.md) becomes the test strategy only**, about 200 to 300 lines: fixtures, fake `bw`, Vaultwarden suite, skip report and the instructions of the manual exercises. The tables of spec scenario coverage go; tests carry the name of their scenario, and the code reviewer checks that. The records of test and CI runs go. The results of manual exercises that other pages cite (backup exercise of 18 November 2026, Cloud and Windows exercise of 19 December 2026, and the like) move to dated notes under `docs/research/`, and the links follow. |
| D2 | **[architecture](../../development/architecture.md) shows the current state**: rules, flow and components without the history in their status column. The roadmap becomes a short list of open items (such as `--json`, progress per attachment, an exit status for an aborted run, FAT and exFAT, the Windows experiment, comparing two generations). "Expected decisions" goes; the [ADR index](../../decisions/README.md) covers it. |
| D3 | **The user pages describe the current state** without dates and history ("since 21 November 2026", "earlier versions"). Evidence stays a link into `docs/research/`. Each change of A to C updates its sections; one pass at the end covers the rest. |
| D4 | **Comments and test file names**, after the changes of A to C: the 479 references such as "design D5 of the change …" and "review of …, finding C3" in Go files become the reason in one sentence or go; a reference to a design stays only where the reason is too long for a comment. Test files named after changes (`reviewfix_test.go`, `hybrid_test.go`, `kept_test.go`, …) get names after behavior. |
| D5 | **Specs consolidated at the end**: the requirements "Report names …" of `backup-run` merge, and scenarios that `backup-run` and `bw-invocation` both state stay in one of them. No behavior changes. |

## Order of the sessions

The order puts the document cut first, so that later changes no longer maintain coverage tables and run records, then the removals with the least risk, then the changes of behavior. The visible changes of B5, B6 and C9 change exit statuses, the call over several accounts and the names a configuration file accepts; scripts will rely on them, so they land before `v0.1.0`.

| Session | Kind | Content | Vaultwarden suite |
|---|---|---|---|
| 1 | infrastructure plan | D1, D2 | no |
| 2 | OpenSpec change `remove-unreleased-paths` | A1, A2, C9 | no; the report lines of A2 do not appear in it |
| 3 | OpenSpec change `export-keys-in-tests` | C8 with ADR 0007 | yes, the suite takes over the key check |
| 4 | OpenSpec change `simple-kept-profile` | B4, B7 | yes |
| 5 | OpenSpec change `simple-logout-and-retry` | B5, B6 | yes |
| 6 | infrastructure plan | C10 | no |
| 7 | OpenSpec change `consolidate-specs` | D5, and the pass of D3; the requirement "The changelog keeps one form" of `release-distribution` cut to the two checks of C10, without the scenarios "Versions out of order" and "Version twice" (maintainer decision of 20 December 2026: session 6 cuts the check first) | no |
| 8 | infrastructure plan | D4 | no |

Session 6 depends on nothing and may run at any time. Sessions 4 and 5 touch `internal/run` and teardown; they stay in this order, because B4 removes the logout of a profile found logged in, which B5 would otherwise have to rework.

Each change names in its design what it removes, and a decision that turns out not to hold during implementation goes back to the maintainer instead of being reinterpreted.

## Left open

All eight sessions are done. Session 8 ([PR #38](https://github.com/sercxanto/bw-takeout/pull/38)) left two points open. Each is a code change, which its plan did not allow:

- The field `scoped` of the verifier in `internal/verify/verify.go` is filled but read nowhere. Its last reader, `referenceAttachments`, went in session 2. Remove the field and the loop that fills it.
- The exit status constant `ExitIncompleteTeardown` (`internal/report/report.go`, `exitIncompleteTeardown` in `cmd/bw-takeout/main.go`) has kept its old name. Since session 5 it stands only for a profile that could not be removed, not for an unfinished logout. The design of `simple-logout-and-retry` (D3) left the rename to session 8, but that plan renamed no identifiers.

## How to start a session

The column "Kind" decides the way. The two ways are separate: neither creates the entries of the other. Superpowers is loaded in every session as a plugin; that does not make a session an infrastructure plan. This document replaces Explore and brainstorming for every session, so the first message says that the decisions are taken.

| Kind | First message of the session | What it creates | Next sessions |
|---|---|---|---|
| OpenSpec change (sessions 2, 3, 4, 5, 7) | `/openspec-propose` with: "Change `<name>`, session `<n>` of docs/superpowers/specs/2026-12-20-consolidation-design.md. The decisions are taken there: no Explore, no brainstorming." | a change under `openspec/changes/<name>/` with proposal, design, tasks and spec delta | the maintainer reviews the artifacts; then a new session with `/openspec-apply-change <name>`, which ends with the two independent reviews; then `/openspec-archive-change <name>` |
| infrastructure plan (sessions 1, 6, 8) | "Write the plan for session `<n>` of docs/superpowers/specs/2026-12-20-consolidation-design.md with superpowers:writing-plans. That document is the design: no brainstorming." | a plan under `docs/superpowers/plans/` | a new session that runs the plan with superpowers:executing-plans; an independent review only when the maintainer asks for one with superpowers:requesting-code-review |

The names of the OpenSpec changes are those of the table above.

## Out of scope

- The archive format version 1, publishing, offline verification and the Vaultwarden suite.
- The original research reports under `docs/research/`, which stay unchanged as evidence.
- New features from the roadmap.
