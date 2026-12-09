package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/run"
)

// The tests of this file belong to the change named-accounts.

const accountEmail = "alice@example.org"

// writeConfig writes a configuration file at path.
func writeConfig(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// account is the section [account.home] for the target and the recipients
// file of the sandbox. Literal strings keep the backslashes of Windows.
func (s sandbox) account(server string) string {
	return "[account.home]\n" +
		"email = \"" + accountEmail + "\"\n" +
		"server = \"" + server + "\"\n" +
		"target = '" + s.target + "'\n" +
		"recipients-file = '" + s.recipients + "'\n"
}

// Scenario "Account flag alone": every input comes from the file.
func TestAccountFlagAlone(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, filepath.Join(dir, "backup.toml"), `
[defaults]
server = "https://vault.example.org"
bw = "tools/bw"

[account.home]
email = "`+accountEmail+`"
target = "target"
recipients-file = "recipients.txt"
ca = "ca.pem"
organizations = ["`+flagOrgB+`", "`+flagOrgA+`"]
`)
	cfg, err := backupFlags([]string{"--account", "home", "--config", path})
	if err != nil {
		t.Fatal(err)
	}
	want := &run.Config{
		Server:         "https://vault.example.org",
		Target:         filepath.Join(dir, "target"),
		RecipientsFile: filepath.Join(dir, "recipients.txt"),
		BW:             filepath.Join(dir, "tools", "bw"),
		CAFile:         filepath.Join(dir, "ca.pem"),
		Organizations:  []string{flagOrgB, flagOrgA},
		Email:          accountEmail,
		ConfigFile:     path,
		Account:        "home",
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("config %+v, want %+v", cfg, want)
	}
}

// Scenarios "Valid address" and "Flags without an email address".
func TestEmailFlag(t *testing.T) {
	flags := []string{"--server", "https://vault.example.org", "--target", "t", "--recipients-file", "r"}
	cfg, err := backupFlags(append(flags, "--email", accountEmail))
	if err != nil || cfg.Email != accountEmail {
		t.Fatalf("config %+v, %v", cfg, err)
	}
	cfg, err = backupFlags(flags)
	if err != nil || cfg.Email != "" || cfg.ConfigFile != "" || cfg.Account != "" {
		t.Fatalf("config %+v, %v", cfg, err)
	}
}

// wantUsage checks a usage error of the flags: the message, then the usage
// text.
func wantUsage(t *testing.T, o outcome, message string) {
	t.Helper()
	if o.code != exitUsage || o.stdout != "" || o.stderr != "bw-takeout: "+message+"\n"+backupUsage {
		t.Errorf("want the usage error %q\n%s", message, o)
	}
}

// Scenarios "Address without an at sign" and "Address that reads as an
// option".
func TestInvalidEmailFlag(t *testing.T) {
	s := newSandbox(t)
	bw := fakeBW(t)
	for _, address := range []string{"alice.example.org", "--apikey@example.org", ""} {
		o := runCommand(t, s.env, s.args("--server", "https://vault.example.org", "--bw", bw, "--email", address)...)
		wantUsage(t, o, "--email is not an email address")
	}
	s.wantNoProfile(t)
}

// Scenario "Account flag with a target flag", for every input flag. The
// file is not read: it does not exist.
func TestAccountFlagWithAnInputFlag(t *testing.T) {
	s := newSandbox(t)
	for flag, value := range map[string]string{
		"--server": "https://vault.example.org", "--target": s.target, "--recipients-file": s.recipients,
		"--bw": fakeBW(t), "--ca": s.recipients, "--organization": flagOrgA, "--email": accountEmail,
	} {
		o := runCommand(t, s.env, "backup", "--account", "home", flag, value)
		wantUsage(t, o, flag+" cannot be combined with --account")
	}
	// Review fix 7.2 (C7): a flag with an invalid value is named as well.
	for flag, value := range map[string]string{"--organization": "nope", "--email": "nope", "--server": "http://x"} {
		wantUsage(t, runCommand(t, s.env, "backup", "--account", "home", flag, value), flag+" cannot be combined with --account")
	}
	// An empty value counts as a given flag.
	wantUsage(t, runCommand(t, s.env, "backup", "--account", "home", "--bw", ""), "--bw cannot be combined with --account")
	s.wantNoProfile(t)
}

// Scenario "Configuration flag without an account".
func TestConfigFlagWithoutAccount(t *testing.T) {
	s := newSandbox(t)
	path := writeConfig(t, filepath.Join(s.config, "c.toml"), s.account("https://vault.example.org"))
	o := runCommand(t, s.env, s.args("--server", "https://vault.example.org", "--bw", fakeBW(t), "--config", path)...)
	wantUsage(t, o, "--config needs --account")
	wantUsage(t, runCommand(t, s.env, "backup", "--config", path), "--config needs --account")
	s.wantNoProfile(t)
}

func TestEmptyConfigFlag(t *testing.T) {
	s := newSandbox(t)
	wantUsage(t, runCommand(t, s.env, "backup", "--account", "home", "--config", ""), "--config is empty")
	s.wantNoProfile(t)
}

// wantFileError checks an error of the configuration file: one line that
// starts with the file, without the usage text.
func wantFileError(t *testing.T, o outcome, path string, parts ...string) {
	t.Helper()
	if o.code != exitUsage || o.stdout != "" || !strings.HasPrefix(o.stderr, "bw-takeout: "+path+": ") ||
		strings.Count(o.stderr, "\n") != 1 {
		t.Errorf("want one line about %s\n%s", path, o)
	}
	for _, part := range parts {
		if !strings.Contains(o.stderr, part) {
			t.Errorf("message lacks %q: %s", part, o.stderr)
		}
	}
}

// Scenario "No file at the default location".
func TestNoFileAtTheDefaultLocation(t *testing.T) {
	s := newSandbox(t)
	o := runCommand(t, s.env, "backup", "--account", "home")
	wantFileError(t, o, s.defaultConfig(), "does not exist")
	s.wantNoProfile(t)
}

// The errors of the file end the command before any bw process: the file
// names the fake bw, and no profile appears.
func TestErrorsOfTheFile(t *testing.T) {
	s := newSandbox(t)
	valid := s.account("https://vault.example.org") + "bw = '" + fakeBW(t) + "'\n"
	for _, c := range []struct {
		name    string
		content string
		account string
		parts   []string
	}{
		{"unknown key", valid + "tagret = \"x\"\n", "home", []string{"account.home.tagret"}},
		{"duplicate section", valid + "[account.home]\n", "home", []string{"account.home"}},
		{"unknown account", valid, "work", []string{`"work"`}},
		{"invalid account name", valid, "a.b", []string{"account name", "--account"}},
		{"server not HTTPS", strings.Replace(valid, "https://", "http://", 1), "home", []string{"account.home.server"}},
		{"organization twice", valid + "organizations = [\"" + flagOrgA + "\", \"" + flagOrgA + "\"]\n", "home", []string{"account.home.organizations"}},
		{"target in the defaults", valid + "[defaults]\ntarget = \"x\"\n", "home", []string{"defaults.target"}},
		{"unsupported prefix", valid + "ca = \"~bob/ca\"\n", "home", []string{"account.home.ca"}},
		{"error in another account", valid + "[account.club]\ntagret = 1\n", "home", []string{"account.club.tagret"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			path := writeConfig(t, s.defaultConfig(), c.content)
			o := runCommand(t, s.env, "backup", "--account", c.account)
			wantFileError(t, o, path, c.parts...)
			s.wantNoProfile(t)
		})
	}
}

// Scenarios "Default location on Linux" and "File given by flag", with the
// setup lines of the file. The fake bw has no scenario in the new profile,
// so the run ends at the version query, after the setup lines.
func TestAccountFromTheFile(t *testing.T) {
	bw := fakeBW(t)
	for _, byFlag := range []bool{false, true} {
		s := newSandbox(t)
		content := s.account("https://vault.example.org") + "bw = '" + bw + "'\norganizations = [\"" + flagOrgA + "\"]\n"
		args := []string{"backup", "--account", "home"}
		var path string
		if byFlag {
			// The file at the default location must not be read.
			writeConfig(t, s.defaultConfig(), "not TOML")
			path = writeConfig(t, filepath.Join(s.config, "other", "backup.toml"), content)
			args = append(args, "--config", path)
		} else {
			path = writeConfig(t, s.defaultConfig(), content)
		}
		o := runCommand(t, s.env, args...)
		if o.code != exitFailed {
			t.Fatal(o)
		}
		for _, line := range []string{
			"Config:      " + path + "\nAccount:     home\nbw:          " + bw + "\n",
			"Server:      https://vault.example.org\n",
			"Target:      " + s.target + "\n",
			"Recipients:  1 from " + s.recipients + "\n",
			"Organizations: " + flagOrgA + "\n",
			"Failed:      version:",
		} {
			if !strings.Contains(o.stdout, line) {
				t.Errorf("report lacks %q\n%s", line, o)
			}
		}
	}
}

// A target that the file names but that does not exist is a failed check,
// not a usage error (design D9).
func TestMissingTargetOfTheFile(t *testing.T) {
	s := newSandbox(t)
	writeConfig(t, s.defaultConfig(), strings.Replace(s.account("https://vault.example.org"), s.target, filepath.Join(s.target, "missing"), 1))
	o := runCommand(t, s.env, "backup", "--account", "home")
	if o.code != exitFailed || !strings.Contains(o.stdout, "Failed:      checks: target is not an existing directory") || o.stderr != "" {
		t.Fatal(o)
	}
	s.wantNoProfile(t)
}

// Scenario "File present, flags given": without --account no file is read,
// so neither a broken one nor one with defaults changes the run.
func TestFlagsDoNotReadTheFile(t *testing.T) {
	for _, content := range []string{"not TOML", "[defaults]\nca = \"missing.pem\"\nbw = \"missing-bw\"\n"} {
		s := newSandbox(t)
		writeConfig(t, s.defaultConfig(), content)
		o := runCommand(t, s.env, s.args("--server", "https://vault.example.org")...)
		// The search path holds no bw, so the checks of the flags end it.
		if o.code != exitFailed || !strings.Contains(o.stdout, "Failed:      checks: bw executable not found") || o.stderr != "" {
			t.Fatal(o)
		}
		s.wantNoProfile(t)
	}
}

// Review fix 7.1 (S4, C4): without a home directory, xdg: is a usage error
// like ~, never a path below /.
func TestUserDirectoryWithoutAHome(t *testing.T) {
	s := newSandbox(t)
	content := strings.Replace(s.account("https://vault.example.org"), "'"+s.target+"'", "\"xdg:documents/bw\"", 1)
	path := writeConfig(t, filepath.Join(s.config, "backup.toml"), content)
	var env []string
	for _, kv := range s.env {
		name, _, _ := strings.Cut(kv, "=")
		if u := strings.ToUpper(name); u != "HOME" && u != "USERPROFILE" {
			env = append(env, kv)
		}
	}
	o := runCommand(t, env, "backup", "--account", "home", "--config", path)
	wantFileError(t, o, path, "account.home.target", "cannot be determined")
	s.wantNoProfile(t)
}

// Review fix 7.14: one run backs up one account, so a second --account is
// not allowed to replace the first one unnoticed.
func TestRepeatedAccountFlag(t *testing.T) {
	s := newSandbox(t)
	writeConfig(t, s.defaultConfig(), s.account("https://vault.example.org"))
	for _, args := range [][]string{
		{"--account", "home", "--account", "club"},
		{"--account", "home", "--account", "home"},
		{"--account", "", "--account", "home"},
	} {
		wantUsage(t, runCommand(t, s.env, append([]string{"backup"}, args...)...), "--account may be given only once")
	}
	s.wantNoProfile(t)
}
