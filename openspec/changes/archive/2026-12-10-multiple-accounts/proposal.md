# Proposal

## Why

With the configuration file of `named-accounts`, one call backs up one account: a user with several accounts calls `bw-takeout backup --account <name>` once per account and collects the exit statuses and reports by hand. The explore session of 7 December 2026 ordered the path to regular use with several accounts: a retry of a refused login (done with `login-retry`), a configuration file with named accounts (done with `named-accounts`), then one run over several accounts. This change is the third step. The explore session of 9 December 2026 settled its shape with the maintainer, who backs up several accounts regularly.

The same session found that the two ways of giving inputs differ in what they can do once a run covers several accounts: flags describe exactly one account, the file names any number. One command with two exclusive forms already needs rules such as "required without `--account`" in its help. The maintainer chose two commands, while no release exists and no script outside the project depends on the call.

## What Changes

- **BREAKING: `bw-takeout backup` takes its inputs from the configuration file only.** Account names are arguments: `bw-takeout backup home club` backs up these accounts in the order given. Without a name, it backs up every account of the file in the order the sections appear in it. `--config` stays. The flag `--account` is removed; a call with it is a usage error that shows the new form.
- **BREAKING: the flag-only way becomes `bw-takeout backup-standalone`.** It takes the flags `backup` takes today without a configuration file (`--server`, `--target`, `--recipients-file`, `--email`, `--bw`, `--ca`, `--organization`), backs up one account and behaves as `backup` with flags does today. It reads no configuration file and takes no account name. `bw-takeout backup` with an input flag is a usage error that names `backup-standalone`.
- **Checks of every account come first.** Before the first `bw` process, `backup` checks the inputs of every account it will back up. An account that fails a check is skipped, named at the top of the output, and the others are backed up. A mistake in the configuration file, an unknown or repeated account name, or a file without accounts still ends the whole call as a usage error before any check.
- **One account failing does not stop the others.** A refused login, a declined retry, a failed snapshot or a failed verdict ends that account only; the run goes on with the next. An interrupt ends the whole call: the current account tears down as today, and accounts not yet started are not started.
- **A header names each account before its login**, on standard error and in the report: its position, its name, its login address and its server, such as `Account 2 of 3: club, alice@club.example.org on https://vault.bitwarden.com`.
- **A summary closes a run over more than one account**, with one line per account: its result and its generation or the reason it has none. A run over one account ends as today.
- **The exit status of `backup` is the worst status of its accounts**, ranked 1 before 4 before 3 before 0. The statuses keep their meaning for the account they come from.
- **Unchanged:** the configuration format and its keys (ADR 0010), the archive format and the manifest, the profile per server and its lock, the login retry per account, the account check, `verify`.

Out of scope: a key in the file that leaves an account out of the run without names, parallel runs over accounts, reading the master password from anywhere but the terminal, configurable time limits, a machine-readable report, and an exit status that tells an aborted run from a failed verdict.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `backup-run`: "Backup inputs are flags", "Organizations are chosen by flag" and "The email flag names the login address" apply to `backup-standalone`. "The account flag replaces the input flags" is removed. New requirements: "Two backup commands", "Accounts of a call are named as arguments", "Every account is checked before the first bw process", "Accounts are backed up one after the other", "An interrupt ends the remaining accounts", "A header names each account before its login", "A summary closes a call over several accounts" and "Exit status of a call over several accounts".
- `backup-config`: "The configuration file has a default location" and "Accounts are sections with restricted names" speak of account names as arguments instead of the account flag, and "Flags keep their meaning without a file" applies to `backup-standalone`. The new requirement "Without names every account is backed up in the order of the file" also makes a file without accounts a usage error for a call that names none.

## Impact

**Product requirements addressed** ([requirements](../../../../docs/product/requirements.md)): multiple accounts and servers are part of the expansion goal. Each account keeps its own target, verdict and report lines, so account scope stays attributable.

**Requirements touched without a delta:** each of them now describes the run of one account. A call of `backup` makes one run per account, `backup-standalone` makes one run.

- `backup-run` "Inputs are checked before the first bw process": holds for the run of each account, which checks again right before its first `bw` process.
- `backup-run` "Interrupts end the run and keep teardown", "Report shows the setup and the leftovers", "Report shows how the run ended", "Report names a failed check of a run with a configuration file" and "Exit status of a backup": unchanged for the run of one account.

- `backup-run` "A run against a server in use ends before bw": holds per account; an account whose server another call is using fails and the run goes on with the next.
- `backup-run` "A refused login can be tried again" and "Answers that end the login": unchanged per account. "No" and the end of input end that account; the summary shows it as failed.
- `backup-run` "Core dumps are limited before the first bw process" and "A run that cannot limit crash dumps does not start bw": hold for the whole call. A limit that cannot be set fails the checks of every account.
- `bw-profile` "One kept profile per server": accounts on one server use the profile one after the other, as two separate calls do today.
- `capture-collection` "The account is confirmed after the status": unchanged per account.

**Code:**

- `cmd/bw-takeout`: the commands `backup` and `backup-standalone`, account names as arguments, the hints for the old forms, the usage texts, signals for a call over several accounts.
- `internal/config`: all accounts in the order of the file; a file without accounts.
- `internal/run`: the checks as a step that can run for every account before the first `bw` process; a run over several accounts with the interrupt that ends the remaining ones.
- `internal/report`: the account header on standard error and in the report, the summary, the combined exit status.
- `internal/e2e`: the scenarios call the new commands; one scenario backs up two accounts in one call.

**Documentation to update:**

- `docs/user/usage.md`: the two commands, account names, the order, skipped accounts, the header, the summary and the combined exit status.
- `docs/user/configuration.md`: `backup` without names, the order of the sections, the first example.
- `docs/user/limitations.md`: "One account per run" and the other statements that name `--account`.
- `docs/user/security.md`, `docs/user/recovery.md`, `README.md`, `docs/development/getting-started.md`, `docs/development/integrations.md`: every call of `backup` with flags or `--account`.
- `docs/development/architecture.md`: the flow, the components and roadmap item 5.
- `docs/development/testing.md`: the spec coverage and the Vaultwarden scenario with two accounts.

**Existing ADRs:** [0010 Configuration file format](../../../../docs/decisions/0010-configuration-format.md), accepted, is not changed: no key is added or renamed. The order of the account sections gains a meaning as the order of a run, which the design records. 0001 to 0009 are not touched. A new ADR 0011 records the command structure as proposed, because the command names and the rule that `backup` without names covers every account become hard to reverse once a release exists and scripts call them.

**Open evidence:**

- Whether a kept profile that one account logged out of logs in a second account of the same server without a new device entry for that account. Separate calls against Vaultwarden 1.37.4 suggest it, and Bitwarden Cloud kept one entry per account across logins from one profile ([Cloud spike, addendum](../../../../docs/research/bitwarden-cloud-spike-2026-12-06.md#addendum-of-the-same-day-reusing-one-profile)). The Vaultwarden scenario with two accounts on one server covers it for Vaultwarden.
- A second interrupt between two accounts, and an interrupt at the prompt of `bw` on Windows, keep the gaps that [limitations](../../../../docs/user/limitations.md#interrupting-a-backup) names today.
