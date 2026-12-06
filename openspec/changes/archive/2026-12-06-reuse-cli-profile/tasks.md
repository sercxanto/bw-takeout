# Tasks

## Recommended apply setup

Model Opus, effort high. The change crosses `profile`, `bwcli`, `run`, `report` and the Vaultwarden suite, adds a file lock with separate Unix and Windows code, and moves an essential security assumption, what stays on disk between runs, so mistakes in the order of lock, status check, logout and removal would leave tokens behind or lose the device.

## 1. Kept profile, location and lock

- [x] 1.1 Normalize the server address and derive the profile name `<host>-<hash>` in `internal/profile` (design D2). Verify with table tests: case of the host, a trailing slash and the default port 443 give the same name; another port, another path and another host give different names; the name holds only characters that are valid in a file name on Linux, macOS and Windows.
- [x] 1.2 Resolve the profile location in a state directory per platform (design D3), with `XDG_STATE_HOME` on Linux when it is an absolute path. Verify with tests per platform under build tags: the default path, `XDG_STATE_HOME` set, `XDG_STATE_HOME` relative (ignored), and that the location is created with mode 0700 on Unix.
- [x] 1.3 Add the exclusive, non-blocking lock on `<name>.lock` beside the profile directory, with `flock` on Linux and macOS and `LockFileEx` on Windows (design D4). Verify with tests on every platform of CI: a second lock in the same process and in a child process is refused without waiting; the lock is free after release; the lock is free after the child that held it is killed; locks of two servers do not block each other.
- [x] 1.4 Open or create the kept profile of a server under the lock, keep its data directory, and require an empty working directory; replace a profile (remove, create empty, same name, lock kept) at most once per run (design D8). Verify with tests: first open creates both directories empty with mode 0700 on Unix; a second open finds the files the first left; a file in the working directory leads to replacement and the file is gone; a profile that cannot be removed gives an error that names the path (missing write permission on Unix, an open file on Windows, as the existing removal tests do).
- [x] 1.5 Change teardown to keep the profile after a logout that succeeded or counts as not needed and to remove it otherwise, and to leave it unchanged when no login was started (design D7). Verify with tests for each scenario of `bw-profile` "Teardown keeps a logged-out profile".
- [x] 1.6 Restrict leftovers to the per-run form, in the new location and in the former location under the cache directory; never list kept profiles or lock files. Verify with tests for each scenario of `bw-profile` "Leftover profiles are reported and never removed", including unrelated entries and a lock file.
- [x] 1.7 Add the scenarios of the `bw-profile` delta to the spec coverage in `docs/development/testing.md`, removing the rows of "Fresh profile for every run". Verify: every scenario has a row whose test names exist in the code.

## 2. Proof that bw uses a kept profile

- [x] 2.1 Teach the fake `bw` in `internal/bwcli/fakebw` and `internal/bwcli/bwclitest` to start with an existing `data.json`, to keep its login state in the data directory across runs, and to take a new scenario for a later run in the same profile. Update its package documentation. Verify with tests in `internal/bwcli/bwclitest`: a second run in the same data directory sees the state the first left, logged in or logged out, and `data.json` is not recreated.
- [x] 2.2 Implement design D6 in `internal/bwcli`: for a kept profile, the confirmation before the login also requires that the status reports the server address of the run in normalized form; a mismatch gives the class profile not used. Verify with tests for each scenario of the `bw-invocation` delta, and that a new profile is confirmed as before.
- [x] 2.3 Add the scenarios of the `bw-invocation` delta to the spec coverage in `docs/development/testing.md`. Verify: every scenario has a row whose test names exist in the code.

## 3. Run, report and exit status

- [x] 3.1 Implement the order of design D5 in `internal/run`: checks and crash dump limits, then lock, open, leftovers, version, the status of a kept profile, a logout of a login left behind with the limit and classes of the teardown logout, replacement when the profile stays logged in, then server and login. A refused lock ends the run before any `bw` process. Verify with run tests against the fake for each scenario of "A run against a server in use ends before bw" and "A profile left logged in is logged out before the login", and that a failed check or crash dump limit leaves an existing kept profile byte for byte unchanged and unlocked.
- [x] 3.2 Keep or remove the profile in teardown as in design D7, and adapt `Outcome.TeardownComplete` and the exit status. Verify with run tests for each changed scenario of "Logout after every login attempt", "Logout is bounded", "Interrupts end the run and keep teardown" and "Exit status of a backup"; the existing tests of "An interrupt during teardown ends the logout" and "A core file left by bw ends the run" pass and still find the profile removed.
- [x] 3.3 Print the state of the profile before the login and at the end in `internal/report` (design D9, requirement "Report names the state of the profile"), and the reason of a refused lock. Verify: the table tests in `report_test.go` compare every new line exactly, and the sentinel test of "Report holds no vault content and no bw text" passes with a profile path that contains a control character.
- [x] 3.4 Run two consecutive runs against the fake in one test, the second reusing the profile, and a run whose profile was left logged in by a killed first run. Verify: the second run reports the profile as reused, the third logs out first, and every run ends with the profile kept and exit status 0.
- [x] 3.5 Update `docs/user/security.md` ("The CLI Profile of a Run" and the leftovers): the location per platform, what a logged-out profile holds, the lock, the case of a killed run, and that a failed logout removes the profile. Update `docs/user/limitations.md` ("One device entry per run", "Interrupting a Backup") and `docs/user/usage.md` (report lines, the refused lock). Verify: no page still says that every run uses a fresh profile or removes its profile at the end.
- [x] 3.6 Add the scenarios of the `backup-run` delta to the spec coverage in `docs/development/testing.md`. Verify: every new or changed scenario has a row whose test names exist in the code.

## 4. ADR

- [x] 4.1 Update the proposed [ADR 0006](../../../docs/decisions/0006-secret-boundary.md) in place as in design D10: replace the paragraph on the profile lifetime by the kept, logged-out profile per server, with the measured content of a logged-out profile, the removal after a logout that was not successful, and the alternatives of design D1. Keep the status proposed. Verify: the ADR links the Cloud spike and its addendum, and the decision index is unchanged apart from the title if it changes.

## 5. Vaultwarden suite

- [x] 5.1 Adapt `internal/e2e` to kept profiles: the profile location moves from the cache to the state directory of the test home, and the check that the location is empty after a run becomes a check that it holds exactly the kept profile of the server and its lock file. Verify: `go vet -tags vaultwarden ./internal/e2e/` passes.
- [x] 5.2 Add a scenario with two backup runs of one account against one server. Verify: both runs are verified with exit status 0, the second report states that the profile was reused, and the device list of the account read over the API holds one device whose identifier is not that of the seed profile or of the API login.
- [x] 5.3 Run `go test -count=1 -tags vaultwarden -v ./internal/e2e/` in the dev container. Verify: all tests pass, including the login failure scenarios, whose profile is kept after a logout that counts as not needed.
- [x] 5.4 Ask the maintainer to start `vaultwarden.yml` on the commit of this change and record the run in `docs/development/testing.md` with the commit, the duration and the scenarios. Verify: the record names a passing run.

## 6. Bitwarden Cloud

- [x] 6.1 Dropped by the maintainer on 6 December 2026, to keep manual tests to a minimum (CONTRIBUTING.md). The Cloud behavior is covered by the addendum of the Cloud spike, in which a second login from a kept, logged-out profile added no device and sent no email, and the product's use of the kept profile by the Vaultwarden suite, locally and in CI, with one device for two runs. That `bw-takeout` itself, run twice against Bitwarden Cloud, adds one device is recorded as open evidence in the design, the limitations and the test strategy; the reports of the first regular Cloud runs (`new`, then `reused`) will show it.

## 7. Roadmap and checks

- [x] 7.1 Update `docs/development/architecture.md`: the component `profile` and the order of phases, and roadmap item 5 with this change implemented, waiting for the reviews, the run of `vaultwarden.yml` and the archive. Verify: no page names a fresh profile per run as the current behavior.
- [x] 7.2 Run `mise run check` and `openspec validate reuse-cli-profile --strict`. Verify: both pass, the skip report shows only expected skips, and `.github/expected-skips.txt` changes only for a lock test that cannot run on a platform, with its reason.

## Review fixes

Review of 6 December 2026, first round. C are findings of the code review, S of the security review.

- [x] R1 (C3) A kept profile is not replaced when `bw` cannot start (class `start`), because `bw` never read it and a new profile fails as well. Regression test `run.TestBWThatCannotStartKeepsTheProfile`.
- [x] R2 (observation of the security review) A profile whose replacement could not be removed is removed again at teardown and never reported as kept. Regression tests `run.TestFailedReplacementIsNotKept` and `profile.TestTeardownAfterAFailedReplacement`.
- [x] R3 (C2) `docs/user/usage.md` and `README.md` no longer say that every run adds a device or uses a per-run profile.
- [x] R4 (C4) `docs/development/testing.md`: the run test environment, step 5 of the backup exercise and the login exercise name the kept profile and its location.
- [x] R5 (S2) The security page, ADR 0006 and the risks of the design state that home backups copy the state directory, and when it holds tokens.
- [x] R6 (S3) The risks of the design and ADR 0006 state the consequence of the weaker proof of D6 for the user's own `bw` profile.
- [x] R7 (C1, maintainer decision of 6 December 2026) A server address that normalizes to `https://bitwarden.com`, which `bw` stores as no address, is a usage error, and the usage text names `https://vault.bitwarden.com`. Spec deltas of `backup-run` "Backup inputs are flags" and `bw-invocation` "Server address is checked before use". Regression tests `bwcli.TestValidServerAddressExported`, `bwcli.TestAddressThatBwStoresAsNoAddress` and `main.TestServerAddressOfTheCloudWithoutHost`.
- [x] R8 (S1, maintainer decision of 6 December 2026) A run sets a reused profile and its two directories back to mode 0700 on Linux and macOS, and ends before `bw` with the path when it cannot. Spec delta of `bw-profile` "Profile is readable by the owner only". Regression test `profile.TestReusedProfileIsReadableByTheOwnerOnly`, skipped on Windows like `TestPermissionsOnLinuxAndMacOS`, with an entry in `.github/expected-skips.txt`.

Second round of 6 December 2026. The fixes were made after the second round on the maintainer's request and were not reviewed again.

- [x] R9 (S1 of the second round, maintainer decision: option 1) A reused profile in which an entry is not owned by the user, is not a directory or a regular file, or is a file with a second hard link ends the run before `bw` with the path of the entry. Spec delta of `bw-profile` "Profile is readable by the owner only". Regression test `profile.TestReusedProfileWithAForeignEntry`, skipped on Windows, with an entry in `.github/expected-skips.txt`.
- [x] R10 (C3 of the second round) A host whose first label is a reserved device name of Windows (`con`, `prn`, `aux`, `nul`, `com0` to `com9`, `lpt0` to `lpt9`) gets a leading underscore in the profile name. Regression test `profile.TestNameOfAHostWithAReservedWindowsName`; not run on Windows.
- [x] R11 (C1 and C2 of the second round) `docs/user/usage.md` names the state `reused, found logged in` and lists `https://bitwarden.com` among the usage errors of the exit status table.
- [x] R12 (observation of the second code review) The security page states that a run killed with SIGKILL cannot stop its `bw` processes, which can go on in the profile after the lock is free.

## Workflow follow-up

- Run the independent code and security reviews as `openspec/config.yaml` requires, after the last task.
- Archive the change after the reviews, the passing run of `vaultwarden.yml` and the Cloud record of task 6.1.
