# Design

## Context

This is session 7 of the [consolidation](../../../docs/superpowers/specs/2026-12-20-consolidation-design.md). Decisions D5 and D3 and the row of session 7 are taken there; this design says how they are carried out and does not reopen them. A decision that turns out not to hold during implementation goes back to the maintainer. See proposal.md for the motivation.

Constraints that shape the approach:

- **OpenSpec 2.3.0 merges a MODIFIED requirement only when it keeps every scenario** of the current block. Archiving fails otherwise ("current spec contains scenario(s) not present in the modified block"). A REMOVED and an ADDED requirement of the same name are refused as a conflict. Dropping a scenario therefore means removing the requirement and adding it again under another name, as `simple-kept-profile` did with "Profile directories are readable by the owner only".
- **`openspec validate --strict` flags a requirement description over 500 characters** in an ADDED requirement and in the main spec. Every description of the current specs is below 450 characters, and all eleven specs pass strict validation. "Report shows how the run ended" already has 495 characters and "Report shows the setup and the leftovers" 418.
- **The tests name their scenarios** (D1 of the consolidation), for example `// Scenarios "Valid address" and "Flags without an email address".` in `cmd/bw-takeout/account_test.go`. A few comments also name a requirement: `internal/report/report_test.go` ("Report names the crash dump protection", "Report names the state of the profile"), `internal/bwcli/ops_test.go` ("Server address is checked before use"), `internal/bwcli/email_test.go` ("The email flag names the login address") and `internal/tools/repocheck/changelog_test.go` ("The changelog keeps one form").
- **The changelog check of session 6** (`internal/tools/repocheck/changelog.go`) makes two checks: `## [Unreleased]` is the first level-two section, and every entry stands under one of the six headings, with no other heading in a section. It no longer reads the version or the date of a heading. `TestChangelogForms` already has the case "unreleased not first".

The archive of this change was tried on a copy of `openspec/`: it applies with 6 added and 9 removed requirements, `backup-run` goes from 40 to 37 requirements, and `openspec validate --specs --strict` passes on the result.

## Goals / Non-Goals

**Goals:**

- Fewer report requirements in `backup-run`, each scenario kept under its name, so that no test needs a new name.
- Each scenario that `backup-run` and `bw-invocation` both state stays in one of them.
- The changelog requirement states what the check does.
- The user pages state the current state, with their evidence as links.

**Non-Goals:**

- Any change of behavior, report text, exit status or test logic.
- Merging within other capabilities, or between `bw-profile` and `backup-run`; D5 names `backup-run` and `bw-invocation` only.
- The four requirements "Report shows …" and "Report holds no vault content and no bw text".
- The development pages (session 1), the comments and test file names in Go code beyond the citations this change breaks (session 8, D4), and the research notes, which stay unchanged as evidence.

## Decisions

### D1. Six report requirements become three, by their place in the report

| New requirement | Takes from |
|---|---|
| Setup lines name the crash dump protection, the profile and a certificate authority file | "Report names the crash dump protection", the setup part of "Report names the state of the profile", "Report names the certificate authority file of the configuration file" |
| Report names a failed check | "Report names a failed check of a run with a configuration file", "Report names a failed account check" |
| Last lines name the login attempts and the profile | "Report names the login attempts", the last line of "Report names the state of the profile" |

The order follows the report: setup lines before the login, the failure that ended the run, then the login attempts and the teardown lines at the end (`report.Writer.Final`). The sentences of the old requirements continue word for word, with two exceptions that keep their meaning. The state of the profile is split between the setup lines and the last lines. "A run with one login attempt SHALL report the login as before" becomes "SHALL hold no statement about login attempts for a run with one", which is what its scenario "One attempt" says, without the reference to an earlier version. The new descriptions have 484, 407 and 272 characters.

*Alternative: fold them into "Report shows the setup and the leftovers" and "Report shows how the run ended".* Rejected. The second already has 495 characters, and the first would pass 800. Strict validation would fail on the main spec, and cutting existing text to fit risks a change of meaning in a change that promises none. *Alternative: one requirement "Report names …".* Rejected for the same length, and because it would mix three places of the report.

### D2. Which scenarios count as stated twice, and which copy stays

A pair counts as stated twice when both scenarios have the same trigger and the same outcome, so that one test could serve both. The copy that states more stays.

| Removed | Stays | Why that copy |
|---|---|---|
| `bw-invocation` "Address without HTTPS" | `backup-run` "Server address not HTTPS" | it also states the usage status |
| `bw-invocation` "Address that bw stores as no address" | `backup-run` "Address of the Cloud without a host" | it also states the usage status and that the usage text names `https://vault.bitwarden.com` |
| `backup-run` "Valid address" | `bw-invocation` "Login with an address" | it states the exact argument and that no master password, method or code is one |

Pairs that were compared and stay, because each side states something the other does not:

- "Login without a terminal": the login is refused without a process (`bw-invocation`), and the second account is not started (`backup-run`).
- "Interrupt at the password prompt" (terminal state restored) and "Interrupt at a prompt of bw" (no question).
- "Flags without an email address" (`backup-run`, the account is not checked after the sync) and "Login without an address" (`bw-invocation`, no argument).
- "Organization ID that starts with a dash" (`bw-invocation`) and "Organization ID not a UUID" (`backup-run`, the value `../x` and the usage status).
- "Failed organization export with a name in the error text" (`bw-invocation`, no sentinel) and "Organization export failed" (`backup-run`, phase, operation and class in the report).
- "bw leaves a core file", which only `bw-invocation` states since `simple-kept-profile`.

The requirement texts stay where they are: "Only a checked server address reaches bw" keeps its sentence that any other address is refused, because `bwcli` refuses it on its own, and `TestAddressWithoutHTTPS` and `TestRefusedServerAddresses` keep testing that sentence. They stay unchanged; their comment names the new requirement. The same holds for `TestEmailFlag`, which still shows that a valid address is accepted.

### D3. A scenario is dropped by a new requirement name

Following the constraint above, three requirements are removed and added again:

| Removed | Added | Text |
|---|---|---|
| `backup-run` "The email flag names the login address" | "The email flag is checked before the first bw process" | unchanged |
| `bw-invocation` "Server address is checked before use" | "Only a checked server address reaches bw" | unchanged |
| `release-distribution` "The changelog keeps one form" | "The changelog starts with Unreleased and uses six headings" | D4 |

Each new name says what the remaining scenarios check. Archive appends an ADDED requirement at the end of its spec, so these three and the three of D1 move to the end of their spec. The Purpose sections stay as they are.

*Alternative: edit `openspec/specs/` by hand and keep the old names.* Rejected: the main specs change only through an archived delta, which keeps the record in `openspec/changes/archive/`.

### D4. The changelog requirement states the two checks of C10

The text names the first section and the six headings, and the three ways the check fails: another section first, another heading, an entry outside the headings. These are the messages of `parseChangelog` and `checkBody`. "Well-formed file" and "Unknown heading" stay word for word. "Unreleased not first" is added for the first check, which `TestChangelogForms` already tests under the case "unreleased not first"; that case gets the scenario name in its comment. "Versions out of order" and "Version twice" go, as the maintainer decided on 20 December 2026. No code changes: session 6 already cut the check.

The form `## [<version>] - <YYYY-MM-DD>` stays the instruction of [releases](../../../docs/development/releases.md), step 3, and "The release text is the changelog section" still needs a section for the version. Neither is checked by the changelog check any more, and neither needs to be: a missing section stops the release workflow.

### D5. The pass over the user pages (D3 of the consolidation)

Rules, applied to the six pages under `docs/user/`:

1. **History goes.** A sentence about when something began or what earlier versions did goes, or becomes a statement of the current state: "since 21 November 2026 by two automated runs" becomes "by two automated runs"; "Versions before the kept profile added one entry per run." goes; "and, before 17 November 2026, with age 1.2.1 for native recipients" goes.
2. **Dates leave the running text; the evidence stays a link.** A link to a note under `docs/research/` keeps its target, and its label names the source rather than its date: "[code notes of 24 November 2026]" becomes, for example, "[code notes on `bw` 2026.11.1]", and "[exercise of 19 December 2026]" becomes "[Cloud and Windows exercise]". "That is one account on one afternoon" and similar statements of the amount of evidence stay.
3. **Versions stay.** The versions of `bw`, age and Vaultwarden a statement was checked with are the current limit of the evidence and stay, as do the version names `v0.1.0-rc.1` and `v0.1.0` of the release pages.
4. **Examples stay.** Generation names such as `bw-takeout-20261114T170000Z-1a2b3c4d`, the output of `--version` and pseudo-versions are examples, not dates of the program.
5. **A contradiction with the current state is corrected.** Found so far: [usage](../../../docs/user/usage.md) ends its first paragraph with "Windows is untested", while [limitations](../../../docs/user/limitations.md) and [installation](../../../docs/user/installation.md) describe the Cloud and Windows exercise; [security](../../../docs/user/security.md) links the backup exercise under the label "testing".

Places found with `grep -n -E '20(25|26)|[Ss]ince |[Ee]arlier|[Bb]efore the kept|before [0-9]'`: installation (the install of 11 December, the first macOS install, the exercise of 19 December), usage (first paragraph), recovery (age 1.2.1), security (first paragraph), limitations (verification, account check on the Cloud, organizations, the device entry, Ctrl-C and the logout, Windows, the target file systems). configuration.md has no such passage. The apply session runs the same search again and goes through every hit.

### D6. What the change makes unnecessary

- **Specs:** nine requirements (six report requirements and three renamed ones) and five scenarios: "Address without HTTPS", "Address that bw stores as no address", "Valid address", "Versions out of order", "Version twice". Nothing else depended on them.
- **Tests:** none. No test tests only a removed scenario: the two server address tests and `TestEmailFlag` test the requirement texts that stay (D2), and session 6 removed the order and duplicate tests of the changelog. Comments that cite a removed requirement or scenario are updated (tasks 2.1).
- **Code and documentation:** none beyond D5. No user page or development page names a removed requirement or scenario; the consolidation design and the plan of session 6 name "The changelog keeps one form" as the record of the decision and stay unchanged.

### ADR criteria

No ADR. The change makes no lasting decision that is hard to reverse, changes no integration boundary and fixes no security assumption; it rewrites the description of the current behavior.

## Risks / Trade-offs

- [A merged requirement changes the meaning of a sentence] → The sentences continue word for word except for the two named in D1; the review compares the removed and the added blocks side by side, and every scenario keeps its text.
- [The renamed requirements move to the end of their spec, away from their neighbors] → Accepted for a spec that is read by search; the scenario names, which the tests cite, do not change.
- [The D5 pass drops evidence together with a date] → Every link into `docs/research/` stays; task 3.7 counts the links per page before and after, and a statement keeps the versions it was checked with.
- [A comment in a test still names an old requirement] → Task 2.2 searches every old name in Go files and documents outside the archive and the consolidation records.

## Review

- C0 (code review): no findings. The reviewer re-ran the archive on a copy and the old-name and date searches, and read the reworded passages; the wording "1, 4, 3, 0" and "a successful `verify` of that backup" were listed as theoretical, and nothing changes.
- S1 (security review): no findings. Observation, theoretical and rejected: the workflow tests of session 6 no longer check `persist-credentials`, `pull_request_target`, secrets and top-level permissions outside `release.yml`. That cut is a decision of session 6 and not part of this change; the workflows are unchanged and still set both.
