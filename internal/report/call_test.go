package report_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/profile"
	"github.com/sercxanto/bw-takeout/internal/publish"
	"github.com/sercxanto/bw-takeout/internal/report"
	"github.com/sercxanto/bw-takeout/internal/run"
	"github.com/sercxanto/bw-takeout/internal/verify"
)

// The tests of this file belong to the change multiple-accounts.

func published(verdict, path string, logout run.LogoutResult) *run.Outcome {
	l := run.Logout{Result: logout}
	if logout == run.LogoutFailed {
		l.Reason = run.ReasonStillLoggedIn
	}
	return &run.Outcome{
		Published:     &publish.Published{Path: path, Verdict: verdict},
		ProfileOpened: true,
		LoginAttempts: 1,
		ProfileKept:   logout != run.LogoutFailed,
		Logout:        l,
	}
}

func verified(path string) *run.Outcome {
	return published(publish.VerdictVerified, path, run.LogoutOK)
}

func unverified(path string) *run.Outcome {
	return published(publish.VerdictUnverified, path, run.LogoutOK)
}

func skippedTarget(path string) *run.Outcome {
	return &run.Outcome{
		Setup:   run.Setup{ConfigFile: "/home/alice/.config/bw-takeout/config.toml", Account: "club"},
		Failure: &run.Failure{Phase: run.PhaseChecks, Err: &run.CheckError{Input: run.CheckTarget, Path: path, Err: run.ErrTarget}},
		Skipped: true,
	}
}

// interrupted is a run that an interrupt ended during its snapshot.
func interrupted() *run.Outcome {
	return &run.Outcome{
		Failure:       &run.Failure{Phase: run.PhaseSnapshot, Err: run.ErrInterrupted, AfterInterrupt: true},
		Interrupted:   true,
		InterruptedIn: run.PhaseSnapshot,
		ProfileOpened: true,
		ProfileKept:   true,
		Logout:        run.Logout{Result: run.LogoutOK},
	}
}

func summary(names []string, outcomes ...*run.Outcome) string {
	var b bytes.Buffer
	report.Summary(&b, names, outcomes)
	return b.String()
}

// Scenario "Second of three accounts".
func TestHeader(t *testing.T) {
	cfg := run.Config{Account: "club", Email: "alice@club.example.org", Server: "https://vault.bitwarden.com"}
	const want = "Account 2 of 3: club, alice@club.example.org on https://vault.bitwarden.com"
	if got := report.Header(2, 3, cfg); got != want {
		t.Errorf("header %q, want %q", got, want)
	}
	cfg.Email = "alice\x1b[31m@example.org"
	if got := report.Header(1, 1, cfg); strings.Contains(got, "\x1b") {
		t.Errorf("header %q holds a control character", got)
	}
}

// Scenario "Report redirected to a file", with standard output that is no
// terminal and with one that is.
func TestHeaderOnStandardError(t *testing.T) {
	cfg := run.Config{Account: "home", Email: "alice@example.org", Server: "https://vault.example.org"}
	header := report.Header(1, 2, cfg) + "\n"
	for _, terminal := range []bool{false, true} {
		var stdout, stderr bytes.Buffer
		c := report.NewCall(&stdout, &stderr, !terminal)
		p := c.Start(1, 2, cfg)
		if p == nil {
			t.Fatal("no progress for the run")
		}
		if !strings.HasPrefix(stdout.String(), header) {
			t.Errorf("terminal %v: standard output %q does not start with the header", terminal, stdout.String())
		}
		want := header
		if terminal {
			want = ""
		}
		if stderr.String() != want {
			t.Errorf("terminal %v: standard error %q, want %q", terminal, stderr.String(), want)
		}
	}
}

// The report of a call: the skipped accounts under one heading, then each
// run led by its header, the blocks separated by an empty line.
func TestReportOfACall(t *testing.T) {
	var stdout, stderr bytes.Buffer
	c := report.NewCall(&stdout, &stderr, false)
	c.Skipped(2, 3, skippedTarget("/media/stick/bw-club"))
	home := run.Config{Account: "home", Email: "alice@example.org", Server: "https://vault.example.org"}
	w := c.Start(1, 3, home)
	o := verified("/backup/bw-home/bw-takeout-20261209T190211Z-1a2b3c4d")
	w.Setup(run.Setup{Version: "v0.1.0", BWPath: "/usr/bin/bw", Server: home.Server, Target: "/backup/bw-home", Recipients: 1})
	c.Finish(1, 3, o)
	work := run.Config{Account: "work", Email: "alice@work.example.org", Server: "https://vault.example.org"}
	c.Start(3, 3, work)
	c.Finish(3, 3, unverified("/backup/bw-work/x.unverified"))
	const want = report.SkippedHeading + `
Config:      /home/alice/.config/bw-takeout/config.toml
Account:     club
Target:      /media/stick/bw-club
Generation:  none published
Failed:      checks: target is not an existing directory

Account 1 of 3: home, alice@example.org on https://vault.example.org
Version:     v0.1.0
bw:          /usr/bin/bw
bw version:  unknown
Server:      https://vault.example.org
Target:      /backup/bw-home
Recipients:  1
Crash dumps: not limited on this platform
Generation:  /backup/bw-home/bw-takeout-20261209T190211Z-1a2b3c4d
Logout:      ok (0 s)
Profile:     kept

Account 3 of 3: work, alice@work.example.org on https://vault.example.org
Generation:  /backup/bw-work/x.unverified
Logout:      ok (0 s)
Profile:     kept
`
	if stdout.String() != want {
		t.Errorf("report\n%s\nwant\n%s", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Errorf("standard error %q", stderr.String())
	}
}

// An interrupt between two runs names no logout (design D4).
func TestInterruptBetweenRuns(t *testing.T) {
	var stdout, stderr bytes.Buffer
	report.NewCall(&stdout, &stderr, true).Interrupted()
	if stderr.String() != "Interrupted.\n" || stdout.Len() != 0 {
		t.Errorf("standard error %q, standard output %q", stderr.String(), stdout.String())
	}
}

// Requirement "A summary closes a call over several accounts".
func TestSummary(t *testing.T) {
	for _, c := range []struct {
		name     string
		names    []string
		outcomes []*run.Outcome
		want     string
	}{
		{
			name:  "Mixed results",
			names: []string{"home", "club", "work"},
			outcomes: []*run.Outcome{
				verified("/backup/bw-home/g1"),
				skippedTarget("/media/stick/bw-club"),
				unverified("/backup/bw-work/g2.unverified"),
			},
			want: `
Summary:
  home  verified    /backup/bw-home/g1
  club  skipped     checks: target is not an existing directory (/media/stick/bw-club)
  work  unverified  /backup/bw-work/g2.unverified
Exit status: 1
`,
		},
		{
			name:     "Account not started after an interrupt",
			names:    []string{"home", "club"},
			outcomes: []*run.Outcome{interrupted(), nil},
			want: `
Summary:
  home  failed       interrupted during snapshot
  club  not started
Exit status: 1
`,
		},
		{
			name:  "Teardown notes and failures",
			names: []string{"a", "bb", "c", "d", "e"},
			outcomes: []*run.Outcome{
				published(publish.VerdictVerified, "/t/g1", run.LogoutFailed),
				func() *run.Outcome {
					o := unverified("/t/g2.unverified")
					o.RemoveErr = &profile.RemoveError{Path: "/p"}
					return o
				}(),
				{Failure: &run.Failure{Phase: run.PhaseLogin, Err: &bwcli.Error{Op: "login", Class: bwcli.ClassExit, ExitCode: 1}}, ProfileOpened: true},
				{Verification: &verify.Result{Verdict: verify.Failed}, ProfileOpened: true},
				{Failure: &run.Failure{Phase: run.PhaseChecks, Err: &run.CheckError{Input: run.CheckTarget, Path: "/gone", Err: run.ErrTarget}}},
			},
			want: `
Summary:
  a   verified                         /t/g1
  bb  unverified, profile not removed  /t/g2.unverified
  c   failed                           login: bw login failed: exit, exit code 1
  d   failed                           the verdict is failed
  e   failed                           checks: target is not an existing directory (/gone)
Exit status: 1
`,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := summary(c.names, c.outcomes...); got != c.want {
				t.Errorf("summary\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

// Scenario "Verified with a failed logout": a failed logout whose profile
// was removed adds no note to the summary line.
func TestVerifiedWithAFailedLogout(t *testing.T) {
	got := summary([]string{"a", "b"}, published(publish.VerdictVerified, "/t/g", run.LogoutFailed), verified("/t/h"))
	if !strings.Contains(got, "\n  a  verified  /t/g\n") {
		t.Errorf("summary\n%s", got)
	}
}

// Scenario "One account".
func TestNoSummaryForOneAccount(t *testing.T) {
	if got := summary([]string{"home"}, verified("/t/g")); got != "" {
		t.Errorf("summary %q", got)
	}
	if got := summary(nil); got != "" {
		t.Errorf("summary %q", got)
	}
}

// The summary cleans the names and the paths.
func TestSummaryValuesAreCleaned(t *testing.T) {
	got := summary([]string{"a\x1b", "b"}, verified("/t/\x1b[31m"), nil)
	if strings.Contains(got, "\x1b") {
		t.Errorf("summary %q holds a control character", got)
	}
}

// Requirement "Exit status of a call over several accounts".
func TestCallExitStatus(t *testing.T) {
	failedLogout := published(publish.VerdictVerified, "/t/g", run.LogoutFailed)
	notRemoved := published(publish.VerdictVerified, "/t/g", run.LogoutFailed)
	notRemoved.RemoveErr = &profile.RemoveError{Path: "/p"}
	noGeneration := &run.Outcome{Failure: &run.Failure{Phase: run.PhaseLogin, Err: run.ErrInterrupted}}
	for _, c := range []struct {
		name     string
		outcomes []*run.Outcome
		want     int
	}{
		{"Verified and unverified", []*run.Outcome{verified("/t/a"), unverified("/t/b")}, report.ExitUnverified},
		{"Verified and failed", []*run.Outcome{verified("/t/a"), noGeneration}, report.ExitFailed},
		{"Unverified and a failed logout", []*run.Outcome{unverified("/t/a"), failedLogout}, report.ExitUnverified},
		{"Unverified and a profile not removed", []*run.Outcome{unverified("/t/a"), notRemoved}, report.ExitIncompleteTeardown},
		{"Every account verified", []*run.Outcome{verified("/t/a"), verified("/t/b")}, report.ExitVerified},
		{"Skipped account", []*run.Outcome{verified("/t/a"), skippedTarget("/t/x")}, report.ExitFailed},
		{"Account not started", []*run.Outcome{verified("/t/a"), nil}, report.ExitFailed},
		{"Failed before a profile not removed", []*run.Outcome{noGeneration, notRemoved}, report.ExitFailed},
		{"One account, verified", []*run.Outcome{verified("/t/a")}, report.ExitVerified},
		{"One account, unverified", []*run.Outcome{unverified("/t/a")}, report.ExitUnverified},
		{"One account, failed logout", []*run.Outcome{failedLogout}, report.ExitVerified},
		{"One account, profile not removed", []*run.Outcome{notRemoved}, report.ExitIncompleteTeardown},
		{"One account, failed", []*run.Outcome{noGeneration}, report.ExitFailed},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := report.CallExitStatus(c.outcomes); got != c.want {
				t.Errorf("exit status %d, want %d", got, c.want)
			}
			if len(c.outcomes) == 1 && c.outcomes[0] != nil {
				if single := report.ExitStatus(c.outcomes[0]); single != c.want {
					t.Errorf("one account: call %d, account %d", c.want, single)
				}
			}
		})
	}
}
