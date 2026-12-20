# bw-takeout

A small CLI that backs up a vault from Bitwarden Cloud or Vaultwarden locally in encrypted form, so it can be read offline later. Passkey key material and file attachments are part of the backup scope.

> [!WARNING]
> **Release candidate for testing.** `v0.1.0-rc.1` is the first release candidate. Its commands and its behavior may still change. Its backups have archive format version 1, which is fixed from `v0.1.0` on, so later versions open them, see [pre-releases](docs/user/limitations.md#pre-releases). Keep your vault in Bitwarden and do not rely on bw-takeout as your only backup. Reports from other systems and servers are welcome.

**Project status:** The development environment and research are in place. The completeness verdict, the encrypted archive format and publishing into a target directory are implemented and tested with synthetic data. The command `bw-takeout verify` checks a backup generation offline. Starting the official `bw` CLI, the interactive login and the kept CLI profile per server are implemented, tested against a fake `bw` and exercised by hand against Vaultwarden on Linux and macOS. The command `bw-takeout backup` backs up the accounts of a configuration file interactively, one after the other, and `bw-takeout backup-standalone` backs up one account given by flags; a backup was run by hand against Vaultwarden on Linux and macOS. A backup against Bitwarden Cloud (US) was run by hand on Linux and on Windows. The first release candidate `v0.1.0-rc.1` has archives for Linux on amd64 and arm64 and for macOS on Apple silicon, see [installation](docs/user/installation.md), and `bw-takeout --version` names the version. The [changelog](CHANGELOG.md) lists what each version changes.

- [Installation](docs/user/installation.md)
- [User guide and documentation overview](docs/README.md)
- [Limits of the completeness check](docs/user/limitations.md)
- [Open the development environment and start Explore](docs/development/getting-started.md)

The project is licensed under the MIT license, see [LICENSE](LICENSE).

bw-takeout is an independent project. It is not affiliated with, endorsed by or sponsored by Bitwarden, Inc. Bitwarden is a trademark of Bitwarden, Inc.
