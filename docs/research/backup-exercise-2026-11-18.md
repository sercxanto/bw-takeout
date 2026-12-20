# Backup Exercise of 18 November 2026

Moved unchanged from the test strategy when the test strategy was cut to the strategy alone ([consolidation design](../superpowers/specs/2026-12-20-consolidation-design.md), D1).

The maintainer ran the [manual backup exercise](../development/testing.md#manual-backup-exercise) against Vaultwarden 1.37.4 with web vault 2026.7.0, fetched and checked as in step 1 of the login exercise, in the dev container on Debian 12, Linux 6.8 aarch64. The command was built from the working tree of the change with Go 1.27.3, for Linux arm64 and for darwin/arm64. The account was a new synthetic account under `example.invalid` with two-step login by an authenticator app. It held the three items of step 2. The web vault imported the passkey item with its passkey shown, and offered the archive action for the third item.

| System | `bw` | Run | Exit | Report |
|---|---|---|---:|---|
| Linux arm64, dev container | npm 2026.10.1, sha256 of `bw.js` `8a443d1190643330826e8cc0b27381fba5af5a06c6c3d7c7254033913a51ee9b` | 1. output on the terminal | 0 | `verified`, 2 of 2 attachments ok, generation published, logout ok (2.6 s), profile removed |
| | | 2. output redirected | 0 | as run 1, logout ok (2.6 s). The prompts of `bw` appeared on the terminal, and the file held the report only |
| | | 3. interrupt during the attachments | 1 | interrupt message on standard error, `Generation:  none published`, `Interrupted during attachments.`, logout ok (2.6 s), profile removed, target empty |
| macOS 26.7.3 (25G342) arm64 | official single-file 2026.10.1, sha256 `447a511044b8add85059c6f3f43b61e0e3dcfa2e0208e5baf68317552c156369`, from the release asset with the digest of the login exercise | 1. output on the terminal | 0 | as run 1 on Linux, logout ok (2.6 s) |
| | | 3. interrupt during the attachments | 1 | as run 3 on Linux, logout ok (2.7 s) |

Results:

- `bw-takeout verify` passed with exit status 0 on the generations of runs 1 and 2 on Linux and of run 1 on macOS, which was copied into the dev container, because the identity stayed there. Each held 3 items, 2 attachments and 7 entries, and the verdict `verified`.
- The attachment of the archived item was in every generation, under `attachments/<item ID>/<attachment ID>`. This is the first observation of an archived item with an attachment in a real capture. The attachment IDs of Vaultwarden have 20 hexadecimal characters.
- The login worked with standard output redirected to a file, as the code of `bwcli` predicts.
- The logout took 2.6 to 2.7 seconds on both systems, below the limit of 10 seconds.
- The profile location was empty after the last run on both systems, and no run left a partial generation.
- After all five runs the web vault listed six devices for the account: one web browser and five CLI entries, one per run with a successful login, including the interrupted runs. The logout did not remove any entry, as finding 10 of the code notes expects.
- `bw` showed the address and the two-step code as typed on the terminal after each prompt. That is output of `bw`, not of the report. The codes are not recorded here.
- No result contradicts a code note, so no research note was added.

Not run: Windows, Linux amd64, Bitwarden Cloud, a second interrupt during the logout, an interrupt at a prompt of `bw` during the backup, an account with organization items (since covered by the [organization scenario](../development/testing.md#vaultwarden-tests) of the Vaultwarden suite), an account with lapsed premium, attachments larger than 20 MB, and run 2 on macOS. Evidence level: manual end-to-end run with a synthetic account, Vaultwarden only.
