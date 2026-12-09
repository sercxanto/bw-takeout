# Usage

`bw-takeout backup` backs up one account interactively. `bw-takeout verify` checks a backup offline. The backup command is tested against a stand-in for `bw`, and was run by hand against a Vaultwarden server on Linux and macOS on 18 November 2026, see [testing](../development/testing.md#backup-exercise-of-18-november-2026), and against Bitwarden Cloud (US region) on Linux on 6 December 2026, see the [Cloud spike](../research/bitwarden-cloud-spike-2026-12-06.md). On Bitwarden Cloud each new CLI profile adds a device entry to the account and sends a notification email. The program keeps one profile per server, so this happens on the first run against a server and after a profile was removed or replaced, see [limitations](limitations.md#using-bw). Windows is untested.

## Making a Backup

```sh
bw-takeout backup --account <name> [--config <file>]
bw-takeout backup --server <https-url> --target <dir> --recipients-file <file> [--email <address>] [--bw <path>] [--ca <file>] [--organization <id>]...
```

One run backs up one account. There are two ways to say what to back up, and they are never mixed:

- **With a configuration file** (first line): `--account` names an account of the file, which holds its server, target, recipients and login address, see [configuration](configuration.md). Only `--config` may be given with it. Any other flag next to `--account` is a usage error that names the flag, and so is a second `--account`.
- **With flags** (second line): every input is given on the command line, and no configuration file is read, also when one exists.

You type the master password and the two-step code at the terminal, where `bw` prompts for them. Without a configuration file and without `--email`, you type the email address there too. An account with more than one two-step method is first asked to choose one, and a login that the server treats as a new device can be asked for a code sent by email, see [limitations](limitations.md#using-bw). Standard input and standard error must be a terminal. Standard output can be redirected to a file. The flags come before any argument, and the command takes no argument.

The flags from `--server` on apply without `--account`; `Required` refers to that form. With `--account`, the configuration file gives the same values.

| Flag | Meaning |
|---|---|
| `--account <name>` | The account of the configuration file to back up, see [configuration](configuration.md). The other inputs then come from the file. |
| `--config <file>` | Optional, only with `--account`. The configuration file to read instead of the one at the [default location](configuration.md#location). A relative path is taken relative to the working directory. |
| `--server <https-url>` | Required. The HTTPS address of the server, such as `https://vault.example.org`. It must have a host and no user information. It is required so that a new profile never falls back to the default cloud server unnoticed. For Bitwarden Cloud (US) give `https://vault.bitwarden.com`: `bw` stores `https://bitwarden.com` as no address, so that address is a usage error. The address also selects the CLI profile the run keeps for this server ([security](security.md#the-cli-profile-of-a-server)). |
| `--target <dir>` | Required. An existing directory that receives the new generation. Existing content is never changed. |
| `--recipients-file <file>` | Required. The age recipients the archive is encrypted to. |
| `--email <address>` | Optional. The email address of the account. It is passed to `bw`, which then does not ask for it, and the run checks after the sync that this account is the one logged in ([account check](#account-check)). The address must hold an `@` that is neither its first nor its last character, must not start with `-`, must hold no space or control character and is at most 256 bytes long. It is visible in the process list during the login ([security](security.md#the-email-address-in-the-process-list)). |
| `--bw <path>` | Optional. The `bw` executable. Without it, `bw` is looked up on the program search path. A relative path is taken relative to the working directory. |
| `--ca <file>` | Optional. An additional certificate authority file, for a server with a certificate of your own authority. |
| `--organization <id>` | Optional and repeatable. The ID of an organization to back up as well, in the form of a UUID. The account must be its owner or admin, see [Organizations](#organizations). The ID is compared without regard to case, and the same ID given twice is a usage error. |

Before it starts `bw`, the command first limits crash dumps: on Linux and macOS it sets the core file size limit of its process to zero, which every `bw` process inherits, and on Linux it also marks its own process as not dumpable, see [security](security.md#swap-hibernation-and-core-dumps). On Linux and macOS a run whose limit or mark cannot be set ends here with `Failed:      checks:` and the part that failed, and exit status 1. On Windows crash dumps are not limited, and the run continues. Then the command checks that the target is an existing directory, that the recipients file holds at least one recipient, that `bw` can be found and is a regular file, and that a given CA file can be read. On Windows it also refuses a server or email address that holds one of `&`, `|`, `<`, `>`, `^`, `"` or `%` unless `bw` is an `.exe` file, see [limitations](limitations.md#using-bw). A mistake then costs no login and no two-step code.

### Login

With an email address, from `--email` or from the configuration file, the run starts `bw login` with that address, and the first prompt of `bw` is the master password. Every attempt passes the same address.

`bw` does not ask again after a wrong master password or two-step code. It ends with an error, and `bw-takeout` then asks on standard error: `Login failed. Try again? [Y/n]`

| You type | What happens |
|---|---|
| Enter, `y` or `yes` | The run logs out and starts a new login in the same profile, so the server lists no further device. You type everything again. |
| `n` or `no` | The run ends with no generation and exit status 1. |
| the end of input (Ctrl-D on Linux and macOS) | As `n`. |
| Ctrl-C | The run ends as interrupted, see [limitations](limitations.md#interrupting-a-backup). |
| anything else | The question is repeated. This is no login attempt. |

Upper and lower case and surrounding spaces do not matter. A run makes at most three login attempts; after the third failed one it ends without the question. The question waits as long as you need, and until then no other run can use the profile of this server.

The question follows only a login that `bw` ended with an error: the failure class `exit` with an exit code. This can also happen for another reason than a typo, such as a server that cannot be reached; answer `n` then. Every other login failure ends the run without the question, also Ctrl-C at a prompt of `bw` (see [limitations](limitations.md#interrupting-a-backup) for what is not observed). The run logs out only after your answer. After a wrong password or code `bw` holds no login; a `bw` that fails after the server has accepted you can still be logged in while the question waits, see [security](security.md#the-cli-profile-of-a-server). When the logout before the next attempt is not successful, the run starts no further login, ends with the failure of the last attempt and logs out once more.

A wrong master password and a wrong two-step code gave the class `exit` on Vaultwarden 1.37.4. Bitwarden Cloud was not tested.

### Account Check

With an email address, the run accepts the status that `bw` reports after the sync only when it names this address. Upper and lower case do not matter. When it names another address or none, the run ends with no generation and exit status 1, before it reads the organization list or requests any document, and logs out. The report then reads `Failed:      snapshot: account: status reports <address>, expected <address>`, or `status reports no address, expected <address>`. This keeps the backup of one account out of the target of another. See [limitations](limitations.md#account-check) for what is compared. Without an address, nothing is compared.

### Organizations

Organizations are chosen with the flag `--organization` or, for a run with `--account`, with the list `organizations` of the [account](configuration.md#sections-and-keys).

Without `--organization` and without `organizations` in the configuration file, a run backs up the personal vault only. Items of organizations that `bw list items` shows still end up in `documents/items.json`, because that list is stored as `bw` wrote it, but they are not checked and their attachments are not downloaded.

With `--organization <id>`, or with the ID in the list `organizations`, the run also backs up the whole organization with that ID. Give the flag or the list entry once per organization. The ID is shown in the address bar of the web vault when the organization is open, or by `bw list organizations`. For each chosen organization:

- After the sync, the run reads `bw list organizations`. The organization must be listed with a confirmed membership and the role owner or admin. Otherwise the run ends with no generation before any document is requested, and the report names the organization ID and the reason. A user, a manager or a custom role is refused, also when a custom role has the export permission, see [limitations](limitations.md#organizations).
- The run requests the plaintext and the encrypted organization export with `bw export --organizationid`. Unlike the personal exports, each call fetches the organization's items from the server. A failure of either export ends the run with no generation.
- The attachments of the organization's items that the item lists show are downloaded like those of personal items.
- The two exports are checked against each other and against the item lists, and each item must have the same revision date in all of them. A difference fails the capture with the reason `organization_changed_during_capture`: the organization was edited during the run. Run the backup again.

Each export is recorded as an event in the organization's event log, visible to its admins, see [security](security.md#organizations).

### Recipients File

The recipients file holds one native age X25519 recipient per line, in the form `age1...`. Empty lines and lines starting with `#` are skipped. A line that is neither is refused with its line number, never its content. The file holds public keys only. Keep the matching identities away from the backing-up system, see [security](security.md).

```text
# Backup key at home
age1<public key of your first identity>
# Backup key in the safe deposit box
age1<public key of your second identity>
```

Replace both placeholder lines with your own recipients: `age-keygen -y <identity-file>` prints the recipient of an identity. The placeholders do not parse, so a copied example is refused instead of encrypting to a key you do not hold. Check the number of recipients in the report.

Each identity alone opens the archive.

### What the Report Shows

Progress and report go to standard output. The prompts of `bw`, the question after a failed login and the interrupt messages go to standard error. The report holds no vault content: no item names, user names, passwords, notes, field values, keys, attachment file names, organization names, session key, and no text `bw` wrote. Characters that are not printable are replaced with `?`.

In this order, it shows:

- for a run with a configuration file, the path of the file in a line `Config:` and the name of the account in a line `Account:`. Such a run also names the recipients file in the line `Recipients:`, as `<number> from <path>`, and a certificate authority file in a line `CA:`. These paths and the target are shown as `~`, `xdg:` and relative paths became. When such a run fails a check before it starts `bw`, the report shows `Config:`, `Account:` and the line of the file or directory the check was about. A run with flags has none of this,
- the `bw` executable with its version and SHA-256, the server, the target, the number of recipients and, when organizations are chosen, a line `Organizations:` with their IDs in the order given,
- the crash dump protection of the run: `Crash dumps: core limit 0, process not dumpable` on Linux, `Crash dumps: core limit 0` on macOS, and `Crash dumps: not limited on this platform` on Windows,
- the CLI profile of the server with its path, in a line `Profile:     <path> (<state>)` ([security](security.md#the-cli-profile-of-a-server)). The state is one of these:
  - `new, the server will list a new device`: the first run against this server, or the profile had been removed,
  - `reused`: the profile an earlier run kept, logged out,
  - `reused, found logged in and logged out first`: a killed run had left the profile logged in, and this run logged it out before its own login,
  - `reused, found logged in`: a killed run had left the profile logged in, and Ctrl-C ended the logout before the login. The run ends, and the profile is removed at its end,
  - `replaced, <reason>, the server will list a new device`: the kept profile could not be used and was replaced by a new one. The reason is `the working directory was not empty`, `the profile directory was incomplete`, `the version query failed with it`, `the status query failed with it` or `it stayed logged in after the logout`,
- leftover profiles of earlier versions, which used one profile per run, and leftover partial generations in the target, each with its path and age, or `none`. They are never changed or removed, see [security](security.md#leftovers),
- after the sync, the server the status names, or the one the run was given when the status names none, and the account address and ID,
- the number of planned attachments and, once all downloads have ended, one line per download in order. A failed download names its item ID, attachment ID and error class. While the downloads run, no line appears, and after an interrupt or a failure during the downloads no attachment line appears,
- the verdict with its scope statement, its standing limits, and every finding and warning, one per line with severity, reason code and IDs. A finding about an organization names it with `organization=<id>`. A warning about an export key unknown to this project names its key path with `field=`, for example `field=items[].login.newKey`, and a warning about an unknown item type its number with `item_type=` ([key names in the report](security.md#key-names-in-the-report)). This is shown for every verdict, also when no generation is published,
- `Login:       <n> attempts`, when the run made more than one [login attempt](#login). A run with one attempt has no such line. The answers to the question are never shown,
- the path of the published generation, with a warning when the target directory could not be flushed to storage afterwards, or that none was published. When a partial generation of this run could not be removed, the report says that it stays in the target,
- what ended the run: a failure with its phase, its `bw` operation and class, for an organization command its organization ID, for a refused organization its ID and the reason, for a failed [account check](#account-check) both addresses, or the phase in which it was interrupted. When another run against the same server is running, the run ends before it starts `bw`, without setup lines, with `Failed:      profile: another run is using the profile of server <address>`; wait until the other run has ended,
- the result of the logout with its duration, and what became of the profile: `Profile:     kept` after a logout that left `bw` logged out, `Profile:     removed` otherwise, or `Profile:     not removed, remove <path> by hand` when it had to be removed and could not be. The line shows the logout at the end of the run, not one between two login attempts. It reads one of these:
  - `ok (<duration>)`: `bw logout` succeeded,
  - `not needed, bw reported no login (<duration>)`: `bw` refused the logout because no account was logged in, and a status query afterwards, run without the session key, reported the state unauthenticated. This is the usual line after a login that the server refused, and after a run in which `bw` logged itself out. It is not an error,
  - `failed (<class>) (<duration>)`: the logout failed and `bw` may still hold a login. The class is `locked` when the status query afterwards reports a locked vault, and `exit` for any other failure,
  - `stopped at the limit (<duration>)` and `skipped by the interrupt (<duration>)`: see [limitations](limitations.md#interrupting-a-backup),
  - `not needed, no login was started`: the run ended before the login.

For a failed verdict the report is the only record, because no generation is published.

### Exit Status

| Exit status | Meaning |
|---:|---|
| 0 | Generation published, capture verified, teardown complete |
| 3 | Generation published, capture unverified, teardown complete |
| 4 | Generation published, but the logout failed, was stopped or skipped, or the profile had to be removed and could not be |
| 1 | No generation: a failed check, login, sync, account check, organization check, export or download, a failed verdict or an interrupt |
| 2 | Usage error: a missing required flag, an unknown flag, an extra argument, a server address that is not HTTPS or that is `https://bitwarden.com`, an organization ID that is not a UUID or is given twice, an invalid `--email`, a flag next to `--account`, a second `--account`, `--config` without `--account`, or a [configuration file](configuration.md#errors) that is missing or has a mistake |

Teardown is complete when the logout succeeded, `bw` reported no login at the logout, or no login was started, and the profile was kept or removed without an error. 0, 1, 2 and 3 mean the same as for `verify`. See [limitations](limitations.md#interrupting-a-backup) for interrupts.

To check a generation later, on this or another system, use `bw-takeout verify` below.

## Checking a Generation Offline

```sh
bw-takeout verify --identity <identity-file> <generation-directory>
```

The command checks one backup generation with an age identity file. It needs no network access and no `bw`, starts no other program and writes no file. The identity can only be given as a file, never as an argument or environment variable. The flag comes before the directory.

It decrypts the archive, reads it to its end, compares the size and SHA-256 of every entry with the manifest and rejects entries the format does not define. On success it prints the generation name, creation time, source server and account, the number of items and attachments, one line per chosen organization with its ID and number of items, and the stored verdict with the number of findings and warnings. It prints no vault content, no attachment file names and no organization names. A generation written before organizations were supported has no organization list in its manifest and is refused. Failures name the affected entry by its path, which holds only IDs.

| Exit status | Meaning |
|---:|---|
| 0 | Intact generation with a verified capture |
| 3 | Intact generation with an unverified capture |
| 1 | Verification failed: damaged, truncated or inconsistent archive, no matching identity, unreadable identity file, unsupported format version, or an incomplete generation (`.partial` marker or no archive file) |
| 2 | Usage error |

The stored verdict was computed when the backup was made, by the version named in the manifest. The command does not compute it again. See [recovery](recovery.md) for opening a generation without this project and [limitations](limitations.md) for what the check shows.
