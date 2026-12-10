//go:build !windows

package run_test

import (
	"testing"

	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/report"
)

// Scenario "Ctrl-C at a prompt of bw" of the change multiple-accounts
// (review fix 8.4): bw ends itself by the signal, so its login has no exit
// code, and the call starts no later account. Windows has no such end.
func TestCtrlCAtAPromptOfBWEndsTheCall(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	cfgs := e.accounts("home", "club")
	c := e.newCalls()
	ended := keptScenarioOf(t, ct.Intact(t))
	ended.Commands["login"] = bwclitest.Behavior{Interrupt: true}
	c.scenarios[1] = ended
	// A question would be answered with yes.
	e.answers("y\n")
	r := e.runAll(cfgs, c)
	if o := r.outcomes[0]; o.Failure == nil || o.Published != nil || o.LoginAttempts != 1 {
		t.Fatalf("first account %+v", o)
	}
	if r.outcomes[1] != nil {
		t.Errorf("second account %+v", r.outcomes[1])
	}
	if n := e.questions(); n != 0 {
		t.Errorf("%d questions", n)
	}
	wantEvents(t, c, "start 1/2 home", "finish 1/2", "interrupted")
	c.wantNoProcessAfter(t, 1)
	wantStarts(t, e, cmdLogin, cmdLogout)
	if want := report.Header(1, 2, cfgs[0]) + "\n" + report.BetweenRunsMessage + "\n"; r.stderr != want {
		t.Errorf("standard error %q, want %q", r.stderr, want)
	}
	r.want(t, "  home  failed       login: bw login failed: exit\n  club  not started\n")
	if r.status != report.ExitFailed {
		t.Errorf("exit status %d", r.status)
	}
}
