package run_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/crashdump"
	"github.com/sercxanto/bw-takeout/internal/profile"
	"github.com/sercxanto/bw-takeout/internal/report"
	"github.com/sercxanto/bw-takeout/internal/run"
	"github.com/sercxanto/bw-takeout/internal/verify"
)

// The tests of this file belong to the change multiple-accounts. The
// accounts of a call share the server, so they share one profile, and
// callRecorder writes the scenario of each account into it before its run.

// syncBuffer is a bytes.Buffer that is safe for concurrent use.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// callRecorder records the calls of RunAll and writes the report through
// report.Call, as the command does.
type callRecorder struct {
	e              *env
	call           *report.Call
	stdout, stderr syncBuffer
	// scenarios holds the scenario of an account by its position; an
	// account without one keeps the scenario of the env.
	scenarios map[int]bwclitest.Scenario
	// onStart and onFinish are called after Start and Finish.
	onStart, onFinish func(position int)

	mu     sync.Mutex
	events []string
	// started and finished hold the number of bw starts at Start and
	// Finish of each position.
	started, finished map[int]int
}

func (e *env) newCalls() *callRecorder {
	c := &callRecorder{e: e, scenarios: map[int]bwclitest.Scenario{}, started: map[int]int{}, finished: map[int]int{}}
	c.call = report.NewCall(&c.stdout, &c.stderr, true)
	return c
}

func (c *callRecorder) add(event string) {
	c.mu.Lock()
	c.events = append(c.events, event)
	c.mu.Unlock()
}

func (c *callRecorder) all() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.events)
}

func (c *callRecorder) Skipped(position, total int, o *run.Outcome) {
	c.add(fmt.Sprintf("skipped %d/%d", position, total))
	c.call.Skipped(position, total, o)
}

func (c *callRecorder) Start(position, total int, cfg run.Config) run.Progress {
	c.add(fmt.Sprintf("start %d/%d %s", position, total, cfg.Account))
	if s, ok := c.scenarios[position]; ok {
		c.e.scenario = s
	}
	n := len(c.e.commands())
	c.mu.Lock()
	c.started[position] = n
	c.mu.Unlock()
	w := c.call.Start(position, total, cfg).(*report.Writer)
	if c.onStart != nil {
		c.onStart(position)
	}
	return tee{c.e.progress, w}
}

func (c *callRecorder) Finish(position, total int, o *run.Outcome) {
	c.add(fmt.Sprintf("finish %d/%d", position, total))
	c.call.Finish(position, total, o)
	n := len(c.e.commands())
	c.mu.Lock()
	c.finished[position] = n
	c.mu.Unlock()
	if c.onFinish != nil {
		c.onFinish(position)
	}
}

func (c *callRecorder) Interrupted() {
	c.add("interrupted")
	c.call.Interrupted()
}

// accounts returns the inputs of accounts of a configuration file, each
// with a target of its own.
func (e *env) accounts(names ...string) []run.Config {
	e.t.Helper()
	cfgs := make([]run.Config, len(names))
	for i, name := range names {
		cfg := e.cfg
		cfg.Account, cfg.ConfigFile = name, filepath.Join(e.root, "config.toml")
		cfg.Target = filepath.Join(e.root, "target-"+name)
		if err := os.Mkdir(cfg.Target, 0o700); err != nil {
			e.t.Fatal(err)
		}
		cfgs[i] = cfg
	}
	return cfgs
}

// called is a call over several accounts, with its report.
type called struct {
	outcomes       []*run.Outcome
	stdout, stderr string
	status         int
}

func (c *callRecorder) result(cfgs []run.Config, outcomes []*run.Outcome) called {
	names := make([]string, len(cfgs))
	for i, cfg := range cfgs {
		names[i] = cfg.Account
	}
	report.Summary(&c.stdout, names, outcomes)
	if len(outcomes) != len(cfgs) {
		c.e.t.Fatalf("%d outcomes for %d accounts", len(outcomes), len(cfgs))
	}
	return called{outcomes: outcomes, stdout: c.stdout.String(), stderr: c.stderr.String(), status: report.CallExitStatus(outcomes)}
}

func (e *env) runAll(cfgs []run.Config, c *callRecorder) called {
	e.t.Helper()
	return c.result(cfgs, run.RunAll(cfgs, e.deps, c))
}

// startAll runs the call in a goroutine. The returned function waits for
// its end.
func (e *env) startAll(cfgs []run.Config, c *callRecorder) func() called {
	done := make(chan []*run.Outcome, 1)
	go func() { done <- run.RunAll(cfgs, e.deps, c) }()
	return func() called {
		e.t.Helper()
		select {
		case outcomes := <-done:
			return c.result(cfgs, outcomes)
		case <-time.After(30 * time.Second):
			e.t.Fatal("the call did not end")
			return called{}
		}
	}
}

func (r called) want(t *testing.T, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(r.stdout, p) {
			t.Errorf("report lacks %q\n%s", p, r.stdout)
		}
	}
}

func wantEvents(t *testing.T, c *callRecorder, want ...string) {
	t.Helper()
	if got := c.all(); !slices.Equal(got, want) {
		t.Errorf("calls %q, want %q", got, want)
	}
}

func (e *env) profilesOpened() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.profiles)
}

// wantNoProcessAfter checks that no bw process started after the run of
// the account at position finished.
func (c *callRecorder) wantNoProcessAfter(t *testing.T, position int) {
	t.Helper()
	c.mu.Lock()
	n, ok := c.finished[position]
	c.mu.Unlock()
	if !ok {
		t.Fatalf("the run of account %d did not finish", position)
	}
	if cmds := c.e.commands(); len(cmds) != n {
		t.Errorf("bw started after account %d: %v", position, cmds[n:])
	}
}

func wantPublished(t *testing.T, o *run.Outcome, verdict string) {
	t.Helper()
	if o == nil || o.Published == nil || o.Published.Verdict != verdict {
		t.Fatalf("outcome %+v, want a %s generation", o, verdict)
	}
}

// Task 4.1: the checks touch no profile and give the outcome a run gives
// when they fail.
func TestCheckTouchesNoProfile(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	d := e.deps
	d.OpenProfile = func(string) (*profile.Profile, error) {
		t.Error("profile opened")
		return nil, errors.New("no profile")
	}
	e.cfg.ConfigFile, e.cfg.Account = filepath.Join(e.root, "config.toml"), "home"
	o := run.Check(e.cfg, d)
	if o.Failure != nil || o.Setup.BWPath == "" || o.Setup.Recipients != 1 {
		t.Fatalf("checks of valid inputs: failure %v, setup %+v", o.Failure, o.Setup)
	}

	e.cfg.Target = filepath.Join(e.root, "missing")
	o = run.Check(e.cfg, d)
	if o.Failure == nil || o.Failure.Phase != run.PhaseChecks || !errors.Is(o.Failure.Err, run.ErrTarget) || o.ProfileOpened || o.Skipped {
		t.Fatalf("failure %v", o.Failure)
	}
	ran := run.Run(e.cfg, d)
	if !reflect.DeepEqual(o.Setup, ran.Setup) || !reflect.DeepEqual(o.Failure, ran.Failure) || !reflect.DeepEqual(o.Leftovers, ran.Leftovers) {
		t.Errorf("checks %+v, %v; run %+v, %v", o.Setup, o.Failure, ran.Setup, ran.Failure)
	}
	if e.limitCalls != 3 {
		t.Errorf("crash dumps limited %d times, want 3", e.limitCalls)
	}
	e.wantNoProcessNoProfile()
}

// Scenario "Target of one account missing".
func TestTargetOfOneAccountMissing(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	cfgs := e.accounts("home", "club", "work")
	missing := filepath.Join(e.root, "missing")
	cfgs[1].Target = missing
	c := e.newCalls()
	r := e.runAll(cfgs, c)
	wantEvents(t, c, "skipped 2/3", "start 1/3 home", "finish 1/3", "start 3/3 work", "finish 3/3")
	wantPublished(t, r.outcomes[0], "verified")
	wantPublished(t, r.outcomes[2], "verified")
	if o := r.outcomes[1]; !o.Skipped || o.Failure == nil || o.Failure.Phase != run.PhaseChecks || o.ProfileOpened {
		t.Fatalf("second account %+v", o)
	}
	if c.started[1] != 0 {
		t.Errorf("bw started before the first run: %v", e.commands()[:c.started[1]])
	}
	if n := e.profilesOpened(); n != 2 {
		t.Errorf("%d profiles opened, want 2", n)
	}
	if n := countOf(e.commands(), cmdLogin); n != 2 {
		t.Errorf("%d logins, want 2", n)
	}
	// The report names the skipped account and its target before the
	// first login.
	skipped := report.SkippedHeading + "\nConfig:      " + cfgs[1].ConfigFile + "\nAccount:     club\nTarget:      " + missing + "\n"
	first := strings.Index(r.stdout, "Account 1 of 3: home")
	if i := strings.Index(r.stdout, skipped); i != 0 || first < 0 {
		t.Errorf("skipped account at %d, first header at %d\n%s", i, first, r.stdout)
	}
	r.want(t, "  club  skipped   checks: target is not an existing directory ("+missing+")\n", "Exit status: 1\n")
	if r.status != report.ExitFailed {
		t.Errorf("exit status %d", r.status)
	}
}

// Scenario "Every account fails its checks".
func TestEveryAccountFailsItsChecks(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	cfgs := e.accounts("home", "club")
	for i := range cfgs {
		cfgs[i].Target = filepath.Join(e.root, "missing")
	}
	c := e.newCalls()
	r := e.runAll(cfgs, c)
	wantEvents(t, c, "skipped 1/2", "skipped 2/2")
	for i, o := range r.outcomes {
		if o == nil || !o.Skipped {
			t.Errorf("account %d: %+v", i+1, o)
		}
	}
	if r.status != report.ExitFailed {
		t.Errorf("exit status %d", r.status)
	}
	if strings.Contains(r.stdout, "Account 1 of") || strings.Contains(r.stderr, "Account 1 of") {
		t.Errorf("a header for a skipped account\n%s", r.stdout)
	}
	e.wantNoProcessNoProfile()
}

// A crash dump limit that cannot be set fails the checks of every account,
// and no bw process starts (requirement "A run that cannot limit crash
// dumps does not start bw", held for the whole call).
func TestCrashDumpLimitThatCannotBeSetSkipsEveryAccount(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	e.limitErr = errors.New("synthetic limit failure")
	cfgs := e.accounts("home", "club", "work")
	c := e.newCalls()
	r := e.runAll(cfgs, c)
	wantEvents(t, c, "skipped 1/3", "skipped 2/3", "skipped 3/3")
	for i, o := range r.outcomes {
		if o == nil || !o.Skipped || o.Failure == nil || o.Failure.Err != e.limitErr {
			t.Errorf("account %d: %+v", i+1, o)
		}
	}
	if e.limitCalls != 3 {
		t.Errorf("crash dumps limited %d times, want 3", e.limitCalls)
	}
	e.wantNoProcessNoProfile()
}

// Scenario "Target removed after the first checks".
func TestTargetRemovedAfterTheFirstChecks(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	cfgs := e.accounts("home", "club")
	c := e.newCalls()
	c.onStart = func(position int) {
		if position == 1 {
			if err := os.Remove(cfgs[1].Target); err != nil {
				t.Error(err)
			}
		}
	}
	r := e.runAll(cfgs, c)
	wantEvents(t, c, "start 1/2 home", "finish 1/2", "start 2/2 club", "finish 2/2")
	wantPublished(t, r.outcomes[0], "verified")
	o := r.outcomes[1]
	if o.Skipped || o.Failure == nil || o.Failure.Phase != run.PhaseChecks || o.ProfileOpened {
		t.Fatalf("second account %+v", o)
	}
	c.wantNoProcessAfter(t, 1)
	if n := e.profilesOpened(); n != 1 {
		t.Errorf("%d profiles opened, want 1", n)
	}
	r.want(t, "  club  failed    checks: target is not an existing directory ("+cfgs[1].Target+")\n")
}

// Scenario "Login of the first account declined".
func TestLoginOfTheFirstAccountDeclined(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	cfgs := e.accounts("home", "club")
	c := e.newCalls()
	declined := keptScenarioOf(t, ct.Intact(t))
	declined.Commands["login"] = refused
	c.scenarios[1] = declined
	c.scenarios[2] = keptScenarioOf(t, ct.Intact(t))
	e.answers("n\n")
	r := e.runAll(cfgs, c)
	if o := r.outcomes[0]; o.Failure == nil || o.Failure.Phase != run.PhaseLogin || o.Published != nil {
		t.Fatalf("first account %+v", o)
	}
	wantPublished(t, r.outcomes[1], "verified")
	// The first account logged out before the second logged in.
	wantStarts(t, e, cmdLogin, cmdLogout, cmdLogin, cmdLogout)
	if e.questions() != 1 {
		t.Errorf("%d questions, want 1", e.questions())
	}
	if r.status != report.ExitFailed {
		t.Errorf("exit status %d", r.status)
	}
	r.want(t, "  home  failed    login: bw login failed: exit, exit code 1\n")
}

// Scenario "Failed verdict of the first account".
func TestFailedVerdictOfTheFirstAccount(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	cfgs := e.accounts("home", "club")
	c := e.newCalls()
	c.scenarios[1] = keptScenarioOf(t, ct.VariantByName(t, ct.MissingItem).Build(t))
	c.scenarios[2] = keptScenarioOf(t, ct.Intact(t))
	r := e.runAll(cfgs, c)
	if o := r.outcomes[0]; o.Verification == nil || o.Verification.Verdict != verify.Failed || o.Published != nil {
		t.Fatalf("first account %+v", o)
	}
	wantPublished(t, r.outcomes[1], "verified")
	r.want(t, "  home  failed    the verdict is failed\n")
}

// Scenario "Two accounts on one server": the second run reuses the profile
// that the first kept.
func TestTwoAccountsOnOneServer(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	cfgs := e.accounts("home", "club")
	c := e.newCalls()
	r := e.runAll(cfgs, c)
	wantPublished(t, r.outcomes[0], "verified")
	wantPublished(t, r.outcomes[1], "verified")
	setups := e.progress.all("setup")
	if len(setups) != 2 || setups[0].setup.Profile.State != profile.StateNew || setups[1].setup.Profile.State != profile.StateReused {
		t.Fatalf("setups %+v", setups)
	}
	second := r.stdout[strings.Index(r.stdout, "Account 2 of 2: club"):]
	if !strings.Contains(second, " (reused)\n") {
		t.Errorf("the second account does not report the profile as reused\n%s", second)
	}
	r.want(t, "Summary:\n  home  verified  ", "\n  club  verified  ", "Exit status: 0\n")
	if r.status != report.ExitVerified || r.stderr != report.Header(1, 2, cfgs[0])+"\n"+report.Header(2, 2, cfgs[1])+"\n" {
		t.Errorf("exit status %d, standard error %q", r.status, r.stderr)
	}
	e.wantProfileKept()
}

// Scenario "Interrupt during the first of two accounts".
func TestInterruptDuringTheFirstOfTwoAccounts(t *testing.T) {
	s := keptScenarioOf(t, ct.Intact(t))
	s.Commands["list items --raw"] = bwclitest.Behavior{Hang: true}
	e := newEnv(t, s)
	cfgs := e.accounts("home", "club")
	c := e.newCalls()
	finish := e.startAll(cfgs, c)
	e.waitForCommand("list items --raw")
	e.signals <- os.Interrupt
	r := finish()
	if o := r.outcomes[0]; !o.Interrupted || o.InterruptedIn != run.PhaseSnapshot || o.Logout.Result != run.LogoutOK {
		t.Fatalf("first account %+v", o)
	}
	if r.outcomes[1] != nil {
		t.Errorf("second account %+v", r.outcomes[1])
	}
	wantEvents(t, c, "start 1/2 home", "finish 1/2")
	c.wantNoProcessAfter(t, 1)
	if r.status != report.ExitFailed {
		t.Errorf("exit status %d", r.status)
	}
	r.want(t, "  home  failed       interrupted during snapshot\n  club  not started\n")
	wantNotices(t, e.progress, false)
}

// Scenario "Interrupt at the question after a refused login".
func TestInterruptAtTheQuestionOfTheFirstAccount(t *testing.T) {
	e := newEnv(t, refusedThenAccepted(t))
	e.terminalInput("")
	cfgs := e.accounts("home", "club")
	c := e.newCalls()
	finish := e.startAll(cfgs, c)
	e.waitForQuestion()
	e.signals <- os.Interrupt
	r := finish()
	if o := r.outcomes[0]; !o.Interrupted || o.InterruptedIn != run.PhaseLogin {
		t.Fatalf("first account %+v", o)
	}
	if r.outcomes[1] != nil {
		t.Errorf("second account %+v", r.outcomes[1])
	}
	wantEvents(t, c, "start 1/2 home", "finish 1/2")
	c.wantNoProcessAfter(t, 1)
	wantStarts(t, e, cmdLogin, cmdLogout)
}

// A signal between the teardown of the first account and the checks of the
// second starts no bw process for the second and names no logout.
func TestSignalBetweenTwoAccounts(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	cfgs := e.accounts("home", "club")
	c := e.newCalls()
	c.onFinish = func(position int) {
		if position == 1 {
			e.signals <- os.Interrupt
		}
	}
	r := e.runAll(cfgs, c)
	wantPublished(t, r.outcomes[0], "verified")
	if r.outcomes[1] != nil {
		t.Errorf("second account %+v", r.outcomes[1])
	}
	wantEvents(t, c, "start 1/2 home", "finish 1/2", "interrupted")
	c.wantNoProcessAfter(t, 1)
	wantNotices(t, e.progress)
	if want := report.Header(1, 2, cfgs[0]) + "\n" + report.BetweenRunsMessage + "\n"; r.stderr != want {
		t.Errorf("standard error %q, want %q", r.stderr, want)
	}
	r.want(t, "  club  not started\n")
	if r.status != report.ExitFailed {
		t.Errorf("exit status %d", r.status)
	}
}

// A second interrupt during the logout of the first account stops that
// logout as in a run of one account, and starts no second account.
func TestSecondInterruptDuringTheLogoutOfTheFirstAccount(t *testing.T) {
	s := keptScenarioOf(t, ct.Intact(t))
	s.Commands[secondAttachment] = bwclitest.Behavior{Hang: true}
	s.Commands[cmdLogout] = bwclitest.Behavior{Hang: true}
	e := newEnv(t, s)
	cfgs := e.accounts("home", "club")
	c := e.newCalls()
	finish := e.startAll(cfgs, c)
	e.waitForCommand(secondAttachment)
	e.signals <- os.Interrupt
	e.waitForCommand(cmdLogout)
	e.signals <- os.Interrupt
	r := finish()
	if o := r.outcomes[0]; o.Logout.Reason != run.ReasonSecondInterrupt || !o.Interrupted {
		t.Fatalf("first account %+v", o)
	}
	if r.outcomes[1] != nil {
		t.Errorf("second account %+v", r.outcomes[1])
	}
	wantNotices(t, e.progress, false, true)
	wantEvents(t, c, "start 1/2 home", "finish 1/2")
	c.wantNoProcessAfter(t, 1)
	e.wantProfileRemoved()
}

// An interrupt during the checks of all accounts starts no run.
func TestInterruptDuringTheChecksOfAllAccounts(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	limit := e.deps.LimitCrashDumps
	var once sync.Once
	e.deps.LimitCrashDumps = func() (crashdump.Protection, error) {
		once.Do(func() { e.signals <- os.Interrupt })
		return limit()
	}
	cfgs := e.accounts("home", "club")
	cfgs[1].Target = filepath.Join(e.root, "missing")
	c := e.newCalls()
	r := e.runAll(cfgs, c)
	if r.outcomes[0] != nil || r.outcomes[1] == nil || !r.outcomes[1].Skipped {
		t.Fatalf("outcomes %+v", r.outcomes)
	}
	// The interrupt can be read before or after the report of the skipped
	// account: the switchboard reads it while the checks go on.
	if got := c.all(); !slices.Equal(got, []string{"interrupted", "skipped 2/2"}) && !slices.Equal(got, []string{"skipped 2/2", "interrupted"}) {
		t.Errorf("calls %q", got)
	}
	e.wantNoProcessNoProfile()
	r.want(t, "  home  not started\n  club  skipped      checks: ")
}

// The redaction of the report holds for a call over two accounts with
// sentinels in both vaults (task 5.2).
func TestSentinelsInTheVaultsOfTwoAccounts(t *testing.T) {
	first, second := ct.Intact(t), ct.VariantByName(t, ct.MissingItem).Build(t)
	e := newEnv(t, keptScenarioOf(t, first))
	cfgs := e.accounts("home", "club")
	c := e.newCalls()
	c.scenarios[1], c.scenarios[2] = keptScenarioOf(t, first), keptScenarioOf(t, second)
	r := e.runAll(cfgs, c)
	wantPublished(t, r.outcomes[0], "verified")
	if !strings.Contains(r.stdout, "Summary:") || !strings.Contains(r.stderr, "Account 2 of 2") {
		t.Fatalf("precondition: report\n%s\n%s", r.stdout, r.stderr)
	}
	for _, f := range []*ct.Fixture{first, second} {
		if found := (reported{stdout: r.stdout, stderr: r.stderr}).leaks(f); len(found) != 0 {
			t.Errorf("output contains %q\nstdout:\n%s\nstderr:\n%s", found, r.stdout, r.stderr)
		}
	}
}

// Scenario "Login without a session key": a login that exits with code 0
// without a session key is not a refusal by bw, so it ends the call
// without a message of an interrupt.
func TestLoginWithoutASessionKeyEndsTheCall(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	cfgs := e.accounts("home", "club")
	c := e.newCalls()
	noKey := keptScenarioOf(t, ct.Intact(t))
	noKey.Commands["login"] = bwclitest.Behavior{}
	c.scenarios[1] = noKey
	e.answers("y\n")
	r := e.runAll(cfgs, c)
	if o := r.outcomes[0]; o.Failure == nil || o.Failure.Phase != run.PhaseLogin || o.Published != nil {
		t.Fatalf("first account %+v", o)
	}
	if r.outcomes[1] != nil {
		t.Errorf("second account %+v", r.outcomes[1])
	}
	if n := e.questions(); n != 0 {
		t.Errorf("%d questions", n)
	}
	wantEvents(t, c, "start 1/2 home", "finish 1/2")
	c.wantNoProcessAfter(t, 1)
	r.want(t, "  home  failed       login: bw login failed: output, exit code 0\n  club  not started\n")
}

// noTerminal is a standard input that is not a terminal.
type noTerminal struct{ fakeTerminal }

func (noTerminal) IsTerminal() bool { return false }

// Scenario "Login without a terminal".
func TestLoginWithoutATerminal(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	e.deps.Terminal = noTerminal{}
	cfgs := e.accounts("home", "club")
	c := e.newCalls()
	r := e.runAll(cfgs, c)
	o := r.outcomes[0]
	if o.Failure == nil || o.Failure.Phase != run.PhaseLogin || bwcli.ClassOf(o.Failure.Err) != bwcli.ClassNoTerminal {
		t.Fatalf("first account %+v", o)
	}
	if r.outcomes[1] != nil {
		t.Errorf("second account %+v", r.outcomes[1])
	}
	wantEvents(t, c, "start 1/2 home", "finish 1/2")
	c.wantNoProcessAfter(t, 1)
	if strings.Contains(r.stderr, "Interrupted") {
		t.Errorf("standard error %q holds a message of an interrupt", r.stderr)
	}
	r.want(t, "  club  not started\n")
}

// Scenario "Three refused logins of the first account": a refusal by bw
// lets the call go on after the last attempt.
func TestThreeRefusedLoginsOfTheFirstAccount(t *testing.T) {
	e := newEnv(t, keptScenarioOf(t, ct.Intact(t)))
	cfgs := e.accounts("home", "club")
	c := e.newCalls()
	declined := keptScenarioOf(t, ct.Intact(t))
	declined.Commands["login"] = refused
	c.scenarios[1] = declined
	c.scenarios[2] = keptScenarioOf(t, ct.Intact(t))
	e.answers("y\ny\n")
	r := e.runAll(cfgs, c)
	if o := r.outcomes[0]; o.Failure == nil || o.Failure.Phase != run.PhaseLogin || o.LoginAttempts != 3 {
		t.Fatalf("first account %+v", o)
	}
	wantPublished(t, r.outcomes[1], "verified")
	wantEvents(t, c, "start 1/2 home", "finish 1/2", "start 2/2 club", "finish 2/2")
	if n := countOf(e.commands(), cmdLogin); n != 4 {
		t.Errorf("%d logins, want 4", n)
	}
}
