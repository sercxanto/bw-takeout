# Design

## Context

See [proposal.md](proposal.md) for the motivation and scope, and the specs of this change for the agreed behavior. The decisions below were taken with the maintainer in the explore session of 9 December 2026 unless a decision says otherwise. This is the state the design builds on:

- **The command line.** `cmd/bw-takeout` knows `backup` and `verify`. `backupFlags` parses both forms of `backup` and tells them apart by `--account`; a second `--account`, an input flag next to it, and `--config` without it are usage errors. `fromFile` calls `config.Load(path, name, dirs)`, which reads and checks the whole file and returns one account.
- **The run.** `run.Run(cfg, deps)` backs up one account and returns an `*Outcome`. It starts its own goroutine that reads `Deps.Signals` (`watchSignals`) and stops it before it returns. `runner.check` sets the crash dump limit (`Deps.LimitCrashDumps`), checks the target, the recipients file, `bw`, the CA file and the Windows shell characters, and lists leftover partial generations. It touches no profile.
- **The report.** `report.Writer` writes progress and the final report to standard output and the interrupt messages to standard error. It keeps the server address of the run as state. `report.ExitStatus(o)` maps one outcome to 0, 1, 3 or 4.
- **The file.** `config.Load` keeps the accounts in a map; the order of the sections is not kept. The library gives the keys in the order of the file (`toml.MetaData.Keys`).
- **Streams.** The prompts of `bw` and the question after a refused login use standard input and standard error, which must be a terminal. Standard output may be redirected.

## Goals / Non-Goals

**Goals:**

- One call backs up several accounts with one login after another, and the call ends with one status a script can test.
- An account that fails costs no other account its backup; an interrupt stops everything.
- The run of one account behaves exactly as a run of `backup --account` does today, so the existing tests of `internal/run` keep their meaning.

**Non-Goals:**

- Running accounts in parallel. Each login needs the terminal, and two accounts of one server share one profile and its lock.
- Reusing a login across accounts, or a shared `bw` process.
- Leaving an account out of a call without names by a key in the file (proposal, out of scope).

## Decisions

### D1: Two commands, the file for `backup`

`backup [--config <file>] [<account>...]` takes everything from the file. `backup-standalone` takes the flags `backup` takes today without `--account` and `--config`, and its code path is the present flag path unchanged. Both commands share `run.Run`, the report and the exit statuses.

`backup` still defines the former input flags and `--account`, only to name them in its error: `--server` gives `bw-takeout: --server belongs to backup-standalone; backup takes its inputs from the configuration file`, `--account home` gives `bw-takeout: account names are arguments now: bw-takeout backup home`. A flag the command never had stays a plain usage error.

Fixed after the review (review of 9 December 2026, C3, and its second round, C1): the hint for the former `--account` names each account once, because `bw-takeout backup home home` is itself a usage error, names the arguments that follow the flag as well, up to a flag that follows them (review of 10 December 2026, C1), and puts `--` before the names when one starts with `-`.

*Alternatives considered (explore session of 9 December 2026):*

- **One command, `--account` repeatable.** The roadmap planned it. Rejected: the help keeps two forms and rules such as "required without `--account`", and only one of the two forms can cover several accounts.
- **One command, account names as arguments, flags without names.** Shorter calls, but the two forms stay mixed in one usage text.
- **Names `backup-adhoc`, `backup-single`, `backup-direct`.** The maintainer chose `backup-standalone`: the flag way stands on its own without any file, and "single" invites `backup-single home` for one account of the file.

### D2: Account names are arguments; none means all, in the order of the file

The arguments after the flags are account names. Go's flag parser stops at the first argument, so a flag after a name would become a name. `backupArgs` therefore refuses any remaining argument that starts with `-` with the message that flags come before the account names, before it checks the names. A name given twice is a usage error that names it. Names given are backed up in the order given.

Without a name, every account of the file is backed up in the order of its sections. `config` gets `LoadAll(path, names, dirs) ([]*Account, error)`: it reads and checks the whole file as `Load` does, then returns the named accounts in the order given, or every account in the order of `MetaData.Keys`, where the first key under `account.<name>` fixes the position of `<name>`. A section written partly with dotted keys keeps the position of its first key. A file without account sections is a usage error for a call without names; with names, the unknown name is the error. `Load` stays for its tests or is folded into `LoadAll`, whichever keeps the code smaller.

This makes the order of the sections meaningful. [ADR 0010](../../../../docs/decisions/0010-configuration-format.md) is not changed: no key is added, renamed or removed, and an existing file reads as before. The design records the new meaning, and `docs/user/configuration.md` states it.

Fixed after the review (review of 9 December 2026):

- C2: a name may start with `-`, as ADR 0010 allows, but such a name could not be given as an argument. After a literal `--` every argument is a name, so `bw-takeout backup -- -x` backs up `[account.-x]`. Before `--`, an argument that starts with `-` stays a usage error.
- C3: the check for a name given twice printed a repeated invalid name, which `config` never repeats. Only valid names are checked for repetition now; an invalid one fails in `config` without its value.

*Alternatives considered:* `--all` and names required otherwise (rejected by the maintainer: the regular call should be the shortest); alphabetical order (rejected: the user cannot choose which account comes first).

### D3: The call layer

A new function in `internal/run`, `RunAll(accounts []Config, d Deps, out Calls) []*Outcome` or similar, owns the call over several accounts. `backup-standalone` keeps calling `run.Run` directly. The call layer:

1. Runs `Check(cfg, d)` for every account: the existing `runner.check` exported as a step that returns its `*Outcome` with a failure in the checks phase or none. It starts no `bw` process and touches no profile, as today. The crash dump limit is set by the first check and confirmed again by each; it is a property of the process, so setting it again is harmless.
2. Reports every skipped account through the progress interface before the first run, with the lines a failed check prints today (`Config:`, `Account:`, the path, `Failed:      checks: ...`), under one heading.
3. Runs each account that passed, in order, with `Run`. `Run` checks again before its first `bw` process, because a target on a removable drive can disappear while an earlier account runs (scenario "Target removed after the first checks").
4. Stops starting runs once an interrupt was seen (D4), and returns one outcome per account, `nil` for an account not started.

*Alternative considered:* the loop in `cmd/bw-takeout`. Rejected: the interrupt between two runs and the order of checks and runs are behavior the spec fixes, and `internal/run` has the test doubles for them (fake `bw`, signals, clock, publisher).

### D4: Signals belong to the call

Today `Run` reads the signal channel the command gives it. With several runs a signal can arrive between two of them, when no run reads the channel; the next run would then read it and end in its checks as interrupted, which the spec does not allow ("An interrupt that arrives between two runs SHALL start no further run").

The call layer reads the process signals itself, in one goroutine for the whole call, and gives each run a channel of its own. While a run is active, it forwards every signal to that run, so the first and the second interrupt work as today. Between runs, it records the interrupt, and the call starts no further run. After each run it also reads `Outcome.Interrupted`, so an interrupt that a run consumed ends the call as well. The interrupt message on standard error and the logout limit stay those of the run; between two runs no logout is pending, so the call prints `Interrupted.` and nothing about a logout.

Changed after the review (review of 9 December 2026, C1 and S1, maintainer decision of 10 December 2026): Ctrl-C at a prompt of `bw` reaches `bw` only, because `bw` reads the terminal in raw mode, so that the terminal sends no interrupt signal; the login stays in the process group of `bw-takeout` (review of 10 December 2026, C2, corrected the reason). `bw` reads the key and ends itself by the signal, the login fails with the class exit and without an exit code, without the question (`refusedByBW`), and the run reports no interrupt. The call started the next account, whose login prompted again; a user who took that prompt for the one of the first account could type the master password of the first account into the login of the second, possibly at another server. The call now ends after such a login as after an interrupt between two runs: once the run has torn down and its report is written, it prints `Interrupted.` and starts no later account. The outcome of the run stays that of a failed login, so its report and the summary name the failure. On Windows `bw` ends there with exit code 1, so the question follows instead, and Ctrl-C at the question ends the call. The spec delta says so in "Accounts are backed up one after the other" and "An interrupt ends the remaining accounts". *Alternative considered:* keeping the next account and documenting the risk (rejected by the maintainer).

Extended after the third round (review of 10 December 2026, S1, maintainer decision of the same day): `bw` 2026.10.1 ends its login at Ctrl-C at a prompt with exit code 0 and no session key (class output). Such a login ends the call as well. `bw` never refuses a login this way, so stopping is the cautious side; a login stopped at the output limit has no exit code and keeps the call going. The code review of the same round also corrected the reason above (C2) and the hint of the former `--account` (C1, see D1).

`RunAll` hands a run's end to the switchboard after `Finish`, so that a message of the call follows the report of the run. A signal that arrives while `Finish` writes waits in the channel of the run and counts as one between two runs.

### D5: The header

Before the setup lines of each account that passed its checks, the call prints `Account <i> of <n>: <name>, <address> on <server>`. `<i>` and `<n>` count every account of the call, also skipped ones, so the numbers match the summary. Name, address and server have passed the checks of the file: the name is ASCII from a fixed set, the address has no control character, and the server is a parsed HTTPS URL; the header still passes them through `printable.Clean` like every other value.

The header goes into the report on standard output, so that a report kept in a file says which account each block belongs to. It is also written to standard error when standard output is not a terminal (`term.IsTerminal` on its descriptor, decided once per call in `cmd/bw-takeout`), so that the person typing a password sees which account `bw` asks for. When both streams are the same terminal, writing it twice would show the line twice; this rule shows it once. The maintainer asked for the header on the terminal and in the report; showing it once on a terminal is this design's reading of that.

`backup-standalone` prints no header: its one account is named by the flags on the same command line.

*Alternative considered:* address only. The maintainer asked for at least the address; the server was added because the same address on two servers is a likely case (Bitwarden Cloud and a self-hosted server).

### D6: The report of a call

The report is the sequence of the per-account reports, each as today, separated by an empty line and led by its header. One `report.Writer` per run, created by the call layer through a factory in `Deps` or by `cmd/bw-takeout`, keeps the per-run state (the server address) from leaking into the next account.

After the last run of a call over more than one account, `report.Summary` prints:

```text
Summary:
  home    verified     /backup/bw-home/2026-12-09T190211Z
  club    skipped      checks: target /media/stick/bw-club does not exist
  work    unverified   /backup/bw-work/2026-12-09T190540Z
  rest    not started
Exit status: 1
```

The result words are `verified`, `unverified`, `failed`, `skipped` and `not started`. A published generation whose logout or profile removal failed adds `, logout failed` or `, profile not removed` after the word. A failed run names its failure with the same text as its `Failed:` line (`failureText`), so the summary holds nothing the report does not already allow ("Report holds no vault content and no bw text"). Names are padded to the longest one. The summary goes to standard output only.

### D7: The exit status of a call

`report.CallExitStatus(outcomes)` ranks 1 before 4 before 3 before 0 and returns the highest. A skipped account and an account not started count as 1. A call over one account returns that account's status, so `backup home` and `backup-standalone` with the same inputs exit alike. Usage errors (2) end the call before any check and never reach this function.

*Alternative considered:* a new status for "some accounts failed". Rejected by the maintainer: scripts keep testing for 0, and the summary says which account needs attention.

### D8: ADR 0011

The command structure gets a new ADR "Backup commands", status proposed: two commands, names as arguments, all accounts without names. The criteria of CONTRIBUTING hold: once a release exists, scripts and scheduled jobs call these commands, and reversing "no names means all" would silently change what such a call backs up. The ADR links ADR 0010 for the file and this design for the details.

## Risks / Trade-offs

- [A call without names backs up an account the user meant to leave out, and asks for its password] → The user names the accounts to back up; the header says which account `bw` asks for, and answering no at the question after a failed login or pressing Ctrl-C costs nothing that was published. A key to leave an account out is a possible later change.
- [Ctrl-C meant to skip one account ends the whole call] → Documented in usage: the answer no after a refused login skips an account, Ctrl-C ends the call. The accounts not started appear in the summary.
- [Decoded copies of the plaintext of an earlier account stay in process memory while later accounts run] → The documents are wiped after each capture as today; decoded strings stay until the garbage collector frees them, which the [security page](../../../../docs/user/security.md#swap-hibernation-and-core-dumps) already names. A call over several accounts lengthens the time such copies can exist. The security page states this; no further measure, because Go offers no reliable way to clear them (roadmap item 6, platform hardening).
- [Profile leftovers of the per-run form of earlier versions are listed once per account] → Accepted: the list is short, appears only on systems that ran an older version, and each block of the report stays complete on its own.
- [An account whose server another call is using fails] → Holds per account as today; the call goes on with the next account, and the summary names the failure.
- [The order of the sections now matters] → An existing file keeps working; only the order of a call without names depends on it, and the documentation says so.
- [Detection of a terminal on standard output differs on Windows] → `golang.org/x/term` covers Windows consoles; a redirected handle is not a terminal there either. The CI tests on Windows run with a redirected standard output and check that the header reaches standard error.

## Migration Plan

No release exists, so no user script needs to change outside this repository. The change updates every call in the documentation, the tests of `cmd/bw-takeout` and the Vaultwarden suite. A call of the old form fails with a usage error that shows the new one (D1). Rollback is reverting the change; no file or archive format changes.

## Evidence

The Vaultwarden scenario with two accounts on one server (task 6.2, 9 December 2026) settled the open evidence of the proposal for Vaultwarden 1.37.4 with `bw` 2026.11.1: the second account logged in with the profile that the first had kept and logged out of, reported it as `reused`, was asked for no new device code, and its device list gained one entry, as the first account's did. Bitwarden Cloud was not tested with two accounts in one call.
