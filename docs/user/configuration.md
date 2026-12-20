# Configuration

A configuration file names each account you back up once, with its login address, server, target and recipients. `bw-takeout backup` takes every input from this file. It backs up the accounts you name, in the order you name them, or without a name every account of the file, in the order in which their sections appear in the file:

```sh
bw-takeout backup home
bw-takeout backup club home
bw-takeout backup
```

Each account is backed up in a run of its own, one after the other, see [usage](usage.md#making-a-backup).

The file is optional. `bw-takeout backup-standalone` takes every input from its flags, backs up one account and reads no file, see [usage](usage.md#backup-without-a-configuration-file).

The program only reads the file; it creates none. Whoever can write the file, or the recipients file it names, controls where your backups go and who can open them, see [security](security.md#the-configuration-file).

## Location

| System | File |
|---|---|
| Linux | `~/.config/bw-takeout/config.toml`, or below `XDG_CONFIG_HOME` when it is set |
| macOS | `~/Library/Application Support/bw-takeout/config.toml` |
| Windows | `%AppData%\bw-takeout\config.toml`, that is `C:\Users\<you>\AppData\Roaming\bw-takeout\config.toml` |

`--config <file>` reads another file instead. A relative path given there refers to the working directory. What is untested on macOS and Windows is listed in the [limitations](limitations.md#configuration-file).

## Example

The file is [TOML](https://toml.io/). Lines that start with `#` are comments, and every text value is in quotes.

```toml
# Used by every account that does not set its own value.
[defaults]
server = "https://vault.example.org"
recipients-file = "recipients.txt"   # next to this file

[account.home]
email = "alice@example.org"
target = "~/backup/bw-home"

[account.club]
email = "alice@club.example.org"
server = "https://vault.bitwarden.com"
target = "xdg:documents/bw-club"
organizations = ["0c000000-0000-4000-8000-00000000000a"]
```

`bw-takeout backup club` backs up the second account, `bw-takeout backup` both, `home` first. The target directories must exist.

## Sections and Keys

Each account is one section `[account.<name>]`. A name has 1 to 64 ASCII letters, digits, `-` and `_`, starts with a letter or a digit, and upper and lower case matter: `bw-takeout backup Home` does not find `[account.home]`.

The order of the sections is the order of a call without names. Move a section up so that its account is backed up sooner. A section written partly with dotted keys, such as `account.home.email = ...`, takes the place of its first key.

| Key | In an account | In `[defaults]` | Meaning |
|---|---|---|---|
| `email` | required | not allowed | The login address. `bw` receives it and does not ask for it, and the run [checks](usage.md#account-check) that this account is the one logged in. |
| `server` | required here or in `[defaults]` | allowed | As [`--server`](usage.md#backup-without-a-configuration-file): an HTTPS address with a host and without user information. For Bitwarden Cloud (US) `https://vault.bitwarden.com`. |
| `target` | required | not allowed | An existing directory for the generations of this account. |
| `recipients-file` | required here or in `[defaults]` | allowed | The [recipients file](usage.md#recipients-file). |
| `bw` | optional | allowed | The `bw` executable. Without it, `bw` is looked up on the program search path. |
| `ca` | optional | allowed | An additional certificate authority file. |
| `organizations` | optional | not allowed | A list of organization IDs to back up as well, in this order, see [organizations](usage.md#organizations). No ID twice. |

A value in the account section replaces the one in `[defaults]`. The file may have no `[defaults]`.

`[defaults]` may not hold `email` or `organizations`, which say which account is backed up and what of it. It may not hold `target` either: the name of a generation does not say which account it holds, so a shared target would mix the generations of several accounts in one directory. Give each account a target of its own. Naming the same target in two account sections is not refused; `bw-takeout verify` shows the account of each generation.

## Paths

The values of `target`, `recipients-file`, `bw` and `ca` are paths:

| Written | Means |
|---|---|
| `~` or `~/backup` | Your home directory, and a path below it |
| `xdg:documents`, `xdg:downloads`, `xdg:desktop`, each also followed by `/...` | Your documents, downloads or desktop directory, as the system defines it |
| `/mnt/backup`, `C:/Backup` | An absolute path, used as it is. On Windows an absolute path starts with a drive such as `C:` or with `\\server\share`: a path that only starts with `/` or `\` counts as relative there |
| `recipients.txt`, `../keys/recipients.txt` | A path relative to the directory of the configuration file, whatever the working directory is |

No environment variable is expanded: `$HOME/backup` is a directory named `$HOME` next to the file. Other forms that start with `~` or `xdg:`, such as `~bob` or `xdg:music`, are errors. On every system, a variable `XDG_DOCUMENTS_DIR`, `XDG_DOWNLOAD_DIR` or `XDG_DESKTOP_DIR` that holds an absolute path replaces the directory the system defines; on Linux `user-dirs.dirs` counts as well. Without a home directory, as in a job that has no `HOME`, `~` and `xdg:` are errors.

`bw = "bw"` therefore means a file named `bw` next to the configuration file. To use the program search path, leave `bw` out. An empty value such as `bw = ""` is an error.

On Windows, write paths in single quotes, `'C:\Users\alice\backup'`, or with forward slashes, `"C:/Users/alice/backup"`. In double quotes a backslash starts an escape sequence, and the file then does not parse.

## Errors

The whole file is checked before `bw` starts, also the accounts you did not name. A mistake ends the whole call before any account is backed up. A mistake is a usage error with exit status 2 and one line on standard error that names the file, and the key and the line where known. The values of the file are not repeated. For example:

```text
bw-takeout: /home/alice/.config/bw-takeout/config.toml: account.home.tagret: unknown key
```

These are errors:

- the file does not exist or cannot be read,
- the file is not valid TOML, or holds a key or section twice, or writes a section as a list, such as `defaults = []`,
- a key or section that this page does not name, also one that differs only in upper and lower case,
- a key in a section where it is not allowed, or a value of the wrong type,
- a missing required key, or an invalid value: an address, a server address, an organization ID or a path,
- an account name that does not have the form above, or that the file does not hold,
- a file without any `[account.<name>]` section, when `bw-takeout backup` runs without a name.

TOML also forbids to write one section partly with dotted keys and partly with its header, and to extend an inline table later. The program does not notice these two and reads the parts as one section. A key given twice is still an error.

A target, recipients file, `bw` or certificate authority file that does not exist is not a mistake of the file: that account fails its checks and is skipped, and the other accounts are backed up, see [usage](usage.md#several-accounts-in-one-call). The report then names the file, the account and the path that the value became, and the exit status of the call is 1.
