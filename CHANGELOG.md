# Changelog

All notable changes to bw-takeout are listed here, for the people who run it. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html). A version with a pre-release part, such as `0.1.0-rc.1`, is a release candidate for testing: its archive format may still change, see [pre-releases](https://github.com/sercxanto/bw-takeout/blob/v0.1.0-rc.1/docs/user/limitations.md#pre-releases).

Each change that users can see adds its line under `Unreleased`, below one of the headings `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` or `Security`. A release renames `Unreleased` to its version and date and starts a new empty `Unreleased`. The section of a version is the text of its GitHub release. Links in a section are absolute, to the files of its tag, because the release page does not resolve relative links. `go run ./internal/tools/repocheck changelog` checks the form of this file.

## [Unreleased]

### Added

- A backup can be encrypted to hybrid post-quantum age recipients: lines of the form `age1pq1...` in the recipients file, as `age-keygen -pq` makes them. They protect an archive copied today against a future quantum computer. A recipients file holds one kind, native or hybrid, and a file with both is refused before the login; reading such an archive needs age 1.3.0 or later, and `bw-takeout verify` accepts hybrid identities.
- From `v0.1.0` on, the archive format is fixed as format version 1: every later version opens and verifies a backup made by `v0.1.0` or by `v0.1.0-rc.1`, and a change of the layout would come with a new format version that still reads version 1.

### Changed

- An account name, in the configuration file and on the command line, now starts with a letter or a digit. Rename a section such as `[account.-x]` or `[account._x]` that worked with `v0.1.0-rc.1`; the program refuses the file and names the section until you do. `--account` no longer shows a hint for the new form and is an unknown flag like any other.
- A kept CLI profile that a killed run left logged in, that names another server, or with which `bw --version` or `bw status` fails is now replaced by a new one, instead of being logged out first or ending the run. The report says `replaced, the kept profile could not be used, the server will list a new device`, and the server lists one new device.
- Exit status 4 now means only that a backup was published but its CLI profile had to be removed and could not be. A published backup whose logout failed and whose profile was removed ends with the status of its verdict, 0 or 3, and the summary of a call no longer adds `, logout failed`.
- The `Logout:` line of the report reads `ok`, `not needed`, or `failed (<reason>)`, where the reason is `bw is still logged in`, `the status query failed`, `stopped at the limit` or `stopped by the second interrupt`. The lines `not needed, bw reported no login`, `stopped at the limit` and `skipped by the interrupt` are gone.
- A second Ctrl-C stops the logout as its limit of 10 seconds does, and prints `Interrupted again. Stopping the logout.`; the first prints `Press Ctrl-C again to stop the logout.`. A first Ctrl-C that arrives while the run already logs out no longer skips the logout.
- In a call over several accounts, a login failure other than a login that `bw` refused with an exit code ends the call after the teardown of that account, for example Ctrl-C at a prompt of `bw`, a login without a terminal or one without a session key. Later accounts are not started, and no `Interrupted.` is printed for it.

### Removed

- A backup no longer warns about export keys and item types that it does not know (`export_key_unknown`, `export_key_unknown_omitted`, `export_item_type_unknown`). The exports are stored as before, and the checks that decide the verdict are unchanged.

### Fixed

- Passkeys with a P-384 key, which Bitwarden apps of version 2026.11.2 can create when Bitwarden has turned this on and a site allows it, are checked like P-256 passkeys and no longer make a backup `unverified`.

## [0.1.0-rc.1] - 2026-12-11

The first release candidate, for testing. Its archive format may still change, and a later version may not open its backups: keep your vault in Bitwarden and do not use bw-takeout as your only backup. See [pre-releases](https://github.com/sercxanto/bw-takeout/blob/v0.1.0-rc.1/docs/user/limitations.md#pre-releases).

### Added

- `bw-takeout backup` backs up the accounts of a configuration file one after the other, each with its own server, target directory and login address; `bw-takeout backup-standalone` backs up one account given by flags. Both drive the official Bitwarden CLI `bw`, with the login and its two-step code typed at the terminal.
- A backup holds the encrypted and the plaintext JSON export of the personal vault, the item lists, every file attachment and the passkeys inside the exports, and, when chosen by ID, the exports of organizations that the account owns or administers.
- Every backup gets a completeness verdict, `verified`, `unverified` or `failed`, with its findings. A failed backup is not published; the report says why.
- A backup is one age-encrypted archive in a new generation directory, readable with any identity of a recipients file, also with the standard `age` and `tar` tools.
- `bw-takeout verify` checks a generation offline, without network and without `bw`, and names the version that wrote it.
- `bw-takeout --version` names the version, the commit, the Go version and the platform. The report of a backup names the version as well.
- Archives for Linux on amd64 and arm64 and for macOS on Apple silicon, with checksums and build provenance, installable with `mise use -g github:sercxanto/bw-takeout@0.1.0-rc.1`.

Not in this version: an archive for Windows, where the program is untested so far, and notarization on macOS. The limits of the completeness verdict, of `bw` and of the storage are listed in [limitations](https://github.com/sercxanto/bw-takeout/blob/v0.1.0-rc.1/docs/user/limitations.md).
