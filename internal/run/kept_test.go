package run_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/profile"
	"github.com/sercxanto/bw-takeout/internal/report"
	"github.com/sercxanto/bw-takeout/internal/run"
)

// The tests of the kept profile of the change reuse-cli-profile (design
// D5 to D9). Several runs share one env and so one profile location. The
// fake keeps its login state in the data directory, so a later run finds
// the profile as the earlier one left it.

// keptStatusOf is the status document of the fake for a profile whose
// server was set: the given state with the server of the run.
func keptStatusOf(state string) bwclitest.Behavior {
	return bwclitest.Behavior{Stdout: `{"serverUrl":` + jsonString(fakeServer) + `,"lastSync":null,"status":"` + state + `"}`,
		Stderr: stderrSentinel}
}

// keptScenarioOf answers the status as bw does in a kept profile:
// unauthenticated while no login is recorded, locked without the session
// key, and the document of scenarioOf with it.
func keptScenarioOf(t *testing.T, f *ct.Fixture) bwclitest.Scenario {
	t.Helper()
	s := scenarioOf(t, f)
	st := s.Commands[cmdStatus]
	locked, unauth := keptStatusOf("locked"), keptStatusOf("unauthenticated")
	st.NoSession, st.LoggedOut = &locked, &unauth
	s.Commands[cmdStatus] = st
	return s
}

// since returns the commands after the first n.
func (e *env) since(n int) []string {
	e.t.Helper()
	cmds := e.commands()
	if n > len(cmds) {
		e.t.Fatalf("%d commands, fewer than %d", len(cmds), n)
	}
	return cmds[n:]
}

// leaveLoggedIn marks the kept profile as logged in, as a run that was
// killed after its login leaves it: the fake then reports it locked
// without the session key until a logout succeeds.
func (e *env) leaveLoggedIn() {
	e.t.Helper()
	p := e.lastProfile()
	if err := os.WriteFile(filepath.Join(p.DataDir, bwclitest.LoginFile), nil, 0o600); err != nil {
		e.t.Fatal(err)
	}
}

// firstRun runs once and checks that the run kept a new profile.
func (e *env) firstRun() reported {
	e.t.Helper()
	r := e.runReported()
	if r.status != report.ExitVerified || !r.o.ProfileKept {
		e.t.Fatalf("first run: status %d, kept %v\n%s", r.status, r.o.ProfileKept, r.stdout)
	}
	r.want(e.t, "Profile:     "+r.o.Setup.Profile.Path+" (new, the server will list a new device)\n")
	return r
}

func wantOrder(t *testing.T, cmds []string, want ...string) {
	t.Helper()
	i := 0
	for _, c := range cmds {
		if i < len(want) && c == want[i] {
			i++
		}
	}
	if i != len(want) {
		t.Errorf("commands %v do not hold %v in this order", cmds, want)
	}
}

// Task 3.4: two consecutive runs, the second reusing the profile, and a
// third whose profile was left logged in.
func TestTwoRunsReuseTheProfile(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	first := e.firstRun()
	path := first.o.Setup.Profile.Path
	dataFile := filepath.Join(path, profile.DataDirName, bwclitest.DataFile)
	before, err := os.Stat(dataFile)
	if err != nil {
		t.Fatal(err)
	}
	n := len(e.commands())

	second := e.runReported()
	if second.status != report.ExitVerified || second.o.Setup.Profile.Path != path || second.o.Setup.Profile.State != profile.StateReused {
		t.Fatalf("second run: status %d, profile %+v\n%s", second.status, second.o.Setup.Profile, second.stdout)
	}
	second.want(t, "Profile:     "+path+" (reused)\n", "Profile:     kept\n")
	cmds := e.since(n)
	wantOrder(t, cmds, cmdVersion, cmdStatus, cmdServer, cmdLogin, cmdLogout)
	if countOf(cmds, cmdLogout) != 1 {
		t.Errorf("commands %v", cmds)
	}
	// The status before the login reported unauthenticated with the
	// server, so the profile was used as it was.
	after, err := os.Stat(dataFile)
	if err != nil || !os.SameFile(before, after) {
		t.Errorf("data.json recreated: %v", err)
	}
	e.wantProfileKept()

	// A third run finds the profile left logged in by a killed run.
	e.leaveLoggedIn()
	n = len(e.commands())
	third := e.runReported()
	if third.status != report.ExitVerified || third.o.Setup.Profile.Path != path {
		t.Fatalf("third run: status %d, profile %+v\n%s", third.status, third.o.Setup.Profile, third.stdout)
	}
	third.want(t, "Profile:     "+path+" (reused, found logged in and logged out first)\n", "Profile:     kept\n")
	cmds = e.since(n)
	wantOrder(t, cmds, cmdVersion, cmdStatus, cmdLogout, cmdStatus, cmdServer, cmdLogin, cmdLogout)
	if countOf(cmds, cmdLogout) != 2 {
		t.Errorf("commands %v", cmds)
	}
	e.wantProfileKept()
	e.mu.Lock()
	n = len(e.archived)
	e.mu.Unlock()
	if n != 0 {
		t.Errorf("a profile was removed %d times", n)
	}
}

// Scenario "Profile logged out".
func TestProfileLoggedOut(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	e.firstRun()
	n := len(e.commands())
	r := e.runReported()
	if r.status != report.ExitVerified {
		t.Fatalf("status %d", r.status)
	}
	cmds := e.since(n)
	for i, c := range cmds {
		if c == cmdLogin {
			if countOf(cmds[:i], cmdLogout) != 0 {
				t.Errorf("logout before the login: %v", cmds)
			}
			break
		}
	}
}

// Scenario "Profile left locked by a killed run".
func TestProfileLeftLockedByAKilledRun(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	e.firstRun()
	e.leaveLoggedIn()
	path := e.profile().Path
	n := len(e.commands())
	r := e.runReported()
	if r.status != report.ExitVerified {
		t.Fatalf("status %d\n%s", r.status, r.stdout)
	}
	p := r.o.Setup.Profile
	if !p.FoundLoggedIn || !p.LoggedOutFirst || p.State != profile.StateReused || p.Path != path {
		t.Errorf("profile %+v", p)
	}
	r.want(t, "found logged in and logged out first")
	wantOrder(t, e.since(n), cmdStatus, cmdLogout, cmdStatus, cmdLogin)
	// The logout before the login carries no session key.
	for _, rec := range e.records()[n:] {
		cmd := strings.Join(rec.Args, " ")
		if cmd == cmdLogin {
			break
		}
		if _, ok := rec.Lookup("BW_SESSION"); ok {
			t.Errorf("%s before the login got a session key", cmd)
		}
	}
	e.wantProfileKept()
}

// Scenario "Logout before the login fails".
func TestLogoutBeforeTheLoginFails(t *testing.T) {
	good := keptScenarioOf(t, ct.Intact(t))
	e := newEnv(t, good)
	e.firstRun()
	e.leaveLoggedIn()
	failing := keptScenarioOf(t, ct.Intact(t))
	failing.Commands[cmdLogout] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	e.scenario, e.replacement = failing, &good
	n := len(e.commands())
	r := e.runReported()
	if r.status != report.ExitVerified {
		t.Fatalf("status %d\n%s", r.status, r.stdout)
	}
	p := r.o.Setup.Profile
	if p.State != profile.StateReplaced || p.Reason != profile.ReasonStillLoggedIn || !p.FoundLoggedIn {
		t.Errorf("profile %+v", p)
	}
	r.want(t, "Profile:     "+p.Path+" (replaced, "+string(profile.ReasonStillLoggedIn)+", the server will list a new device)\n")
	cmds := e.since(n)
	wantOrder(t, cmds, cmdVersion, cmdStatus, cmdLogout, cmdStatus, cmdVersion, cmdServer, cmdLogin, cmdLogout)
	// The new profile is used without a status query before its login.
	for i := len(cmds) - 1; i >= 0; i-- {
		if cmds[i] == cmdVersion {
			if cmds[i+1] != cmdServer {
				t.Errorf("after the second version query: %v", cmds[i+1:])
			}
			break
		}
	}
	e.wantProfileKept()
}

// The logout before the login stops at the limit, and the profile is
// replaced.
func TestLogoutBeforeTheLoginHangs(t *testing.T) {
	good := keptScenarioOf(t, ct.Intact(t))
	e := newEnv(t, good)
	e.firstRun()
	e.leaveLoggedIn()
	hanging := keptScenarioOf(t, ct.Intact(t))
	hanging.Commands[cmdLogout] = bwclitest.Behavior{Hang: true}
	e.scenario, e.replacement = hanging, &good
	e.deps.LogoutLimit = 200 * time.Millisecond
	r := e.runReported()
	if r.status != report.ExitVerified || r.o.Setup.Profile.State != profile.StateReplaced {
		t.Fatalf("status %d, profile %+v\n%s", r.status, r.o.Setup.Profile, r.stdout)
	}
}

// An interrupt during the logout before the login ends the run, and
// teardown removes the profile, which may still hold the login.
func TestInterruptDuringTheLogoutBeforeTheLogin(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	e.firstRun()
	e.leaveLoggedIn()
	hanging := keptScenarioOf(t, ct.Intact(t))
	hanging.Commands[cmdLogout] = bwclitest.Behavior{Hang: true}
	e.scenario = hanging
	e.deps.LogoutLimit = 20 * time.Second
	n := len(e.commands())
	done := make(chan reported)
	go func() { done <- e.runReported() }()
	// The records of the first run are still in the kept profile.
	for deadline := time.Now().Add(20 * time.Second); countOf(e.since(n), cmdLogout) == 0; {
		if time.Now().After(deadline) {
			t.Fatal("no logout before the login")
		}
		time.Sleep(5 * time.Millisecond)
	}
	e.signals <- os.Interrupt
	var r reported
	select {
	case r = <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("the run did not end")
	}
	if r.o.Failure == nil || r.o.Failure.Phase != run.PhaseProfileStatus || !r.o.Interrupted || r.status != report.ExitFailed {
		t.Fatalf("failure %v, interrupted %v, status %d", r.o.Failure, r.o.Interrupted, r.status)
	}
	if countOf(e.since(n), cmdLogin) != 0 {
		t.Errorf("login started: %v", e.since(n))
	}
	if r.o.ProfileKept || r.o.RemoveErr != nil {
		t.Errorf("kept %v, remove error %v", r.o.ProfileKept, r.o.RemoveErr)
	}
	r.want(t, "Profile:     removed\n")
	e.wantProfileRemoved()
	e.wantUnlocked()
}

// Scenario "Two runs against one server": a second run while the first
// holds the lock.
func TestTwoRunsAgainstOneServer(t *testing.T) {
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	release := make(chan struct{})
	held := make(chan struct{})
	e.deps.Publisher = hookPublisher{afterWrite: func() {
		close(held)
		<-release
	}}
	first := make(chan *run.Outcome)
	go func() { first <- run.Run(e.cfg, e.deps) }()
	<-held
	p := e.profile()
	tree := hashTree(t, p.Path)
	n := len(e.commands())

	second := e.deps
	var stdout, stderr bytes.Buffer
	w := report.New(&stdout, &stderr)
	second.Progress, second.Publisher = w, nil
	o := run.Run(e.cfg, second)
	w.Final(o)
	if o.Failure == nil || o.Failure.Phase != run.PhaseProfile || !errors.Is(o.Failure.Err, profile.ErrInUse) {
		t.Fatalf("failure %v", o.Failure)
	}
	if report.ExitStatus(o) != report.ExitFailed || o.ProfileOpened {
		t.Errorf("status %d, opened %v", report.ExitStatus(o), o.ProfileOpened)
	}
	if want := "Failed:      profile: another run is using the profile of server " + fakeServer + "\n"; !strings.Contains(stdout.String(), want) {
		t.Errorf("report lacks %q\n%s", want, stdout.String())
	}
	if cmds := e.since(n); len(cmds) != 0 {
		t.Errorf("the second run started bw: %v", cmds)
	}
	if !sameTree(tree, hashTree(t, p.Path)) {
		t.Error("the second run changed the profile")
	}

	close(release)
	o1 := <-first
	if report.ExitStatus(o1) != report.ExitVerified || !o1.ProfileKept {
		t.Errorf("first run: status %d, kept %v, failure %v", report.ExitStatus(o1), o1.ProfileKept, o1.Failure)
	}
	e.wantProfileKept()
}

// keptProfileTree runs once to keep a profile and returns its tree.
func keptProfileTree(t *testing.T, e *env) (string, map[string]string) {
	t.Helper()
	e.firstRun()
	p := e.profile()
	return p.Path, hashTree(t, filepath.Dir(p.Path))
}

// A failed check leaves an existing kept profile byte for byte unchanged
// and unlocked.
func TestFailedCheckLeavesTheKeptProfile(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(e *env)
	}{
		{"missing target", func(e *env) { e.cfg.Target = filepath.Join(e.root, "missing") }},
		{"bw not found", func(e *env) { e.cfg.BW = filepath.Join(e.root, "no-bw") }},
		{"core limit", func(e *env) { e.limitErr = errors.New("core file size limit cannot be set") }},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
			_, before := keptProfileTree(t, e)
			n := len(e.commands())
			c.setup(e)
			o := e.run()
			if o.Failure == nil || o.Failure.Phase != run.PhaseChecks || o.ProfileOpened {
				t.Fatalf("failure %v, opened %v", o.Failure, o.ProfileOpened)
			}
			if !sameTree(before, hashTree(t, e.location)) {
				t.Error("the profile location changed")
			}
			if cmds := e.since(n); len(cmds) != 0 {
				t.Errorf("bw started: %v", cmds)
			}
			e.wantUnlocked()
		})
	}
}

// Scenario "Version query fails with the kept profile" of bw-profile.
func TestVersionQueryFailsWithTheKeptProfile(t *testing.T) {
	good := keptScenarioOf(t, ct.Intact(t))
	e := newEnv(t, good)
	path, _ := keptProfileTree(t, e)
	failing := keptScenarioOf(t, ct.Intact(t))
	failing.Commands[cmdVersion] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	e.scenario, e.replacement = failing, &good
	n := len(e.commands())
	r := e.runReported()
	if r.status != report.ExitVerified {
		t.Fatalf("status %d\n%s", r.status, r.stdout)
	}
	p := r.o.Setup.Profile
	if p.State != profile.StateReplaced || p.Reason != profile.ReasonVersion || p.Path != path {
		t.Errorf("profile %+v", p)
	}
	r.want(t, "(replaced, "+string(profile.ReasonVersion)+", the server will list a new device)")
	if cmds := e.since(n); countOf(cmds, cmdVersion) != 2 || countOf(cmds, cmdStatus) == 0 || cmds[2] != cmdServer {
		t.Errorf("commands %v", cmds)
	}
	e.wantProfileKept()
}

// Scenario "The new profile fails as well" of bw-profile.
func TestTheNewProfileFailsAsWell(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	keptProfileTree(t, e)
	failing := keptScenarioOf(t, ct.Intact(t))
	failing.Commands[cmdVersion] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	e.scenario = failing
	n := len(e.commands())
	e.mu.Lock()
	removals := len(e.archived)
	e.mu.Unlock()
	r := e.runReported()
	if r.o.Failure == nil || r.o.Failure.Phase != run.PhaseVersion || r.status != report.ExitFailed {
		t.Fatalf("failure %v, status %d", r.o.Failure, r.status)
	}
	cmds := e.since(n)
	if countOf(cmds, cmdVersion) != 2 || countOf(cmds, cmdLogin) != 0 || countOf(cmds, cmdLogout) != 0 {
		t.Errorf("commands %v", cmds)
	}
	e.mu.Lock()
	removals = len(e.archived) - removals
	e.mu.Unlock()
	if removals != 1 {
		t.Errorf("%d profiles replaced, want 1", removals)
	}
	r.want(t, "(replaced, "+string(profile.ReasonVersion)+", the server will list a new device)")
}

// A kept profile whose status names no server is replaced (decision of 6
// December 2026 on design D6).
func TestKeptProfileWithoutServerIsReplaced(t *testing.T) {
	good := keptScenarioOf(t, ct.Intact(t))
	e := newEnv(t, good)
	keptProfileTree(t, e)
	noServer := keptScenarioOf(t, ct.Intact(t))
	st := noServer.Commands[cmdStatus]
	st.LoggedOut = &bwclitest.Behavior{Stdout: bwclitest.StatusUnauthenticated}
	noServer.Commands[cmdStatus] = st
	e.scenario, e.replacement = noServer, &good
	n := len(e.commands())
	r := e.runReported()
	if r.status != report.ExitVerified {
		t.Fatalf("status %d\n%s", r.status, r.stdout)
	}
	if p := r.o.Setup.Profile; p.State != profile.StateReplaced || p.Reason != profile.ReasonStatus {
		t.Errorf("profile %+v", p)
	}
	wantOrder(t, e.since(n), cmdVersion, cmdStatus, cmdVersion, cmdServer, cmdLogin)
}

// A kept profile whose status names another server ends the run before
// the login with the class profile not used, and stays as it was.
func TestKeptProfileReportsAnotherServerInTheRun(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	_, before := keptProfileTree(t, e)
	other := keptScenarioOf(t, ct.Intact(t))
	st := other.Commands[cmdStatus]
	st.LoggedOut = &bwclitest.Behavior{Stdout: `{"serverUrl":"https://other.example.test","status":"unauthenticated"}`}
	other.Commands[cmdStatus] = st
	e.scenario = other
	// The scenario file is rewritten, so the tree is compared without it.
	n := len(e.commands())
	r := e.runReported()
	if r.o.Failure == nil || r.o.Failure.Phase != run.PhaseProfileStatus || bwcli.ClassOf(r.o.Failure.Err) != bwcli.ClassProfileNotUsed {
		t.Fatalf("failure %v", r.o.Failure)
	}
	if cmds := e.since(n); countOf(cmds, cmdLogin) != 0 || countOf(cmds, cmdLogout) != 0 {
		t.Errorf("commands %v", cmds)
	}
	if !r.o.ProfileKept || r.status != report.ExitFailed {
		t.Errorf("kept %v, status %d", r.o.ProfileKept, r.status)
	}
	after := hashTree(t, e.location)
	for path, sum := range before {
		if strings.HasSuffix(path, bwclitest.ScenarioFile) || strings.HasSuffix(path, bwclitest.RecordFile) {
			continue
		}
		if after[path] != sum {
			t.Errorf("%s changed", path)
		}
	}
}

// Scenario "Removal fails" of "A kept profile that cannot be used is
// replaced", in the run: the failure names the path and no login starts.
func TestReplacementRemovalFailsInTheRun(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	path, _ := keptProfileTree(t, e)
	if err := os.WriteFile(filepath.Join(path, profile.WorkDirName, "stray"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	errRemove := errors.New("injected removal error")
	e.store.RemoveAll = func(string) error { return errRemove }
	n := len(e.commands())
	r := e.runReported()
	var re *profile.RemoveError
	if r.o.Failure == nil || r.o.Failure.Phase != run.PhaseProfile || !errors.As(r.o.Failure.Err, &re) || re.Path != path {
		t.Fatalf("failure %v", r.o.Failure)
	}
	r.want(t, "Failed:      profile: remove profile "+path+": injected removal error")
	if cmds := e.since(n); len(cmds) != 0 {
		t.Errorf("bw started: %v", cmds)
	}
	e.wantUnlocked()
}

// Review fix C3: a bw that cannot start never read the profile, so the
// kept profile is not replaced.
func TestBWThatCannotStartKeepsTheProfile(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	path, _ := keptProfileTree(t, e)
	notBW := filepath.Join(e.root, "not-bw.txt")
	if err := os.WriteFile(notBW, []byte("not a program\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.cfg.BW = notBW
	r := e.runReported()
	if r.o.Failure == nil || r.o.Failure.Phase != run.PhaseVersion || bwcli.ClassOf(r.o.Failure.Err) != bwcli.ClassStart {
		t.Fatalf("failure %v", r.o.Failure)
	}
	if p := r.o.Setup.Profile; p.State != profile.StateReused || p.Path != path {
		t.Errorf("profile %+v", p)
	}
	e.mu.Lock()
	removals := len(e.archived)
	e.mu.Unlock()
	if removals != 0 {
		t.Errorf("the profile was removed %d times", removals)
	}
	e.wantProfileKept()
}

// Review fix of the security review: a replacement whose removal failed
// leaves the profile in an unknown state, so teardown removes it and the
// report does not call it kept.
func TestFailedReplacementIsNotKept(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	path, _ := keptProfileTree(t, e)
	failing := keptScenarioOf(t, ct.Intact(t))
	failing.Commands[cmdVersion] = bwclitest.Behavior{Exit: 1, Stderr: stderrSentinel}
	e.scenario = failing
	errRemove := errors.New("injected removal error")
	e.store.RemoveAll = func(string) error { return errRemove }
	r := e.runReported()
	var re *profile.RemoveError
	if r.o.Failure == nil || r.o.Failure.Phase != run.PhaseProfile || !errors.As(r.o.Failure.Err, &re) || re.Path != path {
		t.Fatalf("failure %v", r.o.Failure)
	}
	if r.o.ProfileKept || !errors.As(r.o.RemoveErr, &re) {
		t.Errorf("kept %v, remove error %v", r.o.ProfileKept, r.o.RemoveErr)
	}
	r.want(t, "Profile:     not removed, remove "+path+" by hand\n")
	e.wantUnlocked()
}
