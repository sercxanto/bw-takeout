# Architecture

The fixed integration boundary is the unmodified official `bw` CLI. Decisions and their status are in the [decision index](../decisions/README.md).

## Flow

`bw-takeout backup` takes the accounts of a call from the configuration file (`config`): the named ones in the order given, or every account in the order of the file. The call checks every account before the first `bw` process and skips one that fails, then runs the others one after the other, each in the flow below, and ends with a summary and the highest ranked exit status of its runs. `bw-takeout backup-standalone` takes the inputs of one run from the flags and runs the flow once. An interrupt ends the current run as below and starts no later one, and so does a login that `bw` ended by a signal, as Ctrl-C at its prompt ends it; the call reads the signals itself and forwards them to the active run.

The flow of one run: checks before the first `bw` process → lock and kept profile of the server, version, for a kept profile the status, and a replacement of a kept profile that cannot be used, server and interactive login → sync and inventory → JSON exports and individual attachment downloads → verification result → encrypted archive → published generation → logout, then the profile kept after a logout that left `bw` logged out and removed otherwise. Both commands run this flow in `run` and report it through `report`.

Collecting a capture has two phases:

- **Snapshot**, before the target directory is touched: one forced sync, the freshness check, with an expected address the account check, the role check of the chosen organizations, the four documents and the two organization exports of each chosen organization with their decryption error counts, the source for the manifest and the plan of attachment downloads.
- **Attachments**, inside the write function of the publishing step: one download at a time, each handed to the archive writer and then cleared, with one download result per planned attachment.

`run` calls the snapshot before it touches the target, the attachments inside the write function of the publishing step, and `Snapshot.Wipe` as soon as the capture is parsed. Teardown follows on every path. Personal and organization views are handled separately: the personal exports and the item lists come from the local snapshot, and the organization exports of the chosen organizations from separate reads of the server after it. Their checks run per organization inside the one verdict, and items of organizations that are not chosen are outside the scope ([ADR 0008](../decisions/0008-organization-export.md)).

## Rules

1. Only one component knows `bw`. Everything else works against an interface and is testable with a fake.
2. Verification is a pure function over a captured data model.
3. Plaintext exists only in process memory and inside the encryption stream. This program writes none of it to a file, but the operating system can still put process memory on disk: swap, hibernation and core dumps (see the [security page](../user/security.md#swap-hibernation-and-core-dumps)). On Linux and macOS the core file size limit of the run is zero before the first `bw` process starts and is inherited by every `bw` process, and on Linux the run process is not dumpable (`crashdump`). Windows is not limited.
4. Only one component touches the target directory, and it only creates new names.

## Components

| Component | Responsibility | Status |
|---|---|---|
| `bwcli` | Start `bw`, build the child environment from an allowlist, report the version and the SHA-256 of the executable without judging them ([ADR 0007](../decisions/0007-bw-versions.md)), pass the session key to child processes only, collect stdout in memory, count decryption error lines, classify failures without CLI text, run the interactive login, with the email address as its only argument besides the options when the run has one | tested against a fake `bw`; CI on Linux, macOS and Windows; the login by hand and in the Vaultwarden suite |
| `profile` | One kept CLI profile per server, named after the normalized server address, in a state directory of the user; an exclusive, non-blocking lock per profile (`flock` on Linux and macOS, `LockFileEx` on Windows); replacement of a profile that cannot be used, at most once per run; teardown that keeps the profile after a clean logout and removes it otherwise ([ADR 0006](../decisions/0006-secret-boundary.md)) | tested in the dev container and in CI on Linux, macOS and Windows, including the lock and the location of each platform; the Vaultwarden suite checks that two runs keep one device entry, and that a profile left logged in is replaced with one new device entry |
| `capture` | Capture model and parsers for four documents, with the default and the archived item list as separate documents, decryption error counts per document and download, attachment file names for the manifest, and the one function that decides which attachments are expected | tested with synthetic fixtures; CI on Linux, macOS and Windows |
| `collect` | Collect one capture from a logged-in client in two phases: forced sync, freshness check, account check, documents, download plan, then attachment downloads with retries and classification of failures. Works against an interface that `bwcli.Client` satisfies | tested against an in-memory vault and the fake `bw`; CI on Linux, macOS and Windows |
| `verify` | Turn a capture into a verdict with reasons per ID, over the combined listing of both item lists, including decryption error lines | tested with synthetic fixtures and their variants; the Vaultwarden suite checks an intact and a tampered vault |
| `manifest` | Format version, creation time, source, versions, entry sizes and hashes, embedded verification result | tested; CI on Linux, macOS and Windows |
| `archive` | Write and read the age-encrypted tar stream with four captured documents, recovery instructions, recipient and identity parsing | tested, with recovery by the real `age` and `tar` commands; CI on Linux, macOS and Windows |
| `publish` | Create a new partial generation directory exclusively, flush, publish by verdict without replacing, list leftover partial generations | tested with a fault-injecting file system and a killed process; CI on Linux, macOS and Windows; not run on FAT or exFAT |
| `crashdump` | Set the soft and the hard core file size limit of the process to zero on Linux and macOS, inherited by every `bw` process, and mark the process as not dumpable on Linux, each confirmed by reading it back | implemented for Linux and macOS. Windows reports "not limited" and changes nothing. Tested with the real system calls on Linux and macOS, in the dev container and in CI |
| `run` | Checks before the first `bw` process, order of phases with the lock and the one rule for a kept profile (used when it is complete and the version and status queries confirm it, replaced once otherwise, with no logout before the login), teardown with a bounded logout that keeps or removes the profile, interrupts, one outcome per run. The call over several accounts: the checks of every account first, the skipped accounts, one run after the other, and the signals of the whole call, forwarded to the active run and recorded between runs (`RunAll`). Works against an injected profile store, terminal, clock, signals and publisher | tested against the fake `bw`; end to end against Vaultwarden; by hand against Vaultwarden on Linux and macOS and against Bitwarden Cloud with the real `bw` on Windows |
| `report` | Progress, final report with redaction and every reason and warning of the verdict, exit status of a backup; for a call over several accounts the skipped accounts, a header per account, the summary and the exit status of the call | tested with synthetic outcomes and through `run` |
| `offline` | The `verify` command. Its dependency list holds no network package, no `os/exec` and none of `verify`, `bwcli`, `collect` and `run`, which a test checks | tested; CI on Linux, macOS and Windows; recovery by hand on a second system |
| `printable` | Replacement of characters that are not printable, shared by `offline`, `report` and `config` | tested |
| `config` | Read the configuration file strictly, check every value of every account, resolve its paths and complete an account from the defaults ([ADR 0010](../decisions/0010-configuration-format.md)). Return the named accounts in the order given, or every account in the order of the file. Its messages never repeat a value | tested in the dev container; the Vaultwarden suite runs the intact scenario through a configuration file |

Outside the standard library and `golang.org/x/*`, the module builds three libraries: `filippo.io/age` (with `filippo.io/hpke`) for the encryption, `github.com/BurntSushi/toml` for the configuration file ([ADR 0010](../decisions/0010-configuration-format.md)) and `github.com/adrg/xdg` for the user directories of the platform. The last two are MIT-licensed. `go.mod` pins every version, and [releases](releases.md) names the licenses.

## Roadmap

These are the open items. What is done is in the specs under `openspec/specs/`, the [changelog](../../CHANGELOG.md) and the decision index.

- `v0.1.0`, after the decision on a Windows archive in `rc.2` and the [criteria](releases.md#criteria-for-v010), whose status is in [releases](releases.md#status-of-the-criteria). Homebrew and signing are deferred.
- Organizations on Bitwarden Cloud and with custom roles. [ADR 0008](../decisions/0008-organization-export.md) waits for them.
- A machine-readable report such as `--json`, and whether progress moves to standard error.
- Progress per attachment while the downloads run. `collect` returns the download results only at the end, so the report prints the attachment lines after the downloads.
- An exit status that tells an aborted run from a failed verdict. Both give 1.
- The run of `publish` on FAT and exFAT.
- The Windows experiment: crash dumps through Windows Error Reporting, a job object for the run, stopping the whole process tree, and `bw.cmd`. `npm` installs `bw` as a script there, and whether starting it behaves like the single-file `bw.exe` for arguments, the environment and stopping is untested.
- Comparing two generations offline, such as the passkey counters. Reading an earlier generation needs an identity, which ADR 0003 keeps off the backing-up system.
- Vaultwarden scenarios for a deleted or corrupted attachment file and for an interrupt during a live backup, and a server for blob items, a lapsed premium and the archive filter, which Vaultwarden 1.37.4 cannot produce.
- Publishing failed captures under a marker, for accounts whose premium lapsed.
- Settings in the configuration file for the attachment time limit, the number of download attempts and the logout limit.
- Platform hardening, starting with an experiment on locking memory: it does not reach the `bw` processes, common limits are smaller than a vault with attachments, and Go gives little control over copies on the heap.
- Batch operation, which needs login data taken from another vault instead of the terminal, and a KDBX derivative.

Capturing the trash is not planned, a [non-goal](../product/non-goals.md): both personal exports and both item lists leave deleted items out, see [limitations](../user/limitations.md).
