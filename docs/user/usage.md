# Usage

`bw-takeout backup` backs up the accounts of a [configuration file](configuration.md) interactively, one after the other. `bw-takeout backup-standalone` backs up one account whose inputs are all given as flags. `bw-takeout verify` checks a backup offline. The backup commands are tested against a stand-in for `bw`, and the backup was run by hand against a Vaultwarden server on Linux and macOS on 18 November 2026, see [testing](../development/testing.md#backup-exercise-of-18-november-2026), and against Bitwarden Cloud (US region) on Linux on 6 December 2026, see the [Cloud spike](../research/bitwarden-cloud-spike-2026-12-06.md). On Bitwarden Cloud each new CLI profile adds a device entry to the account and sends a notification email. The program keeps one profile per server, so this happens on the first run against a server and after a profile was removed or replaced, see [limitations](limitations.md#using-bw). Windows is untested.

## Making a Backup

```sh
bw-takeout backup [--config <file>] [<account>...]
```

`bw-takeout backup` takes every input from the [configuration file](configuration.md), which names each account with its server, target, recipients and login address. The arguments are account names: `bw-takeout backup home club` backs up `home` and then `club`. Without a name, every account of the file is backed up, in the order in which its sections appear in the file. Each account is backed up in a run of its own, see [several accounts in one call](#several-accounts-in-one-call). To back up without a configuration file, use [`bw-takeout backup-standalone`](#backup-without-a-configuration-file).

| Flag | Meaning |
|---|---|
| `--config <file>` | Optional. The configuration file to read instead of the one at the [default location](configuration.md#location). A relative path is taken relative to the working directory. |

The flags come before the account names: a flag after a name is a usage error. To name an account whose name starts with `-`, put `--` before the names, as in `bw-takeout backup -- -x`. A name given twice is a usage error, and so is a name that the file does not hold, see [configuration](configuration.md#errors). An input flag of `backup-standalone`, such as `--server`, is a usage error that names `backup-standalone`, and the former `--account <name>` is a usage error that shows `bw-takeout backup <name>`.

You type the master password and the two-step code at the terminal, where `bw` prompts for them. The configuration file gives the login address, so `bw` does not ask for it. An account with more than one two-step method is first asked to choose one, and a login that the server treats as a new device can be asked for a code sent by email, see [limitations](limitations.md#using-bw). Standard input and standard error must be a terminal. Standard output can be redirected to a file.

Before it starts `bw`, a run first limits crash dumps: on Linux and macOS it sets the core file size limit of its process to zero, which every `bw` process inherits, and on Linux it also marks its own process as not dumpable, see [security](security.md#swap-hibernation-and-core-dumps). On Linux and macOS a run whose limit or mark cannot be set ends here with `Failed:      checks:` and the part that failed, and exit status 1. On Windows crash dumps are not limited, and the run continues. Then the run checks that the target is an existing directory, that the recipients file holds at least one recipient, all of one kind, that `bw` can be found and is a regular file, and that a given CA file can be read. On Windows it also refuses a server or email address that holds one of `&`, `|`, `<`, `>`, `^`, `"` or `%` unless `bw` is an `.exe` file, see [limitations](limitations.md#using-bw). A mistake then costs no login and no two-step code.

### Several Accounts in One Call

`bw-takeout backup` backs up its accounts one after the other: the named ones in the order given, without a name every account of the file in the order of its sections. Each account has a run of its own, with its own login, report and exit status, as a call with one name has. Two accounts on the same server use the [profile](security.md#the-cli-profile-of-a-server) of that server one after the other; the second run reports it as `reused`.

Before the first login, the command runs the checks above for every account. An account that fails a check is skipped: no `bw` process starts for it, and no profile is created, locked or changed. The report names every skipped account first, under the heading `Skipped, the checks failed:`, with the lines `Config:`, `Account:`, the file or directory of the failed check and `Failed:      checks: ...`. The other accounts are backed up. Each run checks its account once more right before its first `bw` process, so a target that disappeared while an earlier account was backed up fails then.

A run that ends without a generation does not stop the others: after a refused login that you do not try again, a failed account check, a failed export or a failed verdict, the next account is backed up. To skip an account at the [question after a refused login](#login), answer `n`. Ctrl-C ends the whole call: the current account tears down as after any interrupt, and no further account is started. This holds at a prompt of `bw` as well: there Ctrl-C reaches `bw` only, which ends its login, and the call then ends as after an interrupt, so that the next account does not ask for its password where you wanted to stop, see [limitations](limitations.md#interrupting-a-backup). An interrupt between two accounts writes `Interrupted.` to standard error, with nothing about a logout, because none is pending, and starts no further account.

Before the setup lines of each account, a header names it with its position in the call, its name, its login address and its server:

```text
Account 2 of 3: club, alice@club.example.org on https://vault.bitwarden.com
```

The numbers count every account of the call, also skipped ones, so that they match the summary. The header is part of the report on standard output, and an empty line separates the report of one account from that of the next. When standard output is not a terminal, for example when it is redirected to a file, the header is also written to standard error, where `bw` prompts, so that you see which account the password is for. On a terminal it appears once.

After the last account of a call over more than one account, a summary closes the report on standard output, with one line per account in the order of the call and the [exit status](#exit-status) of the call:

```text
Summary:
  home  verified     /backup/bw-home/bw-takeout-20261209T190211Z-1a2b3c4d
  club  skipped      checks: target is not an existing directory (/media/stick/bw-club)
  work  unverified   /backup/bw-work/bw-takeout-20261209T190540Z-5e6f7a8b.unverified
  rest  not started
Exit status: 1
```

The result of an account is one of these:

- `verified` or `unverified` with the path of its generation. `, logout failed` follows the word when the logout failed, was stopped or skipped, and `, profile not removed` when the profile had to be removed and could not be,
- `failed` with what ended its run, as its `Failed:` line names it, or `interrupted during <phase>`, or `the verdict is failed`,
- `skipped` with its failed check and the path the check was about,
- `not started`: an interrupt ended the call before its run.

A call over one account shows no summary.

### Backup Without a Configuration File

```sh
bw-takeout backup-standalone --server <https-url> --target <dir> --recipients-file <file> [--email <address>] [--bw <path>] [--ca <file>] [--organization <id>]...
```

`bw-takeout backup-standalone` backs up one account, and every input is given on the command line. It reads no configuration file, also when one exists. It takes no argument: an account name or `--config` is a usage error that names `bw-takeout backup`. Without `--email` you type the email address at the prompt of `bw` as well. The flags come before any argument. The [keys](configuration.md#sections-and-keys) of the configuration file have the names of these flags and give the same values.

| Flag | Meaning |
|---|---|
| `--server <https-url>` | Required. The HTTPS address of the server, such as `https://vault.example.org`. It must have a host and no user information. It is required so that a new profile never falls back to the default cloud server unnoticed. For Bitwarden Cloud (US) give `https://vault.bitwarden.com`: `bw` stores `https://bitwarden.com` as no address, so that address is a usage error. The address also selects the CLI profile the run keeps for this server ([security](security.md#the-cli-profile-of-a-server)). |
| `--target <dir>` | Required. An existing directory that receives the new generation. Existing content is never changed. |
| `--recipients-file <file>` | Required. The age recipients the archive is encrypted to. |
| `--email <address>` | Optional. The email address of the account. It is passed to `bw`, which then does not ask for it, and the run checks after the sync that this account is the one logged in ([account check](#account-check)). The address must hold an `@` that is neither its first nor its last character, must not start with `-`, must hold no space or control character and is at most 256 bytes long. It is visible in the process list during the login ([security](security.md#the-email-address-in-the-process-list)). |
| `--bw <path>` | Optional. The `bw` executable. Without it, `bw` is looked up on the program search path. A relative path is taken relative to the working directory. |
| `--ca <file>` | Optional. An additional certificate authority file, for a server with a certificate of your own authority. |
| `--organization <id>` | Optional and repeatable. The ID of an organization to back up as well, in the form of a UUID. The account must be its owner or admin, see [Organizations](#organizations). The ID is compared without regard to case, and the same ID given twice is a usage error. |

The run of `backup-standalone` checks, reports and ends like the run of one account of `bw-takeout backup`, without the [header](#several-accounts-in-one-call) and the summary.

### Login

With an email address, from `--email` or from the configuration file, the run starts `bw login` with that address, and the first prompt of `bw` is the master password. Every attempt passes the same address.

`bw` does not ask again after a wrong master password or two-step code. It ends with an error, and `bw-takeout` then asks on standard error: `Login failed. Try again? [Y/n]`

| You type | What happens |
|---|---|
| Enter, `y` or `yes` | The run logs out and starts a new login in the same profile, so the server lists no further device. You type everything again. |
| `n` or `no` | The run ends with no generation and exit status 1. With several accounts in one call, the next account is backed up. |
| the end of input (Ctrl-D on Linux and macOS) | As `n`. |
| Ctrl-C | The run ends as interrupted, and a call over several accounts starts no further account, see [limitations](limitations.md#interrupting-a-backup). |
| anything else | The question is repeated. This is no login attempt. |

Upper and lower case and surrounding spaces do not matter. A run makes at most three login attempts; after the third failed one it ends without the question. The question waits as long as you need, and until then no other run can use the profile of this server.

The question follows only a login that `bw` ended with an error: the failure class `exit` with an exit code. This can also happen for another reason than a typo, such as a server that cannot be reached; answer `n` then. Every other login failure ends the run without the question, also Ctrl-C at a prompt of `bw` (see [limitations](limitations.md#interrupting-a-backup) for what is not observed). The run logs out only after your answer. After a wrong password or code `bw` holds no login; a `bw` that fails after the server has accepted you can still be logged in while the question waits, see [security](security.md#the-cli-profile-of-a-server). When the logout before the next attempt is not successful, the run starts no further login, ends with the failure of the last attempt and logs out once more.

A wrong master password and a wrong two-step code gave the class `exit` on Vaultwarden 1.37.4. Bitwarden Cloud was not tested.

### Account Check

With an email address, the run accepts the status that `bw` reports after the sync only when it names this address. Upper and lower case do not matter. When it names another address or none, the run ends with no generation and exit status 1, before it reads the organization list or requests any document, and logs out. The report then reads `Failed:      snapshot: account: status reports <address>, expected <address>`, or `status reports no address, expected <address>`. This keeps the backup of one account out of the target of another. See [limitations](limitations.md#account-check) for what is compared. Without an address, nothing is compared.

### Organizations

Organizations are chosen with the list `organizations` of the [account](configuration.md#sections-and-keys) or, for `backup-standalone`, with the flag `--organization`.

Without `--organization` and without `organizations` in the configuration file, a run backs up the personal vault only. Items of organizations that `bw list items` shows still end up in `documents/items.json`, because that list is stored as `bw` wrote it, but they are not checked and their attachments are not downloaded.

With `--organization <id>`, or with the ID in the list `organizations`, the run also backs up the whole organization with that ID. Give the flag or the list entry once per organization. The ID is shown in the address bar of the web vault when the organization is open, or by `bw list organizations`. For each chosen organization:

- After the sync, the run reads `bw list organizations`. The organization must be listed with a confirmed membership and the role owner or admin. Otherwise the run ends with no generation before any document is requested, and the report names the organization ID and the reason. A user, a manager or a custom role is refused, also when a custom role has the export permission, see [limitations](limitations.md#organizations).
- The run requests the plaintext and the encrypted organization export with `bw export --organizationid`. Unlike the personal exports, each call fetches the organization's items from the server. A failure of either export ends the run with no generation.
- The attachments of the organization's items that the item lists show are downloaded like those of personal items.
- The two exports are checked against each other and against the item lists, and each item must have the same revision date in all of them. A difference fails the capture with the reason `organization_changed_during_capture`: the organization was edited during the run. Run the backup again.

Each export is recorded as an event in the organization's event log, visible to its admins, see [security](security.md#organizations).

### Recipients File

The recipients file holds one age recipient per line, in one of two forms:

- a native age X25519 recipient, in the form `age1...`, as `age-keygen` makes it;
- a hybrid post-quantum recipient, in the form `age1pq1...`, as `age-keygen -pq` makes it. It protects an archive copied today against a future quantum computer, see [security](security.md#key-separation). Reading such an archive needs age 1.3.0 or later.

A file holds one kind. A file with both kinds is refused before `bw` starts, with the line numbers of the first recipient of each kind, because a native recipient next to a hybrid one would let an attacker who breaks X25519 open the archive. To encrypt to two keys with post-quantum protection, make two hybrid key pairs.

Empty lines and lines starting with `#` are skipped. A line that is neither is refused with its line number, never its content. The file holds public keys only. Keep the matching identities away from the backing-up system, see [security](security.md).

```text
# Backup key at home
age1<public key of your first identity>
# Backup key in the safe deposit box
age1<public key of your second identity>
```

Replace both placeholder lines with your own recipients: `age-keygen -y <identity-file>` prints the recipient of an identity. The placeholders do not parse, so a copied example is refused instead of encrypting to a key you do not hold. Check the number of recipients in the report. The report does not show the kind; the first characters of each line do.

A hybrid recipient is about 2,000 characters long. Do not copy it by hand; let `age-keygen` write it into the file. To make a hybrid key pair and a new recipients file that holds its recipient:

```sh
age-keygen -pq -o <identity-file>
age-keygen -y <identity-file> > <recipients-file>
```

For a second hybrid key pair, run the same commands with another identity file and `>>` in place of `>`, which adds its recipient to the file. If your recipients file holds native recipients, the hybrid ones replace the native recipients: write a new file as above, do not add to the old one, and keep the old identities for the generations written to them.

Do this on a system other than the backing-up one when you can, and keep `<identity-file>` there, see [recovery](recovery.md).

Each identity alone opens the archive.

### What the Report Shows

Progress and report go to standard output. With `bw-takeout backup`, each account's report follows its [header](#several-accounts-in-one-call). The prompts of `bw`, the question after a failed login and the interrupt messages go to standard error. The report holds no vault content: no item names, user names, passwords, notes, field values, keys, attachment file names, organization names, session key, and no text `bw` wrote. Characters that are not printable are replaced with `?`.

In this order, it shows:

- for a run with a configuration file, the path of the file in a line `Config:` and the name of the account in a line `Account:`. Such a run also names the recipients file in the line `Recipients:`, as `<number> from <path>`, and a certificate authority file in a line `CA:`. These paths and the target are shown as `~`, `xdg:` and relative paths became. When such a run fails a check before it starts `bw`, the report shows `Config:`, `Account:` and the line of the file or directory the check was about. A run of `backup-standalone` has none of this,
- the version of the program in a line `Version:`, the one [`bw-takeout --version`](#version-of-the-program) prints and the manifest of the generation stores. When it is not a release version, that is anything but a plain `v<major>.<minor>.<patch>` such as `v0.1.0`, a line `Note:        pre-release or development build; the archive format may still change, so this is a test backup. Make a new backup after an update.` follows. A pre-release such as `v0.1.0-rc.1`, a development build and a build from a commit get the note. The version does not change the exit status, see [pre-releases](limitations.md#pre-releases),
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
| 2 | Usage error: for `backup`, an input flag of `backup-standalone`, the former `--account`, a flag after an account name, an account name given twice or one that the file does not hold, a file without accounts for a call without names, or a [configuration file](configuration.md#errors) that is missing or has a mistake; for `backup-standalone`, a missing required flag, an argument, `--config`, a server address that is not HTTPS or that is `https://bitwarden.com`, an organization ID that is not a UUID or is given twice, or an invalid `--email`; for both, an unknown flag |

The table holds for the run of one account. The exit status of `bw-takeout backup` is the highest ranked status of its accounts, ranked 1 before 4 before 3 before 0: one account without a generation makes it 1, also when the others are verified. A skipped account and an account not started count as 1. A call over one account exits with the status of that account, as `backup-standalone` does with the same inputs. The [summary](#several-accounts-in-one-call) says which account needs attention. A usage error ends the call before any account is checked.

Teardown is complete when the logout succeeded, `bw` reported no login at the logout, or no login was started, and the profile was kept or removed without an error. 0, 1, 2 and 3 mean the same as for `verify`. See [limitations](limitations.md#interrupting-a-backup) for interrupts.

To check a generation later, on this or another system, use `bw-takeout verify` below.

## Checking a Generation Offline

```sh
bw-takeout verify --identity <identity-file> <generation-directory>
```

The command checks one backup generation with an age identity file. It needs no network access and no `bw`, starts no other program and writes no file. The identity can only be given as a file, never as an argument or environment variable. The flag comes before the directory.

It decrypts the archive, reads it to its end, compares the size and SHA-256 of every entry with the manifest and rejects entries the format does not define. On success it prints the generation name, creation time, the program and version that wrote the generation in a line `Tool:        bw-takeout <version>`, source server and account, the number of items and attachments, one line per chosen organization with its ID and number of items, and the stored verdict with the number of findings and warnings. When the version in the manifest is not a release version, a line `Note:        written by a pre-release or development build; its format may still change and a later version may not open it` follows the `Tool:` line; the exit status stays the one of the stored verdict. It prints no vault content, no attachment file names and no organization names. A generation written before organizations were supported has no organization list in its manifest and is refused. Failures name the affected entry by its path, which holds only IDs.

| Exit status | Meaning |
|---:|---|
| 0 | Intact generation with a verified capture |
| 3 | Intact generation with an unverified capture |
| 1 | Verification failed: damaged, truncated or inconsistent archive, no matching identity, unreadable identity file, unsupported format version, or an incomplete generation (`.partial` marker or no archive file) |
| 2 | Usage error |

The stored verdict was computed when the backup was made, by the version named in the manifest. The command does not compute it again. See [recovery](recovery.md) for opening a generation without this project and [limitations](limitations.md) for what the check shows.

## Version of the Program

```sh
bw-takeout --version
```

The command prints one line and exits with status 0, for example:

```text
bw-takeout v0.1.0-rc.1 (commit 02d25bca7983, go1.27.3, linux/amd64)
```

The line names the version, the first 12 characters of the commit the program was built from, the Go version and the platform. The version is the one Go recorded in the binary: the tag for a release or a build from a clean checkout of a tag, a pseudo-version such as `v0.1.1-0.20261210213011-361ec08299f0` for a build from another commit, `+dirty` after a build from a modified tree, and `(devel)` when the build recorded none. The commit reads `unknown` for a program installed with `go install …@<version>`, which records no commit, and is followed by `+dirty` for a modified tree. The command starts no other program, reads no file and needs no terminal. Any further argument is a usage error with exit status 2.

The same version string appears in the [report](#what-the-report-shows), in the manifest of every generation as `tool.version`, and in the output of [`verify`](#checking-a-generation-offline).
