# Proposal

## Why

Twenty changes each added their own report requirement to `backup-run`, so that the report is now described in ten requirements, six of them named "Report names …", each with a sentence on the setup lines or the last lines. Some scenarios are stated twice, once for the command in `backup-run` and once for the invocation in `bw-invocation`. The requirement "The changelog keeps one form" of `release-distribution` still asks for a version order and unique versions, which session 6 removed from the check. The user pages still carry dates and history. Decisions D5 and D3 of [the consolidation design](../../../docs/superpowers/specs/2026-12-20-consolidation-design.md), and its row for session 7, settle what changes. This change carries them out as the last spec change before `v0.1.0`. No behavior changes.

## What Changes

- **Report requirements merge (D5).** The six requirements "Report names …" of `backup-run` become three, one for each place in the report: the setup lines (crash dump protection, profile state, certificate authority file of the configuration file), a failed check (of a run with a configuration file, and the account check), and the last lines (login attempts, profile kept or removed). Their text and every scenario continue with the scenario names unchanged. The four requirements "Report shows …" stay as they are.
- **Scenarios stated twice keep one copy (D5).** "Address without HTTPS" and "Address that bw stores as no address" of `bw-invocation` repeat "Server address not HTTPS" and "Address of the Cloud without a host" of `backup-run`, which also state the usage status and the usage text; the `backup-run` copies stay. "Valid address" of `backup-run` repeats "Login with an address" of `bw-invocation`, which also states the exact argument and that no secret is one; the `bw-invocation` copy stays.
- **The changelog requirement matches its check (C10).** It states the two checks that remain: `## [Unreleased]` comes first, and entries stand under the six headings only. The scenarios "Versions out of order" and "Version twice" go. The scenario "Unreleased not first" names a case the check already tests.
- **Three requirements get new names.** A delta can drop a scenario only by removing a requirement and adding it again under another name, so "Server address is checked before use", "The email flag names the login address" and "The changelog keeps one form" continue under new names, with their text otherwise unchanged except for the changelog requirement.
- **The user pages describe the current state (D3).** The pass removes dates from the running text and the history of the program ("since …", "versions before …", what was tested "before" a date) from the six pages under `docs/user/`. Evidence stays a link into `docs/research/`, with a label that names the source rather than its date. A statement that contradicts the current state, such as "Windows is untested" in usage, is corrected.
- **Not visible:** no line in the changelog. The program, its output and its exit statuses stay as they are.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `backup-run`: removes "Report names the crash dump protection", "Report names the state of the profile", "Report names the login attempts", "Report names a failed check of a run with a configuration file", "Report names the certificate authority file of the configuration file" and "Report names a failed account check"; adds "Setup lines name the crash dump protection, the profile and a certificate authority file", "Report names a failed check" and "Last lines name the login attempts and the profile" with their text and scenarios. "The email flag names the login address" is removed and continues as "The email flag is checked before the first bw process", without the scenario "Valid address".
- `bw-invocation`: "Server address is checked before use" is removed and continues as "Only a checked server address reaches bw", without the scenarios "Address without HTTPS" and "Address that bw stores as no address".
- `release-distribution`: "The changelog keeps one form" is removed and continues as "The changelog starts with Unreleased and uses six headings", with the two checks of C10, without the scenarios "Versions out of order" and "Version twice", and with the scenario "Unreleased not first".

## Impact

- **Specs:** the three capabilities above. No other spec changes; `bw-profile` and the remaining capabilities are outside D5.
- **Code:** none. Test comments that name a removed or renamed requirement or scenario name the new place: `internal/report/report_test.go`, `cmd/bw-takeout/account_test.go`, `internal/bwcli/ops_test.go`, `internal/bwcli/email_test.go` and `internal/tools/repocheck/changelog_test.go`. The tests themselves stay; a test that named a removed scenario still tests the text of its requirement.
- **Documentation:** [installation](../../../docs/user/installation.md), [configuration](../../../docs/user/configuration.md), [usage](../../../docs/user/usage.md), [recovery](../../../docs/user/recovery.md), [security](../../../docs/user/security.md) and [limitations](../../../docs/user/limitations.md) (D3). The research notes under `docs/research/` stay unchanged. The development pages and the comments in Go code are sessions 1 and 8.
- **ADRs:** none affected; no new ADR, because nothing changes at an integration boundary or in a security assumption.
- **Unchanged:** every behavior, the report lines, the exit statuses, the archive format, publishing, offline verification and the Vaultwarden suite.
- **Open evidence:** none. The change rests on the current specs, the tests that already carry the scenario names, and the check of session 6.
