package run_test

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/run"
)

// The tests of this file belong to the change logout-when-logged-out: a
// failed logout is classified by a status query without the session key, and
// the class not logged in counts as not needed.

const (
	notNeededLine = "Logout:      not needed, bw reported no login ("
	statusLocked  = `{"serverUrl":"` + fakeServer + `","lastSync":null,"userEmail":"` + fakeEmail + `","userId":"` + fakeUser + `","status":"locked"}`
)

// withoutKeyStatus makes the status of the fake answer as bw does without a
// session key.
func withoutKeyStatus(s bwclitest.Scenario, b bwclitest.Behavior) {
	st := s.Commands[cmdStatus]
	st.NoSession = &b
	s.Commands[cmdStatus] = st
}

// waitForStatusAfterLogout waits until the fake started a status query after
// the logout.
func (e *env) waitForStatusAfterLogout() {
	e.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		cmds := e.commands()
		if i := slices.Index(cmds, cmdLogout); i >= 0 && slices.Contains(cmds[i:], cmdStatus) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	e.t.Error("the fake never started a status query after the logout")
}

// Scenario "Login refused by the server": the login exits with code 1 and
// bw is logged out, so the logout is refused and the status afterwards is
// unauthenticated.
func TestLoginRefusedByTheServer(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands["login"] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel, LogOut: true}
	e := newEnv(t, s)
	e.answers("n\n")
	r := e.runReported()
	o := r.o
	if o.Failure == nil || o.Failure.Phase != run.PhaseLogin || bwcli.ClassOf(o.Failure.Err) != bwcli.ClassExit {
		t.Fatalf("failure %v", o.Failure)
	}
	cmds := e.commands()
	if n := countOf(cmds, cmdLogout); n != 1 {
		t.Errorf("%d logouts in %v", n, cmds)
	}
	if o.Logout.Result != run.LogoutNotLoggedIn || o.Logout.Class != "" || !o.TeardownComplete() || !o.Logout.SessionForgotten {
		t.Errorf("logout %+v", o.Logout)
	}
	if o.Published != nil || len(e.targetEntries()) != 0 || r.status != 1 {
		t.Errorf("published %v, target %v, status %d", o.Published, e.targetEntries(), r.status)
	}
	e.wantProfileKept()
	r.want(t, notNeededLine)
	if strings.Contains(r.stdout, "Logout:      failed") {
		t.Errorf("the report calls the logout failed\n%s", r.stdout)
	}
}

// Scenario "bw logged itself out during the run" with a published
// generation: the logout reports no login, the exit status stays 0.
func TestPublishedGenerationLogoutReportsNoLogin(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands[cmdLogout] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel, LogOut: true}
	e := newEnv(t, s)
	r := e.runReported()
	if r.status != 0 || r.o.Published == nil {
		t.Fatalf("status %d, published %v", r.status, r.o.Published)
	}
	if r.o.Logout.Result != run.LogoutNotLoggedIn || !r.o.TeardownComplete() {
		t.Errorf("logout %+v", r.o.Logout)
	}
	r.want(t, "Generation:  "+r.o.Published.Path+"\n", notNeededLine)
	e.wantProfileKept()
}

// Scenario "Logout refused while bw stays logged in".
func TestPublishedGenerationLogoutRefusedWhileLoggedIn(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands[cmdLogout] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	withoutKeyStatus(s, bwclitest.Behavior{Stdout: statusLocked})
	e := newEnv(t, s)
	r := e.runReported()
	if r.status != 4 || r.o.Published == nil {
		t.Fatalf("status %d, published %v", r.status, r.o.Published)
	}
	if r.o.Logout.Result != run.LogoutFailed || r.o.Logout.Class != bwcli.ClassLocked || r.o.TeardownComplete() {
		t.Errorf("logout %+v", r.o.Logout)
	}
	r.want(t, "Logout:      failed (locked)")
	e.wantProfileRemoved()
}

// The status query shares the limit of the logout: a query that does not
// end is stopped at the limit, and the result is that of the limit.
func TestStatusQueryAfterTheLogoutHangs(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands[cmdLogout] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	withoutKeyStatus(s, bwclitest.Behavior{Hang: true})
	e := newEnv(t, s)
	e.deps.LogoutLimit = 300 * time.Millisecond
	start := time.Now()
	o := e.run()
	if o.Logout.Result != run.LogoutLimit || o.Logout.Class != "" || o.TeardownComplete() {
		t.Fatalf("logout %+v", o.Logout)
	}
	if o.Logout.Duration < 300*time.Millisecond || time.Since(start) > 10*time.Second {
		t.Errorf("logout took %v, run %v", o.Logout.Duration, time.Since(start))
	}
	if !o.Logout.SessionForgotten {
		t.Error("session key kept")
	}
	e.wantProfileRemoved()
}

// A second interrupt during the status query skips it, as it skips the
// logout.
func TestSecondInterruptDuringTheStatusQuery(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands[cmdLogout] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	withoutKeyStatus(s, bwclitest.Behavior{Hang: true})
	s.Commands[secondAttachment] = bwclitest.Behavior{Hang: true}
	e := newEnv(t, s)
	done := e.start()
	e.waitForCommand(secondAttachment)
	e.signals <- os.Interrupt
	e.waitForStatusAfterLogout()
	start := time.Now()
	e.signals <- os.Interrupt
	o := e.wait(done)
	if o.Logout.Result != run.LogoutSkipped || o.TeardownComplete() || !o.Logout.SessionForgotten {
		t.Fatalf("logout %+v", o.Logout)
	}
	if time.Since(start) > 4*time.Second {
		t.Errorf("the query was not stopped at once: %v", time.Since(start))
	}
	wantNotices(t, e.progress, false, true)
	e.wantProfileRemoved()
}
