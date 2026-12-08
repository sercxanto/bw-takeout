# Design

## Context

See [proposal.md](proposal.md) for the motivation and scope, and the specs of this change for the agreed behavior. The decisions below were taken with the maintainer in the explore session of 8 December 2026 unless a decision says otherwise. This is the state the design builds on:

- **The inputs.** `cmd/bw-takeout` parses the flags of `backup` into `run.Config` (`Server`, `Target`, `RecipientsFile`, `BW`, `CAFile`, `Organizations`). Any parse error, an extra argument or an invalid server address returns `nil`, and the command prints the usage text and exits with 2. No message names what was wrong. `--organization` is validated while it is parsed (`organizationFlag`).
- **The checks.** `run.check` checks the target, the recipients file, `bw` and the CA file before the first `bw` process. A relative `--bw` refers to the working directory.
- **The login.** `bwcli.Client.Login` starts `bw login --raw` with standard input and standard error on the terminal. `bw` 2026.11.1 takes `login [email] [password]` and prompts for the address only when none is given; the password, the two-step choice and code and the code of a new device verification follow in separate steps (`bw.js` lines 39613 to 39650, command definition at line 46408). `bw` itself requires an `@` in the address and otherwise ends with `Email address is invalid.`
- **The status.** `collect.Collector.Snapshot` syncs, reads the status, accepts it only when unlocked and fresh, then reads the organization list and requests the documents. The status carries `userEmail`, which becomes `manifest.Source.AccountEmail`.
- **The state directory.** `internal/profile` resolves its own directory under `XDG_STATE_HOME` or the platform default and has no dependency for it.
- **Dependencies.** The module requires only `filippo.io/age` and `golang.org/x/*`.

## Goals / Non-Goals

**Goals:**

- One short command per account, and one file that can be copied between systems that are set up alike.
- No silent mistakes from the file: an unknown key, a typo in a section name or a wrong type stops the command before `bw` starts.
- A backup cannot land in the target of another account without the report saying so and without a generation.

**Non-Goals:**

- Several accounts in one run. The file and the flag are shaped for it (D1), but this change runs one account.
- Values in the file that override or extend flags, or flags that override the file.
- Storing the account name in the manifest. The archive format stays as [ADR 0005](../../../../docs/decisions/0005-archive-format.md) fixes it.
- Checking the ownership or permissions of the configuration file (D10).

## Decisions

### D1: Two ways of giving inputs, never mixed

`backup --account <name> [--config <file>]` takes every input from the file. `backup --server ... --target ... --recipients-file ... [--bw] [--ca] [--organization]... [--email]` takes every input from the flags, as today. Any input flag next to `--account` is a usage error that names the flag, and `--config` without `--account` is one as well. Without `--account` no file is read, also when one exists at the default location.

`--account` is a single flag now. The next change can make it repeatable, as `--organization` is, without changing what a single `--account` means. Until then a second `--account` is a usage error: the flag parser would let it replace the first one, and a user could believe that both accounts were backed up (review of 8 December 2026, maintainer decision).

*Alternatives considered (explore session of 8 December 2026):*

- **Flags override values of the file.** Rejected: the command line no longer shows which values apply, the report would need the origin of each value, a repeated `--organization` would need a rule for replacing or adding, and `--email` could defeat the account check. Allowing an override later breaks no file and no call; taking one back would.
- **File only, flags removed.** Rejected: every try needs a file, and the Vaultwarden suite and the documentation use the flags.
- **The file is always read and completes missing flags.** Rejected: the same command would behave differently on two systems without showing it, against the portability the file is for.

### D2: TOML, read with `github.com/BurntSushi/toml`

The file is TOML. TOML gives indentation no meaning, quotes every string, rejects duplicate keys and tables by its specification, and has comments. The library has no dependencies of its own, reports parse errors with a line, and lists the keys the decoder did not use (`MetaData.Undecoded`), which the reader turns into the error for an unknown key. The file is decoded into fixed structs, so a value of the wrong type is a decode error.

A key that the decoder did not use is reported with its full key path, such as `account.home.tagret`. Where the library gives no line for it, the message names the key path and the file only. No message repeats a value of the file.

Found while implementing (8 December 2026): the library matches the names of a struct without regard to case, so `TARGET` would silently replace `target`, it takes `[[account]]` for an empty map, and its parse errors quote values of the file. The reader therefore decodes twice. The first pass decodes into a plain map and checks every section, account name and key by its exact spelling; the second decodes into the fixed structs, which rejects a wrong type. No message of the library is passed on: the reader takes only the line and the key from it and writes its own text. `MetaData.Undecoded` is not needed, as the first pass already rejects every unknown key.

Fixed after the review (review of 8 December 2026):

- The library does not refuse every table that TOML forbids to define twice: a section written partly with dotted keys and partly with its header, and an inline table that later dotted keys extend, are read as one section. A key given twice is still refused. The maintainer chose to keep the library and to document the exception (C3). `github.com/pelletier/go-toml/v2` refuses these spellings and was the alternative.
- Found while checking C3: below a key that holds an array, such as after `defaults = []`, the library adds keys as if it were a table and drops the array and what the array had replaced. A key could then get a second value without an error, which breaks the premise of the decision above. The reader refuses a section whose type in the metadata is not a table.
- The same happens below a value: a table written below `organizations` was dropped by a later list (review of 8 December 2026, second round, C3). The reader therefore checks what was written, not only what was decoded: sections as tables, nothing below a value, no key twice. A first search after the fix of the first item had covered only statements about sections and missed this. After the second fix, a search over random documents of up to six lines that mix headers, dotted keys, inline tables and arrays (4.2 million documents, 48,000 accepted) found no accepted file that loses a value. This is evidence, not a proof: the rules depend on how this version of the library records keys, so an update of the library needs the tests of this file.

*Alternatives considered:*

- **YAML**, as the maintainer's tool go-homebank-csv uses. Rejected by the maintainer: indentation carries meaning, so a shifted line can move a value to another account without an error, and the format is larger than the file needs.
- **JSON.** No dependency, but no comments in a file that is kept by hand.
- **`github.com/pelletier/go-toml/v2`.** Also strict (`DisallowUnknownFields`). BurntSushi was chosen for having no dependencies; either would do.

A configuration format is hard to reverse once users keep files in it, so the choice is recorded in a new ADR 0010, proposed with this change and accepted by the maintainer on 8 December 2026.

### D3: Sections, names and what the defaults may hold

The file has a table `defaults` and a table `account` whose keys are the account names. TOML allows writing an account as `[account.home]` or as dotted keys under `[account]`; both decode to the same and both are accepted. Any other top-level key or table is an unknown key.

An account name is 1 to 64 characters of `A-Z a-z 0-9 - _`. These are the characters of a bare TOML key, so the name in the section header is written exactly as on the command line. A name with a dot would need quotes, and without them it would silently become a nested table. Names are compared with regard to case, as TOML keys are.

The key names follow the flags: `email`, `server`, `target`, `recipients-file`, `bw`, `ca`, `organizations` (a list of strings, plural because it is a list).

`[defaults]` may hold `server`, `recipients-file`, `bw` and `ca`. It may not hold:

- `email` and `organizations`, which say which account and what of it is backed up;
- `target`, because generation names do not hold the account (`bw-takeout-<time>-<random>`), so a shared target would mix the generations of several accounts in one directory. Two accounts that name the same target in their own sections are not refused; the documentation advises against it.

The whole file is validated before the run, including the sections of accounts that are not chosen: every key, every type, every server address, every organization ID, every email address and every path prefix. Checks that need the file system, such as whether the target exists, stay in `run.check` and apply to the chosen account only. A mistake in another account then shows at once, not on the day that account is backed up.

### D4: Path resolution

`target`, `recipients-file`, `bw` and `ca` are resolved once, when the file is read, into absolute paths that `run.Config` receives as if they had been flags:

1. `~` alone, or followed by `/` (and on Windows also `\`), is replaced by `os.UserHomeDir()`.
2. `xdg:documents`, `xdg:downloads` and `xdg:desktop`, alone or followed by a separator, are replaced by `xdg.UserDirs.Documents`, `.Download` and `.Desktop` of `github.com/adrg/xdg`.
3. Any other value that starts with `~` or `xdg:` is an error (`~bob`, `xdg:music`).
4. An absolute path stays as it is.
5. Any other path is joined to the directory of the configuration file. That directory is the absolute form of the path the command read, without resolving symbolic links.

No environment variable is expanded in a value, so nothing from the environment can change a path without the file showing it. `adrg/xdg` itself reads the platform's own settings, on Linux `XDG_DOCUMENTS_DIR` and `user-dirs.dirs`; that is the resolution of the user directory, not an expansion of the value.

An empty path value is an error, also for `bw` and `ca`, where an empty flag means the same as none: an empty value would otherwise name the directory of the file, and to leave out is the way to ask for the default (implementation of 8 December 2026). A user directory that the platform does not give as an absolute path is an error too.

A value `bw` without a separator, such as `bw = "bw"`, therefore names a file next to the configuration file. To use the program search path, leave the key out.

*Alternatives considered:* only `~` and relative paths, which needs no dependency (rejected by the maintainer, who wants the `xdg:` shortcuts as in go-homebank-csv); a resolver of our own for the user directories (rejected: on macOS and Windows these come from platform APIs that `adrg/xdg` already wraps); relative paths from the working directory (rejected: a call from cron or another directory would resolve differently).

Fixed after the review (review of 8 December 2026):

- Without a home directory, `adrg/xdg` takes `/` for it, so `xdg:documents` meant `/Documents` while `~` failed. All user directories are unknown then (S4, C4).
- The file is read by the path as given. `filepath.Abs` removes `..` from the text, which names another file where `..` follows a symbolic link; only in that case are the links resolved for the name and the base directory (C10).
- The documentation says that the `XDG_*_DIR` variables apply on every system, and that on Windows a rooted path without a drive counts as relative (C5, C6).
- The fix for C10 still removed `..` textually when the working directory itself was entered through a link. The directory part of `--config` is now compared with its shortened form and resolved from the resolved working directory when they differ; the file name stays as given (second round, C1).
- Not changed: inside the values of the file, `~/link/../x` is shortened textually, as Go joins paths, and may name another file than the system would. The security review of the second round noted it without counting it as a finding: it needs a contrived value in the user's own file, and the report shows the resulting path.

### D5: Location of the file

The default path is `filepath.Join(os.UserConfigDir(), "bw-takeout", "config.toml")`: `$XDG_CONFIG_HOME` or `~/.config` on Linux, `~/Library/Application Support` on macOS, `%AppData%` on Windows. `--config <file>` replaces it; a relative path there refers to the working directory, as every path flag does.

`adrg/xdg` would place the file under `%LocalAppData%` on Windows, as go-homebank-csv does. The maintainer chose `os.UserConfigDir`; the documentation names the Windows path explicitly.

### D6: The address as argument of the login

With an address, the login starts `bw login <address> --raw`. Before that, the address is checked (spec "The email flag names the login address"):

- an `@` that is neither first nor last, because `bw` refuses an address without `@` and the login retry would then ask three times for nothing;
- no leading `-`, because the command line parser of `bw` would read it as an option;
- no white space or control character, at most 256 bytes.

The check lives in one function used by both the flag and the file.

The address becomes visible in the process list of the system while the login runs, including the time the user types the password. It is not a secret, but it is personal data. `bw` offers no other way to pass the address: no variable and no file. [ADR 0006](../../../../docs/decisions/0006-secret-boundary.md) forbids secrets as arguments and is updated in place to name the address as an argument that is no secret. The [security page](../../../../docs/user/security.md) states it; a user on a shared system can use the flag way without `--email`.

Fixed after the review (review of 8 December 2026, S1, maintainer decision): Windows starts a batch file, such as the `bw.cmd` that npm installs, through `cmd.exe`, which reads `&`, `|`, `<`, `>`, `^`, `"` and `%` in an argument as its own, however the argument is quoted for the program. A crafted address could then start a program. The checks end such a run before the first `bw` process unless `bw` is an `.exe` file, which also covers a path to the batch file without its ending. The address stays accepted on other systems and with `bw.exe`. The tests use a stand-in for `bw`; the behavior of `cmd.exe` with a real `bw.cmd` was not observed. Rejected: refusing these characters everywhere, as some are allowed in an address; documenting it only.

The server address is an argument of `bw config server` and gets the same refusal (second round, S1, maintainer decision of 8 December 2026). `--server` was open to this before the change; a configuration file, which may be copied from elsewhere and need not name a `bw`, made it worth closing here. A server address with a percent-encoded path or a query with `&` then needs `bw.exe` on Windows.

*Alternatives considered:* passing `--` before the address, which would also stop option parsing but depends on the parser of `bw` and is not covered by the code reading; writing the address to the prompt of `bw` through standard input, rejected because standard input is the terminal of the user.

### D7: The account check after the status

`collect.Collector` receives the expected address. After the status is accepted, and before the organization list and the first document, it compares the address with `status.UserEmail` with `strings.EqualFold`. A different or empty address ends the snapshot with an `*AccountError` that carries both addresses. The run fails in the phase `snapshot`, and teardown logs out as after any other failure. It is no login failure, so the login retry does not ask.

Since the login already received the address, a mismatch is not expected in normal use. The check makes the guarantee independent of what `bw` does with the argument, and it covers a profile in which a killed run had left another account logged in. It fails closed: an address that the status writes in another Unicode form than the file ends the run without a generation, not with a wrong one.

The comparison ignores case because Bitwarden lowercases the address in several places (`bw.js` lines 18357, 71796, 77582) and the user may write it differently in the file.

### D8: The report

The setup lines gain, before the line of `bw`, when a file is used:

```text
Config:      /home/alice/.config/bw-takeout/config.toml
Account:     home
```

The target, the recipients file and, when the file sets one, the certificate authority file (a line `CA:` after the server) are named with their resolved paths, so the report shows what `~`, `xdg:` and a relative path became. A failed account check ends with

```text
Failed:      snapshot: account: status reports bob@example.org, expected alice@example.org
```

or `status reports no address, expected alice@example.org`. The addresses are no vault content; the report already names the account address after the sync. Characters that are not printable are replaced as everywhere in the report.

Changed after the review (review of 8 December 2026, maintainer decisions):

- A run with a file that fails a check has no setup lines. Its report names the file, the account and the line of the input that failed, with the path the file's value became, before `Generation:` and `Failed:` (C8). `run` returns such a failure as a `*CheckError` whose text holds no path, so a run from flags keeps its lines. The file and the account are recorded before the first check, the limit of crash dumps (second round, C2 and S2).
- The `CA:` line was added, because a certificate authority of the file decides which server `bw` trusts and no line showed it (S2).
- Declined: renaming the first `Account:` line, which holds the name of the account, although a later line with the same label holds the address and ID (C9). The maintainer keeps the labels.

### D9: Usage errors name what was wrong

A usage error from the file prints one line on standard error, `bw-takeout: <file>: <message>`, with the line where known, and exits with 2 without the usage text, which would not help. A usage error from the flags that this change adds (a flag next to `--account`, `--config` alone, an invalid `--email`) prints `bw-takeout: <message>` before the usage text. The existing flag errors keep their behavior; naming them is not part of this change.

A missing or unreadable configuration file is a usage error too: nothing has run, and the call cannot be interpreted without it. A target or recipients file that the file names but that does not exist stays a failed check with exit status 1, as with flags.

A flag next to `--account` is also named when its value is invalid: the organization IDs are checked after the two ways are told apart. The error of an invalid account name points to `--account` (review of 8 December 2026, C7).

### D10: The ownership and permissions of the file are not checked

The file can name the `bw` executable, the recipients and the target. Whoever can write it can redirect backups to their own recipient or start a program of their own. The same holds today for the recipients file and for a script that calls the flag way, and neither is checked. A user whose configuration directory others can write has a larger problem than this file. The security page states what the file controls and that it, and the recipients file it names, must be writable by the user only (maintainer decision of 8 December 2026).

The security page also says what the report cannot do against a hostile file: the `bw` it names starts for its version query before any line is shown (review of 8 December 2026, S3). The report names a certificate authority file of the configuration file (S2, see D8). The pages that said organizations come from the flag alone are corrected (C2), and the two requirements of `backup-run` that said so are reworded in the delta (C1).

*Alternative considered:* refuse a file that is not owned by the user or that group or others can write, as `ssh` does, on Linux and macOS. Not chosen for consistency with the recipients file and because it does not work the same way on Windows.

## Risks / Trade-offs

- [The address in the process list] → Documented in security.md and ADR 0006; the flag way without `--email` avoids it.
- [`adrg/xdg` on macOS and Windows is not run in CI] → The unit tests cover the resolution logic with an injected user directory; the platform values come from the library. Documented as a limitation.
- [A Windows path in a TOML basic string, `"C:\Users\..."`, is an escape error] → The parse error names the line; the documentation recommends `'...'` or forward slashes.
- [Two accounts with the same target mix generations] → Not refused; documented. `verify` names the account of each generation.
- [Unicode forms of the address differ between the file and the status] → Fails closed with both addresses in the report.
- [Two new dependencies] → Both MIT-licensed; BurntSushi has none of its own; `adrg/xdg` builds nothing but `golang.org/x/sys`. Its `go.mod` also requires `testify` and, through it, `go-spew`, `go-difflib` and `yaml.v3` for its own tests. These four appear in `go list -m all` but are not compiled into the program or its tests (maintainer decision of 8 December 2026: keep the library, check what is built instead of the module graph). Dependabot covers both with the Go ecosystem.

## Migration Plan

None needed: the flag way is unchanged, and the file is new. A user creates the file when they want named accounts. Removing the file restores the previous situation.
