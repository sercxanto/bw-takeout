# Security

The archive contains passkey keys and other highly sensitive data. Anyone who has both an archive and a matching identity can read all of it. Handling of temporary plaintext and leftovers from aborted runs is defined for writing and verifying archives. The handling of the `bw` process and its profile, described below, is built and tested against a stand-in for `bw`. `bw-takeout backup` and `bw-takeout backup-standalone` use it, and a backup was run by hand against a Vaultwarden server on Linux and macOS, see [testing](../development/testing.md#backup-exercise-of-18-november-2026).

## Key Separation

Archives are encrypted with age to one or more recipient keys ([ADR 0003](../decisions/0003-age.md)). The backing-up system needs only the public recipient keys and holds no secret that opens an archive. Keep the identities, the secret keys, away from the archive and from the backing-up system. Each matching identity alone opens an archive, so encrypting to two recipients whose identities are stored in different places protects against losing one. The recipients of one archive must be of one kind, see below.

A recipient is a native age X25519 recipient or a hybrid post-quantum recipient, see [usage](usage.md#recipients-file):

- **What a hybrid recipient protects against.** A large quantum computer could break X25519. Someone who copies an archive today, from a backup medium you do not control, could then open it years later. A hybrid recipient wraps the key of the archive with ML-KEM-768 and X25519 together, so such a copy stays closed unless both schemes are broken. The scheme includes X25519, so an archive written to a hybrid recipient is at least as hard to open as one written to a native recipient.
- **What it does not protect against.** It does not authenticate the sender: anyone who holds the recipient keys can write an archive that `bw-takeout verify` and age accept. It does not protect an archive whose identity is stolen, and it does not change the plaintext that a recovery writes to disk.
- **One kind per archive.** A native recipient next to a hybrid one would let anyone who breaks X25519 open the archive, so age refuses the mix and `bw-takeout` refuses a recipients file with both kinds before it starts `bw`. To protect against losing one key with post-quantum protection, use two hybrid recipients.
- **What was tested.** The post-quantum protection is the one that age 1.3 gives. This project tests that archives written to hybrid recipients open with their identities, in the library and with the age command 1.3.2. It does not test the cryptography beyond the library.

The verify command reads the identity only from a file. Error messages about an identity file name the line, never its content.

## Plaintext

Writing and verifying an archive keep plaintext in memory and inside the encryption stream. Neither creates a temporary file. Manual recovery with age and tar writes plaintext to disk, see [recovery](recovery.md).

## Swap, Hibernation and Core Dumps

This program writes no vault content to a file, but the operating system can still put the memory of the process on disk. During a backup the four captured documents, among them the plaintext export with every password, note and passkey key, stay in memory for the whole download phase, because the verification needs them together with the download results. They are overwritten as soon as the capture is parsed. Decoded copies of parts of them stay in memory as text until the Go runtime frees them, and they cannot be overwritten. `bw-takeout backup` over several accounts runs them in one process, one after the other, so such copies of an earlier account can still be in memory while later accounts are backed up, and the time in which they can reach the disk grows with every account. Back up an account of a vault that needs special care in a call of its own if that matters to you.

While they are in memory, three things can copy them to disk:

- **Swap**: the system can move memory of the process to a swap file or partition.
- **Hibernation**: the system writes all memory to disk when it hibernates.
- **Core dumps**: a crash of the process can write its memory to a core file, depending on the settings of the system.

The same holds for every `bw` process the backup starts: it decrypts the whole vault for an export, the master password at the login, or one attachment.

What a run limits before it starts the first `bw` process:

- **Linux and macOS**: the soft and the hard core file size limit of the process are set to zero and read back. Every `bw` process inherits both limits and cannot raise them. A run whose limit cannot be set, or does not read back as zero, ends in the checks with no generation, before it creates a profile and before it starts `bw`.
- **Linux, in addition**: the `bw-takeout` process marks itself as not dumpable and reads the mark back. The kernel then writes no core for it at all, also not through a crash handler. The mark also means that other processes of the same user can no longer read the memory of the run or trace it, so a debugger cannot attach to a running backup. A run whose mark cannot be set ends in the checks in the same way. Starting a program resets the mark, so it does not reach the `bw` processes, which keep only the core limit.
- **Windows**: nothing is limited yet. Windows Error Reporting can still write a dump of a crashed process, depending on the settings of the system. The report says `Crash dumps: not limited on this platform`, and the run continues.

What stays outside the control of this program: on Linux, the setting `core_pattern` can pipe a core to a crash handler, such as systemd-coredump, apport or abrt. The kernel then does not apply the core limit itself. It passes the limit to the handler, and the handler decides on its own whether it stores the core of a `bw` process. Whether the common handlers honour a limit of zero was not checked on a real distribution, see [testing](../development/testing.md#crash-dump-tests). A `core_pattern` that names a file is subject to the core limit, so no such core is written for `bw-takeout` or a `bw` process. Should a file still appear in the empty working directory of a `bw` process, it ends the run with no generation, and teardown removes it with the profile.

`bw-takeout verify` limits nothing: on every platform a crash of it can write the identity and decrypted archive content to a core file, depending on the settings of the system.

Use encrypted swap or an encrypted disk, such as FileVault on macOS, BitLocker on Windows or LUKS on Linux, on any system that runs a backup or opens a generation. The program does not lock its memory against swap and does nothing about hibernation.

## Permissions

On Linux and macOS a generation directory is created with mode 0700 and the archive file with mode 0600, so only the owner can read them. Only Linux was tested. Windows access control lists are not set, and FAT or exFAT media have no permissions at all. Protect such targets by other means.

## Session Key

The login prints a session key that unlocks the vault for later `bw` commands. It is read from a pipe and kept in memory. It is given to `bw` processes in their environment, never as a command-line argument, and it is overwritten at logout ([ADR 0006](../decisions/0006-secret-boundary.md)). While a `bw` process runs, other processes of the same user that can read its environment can read the key. Copies of it can stay in the memory of this program until the run ends.

Only a fixed list of environment variables is passed to `bw`. Variables such as `BW_CLEANEXIT` or `NODE_OPTIONS` in your own environment have no effect on the commands this program starts.

## The Email Address in the Process List

With `--email` or with a configuration file, the login passes your email address to `bw` as a command-line argument ([ADR 0006](../decisions/0006-secret-boundary.md)). While the login runs, which includes the time you type the master password and the two-step code, other users of the system can see the address in the process list, depending on the settings of the system. `bw` offers no other way to receive it: no environment variable and no file. The address is no secret and unlocks nothing, but it is personal data. On a system you share with others, use `bw-takeout backup-standalone` without `--email`: `bw` then asks for the address at the terminal. A configuration file needs the address, so `bw-takeout backup` always passes it.

On Windows, an npm installation provides `bw` as a batch file, `bw.cmd`, which Windows runs through its command shell. The shell reads `&`, `|`, `<`, `>`, `^`, `"` and `%` in an argument as its own, so a crafted email or server address could start a program. The run therefore ends before it starts `bw` when one of the two addresses holds one of these characters and `bw` is not an `.exe` file. This was not tried on Windows.

## The Configuration File

A [configuration file](configuration.md) decides what `bw-takeout backup` does for each of its accounts: which server you log in to and type your master password for, which `bw` program is started and gets that password, which certificate authority is trusted, which organizations are stored with it ([organizations](#organizations)), where the backup goes and, through the recipients file it names, who can open it. Whoever can change the file or the recipients file can send your next backup to their own key, or start their own program in place of `bw`. Keep the file, the recipients file and the directories they lie in writable by you only, and do the same for a `bw` or a certificate authority file that they name. **The program does not check ownership or permissions of any of them.**

A copied configuration file takes effect on the system it is copied to. **Read a file you did not write before the first run with it.** The `bw` that the file names is started for its version query before anything is shown, so a hostile program named there starts before the report names it. The report names the configuration file, the account, the `bw` executable with its SHA-256, the server, a certificate authority file, the target, the recipients file with the number of recipients and the chosen organizations before the login. These lines help to confirm where a backup goes; they do not protect against the file. The file holds no secret: no password, no key that opens an archive.

## The CLI Profile of a Server

The program keeps one CLI profile per server, separate from your own `bw` profile. The first run against a server creates it, and later runs against the same server use it again, so that the server lists one device for this program instead of one per run. Addresses that differ only in the case of the host, a trailing slash or the port 443 use the same profile. Several accounts on one server share the profile, and each account sees one device. The profiles live in a directory for lasting application state, not in a cache, because a cache cleaner that removed a profile would cost a new device entry:

| System | Location |
|---|---|
| Linux | `$XDG_STATE_HOME/bw-takeout/profiles` when `XDG_STATE_HOME` is an absolute path, by default `~/.local/state/bw-takeout/profiles` |
| macOS | `~/Library/Application Support/bw-takeout/profiles` |
| Windows | `%LocalAppData%\bw-takeout\profiles` |

The location and each profile are created with mode 0700 on Linux and macOS, and a run that reuses a profile sets the profile and its two directories back to 0700 before it starts `bw`; a run that cannot ends before `bw` and names the path. Before that, the run requires that everything in a reused profile belongs to you and is a directory or a regular file without a second hard link. Otherwise another user could have placed a file there while the mode was wider, and `bw` would write the tokens of the login into it. Such a run ends before `bw` with the path of the entry; remove the profile by hand after you have checked it. On Windows no access control lists are set. Each profile is a directory `<host>-<hash>`, such as `vault.example.org-3f9a0c1b2d4e5f60`, with a data directory and an empty working directory. Beside it lies a lock file `<host>-<hash>.lock`, which is empty and stays.

**What stays on disk between runs.** Every run logs out at its end. After a logout that succeeded, or that `bw` refused because no login was left, the profile is kept. A logged-out profile was measured on Vaultwarden 1.37.4 and on Bitwarden Cloud with `bw` 2026.11.1 ([Cloud spike, addendum](../research/bitwarden-cloud-spike-2026-12-06.md#addendum-of-the-same-day-reusing-one-profile)): it holds the device ID, the server configuration and address, the state version, the account ID of each account that used it with an empty address, and two vault timeout settings. It holds no access or refresh token, no key material and no vault cache. None of these values unlocks anything. The measurement covered successful runs of a personal vault; whether `bw logout` clears the same entries after a refused login, a run with organizations or another version of `bw` was not measured.

**After a logout that did not succeed.** When the logout failed, was stopped at its limit or was skipped by a second Ctrl-C, the program removes the whole profile, as the tokens may still be in it. The next run against that server creates a new profile, and the server lists a new device. The report says so.

**Backups of your home directory.** The state directory is not a cache, so backup tools that skip caches, such as Time Machine with `~/Library/Caches` or many Linux home backups with `~/.cache`, usually copy it. A logged-out profile holds nothing that unlocks the vault. During a run, and after a killed run until the next one, the profile holds the access and refresh token and the encrypted vault cache, so a backup taken at that moment can contain them. Whether `bw logout` revokes the refresh token on the server is not known. Exclude the profile location from your backups if you back up your home directory while a backup runs. This program sets no exclusion marker.

**One run per server at a time.** A run holds an exclusive lock on the lock file of its profile from before the first `bw` process until its end. A second run against the same server does not wait: it ends at once with no generation, before it starts `bw`, and the report says `Failed:      profile: another run is using the profile of server <address>`. The system releases the lock when a run ends, also when it is killed, so a lock is never left behind. A run killed with SIGKILL, which cannot be caught, cannot stop its `bw` processes: a long command such as an export or an attachment download can go on in the profile after the lock is free, and a run started in that time could use the profile at the same time. Wait until no `bw` process of the killed run is left before you start the next run. Whether the lock works across machines on a network file system was not tested.

**A run that was killed.** A run killed after its login leaves its profile logged in, with the access tokens and the encrypted vault cache on disk, until the next run against that server. That run finds the profile logged in, says so in the report and logs it out before its own login. If the profile stays logged in, the run removes it and continues with a new profile. Remove the profile by hand if you do not run against that server again.

**While the run asks to try a failed login again.** The run logs out after the answer, not before the question. A wrong master password or two-step code leaves no login behind. A `bw login` that fails after the server has accepted the login can leave `bw` logged in, and the profile then holds the tokens as long as the question waits. Every answer and every interrupt is followed by a logout; a run killed at the question is a killed run as above. This comes from reading the code of `bw` 2026.11.1 and was not observed.

**A profile that `bw` cannot use** is replaced: when `bw --version` or `bw status` fails with it, when its status names no server, or when a file was left in its working directory, such as a core file. The report names the reason and that the server will list a new device. A kept profile whose status names another server than the run was given ends the run before the login, because `bw` then did not use the profile.

To remove a kept profile, for example before you stop using this program, make sure no run is active and delete its directory, for example on Linux:

```sh
rm -r -- ~/.local/state/bw-takeout/profiles/<host>-<hash>
```

## Organizations

A run with `--organization`, or with `organizations` in its account of the [configuration file](configuration.md), stores the whole organization in the archive: the plaintext organization export holds every password, note, field and passkey key of every item of that organization in clear text, also of collections the backing-up account is not assigned to, and the attachments of the items the account sees. Anyone who can open the archive can read all of it, so the archive needs the protection the organization's data needs, and the recipients decide who can read the organization's vault. The encrypted organization export is sealed with the organization key and can only be opened inside that organization. The name of each organization is stored in the encrypted manifest only. The report, the verification result and `bw-takeout verify` print its ID, never its name.

The backing-up account must be an owner or admin of each chosen organization. These roles give the account access to the whole organization, and its session key in the environment of each `bw` process grants that access while the run lasts. Use an account whose credentials you protect accordingly. A run refuses every other role before it requests an organization export, because on Vaultwarden the export of an account without the permission was answered with 401 and `bw` then logged itself out.

Each organization export is recorded by `bw` as an event `Organization_ClientExportedVault` in the organization's event log, visible to its owners and admins. Every run with a chosen organization therefore leaves one or two such events per organization. This is the behavior of `bw` and cannot be avoided with its public commands. Tell the other admins of the organization that the backup does this, so that the events are not taken for an unexplained export.

## Key Names in the Report

When an export holds a key that this project does not know, the report and the verification result name its path, for example `field=items[].login.fido2Credentials[].newKey`, together with the document and a count ([limitations](limitations.md#what-a-verdict-can-and-cannot-detect), [ADR 0007](../decisions/0007-bw-versions.md)). The path holds key names only, never a value. A key enters it only when it has the form of an identifier, an ASCII letter followed by at most 63 ASCII letters or digits. Every other key is printed as `<other>`, so a key with spaces, punctuation or letters outside ASCII never appears. At most 32 paths are named per document. This is the one exception to the rule that no text of `bw` reaches an output ([ADR 0006](../decisions/0006-secret-boundary.md)).

Residual risk: the keys of the export forms are names that `bw` defines, not vault content. If a future `bw` exported an object whose keys were chosen by the user at a place this project walks, an identifier-shaped key of that object could appear in the report, which is printed to the terminal in clear text. The parsers walk only places whose keys are fixed in the source of `bw`, and never the value of an unknown key, so this needs a change of a known place in `bw`. The code notes of each new `bw` version check those places.

## What Is Visible Without a Key

Item names, attachment file names, organization names, IDs and all vault content are inside the encryption. The directory name of a generation shows its creation time and whether it is partial or unverified. The size of the archive file is visible.

## No Proof of Origin

Recipient encryption does not authenticate the sender. Anyone who knows a recipient key can create an archive that passes the offline check. A successful check proves that the archive is consistent and readable with your identity, not that this project or your system wrote it. Store archives where others cannot place files.

## Checking a Download

A release holds the archives, a file `SHA256SUMS` and, stored by GitHub, a build provenance attestation for each archive ([ADR 0012](../decisions/0012-versions-and-releases.md)). The [installation page](installation.md#from-a-downloaded-archive) gives the commands.

- **The checksum** shows that the archive was not damaged on the way. It does not show where the archive comes from: `SHA256SUMS` sits next to the archives, so whoever could replace an archive could replace it as well.
- **The attestation**, checked with `gh attestation verify <archive> --repo sercxanto/bw-takeout --signer-workflow sercxanto/bw-takeout/.github/workflows/release.yml --source-ref refs/tags/<tag> --deny-self-hosted-runners` as the [installation page](installation.md#from-a-downloaded-archive) gives it, shows that the archive was built on a GitHub-hosted runner by a workflow at `.github/workflows/release.yml` of this repository, from the commit of that tag. Without `--deny-self-hosted-runners` it also accepts an attestation made on a self-hosted runner, and without `--signer-workflow` and `--source-ref` it accepts an attestation of any workflow and any ref of the repository. The check needs the GitHub CLI and a GitHub login.
- **The check of mise.** `mise use` gets the release data, with the checksum GitHub lists for each archive, and the attestation through `mise-versions.jdx.dev`, a service of the mise project, and checks the archive against both. It does not show which repository, workflow and tag it requires of the attestation, so what it proves depends on that service and on settings of mise that this project does not control. For proof of origin, check a downloaded archive with the `gh attestation verify` command above.
- **None of these checks shows that the commit went through `main`.** GitHub runs the `release.yml` of the tagged commit, and that workflow refuses a tag whose commit is not on `main`. Only people with the admin role of the repository may create a tag `v*`, which a tag ruleset enforces, and today that is only the maintainer. One of them could still tag a commit on another branch whose `release.yml` leaves that check out, and its archives would pass the same attestation check. Nor does the attestation show that the source is free of mistakes.
- **None of them is a signature by the maintainer.** Tags, archives and the macOS executable are not signed with a personal or an Apple key. A published version is never replaced: the same version always means the same files.

`go install` takes the source of the tag through the Go module proxy and the checksum database, which record the first content of a version for everyone.

## Leftovers

An aborted run leaves a directory with the `.partial` marker that holds ciphertext only. It is never removed automatically, because it may belong to a run that is still in progress. Remove it by hand once you know that no run is active.

Earlier versions of this program created one CLI profile per run, named `profile-<time>-<random>`, under the user cache directory: `$XDG_CACHE_HOME/bw-takeout/profiles` or `~/.cache/bw-takeout/profiles` on Linux, `~/Library/Caches/bw-takeout/profiles` on macOS and `%LocalAppData%\bw-takeout\profiles` on Windows. A run of such a version that was killed before its end could leave its profile behind, with access tokens and the encrypted vault cache. Each run lists every profile directory of this form, in that location and in the current one, with its path and age, and never removes it. The kept profiles of servers and their lock files are not listed. Once you know that no run of an earlier version is active, delete the listed directory with everything in it, for example on Linux or macOS:

```sh
rm -r -- "<listed path>"
```
