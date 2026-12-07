# Tasks

## Recommended apply setup

Model Sonnet, effort high. The change is small and fully designed, but it adds a read of the terminal that must end on an interrupt and must not take input from the next `bw login`, and it runs a logout outside teardown, where the order of cause, limit and interrupt decides the result.

## 1. Fake with a changing login

- [x] 1.1 Let `internal/bwcli/fakebw` answer the login differently per call, so that a scenario can refuse the first one or two logins with exit code 1 and let the next one succeed (design D7). Update the documentation of the fake and of its scenario format. Verify with a test in `internal/bwcli/bwclitest`: a scenario that refuses one login and accepts the second gives the class `exit` and then a session key, and an existing scenario with one login answer behaves as before.

## 2. The retry in the run

- [x] 2.1 Add the question to `internal/run` as in design D3: printed on standard error on a line of its own, one line read byte by byte from standard input in its own goroutine, the run waiting for the line or the end of its context, the answers yes (empty, `y`, `yes`), no (`n`, `no`, end of input) and unknown (anything else, also a line over 64 bytes, whose rest is dropped). Verify with unit tests over a pipe: each answer, case and white space, a line over 64 bytes, the end of input, an unknown answer followed by an empty one, a cancelled context while the read waits, and that bytes after the line ending stay in the pipe.
- [x] 2.2 Put the loop around the login in `run.session` as in design D1, D2 and D4: only the class `exit` leads to the question, at most three attempts, a logout bounded by the logout limit under the run context after a yes and before the next login, judged by `logoutResult`, and the error of the last attempt for every ending path. Record the number of attempts in the outcome. Verify with run tests against the fake for every scenario of "A refused login can be tried again" and "Answers that end the login" in the delta, and for "Login refused twice": the number of logins and logouts, the profile directory, the exit status, the `Failed:` line, and for the interrupt that the report states an interrupt. The existing tests of a refused login (`teardown_test.go`, `logout_status_test.go`) pass after they answer the question with no, and no other existing test changes.
- [x] 2.3 Add a run test where an interrupt arrives during the logout after a yes. Verify: no further login is started, the report states an interrupt, teardown logs out within its limit, and the exit status is 1.

## 3. Report

- [x] 3.1 Print `Login:       <n> attempts` in `internal/report` for a run with more than one attempt, before `Generation:`, as in design D5. Verify with the table tests in `report_test.go`: two and three attempts give the line exactly, one attempt gives no line, and the redaction test of the run (`redaction_test.go`) still finds no sentinel with an answer of the question that holds a sentinel.

## 4. Documentation

- [x] 4.1 Update `docs/user/usage.md`: the login section with the question, its answers, the three attempts and which failures lead to it, and the new report line. Update `docs/user/limitations.md` "Interrupting a Backup": Ctrl-C at a prompt of `bw` still ends the run without the question, Ctrl-C at the question is an interrupt, and the behavior at the question on Windows is not observed. Verify by reading both pages against the delta: every answer and both Ctrl-C cases are described, and no sentence still says that a refused login always ends the run.
- [x] 4.2 Update `docs/development/architecture.md`: roadmap item 5 names this change and the order of the next two changes from the explore session of 7 December 2026 (a configuration file with named accounts, then one run over several accounts), and the note "Waiting for the archive" of `reuse-cli-profile` is replaced by its archive date, 6 December 2026. Verify: `grep -n "Waiting for the archive" docs/development/architecture.md` prints nothing.
- [x] 4.3 Add every scenario of the delta to the spec coverage in `docs/development/testing.md`, and note there that the fake now answers a login per call, which covers a retry with a later success beyond unit level. Verify: every new or changed scenario has a row whose test names exist in the code.

## 5. Vaultwarden suite

- [x] 5.1 In `internal/e2e/login_failure_test.go`, answer the question with `n` in both login failure scenarios and assert that it appeared once after the prompts of `bw`. Add a scenario that types a wrong master password, answers the question with an empty line, then types the right password and code, and expects exit status 0, a verified generation, `Login:       2 attempts`, a kept profile and one device entry (design D7). Update the description of the scenarios in `docs/development/testing.md`. Verify: `go vet -tags vaultwarden ./internal/e2e/` passes.
- [x] 5.2 Run `go test -count=1 -tags vaultwarden -v ./internal/e2e/` in the dev container. Verify: all tests pass, the question appears in both login failure scenarios and in the new one, and the new scenario reports two attempts. If a refused login gives another class than `exit`, record it and stop for a maintainer decision.
- [ ] 5.3 Ask the maintainer to start `vaultwarden.yml` on the commit of this change and record the run in `docs/development/testing.md` with the commit, the duration and the `Failed:`, `Login:` and `Logout:` lines of the login scenarios. Verify: the record names a passing run.

## 6. Review fixes

- [x] 6.1 (C2, S2) An end of input at the question that comes before its signal is recorded must not turn that signal into an interrupt during teardown, which skips the logout. The question waits 200 ms for the end of the run context after its input ended (design D6). Verify with `TestInterruptThatFollowsTheEndOfInput`, which fails without the fix.
- [x] 6.2 (C1) Ctrl-C at a prompt of `bw` 2026.11.1 gives the class `exit` and led to the question. Maintainer decision of 7 December 2026: ask only when `bw` ended with an exit code (design D1). Verify with `TestBWEndedByASignalIsNotRetried` and, against the real `bw`, `TestCtrlCAtAPromptEndsTheRun`, which both fail without the fix.
- [x] 6.3 (S1) A `bw login` that fails after the authentication can leave `bw` logged in while the question waits. Maintainer decision of 7 December 2026: keep the order, correct the risk in design.md and state it in the user documentation. Verify by reading: design D2 and its risks, `docs/user/usage.md` and `docs/user/security.md` say that the logout follows the answer.
- [x] 6.4 (second round, C1) Ctrl-C at a prompt of `bw` on Windows is expected to lead to the question, not only possibly. Say so in the design risks and in `docs/user/limitations.md`. Documentation only; verify by reading both.
- [x] 6.5 (second round, C2) The alternative "Log out first, then ask" in design D2 names both differences for the user. Documentation only.
- [x] 6.6 (second round, C3) The comment of `TestOtherLoginFailuresAreNotRetried` names the scenario and cases it covers. Comment only.

## Workflow follow-up

- Archive the change after the reviews of the apply guidance and the run of `vaultwarden.yml` passed.
- Start the explore session for the configuration file with named accounts.
