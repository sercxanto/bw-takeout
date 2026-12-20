//go:build vaultwarden && linux

package e2e

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/publish"
)

// Scenario of the change multiple-accounts, task 6.1: one call of
// bw-takeout backup without names backs up two synthetic accounts of the
// same server, both with two-step login, from a configuration file with
// both sections. The second account reuses the profile that the first
// kept.

// callAccount is one account of the call with its target.
type callAccount struct {
	name   string
	a      *account
	inv    *inventory
	target string
	before []string // its devices before the call
	api    *apiSession
}

func TestTwoAccountsInOneCall(t *testing.T) {
	// The call and its preparation log in more often against one server
	// than the burst of 10 logins per minute that Vaultwarden allows by
	// default.
	s := startServerWith(t, "LOGIN_RATELIMIT_MAX_BURST=100")
	accounts := []*callAccount{{name: "home"}, {name: "club"}}
	for _, c := range accounts {
		c.a = newAccount(t)
		if err := c.a.register(s.Client, s.URL); err != nil {
			t.Fatal(err)
		}
		c.inv, _, _ = seedVault(t, s, c.a)
		// The API login of the test has no two-step code, so its session
		// is taken before two-step login is enabled. Its access token
		// still lists the devices afterwards, also those of the logins of
		// enableTwoStepChecked.
		api, err := c.a.login(s.Client, s.URL)
		if err != nil {
			t.Fatal(err)
		}
		enableTwoStepChecked(t, s, c.a)
		c.api, c.before = api, api.deviceIDs(t)
	}
	home, club := accounts[0], accounts[1]
	homeCode, clubCode := twoStepAnswers(t, home.a)[codePrompt], twoStepAnswers(t, club.a)[codePrompt]
	answers := map[string]answerFunc{
		"Master password": inTurn(fixed(home.a.Password), fixed(club.a.Password)),
		codePrompt:        inTurn(homeCode, clubCode),
	}

	var file string
	r := runBackupOf(t, home.a, []*account{club.a}, answers, 2*backupLimit, "", func(root string, r *backupRun, recipients string) []string {
		var sections strings.Builder
		for _, c := range accounts {
			c.target = filepath.Join(root, "target-"+c.name)
			if err := os.Mkdir(c.target, 0o700); err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&sections, "\n[account.%s]\nemail = %q\ntarget = %q\n", c.name, c.a.Email, c.target)
		}
		file = filepath.Join(root, "config.toml")
		content := fmt.Sprintf("[defaults]\nserver = %q\nrecipients-file = %q\nca = %q\nbw = %q\n", s.URL, recipients, s.CAFile, bwPath(t)) +
			sections.String()
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return []string{"backup", "--config", file}
	})
	t.Logf("report:\n%s", r.redacted(home.a))

	if r.ExitCode != 0 {
		t.Fatalf("exit status %d, want 0", r.ExitCode)
	}
	// Each header precedes the login of its account, and bw asked for no
	// address.
	want := []string{"Account 1 of 2", "Master password", codePrompt, "Account 2 of 2", "Master password", codePrompt}
	if !slices.Equal(r.Sequence, want) {
		t.Fatalf("the terminal showed %q, want %q", r.Sequence, want)
	}
	for i, c := range accounts {
		header := fmt.Sprintf("Account %d of 2: %s, %s on %s\n", i+1, c.name, c.a.Email, s.URL)
		if !strings.Contains(r.Report, header+"Config:      "+file+"\nAccount:     "+c.name+"\n") {
			t.Errorf("the report lacks the header of %s before its setup lines", c.name)
		}
	}
	second := r.Report[strings.Index(r.Report, "Account 2 of 2:"):]
	if p, _ := (&backupRun{Report: second}).reportLine("Profile:"); !strings.HasSuffix(p, "(reused)") {
		t.Errorf("second account: profile line %q, want the reused profile", p)
	}
	summary := r.Report[strings.Index(r.Report, "\nSummary:\n"):]
	for _, c := range accounts {
		if !strings.Contains(summary, "\n  "+c.name+"  verified  "+c.target+string(filepath.Separator)+publish.NamePrefix) {
			t.Errorf("the summary does not name %s as verified in its target:\n%s", c.name, summary)
		}
	}
	if !strings.HasSuffix(summary, "\nExit status: 0\n") {
		t.Errorf("summary ends with %q", summary)
	}

	for _, c := range accounts {
		entries, err := os.ReadDir(c.target)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), publish.NamePrefix) || strings.Contains(entries[0].Name(), ".") {
			t.Fatalf("%s: the target holds %d entries, want one verified generation", c.name, len(entries))
		}
		gen := filepath.Join(c.target, entries[0].Name())
		out, err := exec.Command(takeout, "verify", "--identity", r.Identity, gen).CombinedOutput()
		if err != nil || !strings.Contains(string(out), "Account:     "+c.a.Email+" (") {
			t.Errorf("%s: verify does not name its address: %v\n%s", c.name, err, redactAddress(string(out), c.a.Email))
		}
		got := readGeneration(t, gen, r.Identity)
		if len(got.attachments) != len(c.inv.Attachments) || !sameIDs(got.passkeys, c.inv.credentialIDs()) {
			t.Errorf("%s: %d attachments and %d passkeys, want %d and %d", c.name, len(got.attachments), len(got.passkeys), len(c.inv.Attachments), len(c.inv.credentialIDs()))
		}
		// One device entry per account: the call added one to each, also
		// to the account that reused the profile of the first.
		if added := added(c.before, c.api.deviceIDs(t)); len(added) != 1 {
			t.Errorf("%s: the call added %d devices, want 1", c.name, len(added))
		}
		wantKnownExportKeys(t, gen, r.Identity)
	}
	r.wantKeptProfile(t, s)
}

// TestCtrlCAtAPromptEndsTheCall presses Ctrl-C at the password prompt of
// the first of two accounts. bw ends itself by the signal, and the call
// starts no second account (review fix 8.4 of the change
// multiple-accounts, maintainer decision of 10 December 2026).
func TestCtrlCAtAPromptEndsTheCall(t *testing.T) {
	s := startServer(t)
	home, club := newAccount(t), newAccount(t)
	for _, a := range []*account{home, club} {
		if err := a.register(s.Client, s.URL); err != nil {
			t.Fatal(err)
		}
	}
	answers := map[string]answerFunc{
		"Master password": fixed(ctrlC),
		// A question would be answered, so that the run still ends and
		// the prompts show it.
		retryPrompt: fixed("n"),
	}
	var clubTarget string
	r := runBackupOf(t, home, []*account{club}, answers, loginFailureLimit, "", func(root string, r *backupRun, recipients string) []string {
		clubTarget = filepath.Join(root, "target-club")
		if err := os.Mkdir(clubTarget, 0o700); err != nil {
			t.Fatal(err)
		}
		content := fmt.Sprintf("[defaults]\nserver = %q\nrecipients-file = %q\nca = %q\nbw = %q\n", s.URL, recipients, s.CAFile, bwPath(t)) +
			fmt.Sprintf("\n[account.home]\nemail = %q\ntarget = %q\n", home.Email, r.Target) +
			fmt.Sprintf("\n[account.club]\nemail = %q\ntarget = %q\n", club.Email, clubTarget)
		file := filepath.Join(root, "config.toml")
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return []string{"backup", "--config", file}
	})
	t.Logf("report:\n%s", r.redacted(home))

	if want := []string{"Account 1 of 2", "Master password"}; !slices.Equal(r.Sequence, want) {
		t.Fatalf("the terminal showed %q, want %q", r.Sequence, want)
	}
	if r.ExitCode != 1 {
		t.Errorf("exit status %d, want 1", r.ExitCode)
	}
	if failed, _ := r.reportLine("Failed:"); failed != "login: bw login failed: exit" {
		t.Errorf("failed line %q, want the class exit without an exit code", failed)
	}
	if strings.Contains(r.Report, "Account 2 of 2") || !strings.Contains(r.Report, "\n  club  not started\n") {
		t.Errorf("the second account was started or is not named as not started")
	}
	// The login failure ends the call, which is not an interrupt between
	// two runs (design D6 of the change simple-logout-and-retry).
	if r.BetweenRuns {
		t.Error("standard error holds the line Interrupted.")
	}
	for _, target := range []string{r.Target, clubTarget} {
		if entries, err := os.ReadDir(target); err != nil || len(entries) != 0 {
			t.Errorf("the target %s holds %d entries (%v)", filepath.Base(target), len(entries), err)
		}
	}
	r.wantKeptProfile(t, s)
}
