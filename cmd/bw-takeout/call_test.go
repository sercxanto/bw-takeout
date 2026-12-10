package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// The tests of this file belong to the change multiple-accounts. The fake
// bw has no scenario in the profile, so each run ends at the version query
// after its setup lines.

const (
	homeHeader = "Account 1 of 2: home, " + accountEmail + " on https://vault.example.org"
	clubHeader = "Account 2 of 2: club, " + accountEmail + " on https://vault.example.org"
)

// twoAccounts writes a configuration file with home before club, both with
// the fake bw, and returns its path.
func (s sandbox) twoAccounts(t *testing.T) string {
	t.Helper()
	bw := "bw = '" + fakeBW(t) + "'\n"
	return writeConfig(t, s.defaultConfig(), s.namedAccount("home", "https://vault.example.org")+bw+
		s.namedAccount("club", "https://vault.example.org")+bw)
}

// wantInOrder checks that the parts appear in text in their order.
func wantInOrder(t *testing.T, text string, parts ...string) {
	t.Helper()
	at := 0
	for _, p := range parts {
		i := strings.Index(text[at:], p)
		if i < 0 {
			t.Errorf("%q missing or out of order in\n%s", p, text)
			return
		}
		at += i + len(p)
	}
}

// Scenario "Report redirected to a file", and the header of each account
// before its setup lines, through the built command without names.
func TestHeaderOfEachAccount(t *testing.T) {
	s := newSandbox(t)
	path := s.twoAccounts(t)
	o := runCommand(t, s.env, "backup")
	if o.code != exitFailed {
		t.Fatal(o)
	}
	wantInOrder(t, o.stdout,
		homeHeader+"\nConfig:      "+path+"\nAccount:     home\n", "Failed:      version:",
		"\n\n"+clubHeader+"\nConfig:      "+path+"\nAccount:     club\n", "Failed:      version:",
		"\n\nSummary:\n  home  failed  version: ", "\n  club  failed  version: ", "\nExit status: 1\n")
	if o.stderr != homeHeader+"\n"+clubHeader+"\n" {
		t.Errorf("standard error %q, want both headers", o.stderr)
	}
}

// A skipped account is named before the first header, and its position
// counts.
func TestSkippedAccountOfTheCall(t *testing.T) {
	s := newSandbox(t)
	missing := filepath.Join(s.target, "missing")
	bw := "bw = '" + fakeBW(t) + "'\n"
	path := writeConfig(t, s.defaultConfig(), s.namedAccount("home", "https://vault.example.org")+bw+
		strings.Replace(s.namedAccount("club", "https://vault.example.org"), s.target, missing, 1)+bw)
	o := runCommand(t, s.env, "backup", "club", "home")
	if o.code != exitFailed {
		t.Fatal(o)
	}
	if !strings.HasPrefix(o.stdout, "Skipped, the checks failed:\nConfig:      "+path+"\nAccount:     club\nTarget:      "+missing+"\n") {
		t.Errorf("report does not start with the skipped account\n%s", o)
	}
	wantInOrder(t, o.stdout, "Failed:      checks: target is not an existing directory\n\n",
		"Account 2 of 2: home, ", "\n  club  skipped  checks: target is not an existing directory ("+missing+")\n",
		"  home  failed   version: ")
	if o.stderr != "Account 2 of 2: home, "+accountEmail+" on https://vault.example.org\n" {
		t.Errorf("standard error %q", o.stderr)
	}
}

// Requirement "A header names each account before its login" with a
// standard output that reports a terminal: the header appears there once,
// and not on standard error.
func TestHeaderOnATerminal(t *testing.T) {
	s := newSandbox(t)
	path := s.twoAccounts(t)
	// The command runs in this process, so its profile goes below the
	// directories of the sandbox.
	for _, kv := range s.env {
		name, value, _ := strings.Cut(kv, "=")
		switch strings.ToUpper(name) {
		case "HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME", "LOCALAPPDATA", "XDG_CONFIG_HOME", "APPDATA":
			t.Setenv(name, value)
		}
	}
	for _, terminal := range []bool{true, false} {
		before := stdoutIsTerminal
		stdoutIsTerminal = func() bool { return terminal }
		var stdout, stderr bytes.Buffer
		code := dispatch([]string{"backup", "--config", path}, &stdout, &stderr)
		stdoutIsTerminal = before
		if code != exitFailed {
			t.Fatalf("exit status %d\n%s\n%s", code, stdout.String(), stderr.String())
		}
		wantInOrder(t, stdout.String(), homeHeader+"\n", clubHeader+"\n", "Summary:")
		want := homeHeader + "\n" + clubHeader + "\n"
		if terminal {
			want = ""
		}
		if stderr.String() != want {
			t.Errorf("terminal %v: standard error %q, want %q", terminal, stderr.String(), want)
		}
	}
}

// Scenario "Standalone command": no header in the report or on standard
// error, and no summary.
func TestStandaloneWritesNoHeader(t *testing.T) {
	s := newSandbox(t)
	o := runCommand(t, s.env, s.args("--server", "https://vault.example.org", "--bw", fakeBW(t), "--email", accountEmail)...)
	if o.code != exitFailed || !strings.Contains(o.stdout, "Failed:      version:") {
		t.Fatal(o)
	}
	if strings.Contains(o.stdout+o.stderr, "Account 1 of") || strings.Contains(o.stdout, "Summary:") || o.stderr != "" {
		t.Errorf("header or summary of backup-standalone\n%s", o)
	}
}
