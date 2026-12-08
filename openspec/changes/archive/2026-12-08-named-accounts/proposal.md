# Proposal

## Why

A backup today needs the full set of flags on every run: server, target, recipients file, and optionally `bw`, a certificate authority file and each organization ID. A user with several accounts keeps these lines in scripts, retypes them, or copies them between systems with different paths. Nothing ties a target directory to an account either: `bw` asks for the address at the terminal, so a login with the wrong account writes its backup into the target of another one without a warning.

The explore session of 7 December 2026 ordered the path to regular use with several accounts: first a retry of a refused login (done with `login-retry`), then a configuration file with named accounts, then one run over several accounts. This change is the second step. The explore session of 8 December 2026 settled its shape with the maintainer.

## What Changes

- **A configuration file in TOML** at `bw-takeout/config.toml` in the user configuration directory of the platform (`os.UserConfigDir`), or at a path given with the new flag `--config`. It holds a section `[defaults]` and one section `[account.<name>]` per account. Account names consist of ASCII letters, digits, `-` and `_`.
- **`bw-takeout backup --account <name>`** runs the backup of the named account with the values of its section, completed from `[defaults]`. Only `--config` may be combined with it; any other input flag next to `--account` is a usage error. The existing flag-only way stays unchanged for runs without a file.
- **Each account names its login email address**, required in the file and available as the new optional flag `--email` in the flag-only way. The run passes it to `bw login`, so `bw` no longer prompts for the address, and checks after the sync that the status reports this address, compared without regard to case. A different or missing address ends the run with no generation before the organization list or any document is requested.
- **Portable paths in the file.** A leading `~` stands for the home directory; `xdg:documents`, `xdg:downloads` and `xdg:desktop`, each optionally followed by `/...`, stand for the user directories of the platform; a relative path refers to the directory of the configuration file. No environment variable is expanded. Paths given as flags keep their meaning.
- **Strict reading.** An unknown key, a key in a section where it is not allowed, a duplicate key or section, a missing required key, an invalid value, an unknown account name and a file that cannot be read are usage errors, reported before any `bw` process starts, naming the file, the key and, where known, the line.
- **The report names the configuration file and the account** in its setup lines when the run uses a file, and names the expected and the reported address when the account check ends the run.
- **Unchanged:** the archive format and the manifest (the account name is not stored), the exit statuses and their meaning, the profile per server, the login retry, the checks before the first `bw` process.

Out of scope: one run over several accounts (the next change; `--account` is meant to become repeatable then), configurable time limits and attempt counts, flags that override values of the file, and reading the master password from anywhere but the terminal.

## Capabilities

### New Capabilities

- `backup-config`: the configuration file of the backup command: its location and the flag `--config`, the TOML format and strict reading, the sections `[defaults]` and `[account.<name>]`, the allowed keys and their validation, account names, and the resolution of paths in the file.

### Modified Capabilities

- `backup-run`: "Backup inputs are flags" applies only without the account flag. The new requirements "The account flag replaces the input flags", "The email flag names the login address" with the check of an address, "Report names a failed account check", and from the review "An address that the Windows shell would read ends the run", which also holds for the server address of a run from flags, "Report names a failed check of a run with a configuration file" and "Report names the certificate authority file of the configuration file". "Report shows the setup and the leftovers" gains the lines of the configuration file and the account. "Organizations are chosen by flag" and "Report shows how the run ended" are reworded, so that they also hold for a run from a configuration file.
- `bw-invocation`: the new requirement "The login receives a given email address", which passes a validated address as the argument of `bw login` and leaves every other prompt of `bw` at the terminal.
- `capture-collection`: the new requirement "The account is confirmed after the status", which compares the expected address with the accepted status before the organization list and the first document.

## Impact

**Product requirements addressed** ([requirements](../../../../docs/product/requirements.md)): several accounts and servers are part of the expansion goal, and server and account scope must be clearly attributable. The account check ties each target to the account its file names.

**Requirements touched without a delta:**

- `backup-run` "Inputs are checked before the first bw process": the checks apply unchanged to the resolved values of the file. A target that does not exist is still a failed check, not a usage error.
- `backup-run` "A refused login can be tried again": unchanged; each attempt passes the same address.
- `backup-run` "Exit status of a backup": unchanged. A failed account check gives 1, an error in the file 2.
- `capture-collection` "Source comes from the status": unchanged; the source still comes from the status.
- `bw-profile` "One kept profile per server": accounts on one server share the profile, as today.

**Code:**

- `cmd/bw-takeout`: the flags `--account`, `--config` and `--email`, their exclusiveness and the usage text.
- A new package `internal/config`: reading, validation and path resolution of the file.
- `internal/run`: the expected address in `Config`, the configuration file and account name in the setup.
- `internal/bwcli`: the address as argument of the login, its validation; the fake `bw` checks the argument.
- `internal/collect`: the account check after the status.
- `internal/report`: the two setup lines and the failure of the account check.
- `internal/e2e`: the Vaultwarden suite runs one scenario through a configuration file.

**Dependencies:** two new Go modules, `github.com/BurntSushi/toml` for TOML and `github.com/adrg/xdg` for the user directories. Both are MIT-licensed; their own dependencies are checked in the tasks.

**Documentation to update:**

- `docs/user/configuration.md`: replaced by the description of the file, its location, keys, defaults, paths and errors, with an example.
- `docs/user/usage.md`: the two ways of giving inputs, `--account`, `--config`, `--email`, the shorter login, the report lines and the failure of the account check.
- `docs/user/security.md`: the address appears in the process list during the login; what the configuration file controls and who may write it.
- `docs/user/limitations.md`: what the account check cannot see.
- `docs/development/architecture.md`: inputs, the new package, roadmap item 5.
- `docs/development/testing.md`: the spec coverage and the Vaultwarden scenario.

**Existing ADRs:** [0006 Secret boundary](../../../../docs/decisions/0006-secret-boundary.md), proposed: updated in place, because it lists what reaches `bw` as an argument; the address is no secret but becomes visible in the process list. 0001 to 0005, 0007 to 0009 are not touched. A new ADR 0010 records the configuration format, because user files make it hard to reverse.

**Open evidence:**

- `bw` 2026.11.1 skips only the address prompt when the address is given as argument; the password, the two-step choice and code, and the code of a new device verification follow unchanged (code reading, `bw.js` lines 39613 to 39650 and 46408). The Vaultwarden suite confirms it in this change; Bitwarden Cloud is not tested.
- Whether the status of `bw` reports the address with the case the user typed or as the server stores it. The comparison ignores case for this reason.
- How `adrg/xdg` resolves the user directories on macOS and Windows is taken from its documentation; only Linux runs in CI.
