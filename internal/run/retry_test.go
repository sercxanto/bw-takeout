package run_test

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/publish"
	"github.com/sercxanto/bw-takeout/internal/report"
	"github.com/sercxanto/bw-takeout/internal/run"
)

// The tests of this file belong to the change login-retry.

const (
	retryQuestion = "Login failed. Try again? [Y/n] "
	refusedLine   = "Failed:      login: bw login failed: exit, exit code 1\n"
)

// refused is a login the server refused: bw exits with code 1 and holds no
// login, so the logout after it counts as not needed.
var refused = bwclitest.Behavior{Exit: 1, LogOut: true, Stderr: stderrSentinel}

// refusedThenAccepted is a scenario whose first login is refused.
func refusedThenAccepted(t *testing.T) bwclitest.Scenario {
	t.Helper()
	s := scenarioOf(t, ct.Intact(t))
	s.Commands["login"] = bwclitest.Behavior{Stdout: fakeKey, First: []bwclitest.Behavior{refused}}
	return s
}

// terminalInput makes a pipe the standard input of the run, holding input,
// and returns its write end.
func (e *env) terminalInput(input string) *os.File {
	e.t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		e.t.Fatal(err)
	}
	e.t.Cleanup(func() { r.Close(); w.Close() })
	if _, err := w.WriteString(input); err != nil {
		e.t.Fatal(err)
	}
	e.deps.Stdin = r
	return w
}

// answers is the terminal input of the run, which ends after it.
func (e *env) answers(input string) {
	e.t.Helper()
	e.terminalInput(input).Close()
}

// questions counts the questions on the standard error of the run.
func (e *env) questions() int {
	e.t.Helper()
	b, err := os.ReadFile(e.deps.Stderr.Name())
	if err != nil {
		e.t.Fatal(err)
	}
	return strings.Count(string(b), retryQuestion)
}

// loginsAndLogouts returns the logins and logouts of the runs, in order.
func (e *env) loginsAndLogouts() []string {
	e.t.Helper()
	return slices.DeleteFunc(e.commands(), func(c string) bool { return c != cmdLogin && c != cmdLogout })
}

func wantStarts(t *testing.T, e *env, want ...string) {
	t.Helper()
	if got := e.loginsAndLogouts(); !slices.Equal(got, want) {
		t.Errorf("logins and logouts %q, want %q", got, want)
	}
}

// wantRefused checks a run that ended with a refused login.
func wantRefused(t *testing.T, e *env, r reported, attempts int) {
	t.Helper()
	o := r.o
	if o.Failure == nil || o.Failure.Phase != run.PhaseLogin || bwcli.ClassOf(o.Failure.Err) != bwcli.ClassExit {
		t.Fatalf("failure %v", o.Failure)
	}
	if o.Published != nil || len(e.targetEntries()) != 0 || r.status != 1 {
		t.Errorf("published %v, target %v, status %d", o.Published, e.targetEntries(), r.status)
	}
	if o.LoginAttempts != attempts {
		t.Errorf("%d attempts, want %d", o.LoginAttempts, attempts)
	}
	r.want(t, refusedLine)
}

// wantVerified checks a run that published a verified generation after the
// given number of login attempts and kept its profile.
func wantVerified(t *testing.T, e *env, r reported, attempts int) {
	t.Helper()
	o := r.o
	if o.Failure != nil || o.Published == nil || o.Published.Verdict != publish.VerdictVerified || r.status != 0 {
		t.Fatalf("failure %v, status %d\n%s", o.Failure, r.status, r.stdout)
	}
	if o.LoginAttempts != attempts {
		t.Errorf("%d attempts, want %d", o.LoginAttempts, attempts)
	}
	e.wantProfileKept()
}

// Scenario "Login at the second attempt".
func TestLoginAtTheSecondAttempt(t *testing.T) {
	e := newEnv(t, refusedThenAccepted(t))
	e.answers("y\n")
	r := e.runReported()
	wantVerified(t, e, r, 2)
	// Scenario "Two attempts".
	r.want(t, "Login:       2 attempts\n")
	wantStarts(t, e, cmdLogin, cmdLogout, cmdLogin, cmdLogout)
	if n := e.questions(); n != 1 {
		t.Errorf("%d questions", n)
	}
	var dirs []string
	for _, rec := range e.records() {
		if strings.Join(rec.Args, " ") == cmdLogin {
			dir, _ := rec.Lookup("BITWARDENCLI_APPDATA_DIR")
			dirs = append(dirs, dir)
		}
	}
	if len(dirs) != 2 || dirs[0] != dirs[1] || dirs[0] != e.profile().DataDir {
		t.Errorf("data directories of the logins %q", dirs)
	}
}

// Scenarios "Login with an address" and "Second attempt with an address"
// of the change named-accounts: every attempt passes the address.
func TestEveryAttemptPassesTheAddress(t *testing.T) {
	e := newEnv(t, refusedThenAccepted(t))
	e.cfg.Email = fakeEmail
	e.answers("y\n")
	r := e.runReported()
	if r.status != 0 || r.o.LoginAttempts != 2 {
		t.Fatalf("status %d, %d attempts\n%s", r.status, r.o.LoginAttempts, r.stdout)
	}
	var logins [][]string
	for _, rec := range e.records() {
		if rec.Args[0] == "login" {
			logins = append(logins, rec.Args)
		}
	}
	want := []string{"login", fakeEmail, "--raw"}
	if len(logins) != 2 || !slices.Equal(logins[0], want) || !slices.Equal(logins[1], want) {
		t.Errorf("logins %q, want twice %q", logins, want)
	}
}

// Scenario "Three refused logins". The third answer must stay unread.
func TestThreeRefusedLogins(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands["login"] = refused
	e := newEnv(t, s)
	e.answers("y\ny\ny\n")
	r := e.runReported()
	wantRefused(t, e, r, 3)
	// Scenario "Three failed attempts".
	r.want(t, "Login:       3 attempts\n")
	wantStarts(t, e, cmdLogin, cmdLogout, cmdLogin, cmdLogout, cmdLogin, cmdLogout)
	if n := e.questions(); n != 2 {
		t.Errorf("%d questions", n)
	}
	e.wantProfileKept()
}

// Scenario "No session key", and a stray file: classes other than exit are
// not retried (design D1). The end by a signal is in retry_unix_test.go.
func TestOtherLoginFailuresAreNotRetried(t *testing.T) {
	for name, c := range map[string]struct {
		login bwclitest.Behavior
		class bwcli.Class
	}{
		"no session key": {bwclitest.Behavior{}, bwcli.ClassOutput},
		"stray file":     {bwclitest.Behavior{Exit: 1, WriteFile: "stray"}, bwcli.ClassStrayFile},
	} {
		t.Run(name, func(t *testing.T) {
			s := scenarioOf(t, ct.Intact(t))
			s.Commands["login"] = c.login
			e := newEnv(t, s)
			e.answers("y\n")
			r := e.runReported()
			if r.o.Failure == nil || bwcli.ClassOf(r.o.Failure.Err) != c.class || r.status != 1 {
				t.Fatalf("failure %v, status %d", r.o.Failure, r.status)
			}
			if n := e.questions(); n != 0 || r.o.LoginAttempts != 1 {
				t.Errorf("%d questions, %d attempts", n, r.o.LoginAttempts)
			}
			wantStarts(t, e, cmdLogin, cmdLogout)
		})
	}
}

// Scenario "One attempt".
func TestOneLoginAttemptIsNotReported(t *testing.T) {
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	r := e.runReported()
	wantVerified(t, e, r, 1)
	if strings.Contains(r.stdout, "Login:") || e.questions() != 0 {
		t.Errorf("%d questions\n%s", e.questions(), r.stdout)
	}
}

// The failure of the run is that of the last attempt.
func TestSecondAttemptFailsInAnotherWay(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands["login"] = bwclitest.Behavior{First: []bwclitest.Behavior{refused}}
	e := newEnv(t, s)
	e.answers("y\ny\n")
	r := e.runReported()
	if r.o.Failure == nil || bwcli.ClassOf(r.o.Failure.Err) != bwcli.ClassOutput || r.o.LoginAttempts != 2 {
		t.Fatalf("failure %v, %d attempts", r.o.Failure, r.o.LoginAttempts)
	}
	if n := e.questions(); n != 1 || r.status != 1 {
		t.Errorf("%d questions, status %d", n, r.status)
	}
	wantStarts(t, e, cmdLogin, cmdLogout, cmdLogin, cmdLogout)
}

// Scenario "Logout before the next attempt fails".
func TestLogoutBeforeTheNextAttemptFails(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands["login"] = bwclitest.Behavior{Exit: 1}
	s.Commands[cmdLogout] = bwclitest.Behavior{Exit: 1}
	withoutKeyStatus(s, bwclitest.Behavior{Stdout: statusLocked})
	e := newEnv(t, s)
	e.answers("y\ny\n")
	r := e.runReported()
	wantRefused(t, e, r, 1)
	wantStarts(t, e, cmdLogin, cmdLogout, cmdLogout)
	if r.o.Logout.Result != run.LogoutFailed || r.o.Logout.Class != bwcli.ClassLocked || r.o.ProfileKept {
		t.Errorf("logout %+v, kept %v", r.o.Logout, r.o.ProfileKept)
	}
	e.wantProfileRemoved()
}

// The logout before the next attempt has the logout limit. Stopped there,
// it is not clean, and teardown logs out once more (design D2).
func TestLogoutBeforeTheNextAttemptHangs(t *testing.T) {
	s := refusedThenAccepted(t)
	s.Commands["login"] = bwclitest.Behavior{Stdout: fakeKey, First: []bwclitest.Behavior{{Exit: 1}}}
	logout := s.Commands[cmdLogout]
	logout.First = []bwclitest.Behavior{{Hang: true}}
	s.Commands[cmdLogout] = logout
	e := newEnv(t, s)
	e.deps.LogoutLimit = 2 * time.Second
	e.answers("y\n")
	r := e.runReported()
	wantRefused(t, e, r, 1)
	wantStarts(t, e, cmdLogin, cmdLogout, cmdLogout)
	if r.o.Logout.Result != run.LogoutOK {
		t.Errorf("logout %+v", r.o.Logout)
	}
	e.wantProfileKept()
}

// Scenarios "Answer no" and "End of input at the question".
func TestAnswersThatEndTheLogin(t *testing.T) {
	for name, input := range map[string]string{"no": "n\ny\n", "end of input": ""} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t, refusedThenAccepted(t))
			e.answers(input)
			r := e.runReported()
			wantRefused(t, e, r, 1)
			wantStarts(t, e, cmdLogin, cmdLogout)
			if n := e.questions(); n != 1 {
				t.Errorf("%d questions", n)
			}
			e.wantProfileKept()
		})
	}
}

// Scenario "Unknown answer".
func TestUnknownAnswer(t *testing.T) {
	e := newEnv(t, refusedThenAccepted(t))
	e.answers("x\n\n")
	r := e.runReported()
	wantVerified(t, e, r, 2)
	if n := e.questions(); n != 2 {
		t.Errorf("%d questions", n)
	}
}

// Scenario "Login refused twice".
func TestLoginRefusedTwice(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands["login"] = refused
	e := newEnv(t, s)
	e.answers("y\nn\n")
	r := e.runReported()
	wantRefused(t, e, r, 2)
	wantStarts(t, e, cmdLogin, cmdLogout, cmdLogin, cmdLogout)
	if r.o.Logout.Result != run.LogoutNotLoggedIn {
		t.Errorf("logout %+v", r.o.Logout)
	}
	e.wantProfileKept()
}

// startReported runs the backup in a goroutine, wired through package
// report. The returned function waits for the end and writes the report.
func (e *env) startReported() func() reported {
	var stdout, stderr bytes.Buffer
	w := report.New(&stdout, &stderr)
	e.deps.Progress = tee{e.progress, w}
	done := e.start()
	return func() reported {
		o := e.wait(done)
		w.Final(o)
		return reported{o: o, stdout: stdout.String(), stderr: stderr.String(), status: report.ExitStatus(o)}
	}
}

// wantInterruptedInLogin checks a run that an interrupt ended while it was
// still at the login.
func wantInterruptedInLogin(t *testing.T, e *env, r reported) {
	t.Helper()
	if !r.o.Interrupted || r.o.InterruptedIn != run.PhaseLogin || r.o.Published != nil || r.status != 1 {
		t.Fatalf("interrupted %v in %s, status %d", r.o.Interrupted, r.o.InterruptedIn, r.status)
	}
	r.want(t, "Interrupted during login.\n")
	if strings.Contains(r.stdout, "Failed:") {
		t.Errorf("the report names a failure instead of the interrupt\n%s", r.stdout)
	}
	wantNotices(t, e.progress, false)
	e.wantProfileKept()
}

// waitForQuestion waits until the run has asked.
func (e *env) waitForQuestion() {
	e.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for e.questions() == 0 {
		if time.Now().After(deadline) {
			e.t.Fatal("the run never asked")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// The input can end before the signal that goes with it is recorded: a
// closed terminal gives both, and the console of Windows ends the read at
// Ctrl-C. The interrupt must not be taken for one during teardown, which
// would skip the logout (review of 7 December 2026, findings C2 and S2).
func TestInterruptThatFollowsTheEndOfInput(t *testing.T) {
	e := newEnv(t, refusedThenAccepted(t))
	w := e.terminalInput("")
	finish := e.startReported()
	e.waitForQuestion()
	w.Close()
	time.Sleep(20 * time.Millisecond)
	e.signals <- os.Interrupt
	r := finish()
	wantInterruptedInLogin(t, e, r)
	wantStarts(t, e, cmdLogin, cmdLogout)
	if r.o.Logout.Result != run.LogoutNotLoggedIn {
		t.Errorf("logout %+v", r.o.Logout)
	}
}

// Scenario "Interrupt at the question". The input stays open, as a terminal
// does, so only the interrupt can end the wait.
func TestInterruptAtTheQuestion(t *testing.T) {
	e := newEnv(t, refusedThenAccepted(t))
	e.terminalInput("")
	finish := e.startReported()
	e.waitForQuestion()
	e.signals <- os.Interrupt
	r := finish()
	wantInterruptedInLogin(t, e, r)
	wantStarts(t, e, cmdLogin, cmdLogout)
}

// An interrupt during the logout after a yes stops that logout: no further
// login starts, and teardown logs out under its own limit.
func TestInterruptDuringTheLogoutBeforeTheNextAttempt(t *testing.T) {
	s := refusedThenAccepted(t)
	s.Commands["login"] = bwclitest.Behavior{Stdout: fakeKey, First: []bwclitest.Behavior{{Exit: 1}}}
	logout := s.Commands[cmdLogout]
	logout.First = []bwclitest.Behavior{{Hang: true}}
	s.Commands[cmdLogout] = logout
	e := newEnv(t, s)
	e.answers("y\n")
	finish := e.startReported()
	e.waitForCommand(cmdLogout)
	start := time.Now()
	e.signals <- os.Interrupt
	r := finish()
	// Well below the limit of 5 seconds: the interrupt ended the logout.
	if took := time.Since(start); took > 4*time.Second {
		t.Errorf("the run ended %v after the interrupt", took)
	}
	wantInterruptedInLogin(t, e, r)
	wantStarts(t, e, cmdLogin, cmdLogout, cmdLogout)
	if r.o.Logout.Result != run.LogoutOK || r.o.LoginAttempts != 1 {
		t.Errorf("logout %+v, %d attempts", r.o.Logout, r.o.LoginAttempts)
	}
}
