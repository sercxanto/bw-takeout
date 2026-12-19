# Tasks

## Recommended apply setup

Model Opus, effort medium. The code surface is three functions of `internal/archive` and one input check, but a wrong check would let a file with a classic recipient pass as post-quantum, or let a key or an identity into an error text, and no test of the happy path would notice it. The tests of the failure cases are the work.

## 1. Recipients and identities

- [x] 1.1 Add `NewHybridKey(t)` to `internal/archive/archivetest`, next to `NewKey`, which generates a hybrid identity with `age.GenerateHybridIdentity` and returns it with its recipient. Verify: a test that the recipient string starts with `age1pq1`, the identity string parses with `age.ParseHybridIdentity` and no key is read from a file or from the repository.
- [x] 1.2 Extend `ParseRecipients` in `internal/archive/archive.go` (design D1, D2) to accept hybrid recipients and to refuse a list with both kinds, naming the one-based position of the first recipient of each kind and no value. Verify with tests, one per scenario of the delta of `backup-archive`: `TestTwoHybridRecipientsOpenEach` (the identity of either alone opens the archive), `TestBothKindsRefusedAtWriting` (the error names the two positions, contains neither recipient string, and the destination writer received no byte), the existing two-recipient and no-recipient tests, and `TestUnsupportedRecipientNamesPosition` with a string that begins with `age1pq1` and is damaged, which must give the position and not the string.
- [x] 1.3 Change `ParseRecipientFile` to accept hybrid recipients and to refuse both kinds with the line numbers of the first recipient of each kind, lower number first, and no key (design D2). Verify with tests: a file with two hybrid recipients, comments and empty lines returns both; a file with a native recipient on line 2 and a hybrid one on line 4 is refused with an error that names lines 2 and 4 and contains neither line (`errors.Is` with `ErrRecipientFile`); the same with the kinds swapped; a damaged hybrid line is refused with its line number.
- [x] 1.4 Change `ParseIdentityFile` to accept hybrid identities, in any mix with native ones, and to name the line of a line that is no identity without quoting it (design D3). Verify with tests: a file with one hybrid identity; a file with a native identity on line 1 and a hybrid one on line 2 returns both; a damaged line 2 is refused with `ErrIdentityFile`, names line 2 and contains no part of the line; an empty file is still refused.
- [x] 1.5 Extend `keyPatterns` in `internal/tools/repocheck/main.go` with the start of a hybrid identity, built from pieces like the others, and extend the sentence and the search command in `docs/development/testing.md` (design D8). Verify: `go test ./internal/tools/repocheck` has a case in which a file holding a generated hybrid identity is found, and `go run ./internal/tools/repocheck keys` still finds nothing in the repository.

## 2. Run and verify

- [x] 2.1 Test the input check of the run: a recipients file with both kinds ends the run with the status for no generation, before `bw` starts. Verify with a test in `internal/run` or `internal/e2e` against the fake `bw`, one per scenario "Both kinds in one file": the fake records no call, the profile directory does not exist, the target is unchanged, and the report names the two line numbers and no key.
- [x] 2.2 Test a backup to a hybrid recipients file end to end with the fake `bw`, as the existing backup tests do. Verify: the run publishes a generation, `bw-takeout verify --identity` with the hybrid identity file ends with status 0 and the counts of the fixture, and the same with a mixed identity file whose first line is a native identity that does not match.
- [x] 2.3 Test `verify` of a generation with an identity file whose second line is not an identity (`internal/offline` and the command test). Verify: status 1, the output names line 2 and contains no part of the line.
- [x] 2.4 Check the usage texts of `cmd/bw-takeout/main.go` and the messages of the checks that name "X25519", and change them to say that a recipient is native X25519 or hybrid. Verify: `grep -rn -i x25519 cmd internal --include=*.go` lists only code, comments that name the kind on purpose and tests, and the tests that compare usage text with `docs/user/usage.md` pass.

## 3. Recovery with standard tools

- [x] 3.1 Add the sentence of design D4 to `RECOVERY.txt` in `internal/archive/recovery.go`. Verify: the tests that compare or inspect the text pass after their expectation was updated, and `bw-takeout verify` still ends with status 0 on a generation written by the changed program.
- [x] 3.2 Add `TestRecoveryWithStandardTools` for a hybrid recipient (design D6): write an archive to a hybrid recipient, decrypt it with the age command and unpack it with tar, and compare every file with the captured bytes, the documents of a chosen organization included. Verify: `go test -v -run TestRecovery ./internal/archive` in the dev container shows both tests as passed, not skipped, with age 1.3.2 from `mise.lock`; the test skips only when `age` or `tar` is not in the search path.

## 4. Documentation

- [x] 4.1 Update `docs/user/usage.md` ("Recipients File"): the two forms and their prefixes, that a file holds one kind and the refusal for a mix, that a hybrid recipient is about 2,000 characters long and belongs in the file, the creation with `age-keygen -pq -o <identity-file>` and `age-keygen -y <identity-file>`, and that the number of recipients in the report does not show the kind. Verify: the commands run as written in the dev container with age 1.3.2 and the recipient they print is accepted by `bw-takeout backup-standalone` in a test with the fake `bw`.
- [x] 4.2 Update `docs/user/recovery.md`: what to keep (an age program of version 1.3.0 or later for a hybrid identity, tested with 1.3.2), and the key pair of both kinds. Verify: `grep -n "1.3.2" docs/user/recovery.md` agrees with `mise.toml`, and the commands match 3.2.
- [x] 4.3 Update `docs/user/security.md` ("Key Separation"): what a hybrid recipient protects against and what it does not (an archive copied today, opened with a future quantum computer; the sender is still not authenticated), that the hybrid scheme includes X25519, and that the protection is the one of age 1.3 and not tested here beyond the library. Keep the page's claim about several recipients and say that they must be of one kind.
- [x] 4.4 Update ADR 0003 in place (design D7): the recipient model, the settled open point with the reason for one kind per archive, the age version needed to read, and a note that it stays proposed. Update `docs/decisions/0005-archive-format.md` only if a sentence there names the recipient kind. Verify: `grep -n -i "hybrid\|post-quantum" docs/decisions/0003-age.md` shows no text that says hybrid recipients are not supported.
- [x] 4.5 Update `docs/development/testing.md`: the coverage rows of the new scenarios of the three deltas, with the test names, and a section for the run of this change with the versions of age and `bw-takeout`, the commands and the result. Update `docs/development/architecture.md` where it describes the recipient model. Verify: every scenario of the three deltas has a row naming an existing test (`go test -list` shows the names).
- [x] 4.6 Update `docs/development/releases.md` under "Status of the Criteria": the open point of ADR 0003 and what it waits for. Update `docs/user/limitations.md` only where a sentence names X25519 as the only scheme. Verify: `grep -rn -i "x25519" docs/user docs/development` lists no sentence that is false after the change.

## 5. Release notes

- [x] 5.1 Add one line under `## [Unreleased]`, `### Added` in `CHANGELOG.md`, for a person who runs the program: a backup can be encrypted to hybrid post-quantum age recipients, `age1pq1...` lines of the recipients file as `age-keygen -pq` makes them, which protect an archive copied today against a future quantum computer; a recipients file holds one kind, and reading such an archive needs age 1.3.0 or later. Verify: `go run ./internal/tools/repocheck changelog` passes.

## 6. Checks and decision

- [x] 6.1 Run `gofmt -l .`, `go vet ./...`, `go test -race ./...` and `mise run lint`. Verify: no output from the first, exit status 0 from the others, and `mise run notices-check` reports no change, because `filippo.io/hpke` is already listed.
- [x] 6.2 Run the Vaultwarden suite only if code outside `internal/archive`, `internal/run`, `internal/offline`, `cmd/bw-takeout` and `internal/tools/repocheck` changed; otherwise state in the record of 4.5 that it did not run and why. Verify: the record says which case applies.
- [x] 6.3 After the review rounds of the apply session, ask the maintainer whether ADR 0003 is accepted, with its remaining open point, no sender authentication. Verify: the maintainer's answer is recorded. If it is yes, set `Status: accepted` with the date, update `docs/decisions/README.md`, `docs/development/releases.md` and `docs/development/architecture.md`, and run the lint again. If it is no, leave the status and the notes as 4.4 left them.

## Review fixes

Findings of the first review round of 19 December 2026 (code review C2 to C5; the security review reported no finding and named C3 as well).

- [x] 7.1 (C2) Make ADR 0003 and `docs/development/architecture.md` agree with the code and with `docs/development/releases.md`: the maintainer's note of 19 December 2026 in ADR 0003 and the ADR sentence on `architecture.md` no longer say that hybrid recipients are missing, and the recipient model says that a recipients file is refused before the first `bw` process and a list when the archive is written. Verify: `main.TestPagesAboutHybridRecipients` fails before the fix and passes after it.
- [x] 7.2 (C3) The usage page makes a new recipients file with `>` and says that hybrid recipients replace native ones and are not appended to a file that holds them. Verify: the same test.
- [x] 7.3 (C4) Add a MODIFIED requirement "Inputs are checked before the first bw process" to the delta of `backup-run`, whose text says that the recipients file yields at least one recipient under the rules of "Recipients come from a file", one kind included. Verify: `openspec validate hybrid-age-recipients --strict` passes.
- [x] 7.4 (C5) Test that a hybrid identity that does not match, and a hybrid identity against an archive of a native recipient, give `archive.ErrNoIdentityMatch`, and that `verify` reports "no identity in the identity file matches". Verify: the new tests pass.

Findings of the second review round of 19 December 2026 (code review C1 and C2 of that round; the security review reported no finding). The maintainer chose to fix them without a third round.

- [x] 7.5 (round 2, C1) Write the maintainer's note of 19 December 2026 in ADR 0003 in the past tense throughout and name v1.3.2, the pinned version, as one that provides the hybrid recipients; point the ADR 0003 clause of the bullet "Done, the ADRs" in `docs/development/releases.md` to the current state. Verify: `main.TestPagesAboutHybridRecipients` fails before the fix and passes after it.
- [x] 7.6 (round 2, C2) Name the one-kind rule in the lists of the checks before the first `bw` process in `docs/user/usage.md`, `docs/development/architecture.md` and `internal/run/doc.go`. Verify: the same test, and `go vet ./internal/run`.

## Workflow follow-up

- Archive the change after the review and the decision of 6.3.
- No manual test is planned. The change needs no Bitwarden login: the archive layer, the recipients check and `verify` run against synthetic data, and the real age command is exercised by the recovery test in the dev container and in CI. A run of a real vault to a hybrid recipient would add nothing that these tests do not show.
