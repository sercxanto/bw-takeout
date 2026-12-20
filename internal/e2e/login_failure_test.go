//go:build vaultwarden && linux

package e2e

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// loginFailureLimit bounds a run that ends at a refused login (design D5).
// Such a run starts about five bw processes and the logout. If bw asks
// again after a wrong answer, the reader skips the second prompt as a
// redraw, and this limit ends the run instead of backupLimit.
const loginFailureLimit = 90 * time.Second

// twoStepServer starts a server and registers an account with two-step
// login. It seeds no vault, because the run ends before the first document
// (design D5).
func twoStepServer(t *testing.T) (*vaultServer, *account) {
	t.Helper()
	s := startServer(t)
	a := newAccount(t)
	if err := a.register(s.Client, s.URL); err != nil {
		t.Fatal(err)
	}
	enableTwoStepChecked(t, s, a)
	return s, a
}

// loginRefusedLogout is the start of the logout line after a refused login:
// bw refuses the logout, and the status query afterwards reports
// unauthenticated.
const loginRefusedLogout = "not needed ("

// wantLoginRefused checks what the failure scenarios assert (design D5 of
// the change vaultwarden-totp-login, and the change
// simple-logout-and-retry). The class after "login:" is logged, not
// asserted. The logout line must be "not needed" with a duration: after a
// refused login bw holds no access token, so it refuses the logout and the
// status query afterwards reports unauthenticated.
func wantLoginRefused(t *testing.T, s *vaultServer, r *backupRun, a *account) {
	t.Helper()
	failed, _ := r.reportLine("Failed:")
	logout, _ := r.reportLine("Logout:")
	login, tried := r.reportLine("Login:")
	t.Logf("duration %v, Failed: %s, Logout: %s", r.Duration.Round(time.Second), failed, logout)

	// No question, or the answer no: one attempt.
	if tried {
		t.Errorf("login line %q, want none", login)
	}

	if r.ExitCode != 1 {
		t.Errorf("exit status %d, want 1", r.ExitCode)
	}
	if g, _ := r.reportLine("Generation:"); !strings.HasPrefix(g, "none published") {
		t.Errorf("generation line %q, want none published", g)
	}
	if !strings.HasPrefix(failed, "login:") {
		t.Errorf("failed line %q, want a login failure", failed)
	}
	if !strings.HasPrefix(logout, loginRefusedLogout) {
		t.Errorf("logout line %q, want one that starts with %q", logout, loginRefusedLogout)
	}
	// The logout counts as not needed, so the profile is kept (change
	// reuse-cli-profile).
	if p := lastReportLine(r.Report, "Profile:"); p != "kept" {
		t.Errorf("profile line %q, want kept", p)
	}
	entries, err := os.ReadDir(r.Target)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("the target holds %d entries, want none", len(entries))
	}
	r.wantKeptProfile(t, s)
}

// TestWrongPasswordFailsLogin types a wrong master password. bw must not
// ask for the second factor before it checked the password.
func TestWrongPasswordFailsLogin(t *testing.T) {
	s, a := twoStepServer(t)
	wrong := newAccount(t) // a second random password of the same form
	r := runBackupLimit(t, s, a, map[string]answerFunc{
		"Email address":   fixed(a.Email),
		"Master password": fixed(wrong.Password),
		retryPrompt:       fixed("n"),
	}, loginFailureLimit)
	t.Logf("report:\n%s", r.redacted(a))

	if got, want := promptNames(r.Prompts), "Email address, Master password, "+retryPrompt; got != want {
		t.Errorf("the prompts were %q, want %q in this order", got, want)
	}
	wantLoginRefused(t, s, r, a)
}

// wrongCode returns a code that is wrong by construction (design D5): the
// code of a step 100 steps before the current one, moved back further
// while it equals the code of one of the three steps the server accepts or
// of the last used step.
func (a *account) wrongCode() string {
	current := totpStep(a.clock())
	accepted := map[string]bool{totpCode(a.totpSecret, a.lastStep): true}
	for step := current - 1; step <= current+1; step++ {
		accepted[totpCode(a.totpSecret, step)] = true
	}
	step := current - 100
	for accepted[totpCode(a.totpSecret, step)] {
		step--
	}
	return totpCode(a.totpSecret, step)
}

// TestWrongTwoStepCodeFailsLogin types the right password and a wrong code.
func TestWrongTwoStepCodeFailsLogin(t *testing.T) {
	s, a := twoStepServer(t)
	r := runBackupLimit(t, s, a, map[string]answerFunc{
		"Email address":   fixed(a.Email),
		"Master password": fixed(a.Password),
		codePrompt:        func() (string, error) { return a.wrongCode(), nil },
		retryPrompt:       fixed("n"),
	}, loginFailureLimit)
	t.Logf("report:\n%s", r.redacted(a))

	if got, want := promptNames(r.Prompts), "Email address, Master password, "+codePrompt+", "+retryPrompt; got != want {
		t.Errorf("the prompts were %q, want %q in this order", got, want)
	}
	wantLoginRefused(t, s, r, a)
}

// TestCtrlCAtAPromptEndsTheRun presses Ctrl-C at each prompt of bw. bw ends
// itself with an interrupt signal there, which gives the class exit without
// an exit code, and the run must not ask whether to try again (design D1 of
// the change login-retry, review of 7 December 2026, finding C1).
func TestCtrlCAtAPromptEndsTheRun(t *testing.T) {
	s, a := twoStepServer(t)
	for _, c := range []struct {
		name    string
		answers map[string]answerFunc
		prompts string
	}{
		{"email", map[string]answerFunc{
			"Email address": fixed(ctrlC),
		}, "Email address"},
		{"password", map[string]answerFunc{
			"Email address":   fixed(a.Email),
			"Master password": fixed(ctrlC),
		}, "Email address, Master password"},
		{"code", map[string]answerFunc{
			"Email address":   fixed(a.Email),
			"Master password": fixed(a.Password),
			codePrompt:        fixed(ctrlC),
		}, "Email address, Master password, " + codePrompt},
	} {
		t.Run(c.name, func(t *testing.T) {
			// A question would be answered, so that the run still ends and
			// the prompts show it.
			c.answers[retryPrompt] = fixed("n")
			r := runBackupLimit(t, s, a, c.answers, loginFailureLimit)
			t.Logf("report:\n%s", r.redacted(a))

			if got := promptNames(r.Prompts); got != c.prompts {
				t.Errorf("the prompts were %q, want %q in this order", got, c.prompts)
			}
			if failed, _ := r.reportLine("Failed:"); failed != "login: bw login failed: exit" {
				t.Errorf("failed line %q, want the class exit without an exit code", failed)
			}
			wantLoginRefused(t, s, r, a)
		})
	}
}

// TestSecondLoginAttemptSucceeds types a wrong master password, answers the
// question with an empty line and then logs in with the right password and
// code (design D7 of the change login-retry). A wrong password is used
// rather than a wrong code, so that the TOTP replay rule of the server
// cannot interfere. The server must list one device for the run.
func TestSecondLoginAttemptSucceeds(t *testing.T) {
	s, a, _ := seededServer(t)
	// The API login comes first, because a password grant needs a code
	// once two-step login is enabled.
	api, err := a.login(s.Client, s.URL)
	if err != nil {
		t.Fatal(err)
	}
	enableTwoStepChecked(t, s, a)
	before := api.deviceIDs(t)

	wrong := newAccount(t) // a second random password of the same form
	passwords := []string{wrong.Password, a.Password}
	answers := twoStepAnswers(t, a)
	answers["Master password"] = func() (string, error) {
		if len(passwords) == 0 {
			return "", errors.New("a third password prompt")
		}
		p := passwords[0]
		passwords = passwords[1:]
		return p, nil
	}
	answers[retryPrompt] = fixed("")
	r := runBackup(t, s, a, answers)
	t.Logf("report:\n%s", r.redacted(a))
	login, _ := r.reportLine("Login:")
	logout, _ := r.reportLine("Logout:")
	t.Logf("duration %v, Login: %s, Logout: %s", r.Duration.Round(time.Second), login, logout)

	want := "Email address, Master password, " + retryPrompt + ", Email address, Master password, " + codePrompt
	if got := promptNames(r.Prompts); got != want {
		t.Errorf("the prompts were %q, want %q in this order", got, want)
	}
	if r.ExitCode != 0 {
		t.Fatalf("exit status %d, want 0", r.ExitCode)
	}
	if v, _ := r.reportLine("Verdict:"); v != "verified" {
		t.Errorf("verdict %q, want verified", v)
	}
	if login != "2 attempts" {
		t.Errorf("login line %q, want 2 attempts", login)
	}
	gen, _ := r.reportLine("Generation:")
	entries, err := os.ReadDir(r.Target)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || filepath.Join(r.Target, entries[0].Name()) != gen {
		t.Errorf("the target holds %d entries, want the generation %q", len(entries), gen)
	}
	if p := lastReportLine(r.Report, "Profile:"); p != "kept" {
		t.Errorf("profile line %q, want kept", p)
	}
	r.wantKeptProfile(t, s)
	if n := len(added(before, api.deviceIDs(t))); n != 1 {
		t.Errorf("the run added %d devices, want 1", n)
	}
}
