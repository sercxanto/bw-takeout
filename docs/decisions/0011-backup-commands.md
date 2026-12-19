# Backup Commands

Status: accepted

Accepted by the maintainer on 19 December 2026.

## Context

A backup can take its inputs in two ways: from flags that describe exactly one account, or from the configuration file of [ADR 0010](0010-configuration-format.md), which names any number of accounts. A user with several accounts wants one call that backs them up one after the other and ends with one status. One command with both forms needs rules such as "required without `--account`" in its help, and only the form with the file can cover several accounts. Scripts and scheduled jobs will call these commands once a release exists, so their names and the meaning of a call without arguments are hard to change later.

## Decision

- **Two commands.** `bw-takeout backup` takes its inputs from the configuration file only. `bw-takeout backup-standalone` takes them from flags only (`--server`, `--target`, `--recipients-file`, `--email`, `--bw`, `--ca`, `--organization`), reads no configuration file, takes no argument and backs up one account. An input flag given to `backup`, and an argument or `--config` given to `backup-standalone`, are usage errors that name the other command.
- **Account names are arguments.** `bw-takeout backup home club` backs up `home` and then `club`, in the order given, each in a run of its own. A name given twice is a usage error. The former flag `--account` is a usage error that shows the new form.
- **No names means every account, in the order of the file.** `bw-takeout backup` without a name backs up every account of the file in the order in which its sections appear. A file without accounts is then a usage error.

The details are in the design of the change multiple-accounts, decisions D1, D2 and D7.

## Alternatives

- **One command with a repeatable `--account`.** The roadmap planned it. The help keeps two forms with rules between them, and only one of the two forms can cover several accounts.
- **One command, account names as arguments, flags when no name is given.** Shorter calls, but the two forms stay mixed in one usage text.
- **`backup-adhoc`, `backup-single` or `backup-direct` as the name of the flag command.** `backup-standalone` says that the flag way stands on its own without any file; "single" invites `backup-single home` for one account of the file.
- **`--all`, and names required otherwise.** The regular call should be the shortest one.
- **All accounts in alphabetical order.** The user could not choose which account comes first.

## Consequences

- The command names and the meaning of `backup` without names are hard to change once a release exists: reversing "no names means all" would silently change what an existing script backs up.
- The order of the account sections in the configuration file gains a meaning: it is the order of a call without names. ADR 0010 is not changed; no key is added, renamed or removed.
- A call without names backs up every account of the file, also one that the user meant to leave out. A key to leave an account out is a possible later change.
- The flag way keeps working without any file, under a new name.
