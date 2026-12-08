# Tasks

## Recommended apply setup

Model Sonnet, effort high. The change touches many packages and adds two dependencies, but each part is small and fully designed. The risky parts, strict reading, path resolution and the address as an argument, are pure functions that table tests cover well.

## 1. Dependencies and ADR

- [x] 1.1 Add `github.com/BurntSushi/toml` and `github.com/adrg/xdg` with `go get`, pinned to their latest releases, and run `go mod tidy`. Check their licenses and their own requirements: BurntSushi must add no module, `adrg/xdg` nothing beyond `golang.org/x/sys`. Record both in `docs/development/architecture.md` where the dependencies are named. Verify: `go mod tidy -diff` shows no change, `go list -deps -test ./...` shows no package of a module that this change adds beyond the two and `golang.org/x/sys` (the test requirements of `adrg/xdg` stay in the module graph only, see design, risks), and `.github/dependabot.yml` covers the Go modules.
- [x] 1.2 Write ADR 0010 "Configuration file format" with status proposed (design D2 and D3): context, TOML with strict reading, the sections and key names, alternatives YAML and JSON, and the consequence that the format is hard to change once users keep files. Add it to `docs/decisions/README.md`. Verify: the ADR list links it and names it proposed.

## 2. Reading the file

- [x] 2.1 Create `internal/config` with the reader of design D2 and D3: decode into fixed structs with BurntSushi, turn every undecoded key into an error with its key path, check account names, the allowed keys of `[defaults]` and of an account, the required keys after the defaults are applied, and every value of every account with the same checks as the flags (server address via `bwcli.ValidServerAddress`, organization IDs via `vaultid.ValidOrganizationID` with the duplicate rule, the address check of task 3.1). Errors name the file, the key path and the line where the library gives one, and never a value. Verify with table tests for every scenario of the requirements "The file is TOML and read strictly", "Accounts are sections with restricted names", "An account names its address, server, target and recipients" and "Defaults complete an account" in the `backup-config` delta, plus: dotted keys under `[account]` decode like a section, a key `target` or `email` in `[defaults]` fails, a sentinel value in an invalid key never appears in the message.
- [x] 2.2 Add the path resolution of design D4 to `internal/config`, with the home directory, the user directories and the directory of the file injected for tests. Verify with table tests for every scenario of "Paths in the file are portable", plus `~` alone, `xdg:documents` alone, an absolute path unchanged, `..` from the file's directory, `~\x` on Windows only (build-tagged or `filepath.Separator`-aware test), and `bw = "bw"` resolving next to the file.
- [x] 2.3 Add the default location of design D5 (`os.UserConfigDir()/bw-takeout/config.toml`). Verify with a test that sets `XDG_CONFIG_HOME` on Linux and expects the path below it, and with tests for "No file at the default location" and an unreadable file: both are usage errors naming the path.

## 3. Command line and login address

- [x] 3.1 Add the address check of design D6 as one exported function (in `internal/bwcli`, next to `ValidServerAddress`). Verify with a table test for every scenario of "The email flag names the login address", plus a leading or trailing `@`, a tab, a control character and 257 bytes.
- [x] 3.2 Extend `cmd/bw-takeout` as in design D1 and D9: the flags `--account`, `--config` and `--email`; with `--account` only `--config` is allowed and the file gives every input; `--config` alone is a usage error; a new usage error prints `bw-takeout: <message>`, and an error of the file prints `bw-takeout: <file>: <message>` without the usage text. Extend `run.Config` with the address, the path of the file and the account name. Update the usage text. Verify with tests in `cmd/bw-takeout` for every scenario of "The account flag replaces the input flags", "Backup inputs are flags" and "Flags keep their meaning without a file", each asserting that no `bw` process was started and no profile was created where the scenario says so, and that `docs_test.go` still matches the usage text.
- [x] 3.3 Pass the address to the login as `bw login <address> --raw` in `internal/bwcli` (design D6), on every attempt of the login retry. Let the fake `bw` record the arguments of the login. Verify with tests for every scenario of "The login receives a given email address" in the `bw-invocation` delta, using the recorded arguments.

## 4. Account check and report

- [x] 4.1 Add the account check of design D7 to `internal/collect`: after the status is accepted and before the organization list, compare with `strings.EqualFold`; a mismatch or an empty address returns an `*AccountError` with both addresses. Verify with tests for every scenario of "The account is confirmed after the status" in the `capture-collection` delta, asserting through the fake that neither the organization list nor any document was requested after a mismatch.
- [x] 4.2 Report the setup lines `Config:` and `Account:` and the resolved paths, and the `Failed:` line of a failed account check, in `internal/report` as in design D8. Verify with the table tests in `report_test.go` for the scenarios "Run with a configuration file", "Run with flags only", "Another account logged in" and "Status without an address", and with a run test that a mismatch gives exit status 1, no generation, no login question and a logout in teardown. The redaction test of the run still finds no sentinel.

## 5. Documentation

- [x] 5.1 Rewrite `docs/user/configuration.md`: location per platform with the Windows path of design D5, `--config`, an example file with `[defaults]` and two accounts, every key, what `[defaults]` may hold and why `target` may not, account names, the path rules with `~`, `xdg:` and relative paths, the advice to quote Windows paths with `'...'` or use `/`, the advice against a shared target, and the usage errors. Verify by reading it against the `backup-config` delta: every requirement is described, and the example file parses with the reader (add it as a test fixture that `internal/config` tests read).
- [x] 5.2 Update `docs/user/usage.md`: the two ways of giving inputs, `--account`, `--config` and `--email` in the flag table, the login without the address prompt, the report lines `Config:` and `Account:`, and the `Failed:` line of the account check. Update `docs/user/limitations.md` with what the account check compares (the address, case ignored) and that the user directories on macOS and Windows are untested. Verify by reading both pages against the deltas of `backup-run` and `capture-collection`.
- [x] 5.3 Update `docs/user/security.md` and ADR 0006 in place (design D6 and D10): the address is visible in the process list during the login, the flag way without `--email` avoids it; the configuration file and the recipients file it names control where backups go and to whom they are encrypted, so only the user may write them, and the program does not check this. Verify by reading: ADR 0006 names the address as an argument that is no secret, and security.md names both points.
- [x] 5.4 Update `docs/development/architecture.md`: the inputs (flags or file, no longer "no configuration file yet"), the package `internal/config`, and roadmap item 5 with this change. Add every scenario of the four deltas to the spec coverage in `docs/development/testing.md`. Verify: `grep -n "no configuration file yet" docs/development/architecture.md docs/user/configuration.md` prints nothing, and every new scenario has a row whose test names exist in the code.

## 6. Vaultwarden suite

- [x] 6.1 Run the intact scenario of `internal/e2e` once through a configuration file written to a temporary directory, with `--account`, a relative recipients file and the address of the test account, so that `bw` does not prompt for the address. Keep the existing flag-based scenarios. Update the description of the scenarios in `docs/development/testing.md`. Verify: `go vet -tags vaultwarden ./internal/e2e/` passes.
- [x] 6.2 Run `go test -count=1 -tags vaultwarden -v ./internal/e2e/` in the dev container. Verify: all tests pass, the scenario with the file sees no prompt `Email address:` and reports `Config:` and `Account:`, and the generation names the account of the file. If `bw` prompts for the address despite the argument, record it and stop for a maintainer decision.
- [x] 6.3 Ask the maintainer to start `vaultwarden.yml` on the commit of this change and record the run in `docs/development/testing.md` with the commit, the duration and the `Config:`, `Account:` and `Logout:` lines of the scenario with the file. Verify: the record names a passing run.

## Review fixes

First round of 8 December 2026.

- [x] 7.1 S4, C4: without a home directory `xdg:` resolved below `/`. `SystemDirs` now returns no directory then, so `~` and `xdg:` are errors. Tests: `config.TestSystemDirsWithoutAHome`, `main.TestUserDirectoryWithoutAHome`.
- [x] 7.2 C7: an input flag with an invalid value next to `--account` was not named, and the error of an invalid account name did not point to `--account`. Tests: cases of `main.TestAccountFlagWithAnInputFlag` and `main.TestErrorsOfTheFile`.
- [x] 7.3 C10: `--config` with `..` after a symbolic link read another file than the one given. Test: `config.TestFileBehindALinkAndDotDot`.
- [x] 7.4 C1: "Organizations are chosen by flag" and "Report shows how the run ended" would contradict a run from a file after archiving. Both are reworded in the delta, without a change of behavior. Check: `openspec validate named-accounts --strict`.
- [x] 7.5 C2: user pages said organizations come from `--organization` only, and the list of what the file controls left them out.
- [x] 7.6 S2, documentation part: the security page says that the report does not name a certificate authority file.
- [x] 7.7 S3: the security page says that the `bw` a file names starts before the report names it.
- [x] 7.8 C5: the `XDG_*_DIR` variables apply on every system, not only on Linux.
- [x] 7.9 C6: on Windows a path without a drive that starts with a separator counts as relative.

Tasks 7.5 to 7.9 are checked by `main.TestUserPagesAboutTheConfigurationFile`.

Decisions of the maintainer on the findings that change the agreed behavior, 8 December 2026.

- [x] 7.10 C3: two spellings that TOML forbids stay accepted and are documented. Found while checking it: after a key had held a list, such as `defaults = []`, a key could get a second value without an error; such a section is refused. Tests: `config.TestASectionIsNeverBuiltFromAnArray`, `config.TestAKeyIsNeverGivenTwice`.
- [x] 7.11 S1: on Windows an address with characters of the command shell ends the run before any `bw` process unless `bw` is an `.exe` file. Tests: `run.TestAddressThatTheWindowsShellWouldRead`, `run.TestAddressThatBWReceives`.
- [x] 7.12 C8: a failed check of a run with a configuration file names the file, the account and the path. Tests: `run.TestFailedCheckNamesThePath`, `report.TestFailedCheckLines`.
- [x] 7.13 S2: a `CA:` line names the certificate authority file of the configuration file. Tests: `run.TestSetupNamesTheCertificateAuthority`, `report.TestCertificateAuthorityLine`.
- [x] 7.14 A second `--account` replaced the first one unnoticed; it is a usage error. Test: `main.TestRepeatedAccountFlag`.

Second round of 8 December 2026.

- [x] 8.1 C1: `--config` starting with `..`, from a working directory entered through a symbolic link, read one file and took its name and relative paths from another directory. Test: `config.TestDotDotFromALinkedWorkingDirectory`.
- [x] 8.2 C2, S2: a failed crash dump limit did not name the configuration file and the account. Test: `run.TestFailedCrashDumpLimitNamesTheAccount`.
- [x] 8.3 C3: a table written below `organizations` was dropped by a later list. The reader refuses anything written below a value and a key written twice. Test: `config.TestNothingIsWrittenBelowAValue`.
- [x] 8.4 S1, maintainer decision: on Windows a server address with characters of the command shell ends the run as an email address does. Tests: `run.TestServerAddressThatTheWindowsShellWouldRead`, `run.TestServerAddressThatBWReceives`.

## Workflow follow-up

- Archive the change after the reviews of the apply guidance and the run of `vaultwarden.yml` passed.
- Start the explore session for one run over several accounts (`--account` repeatable).
