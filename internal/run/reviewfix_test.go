package run_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/publish"
	"github.com/sercxanto/bw-takeout/internal/report"
	"github.com/sercxanto/bw-takeout/internal/run"
)

// flushFailingPublisher publishes and then reports the error that
// publish.Publisher returns when the target directory cannot be flushed
// after the rename: the generation together with an error.
type flushFailingPublisher struct{}

func (flushFailingPublisher) Publish(target string, write publish.WriteFunc) (*publish.Published, error) {
	pub, err := (&publish.Publisher{}).Publish(target, write)
	if err != nil {
		return pub, err
	}
	return pub, errors.New("generation " + pub.Name + " is complete, but the target directory could not be flushed")
}

// Review fix 9.1 (C1, S1).
func TestPublishedGenerationWithFlushError(t *testing.T) {
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	e.deps.Publisher = flushFailingPublisher{}
	r := e.runReported()
	if r.o.Published == nil || r.o.PublishWarning == nil || r.o.Failure != nil {
		t.Fatalf("published %v, warning %v, failure %v", r.o.Published, r.o.PublishWarning, r.o.Failure)
	}
	if r.status != report.ExitVerified {
		t.Errorf("status %d, want 0", r.status)
	}
	r.want(t, "Generation:  "+r.o.Published.Path+"\n", "Warning:     generation ")
	if strings.Contains(r.stdout, "none published") || strings.Contains(r.stdout, "stays in the target") {
		t.Errorf("report denies the generation\n%s", r.stdout)
	}
}

// blockAbort puts a file of its own into the partial directory of the run
// once the write function has returned, so that the abort leaves the
// directory in place.
func blockAbort(t *testing.T, e *env) {
	t.Helper()
	e.deps.Publisher = hookPublisher{afterWrite: func() {
		entries, err := os.ReadDir(e.target)
		if err != nil {
			t.Error(err)
			return
		}
		for _, x := range entries {
			if strings.HasSuffix(x.Name(), publish.PartialMarker) {
				if err := os.WriteFile(filepath.Join(e.target, x.Name(), "foreign"), nil, 0o600); err != nil {
					t.Error(err)
				}
			}
		}
	}}
}

func partials(t *testing.T, e *env) int {
	t.Helper()
	n := 0
	for _, name := range e.targetEntries() {
		if strings.HasSuffix(name, publish.PartialMarker) {
			n++
		}
	}
	return n
}

// Review fix 9.2 (C2, S3): a failed verdict whose partial directory cannot
// be removed.
func TestFailedVerdictWithFailedAbort(t *testing.T) {
	e := newEnv(t, scenarioOf(t, ct.VariantByName(t, ct.MissingItem).Build(t)))
	blockAbort(t, e)
	r := e.runReported()
	if !r.o.PartialLeft || r.o.Failure == nil || r.o.Failure.Phase != run.PhaseCommit || !errors.Is(r.o.Failure.Err, publish.ErrFailedCapture) {
		t.Fatalf("partial left %v, failure %v", r.o.PartialLeft, r.o.Failure)
	}
	if partials(t, e) != 1 || r.status != 1 {
		t.Errorf("%d partial directories, status %d", partials(t, e), r.status)
	}
	r.want(t, "Verdict:     failed", "The partial generation stays in the target")
}

// Review fix 9.2 (C2): a failed write whose partial directory cannot be
// removed, and one whose partial directory is removed.
func TestWriteFailureWithFailedAbort(t *testing.T) {
	broken := func(t *testing.T) bwclitest.Scenario {
		s := scenarioOf(t, ct.Intact(t))
		s.Commands["export --format json --raw"] = bwclitest.Behavior{Stdout: "[not json"}
		return s
	}
	t.Run("abort fails", func(t *testing.T) {
		e := newEnv(t, broken(t))
		blockAbort(t, e)
		r := e.runReported()
		if !r.o.PartialLeft || r.o.Failure == nil || r.o.Failure.Phase != run.PhaseArchive {
			t.Fatalf("partial left %v, failure %v", r.o.PartialLeft, r.o.Failure)
		}
		if partials(t, e) != 1 {
			t.Errorf("%d partial directories", partials(t, e))
		}
		r.want(t, "The partial generation stays in the target")
	})
	t.Run("abort succeeds", func(t *testing.T) {
		e := newEnv(t, broken(t))
		r := e.runReported()
		if r.o.PartialLeft || len(e.targetEntries()) != 0 || strings.Contains(r.stdout, "stays in the target") {
			t.Fatalf("partial left %v, target %v\n%s", r.o.PartialLeft, e.targetEntries(), r.stdout)
		}
	})
}

// Review fix 9.3 (C4): a panic after the login still logs out and removes
// the profile, and its value is not reported.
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

// The one question after a logout (design D1 of the change
// simple-logout-and-retry): the cause of the end of the context decides
// first, also when bw ended on its own with a non-zero exit code; then the
// status query without the session key.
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

// Review fix 9.9 (R2-C1): a failure before the first signal stays in the
// report when the signal arrives during teardown.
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
