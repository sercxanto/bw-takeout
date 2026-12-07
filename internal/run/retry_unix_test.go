//go:build !windows

package run_test

import (
	"testing"

	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
)

// Scenario "Interrupt at a prompt of bw". bw 2026.11.1 ends itself with an
// interrupt signal there, so the login has the class exit but no exit code
// (review of 7 December 2026, finding C1). Windows has no such end.
func TestBWEndedByASignalIsNotRetried(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands["login"] = bwclitest.Behavior{Interrupt: true}
	e := newEnv(t, s)
	e.answers("y\n")
	r := e.runReported()
	r.want(t, "Failed:      login: bw login failed: exit\n")
	if n := e.questions(); n != 0 || r.o.LoginAttempts != 1 || r.status != 1 {
		t.Errorf("%d questions, %d attempts, status %d", n, r.o.LoginAttempts, r.status)
	}
	wantStarts(t, e, cmdLogin, cmdLogout)
}
