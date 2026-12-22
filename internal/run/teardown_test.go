package run_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/profile"
	"github.com/sercxanto/bw-takeout/internal/publish"
	"github.com/sercxanto/bw-takeout/internal/run"
	"github.com/sercxanto/bw-takeout/internal/verify"
)

func TestLoginRefused(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands["login"] = bwclitest.Behavior{Stdout: "not a session key\n"}
	e := newEnv(t, s)
	o := e.run()
	if o.Failure == nil || o.Failure.Phase != run.PhaseLogin || bwcli.ClassOf(o.Failure.Err) != bwcli.ClassOutput {
		t.Fatalf("failure %v", o.Failure)
	}
	if n := countOf(e.commands(), cmdLogout); n != 1 || o.Logout.Result != run.LogoutOK {
		t.Errorf("%d logouts, logout %+v", n, o.Logout)
	}
	e.wantProfileKept()
	if o.Published != nil || len(e.targetEntries()) != 0 {
		t.Errorf("published %v, target %v", o.Published, e.targetEntries())
	}
}

func TestFailureBeforeTheLogin(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands[cmdVersion] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	e := newEnv(t, s)
	o := e.run()
	if o.Failure == nil || o.Failure.Phase != run.PhaseVersion {
		t.Fatalf("failure %v", o.Failure)
	}
	cmds := e.commands()
	if countOf(cmds, cmdLogin) != 0 || countOf(cmds, cmdLogout) != 0 {
		t.Errorf("commands %v", cmds)
	}
	if o.Logout.Result != run.LogoutNotNeeded {
		t.Errorf("logout %+v", o.Logout)
	}
	// No login was started, so the new profile stays as the run left it.
	if !o.ProfileKept {
		t.Error("profile not kept")
	}
	e.wantUnlocked()
}

func TestLogoutHangs(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands[cmdLogout] = bwclitest.Behavior{Hang: true}
	e := newEnv(t, s)
	e.deps.LogoutLimit = 200 * time.Millisecond
	start := time.Now()
	o := e.run()
	if o.Logout.Result != run.LogoutFailed || o.Logout.Reason != run.ReasonLimit {
		t.Fatalf("logout %+v", o.Logout)
	}
	if o.Logout.Duration < 200*time.Millisecond || time.Since(start) > 10*time.Second {
		t.Errorf("logout took %v, run %v", o.Logout.Duration, time.Since(start))
	}
	if o.Published == nil {
		t.Errorf("not published: %v", o.Failure)
	}
	e.wantProfileRemoved()
}

func TestDefaultLogoutLimit(t *testing.T) {
	if run.DefaultLogoutLimit != 10*time.Second {
		t.Fatalf("default %v", run.DefaultLogoutLimit)
	}
	if got := run.LogoutLimitOf(run.Deps{}); got != 10*time.Second {
		t.Fatalf("zero limit takes %v", got)
	}
	if got := run.LogoutLimitOf(run.Deps{LogoutLimit: time.Second}); got != time.Second {
		t.Fatalf("given limit becomes %v", got)
	}
}

func TestLogoutFails(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands[cmdLogout] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	e := newEnv(t, s)
	o := e.run()
	if o.Logout.Result != run.LogoutFailed || o.Logout.Reason != run.ReasonStillLoggedIn {
		t.Fatalf("logout %+v", o.Logout)
	}
	e.wantProfileRemoved()
}

func TestProfileKeptAfterFailedVerdict(t *testing.T) {
	e := newEnv(t, scenarioOf(t, ct.VariantByName(t, ct.MissingItem).Build(t)))
	o := e.run()
	if o.Published != nil || o.Failure != nil {
		t.Fatalf("published %v, failure %v", o.Published, o.Failure)
	}
	if o.Verification == nil || o.Verification.Verdict != verify.Failed {
		t.Fatalf("verification %+v", o.Verification)
	}
	if names := e.targetEntries(); len(names) != 0 {
		t.Errorf("target holds %v", names)
	}
	if o.Logout.Result != run.LogoutOK {
		t.Errorf("logout %+v", o.Logout)
	}
	e.wantProfileKept()
}

// keepProfile makes the removal of each new profile fail: on Unix the
// profile directory loses its write permission, on Windows a file inside
// it stays open. The cleanup undoes both. A run against such a profile
// still keeps it after a clean logout.
func keepProfile(t *testing.T, e *env) {
	t.Helper()
	e.onProfile = func(p *profile.Profile) {
		if runtime.GOOS == "windows" {
			f, err := os.Create(filepath.Join(p.Path, "held-open"))
			if err != nil {
				t.Error(err)
				return
			}
			t.Cleanup(func() { f.Close(); os.RemoveAll(p.Path) })
			return
		}
		if err := os.Chmod(p.Path, 0o500); err != nil {
			t.Error(err)
		}
		t.Cleanup(func() { os.Chmod(p.Path, 0o700); os.RemoveAll(p.Path) })
	}
}

func TestRemovalFailureInOutcome(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands[cmdLogout] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	e := newEnv(t, s)
	keepProfile(t, e)
	o := e.run()
	var re *profile.RemoveError
	if !errors.As(o.RemoveErr, &re) || re.Path != e.profile().Path {
		t.Fatalf("remove error %v", o.RemoveErr)
	}
	if o.Logout.Result != run.LogoutFailed || o.Published == nil || o.Published.Verdict != publish.VerdictVerified {
		t.Errorf("logout %+v, published %v", o.Logout, o.Published)
	}
}

// A panic after the login still runs teardown, which logs out and keeps the
// profile, and the value of the panic, which could hold vault content, is
// not reported.
func TestPanicKeepsTeardown(t *testing.T) {
	for _, c := range []struct {
		name  string
		kind  string
		phase run.Phase
	}{
		{"after the snapshot", "snapshot", run.PhaseSnapshot},
		{"inside the write function", "attachment", run.PhaseAttachments},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t, scenarioOf(t, ct.Intact(t)))
			e.progress.on = func(x call) {
				if x.kind == c.kind {
					panic(ct.Marker + "-panic-value")
				}
			}
			r := e.runReported()
			if r.o.Failure == nil || r.o.Failure.Err != run.ErrInternal || r.o.Failure.Phase != c.phase {
				t.Fatalf("failure %v", r.o.Failure)
			}
			if n := countOf(e.commands(), cmdLogout); n != 1 || r.o.Logout.Result != run.LogoutOK {
				t.Errorf("%d logouts, logout %+v", n, r.o.Logout)
			}
			e.wantProfileKept()
			if names := e.targetEntries(); len(names) != 0 || r.o.Published != nil {
				t.Errorf("target holds %v, published %v", names, r.o.Published)
			}
			if strings.Contains(r.stdout+r.stderr, ct.Marker) {
				t.Errorf("panic value in the output\n%s", r.stdout)
			}
		})
	}
}
