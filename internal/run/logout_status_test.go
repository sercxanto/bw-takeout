package run_test

import (
	"context"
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

// The tests of this file check the one question after a logout: bw is
// logged out when the logout succeeded, or when a status query without the
// session key afterwards reports unauthenticated.

const (
	notNeededLine = "Logout:      not needed ("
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

// Scenarios "Login refused by the server" and "Logout without a login": the
// login exits with code 1 and bw is logged out, so the logout is refused,
// the status afterwards is unauthenticated, and the line is "not needed"
// with its duration.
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
	if o.Logout.Result != run.LogoutNotNeeded || o.Logout.Reason != "" {
		t.Errorf("logout %+v", o.Logout)
	}
	if o.Published != nil || len(e.targetEntries()) != 0 || r.status != 1 {
		t.Errorf("published %v, target %v, status %d", o.Published, e.targetEntries(), r.status)
	}
	e.wantProfileKept()
	r.want(t, notNeededLine)
	if strings.Contains(r.stdout, "Logout:      failed") {
		t.Errorf("the report names a failed logout\n%s", r.stdout)
	}
}

// Scenario "Successful logout": no status query follows a logout that
// exits with code 0, and the profile is kept.
func TestSuccessfulLogout(t *testing.T) {
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	o := e.run()
	if o.Logout.Result != run.LogoutOK {
		t.Fatalf("logout %+v", o.Logout)
	}
	cmds := e.commands()
	i := slices.Index(cmds, cmdLogout)
	if i < 0 || slices.Contains(cmds[i:], cmdStatus) {
		t.Errorf("commands %v, want no status query after the logout", cmds)
	}
	e.wantProfileKept()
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
	if r.o.Logout.Result != run.LogoutNotNeeded {
		t.Errorf("logout %+v", r.o.Logout)
	}
	r.want(t, "Generation:  "+r.o.Published.Path+"\n", notNeededLine)
	e.wantProfileKept()
}

// Scenario "Logout refused while bw stays logged in", and "Published
// generation, logout failed": the profile is removed, so the exit status is
// that of the verdict.
func TestPublishedGenerationLogoutRefusedWhileLoggedIn(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands[cmdLogout] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	withoutKeyStatus(s, bwclitest.Behavior{Stdout: statusLocked})
	e := newEnv(t, s)
	r := e.runReported()
	if r.status != 0 || r.o.Published == nil {
		t.Fatalf("status %d, published %v", r.status, r.o.Published)
	}
	if r.o.Logout.Result != run.LogoutFailed || r.o.Logout.Reason != run.ReasonStillLoggedIn {
		t.Errorf("logout %+v", r.o.Logout)
	}
	r.want(t, "Logout:      failed (bw is still logged in) (")
	e.wantProfileRemoved()
}

// Scenario "Status query after a failed logout fails".
func TestStatusQueryAfterAFailedLogoutFails(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands[cmdLogout] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	withoutKeyStatus(s, bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel})
	e := newEnv(t, s)
	r := e.runReported()
	if r.o.Logout.Result != run.LogoutFailed || r.o.Logout.Reason != run.ReasonStatusFailed {
		t.Fatalf("logout %+v", r.o.Logout)
	}
	r.want(t, "Logout:      failed (the status query failed) (")
	e.wantProfileRemoved()
}

// Scenario "Status query after the logout hangs": the status query shares
// the limit of the logout.
func TestStatusQueryAfterTheLogoutHangs(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands[cmdLogout] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	withoutKeyStatus(s, bwclitest.Behavior{Hang: true})
	e := newEnv(t, s)
	e.deps.LogoutLimit = 300 * time.Millisecond
	start := time.Now()
	o := e.run()
	if o.Logout.Result != run.LogoutFailed || o.Logout.Reason != run.ReasonLimit {
		t.Fatalf("logout %+v", o.Logout)
	}
	if o.Logout.Duration < 300*time.Millisecond || time.Since(start) > 10*time.Second {
		t.Errorf("logout took %v, run %v", o.Logout.Duration, time.Since(start))
	}
	e.wantProfileRemoved()
}

// A second interrupt during the status query stops it, as it stops the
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
	wantSecondInterrupt(t, o)
	if time.Since(start) > 4*time.Second {
		t.Errorf("the query was not stopped at once: %v", time.Since(start))
	}
	wantNotices(t, e.progress, false, true)
	e.wantProfileRemoved()
}

// The one question after a logout: the cause of the end of the context
// decides first, also when bw ended on its own with a non-zero exit code,
// as on Windows after an interrupt; then the status query without the
// session key.
func TestLogOutReasons(t *testing.T) {
	exit1 := bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	unauthenticated := bwclitest.Behavior{Stdout: `{"serverUrl":null,"lastSync":null,"status":"unauthenticated"}`}
	for name, c := range map[string]struct {
		logout, status bwclitest.Behavior
		cause          error
		want           run.LogoutResult
		reason         run.LogoutReason
		processes      int
	}{
		"logout succeeds":        {bwclitest.Behavior{Stdout: "You have logged out.\n"}, unauthenticated, nil, run.LogoutOK, "", 1},
		"bw holds no login":      {exit1, unauthenticated, nil, run.LogoutNotNeeded, "", 2},
		"bw is still logged in":  {exit1, bwclitest.Behavior{Stdout: statusLocked}, nil, run.LogoutFailed, run.ReasonStillLoggedIn, 2},
		"the status query fails": {exit1, exit1, nil, run.LogoutFailed, run.ReasonStatusFailed, 2},
		"stopped at the limit":   {exit1, unauthenticated, run.ErrLogoutLimit, run.LogoutFailed, run.ReasonLimit, 0},
		"stopped by the second":  {exit1, unauthenticated, run.ErrSecondInterrupt, run.LogoutFailed, run.ReasonSecondInterrupt, 0},
		"ended by the first":     {exit1, unauthenticated, context.Canceled, run.LogoutFailed, run.ReasonStillLoggedIn, 0},
	} {
		t.Run(name, func(t *testing.T) {
			dataDir, workDir := t.TempDir(), t.TempDir()
			s := bwclitest.Scenario{Commands: map[string]bwclitest.Behavior{cmdLogout: c.logout, cmdStatus: c.status}}
			if err := bwclitest.WriteScenario(dataDir, s); err != nil {
				t.Fatal(err)
			}
			client, err := bwcli.New(bwcli.Config{Executable: fakePath, DataDir: dataDir, WorkDir: workDir})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancelCause(context.Background())
			defer cancel(nil)
			if c.cause != nil {
				cancel(c.cause)
			}
			got := run.LogOut(ctx, client)
			if got.Result != c.want || got.Reason != c.reason {
				t.Errorf("got %s %q, want %s %q", got.Result, got.Reason, c.want, c.reason)
			}
			if got.LoggedOut() != (c.want != run.LogoutFailed) {
				t.Errorf("logged out %v", got.LoggedOut())
			}
			recs, err := bwclitest.ReadRecords(dataDir)
			if err != nil && c.processes > 0 {
				t.Fatal(err)
			}
			if len(recs) != c.processes {
				t.Errorf("%d processes, want %d", len(recs), c.processes)
			}
		})
	}
}

// A failure before the first signal stays in the report when the signal
// arrives during teardown.
func TestFailureBeforeAnInterruptDuringTheLogout(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands["login"] = bwclitest.Behavior{Stdout: "not a session key\n"}
	s.Commands[cmdLogout] = bwclitest.Behavior{Stdout: "You have logged out.\n", DelayMillis: 1000}
	e := newEnv(t, s)
	go func() {
		e.waitForCommand(cmdLogout)
		e.signals <- os.Interrupt
	}()
	r := e.runReported()
	if r.o.Failure == nil || r.o.Failure.Phase != run.PhaseLogin || r.o.Failure.AfterInterrupt || r.o.InterruptedIn != run.PhaseTeardown {
		t.Fatalf("failure %+v, interrupted in %s", r.o.Failure, r.o.InterruptedIn)
	}
	r.want(t, "Failed:      login: bw login failed: output, exit code 0\n", "Interrupted during teardown.\n", "Logout:      ok (")
}
