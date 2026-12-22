package run_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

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

// A generation whose target directory could not be flushed after the
// rename stays published, with the error as a warning, so that the exit
// status follows the verdict and the report names its path.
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

// A failed verdict whose partial directory cannot be removed.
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

// A failed write whose partial directory cannot be removed, and one whose
// partial directory is removed. Only the first reports that the partial
// generation stays.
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
