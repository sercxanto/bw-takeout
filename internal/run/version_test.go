package run_test

import (
	"runtime/debug"
	"strings"
	"testing"

	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/publish"
	"github.com/sercxanto/bw-takeout/internal/report"
	"github.com/sercxanto/bw-takeout/internal/version"
)

// The tests of this file belong to the change first-release-candidate,
// spec tool-version.

// built makes the run read the given module version as its own.
func built(v string) func() {
	return version.Replace(&debug.BuildInfo{Main: debug.Module{Path: "github.com/sercxanto/bw-takeout", Version: v}})
}

const noteLine = "Note:        " + report.PreReleaseNote + "\n"

// TestManifestNamesTheVersion covers "One version string everywhere": a
// generation written through the publishing step stores the version that
// the setup lines and --version name.
func TestManifestNamesTheVersion(t *testing.T) {
	defer built("v0.1.0-rc.1")()
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	o := e.run()
	if o.Failure != nil || o.Published == nil || o.Published.Verdict != publish.VerdictVerified {
		t.Fatalf("failure %v, published %v", o.Failure, o.Published)
	}
	m, _ := e.open(o.Published)
	if m.Tool.Version != version.Tool() || m.Tool.Version != "v0.1.0-rc.1" || m.Tool.Name != version.Name {
		t.Errorf("manifest tool %+v, version.Tool() %q", m.Tool, version.Tool())
	}
	if o.Setup.Version != m.Tool.Version {
		t.Errorf("setup version %q, manifest %q", o.Setup.Version, m.Tool.Version)
	}
}

// setupLines returns the report up to the login.
func setupLines(t *testing.T, stdout string) string {
	t.Helper()
	setup, _, ok := strings.Cut(stdout, "Sync:")
	if !ok {
		t.Fatalf("no sync line\n%s", stdout)
	}
	return setup
}

// Scenario "Run by a pre-release".
func TestReportOfARunByAPreRelease(t *testing.T) {
	defer built("v0.1.0-rc.1")()
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	r := e.runReported()
	setup := setupLines(t, r.stdout)
	if !strings.HasPrefix(setup, "Version:     v0.1.0-rc.1\n"+noteLine+"bw:          ") {
		t.Errorf("setup lines\n%s", setup)
	}
	if !strings.Contains(report.PreReleaseNote, "the archive format may still change") || !strings.Contains(report.PreReleaseNote, "this is a test backup") {
		t.Errorf("note %q", report.PreReleaseNote)
	}
}

// Scenario "Run by a release".
func TestReportOfARunByARelease(t *testing.T) {
	defer built("v0.1.0")()
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	r := e.runReported()
	setup := setupLines(t, r.stdout)
	if !strings.HasPrefix(setup, "Version:     v0.1.0\nbw:          ") {
		t.Errorf("setup lines\n%s", setup)
	}
	if strings.Contains(r.stdout, "Note:") || strings.Contains(r.stdout, "test backup") {
		t.Errorf("a release run holds the note\n%s", r.stdout)
	}
}

// The exit status does not depend on the version: the same run gives the
// same status for a release and a pre-release.
func TestExitStatusDoesNotDependOnTheVersion(t *testing.T) {
	statuses := map[string]int{}
	for _, v := range []string{"v0.1.0", "v0.1.0-rc.1"} {
		restore := built(v)
		e := newEnv(t, scenarioOf(t, ct.Intact(t)))
		statuses[v] = e.runReported().status
		restore()
	}
	if statuses["v0.1.0"] != statuses["v0.1.0-rc.1"] || statuses["v0.1.0"] != report.ExitVerified {
		t.Errorf("statuses %v", statuses)
	}
}

// Scenario "Each account of a call".
func TestEachAccountOfACallNamesTheVersion(t *testing.T) {
	defer built("v0.1.0-rc.1")()
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	cfgs := e.accounts("home", "club")
	r := e.runAll(cfgs, e.newCalls())
	wantPublished(t, r.outcomes[0], "verified")
	wantPublished(t, r.outcomes[1], "verified")
	second := strings.Index(r.stdout, "Account 2 of 2: club")
	if second < 0 {
		t.Fatalf("no second account\n%s", r.stdout)
	}
	for i, block := range []string{r.stdout[:second], r.stdout[second:]} {
		if !strings.Contains(block, "Account:     "+cfgs[i].Account+"\nVersion:     v0.1.0-rc.1\n"+noteLine+"bw:          ") {
			t.Errorf("account %d lacks the version and the note\n%s", i+1, block)
		}
	}
}
