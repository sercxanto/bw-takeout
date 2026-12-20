# Configuration File Format

Status: accepted

## Context

A backup needs a server, a target, a recipients file, the login address and optionally `bw`, a certificate authority file and organization IDs. A user with several accounts needs these once per account, under a name, in a file that is kept by hand and can be copied between systems that are set up alike. The file decides where a backup goes, to whom it is encrypted and which `bw` runs, so a mistake in it must not pass unnoticed. Once users keep files, the format and the key names are hard to change: every change breaks their files or needs two readers.

## Decision

- **TOML, read strictly.** A key or table that the program does not know, a key in a section where it is not allowed, a duplicate key, a section given twice, a section written as a list and a value of the wrong type are errors, and the program stops before it starts `bw`. No key can get a second value. The whole file is checked, also the accounts that a run does not use. Error messages name the key and never repeat a value. The library is `github.com/BurntSushi/toml`.
- **Sections.** `[defaults]` and one `[account.<name>]` per account. A name has 1 to 64 characters of `A-Z a-z 0-9 - _`, the characters of a bare TOML key, starts with a letter or a digit, and is compared with regard to case. A name is therefore written in the file as on the command line. Because of its first character, no argument that starts with `-` is a name.
- **Key names follow the flags:** `email`, `server`, `target`, `recipients-file`, `bw`, `ca`, and `organizations` as a list. `[defaults]` may hold `server`, `recipients-file`, `bw` and `ca` only. `target` is not allowed there, because generation names do not hold the account, so a shared target would mix the generations of several accounts.
- **Paths.** A leading `~` is the home directory, `xdg:documents`, `xdg:downloads` and `xdg:desktop` are the user directories of the platform, and any other relative path refers to the directory of the file. No environment variable is expanded.

The details are in the design of the change named-accounts, decisions D1 to D5.

## Alternatives

- **YAML.** Indentation carries meaning, so a shifted line can move a value to another account without an error, and the format is larger than the file needs.
- **JSON.** It needs no dependency, but it has no comments, which a file kept by hand needs.
- **`github.com/pelletier/go-toml/v2` as the library.** Also strict, and it refuses the two spellings below that `BurntSushi/toml` accepts. `BurntSushi/toml` was chosen because it has no dependencies of its own, and kept after this was found (maintainer decision of 8 December 2026).

## Consequences

- The format and the key names are hard to change once users keep files. A new key is compatible with an existing file; renaming or removing one is not, and a file with a key of a later version is refused by an earlier one.
- Two spellings that TOML forbids are read as one section: a section written partly with dotted keys and partly with its header, and an inline table that later dotted keys extend. The values of both parts count. A reader of another library may refuse such a file.
- A Windows path in a TOML string with double quotes needs escaped backslashes. The documentation advises single quotes or forward slashes.
- The program has two dependencies more, `github.com/BurntSushi/toml` and, for the user directories, `github.com/adrg/xdg`.
- The ownership and the permissions of the file are not checked. Whoever can write it controls what it names ([security](../user/security.md)).
