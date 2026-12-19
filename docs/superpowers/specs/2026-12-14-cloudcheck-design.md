# cloudcheck: a manual exercise against Bitwarden Cloud on Windows and Linux (design)

Status: approved in conversation on 14 December 2026. Size: a small change, no OpenSpec change (a development tool and a test record, no product behavior is touched).

## Intent

The criteria for `v0.1.0` in [releases](../../development/releases.md#criteria-for-v010) ask for a backup run against Bitwarden Cloud with a release candidate and for a test on Windows with the real `bw`. The only Cloud run so far was the [spike of 6 December 2026](../../research/bitwarden-cloud-spike-2026-12-06.md), made by hand with the code of before `reuse-cli-profile`, `login-retry`, `named-accounts`, `multiple-accounts` and the release. The Windows build has only run against a stand-in for `bw`.

Both questions are answered by the same exercise: run the release candidate twice against the Cloud on a system, check the result and record it. The Cloud account is the maintainer's private one, so it stays out of CI ([CONTRIBUTING](../../../CONTRIBUTING.md): no credentials of a private account in a workflow). The exercise runs in a Windows VM and in the dev container, and the maintainer types the master password and the two-step code at the terminal, as every user does. Everything else is automated.

## Goals

- One program, `internal/tools/cloudcheck`, that runs on Windows and on Linux and does the steps after the typing: two backup runs, `verify` of both generations, the checks, and a record for the test strategy.
- A record that holds no secret and no vault content, and that the maintainer can paste into [testing](../../development/testing.md).
- The same program for the Windows test and for the Cloud test, so one run on each system answers both criteria.

## Non-goals and anti-goals

- No credential of the account is stored, passed as a flag or written to a file, and none is typed by the program. The master password and the code are typed at the prompts of `bw`.
- No use in CI and no change to product code, to `bw-takeout` or to its specs.
- No seeding of the account. The items of the spike (four items, two attachments, a passkey, an archived item) are expected to be still there; the maintainer checks. Without them the run still checks, with the counts the maintainer gives.
- Not a replacement for the Vaultwarden suite. It adds the cases that only the Cloud and Windows show.

## Constraints

- `bw-takeout backup-standalone` needs a terminal on standard input and standard error. The program passes its own standard input and standard error to the child and copies standard output, so on Windows the real console is the one the maintainer types in.
- The program must survive a Ctrl-C of the maintainer, because on Windows and on Linux the console sends it to every process of the group, and still record the outcome.
- The run adds one device entry and one email on the first login of a new profile ([spike](../../research/bitwarden-cloud-spike-2026-12-06.md)); the second login of the exercise must add none.
- A generation holds the whole vault. The throwaway work directory is removed at the end unless the maintainer asks to keep it.

## Approaches

- **A, a PowerShell script for Windows and a shell script for Linux.** Two languages and two copies of the checks, and no tests. Rejected.
- **B, a Go program in `internal/tools`, built for both systems. Chosen.** One code base, the existing age library generates the throwaway key so the VM needs no `age`, and the parsing of the report is covered by unit tests. It is cross-built in the dev container, so the VM needs no Go.
- **C, an automated run in CI with the credentials in secrets.** Declined by the maintainer: the account is private and may hold private data later.

## Design

`cloudcheck -takeout <exe> -bw <exe> -email <address> [-server <url>] [-work <dir>] [-expect-items N] [-expect-attachments N] [-interrupt] [-keep]`

1. **Preflight.** It reads `bw-takeout --version` and `bw --version`, hashes the `bw` file, and creates the work directory with a throwaway age identity and its recipients file. It refuses a work directory that exists.
2. **Rounds.** Round 1 and round 2 run `bw-takeout backup-standalone` against the server (default `https://vault.bitwarden.com`) with the email address, so `bw` asks only for the password and the code. With `-interrupt`, a third round is started in which the maintainer presses Ctrl-C.
3. **Reading the report.** The program keeps only the lines it knows: `Version:`, the `bw` line, `Profile:`, `Attachments:`, `Verdict:` with its counts, `Logout:`, the path of the generation, the lines of findings and warnings, and `Interrupted`. It never keeps the account address or ID, the paths, or any other line.
4. **Verify.** `bw-takeout verify --identity` of the generation of each round, with its exit status and the counts it prints.
5. **Checks.** Round 1 and round 2: exit status 0, verdict verified, 0 findings (warnings are listed and never fail a check, because they do not change the verdict), the logout `ok`, the profile removed or kept as the run reports it, equal counts in both rounds and in both `verify` outputs, the expected counts when given, round 2 `Profile:` state `reused`, and the version line names a release candidate. Interrupt round: exit status 1, the report says it was interrupted, the logout line is present, no generation of the round exists.
6. **Record.** It prints a Markdown block with the date, system and architecture, the versions, the `bw` hash, the table of checks with pass or fail, and the lines kept in step 3. Its exit status is 0 when every check passed and 1 otherwise. The work directory is removed unless `-keep`.

What stays manual: typing in the rounds, looking at the device list of the web vault before and after (one new entry expected), and the Ctrl-C of the optional round.

## Decided

- The work is a development tool, so it follows the pattern of `loginprobe`: its own package under `internal/tools`, imported by nothing.
- Windows gets a cross-built `bw-takeout.exe` from the tag `v0.1.0-rc.1`, because there is no Windows archive yet. The result for Windows therefore says "built from the tag, not from an archive".
- `bw` for Windows is the official single-file build, the case that [limitations](../../user/limitations.md#using-bw) call untested.

## Left to the builder

- Splitting the program into functions that the unit tests reach (report parsing, the checks, the record) and a thin part that starts processes.
- The wording of the record, as long as it names no secret.
