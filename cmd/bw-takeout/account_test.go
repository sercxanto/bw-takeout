package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/run"
)

// The tests of this file belong to the changes named-accounts and
// multiple-accounts.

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
	return s.namedAccount("home", server)
}

// namedAccount is the section of the account name for the target and the
// recipients file of the sandbox.
func (s sandbox) namedAccount(name, server string) string {
	return "[account." + name + "]\n" +
		"email = \"" + accountEmail + "\"\n" +
		"server = \"" + server + "\"\n" +
		"target = '" + s.target + "'\n" +
		"recipients-file = '" + s.recipients + "'\n"
}

// Scenario "Chosen account" (formerly "Account flag alone"): every input
// comes from the file.
func TestAccountNamedAsArgument(t *testing.T) {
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

[account.club]
email = "`+accountEmail+`"
target = "club"
recipients-file = "recipients.txt"
`)
	cfgs, err := backupArgs([]string{"--config", path, "home"})
	if err != nil {
		t.Fatal(err)
	}
	want := []run.Config{{
		Server:         "https://vault.example.org",
		Target:         filepath.Join(dir, "target"),
		RecipientsFile: filepath.Join(dir, "recipients.txt"),
		BW:             filepath.Join(dir, "tools", "bw"),
		CAFile:         filepath.Join(dir, "ca.pem"),
		Organizations:  []string{flagOrgB, flagOrgA},
		Email:          accountEmail,
		ConfigFile:     path,
		Account:        "home",
	}}
	if !reflect.DeepEqual(cfgs, want) {
		t.Errorf("config %+v, want %+v", cfgs, want)
	}
}

// accountsOf returns the account names of the inputs.
func accountsOf(cfgs []run.Config) []string {
	var names []string
	for _, c := range cfgs {
		names = append(names, c.Account)
	}
	return names
}

// Scenarios "Two names", "Two accounts, no name" and "Order of the file,
// not of the alphabet".
func TestOrderOfTheAccounts(t *testing.T) {
	s := newSandbox(t)
	path := writeConfig(t, filepath.Join(s.config, "c.toml"),
		s.namedAccount("work", "https://vault.example.org")+s.namedAccount("home", "https://vault.example.org")+
			s.namedAccount("club", "https://vault.example.org"))
	for _, c := range []struct {
		args []string
		want []string
	}{
		{nil, []string{"work", "home", "club"}},
		{[]string{"club", "home"}, []string{"club", "home"}},
		{[]string{"home"}, []string{"home"}},
	} {
		cfgs, err := backupArgs(append([]string{"--config", path}, c.args...))
		if err != nil {
			t.Fatal(err)
		}
		if got := accountsOf(cfgs); !reflect.DeepEqual(got, c.want) {
			t.Errorf("arguments %v: accounts %v, want %v", c.args, got, c.want)
		}
	}
}

// Scenarios "Valid address" and "Flags without an email address".
func TestEmailFlag(t *testing.T) {
	flags := []string{"--server", "https://vault.example.org", "--target", "t", "--recipients-file", "r"}
	cfg, err := standaloneFlags(append(flags, "--email", accountEmail))
	if err != nil || cfg.Email != accountEmail {
		t.Fatalf("config %+v, %v", cfg, err)
	}
	cfg, err = standaloneFlags(flags)
	if err != nil || cfg.Email != "" || cfg.ConfigFile != "" || cfg.Account != "" {
		t.Fatalf("config %+v, %v", cfg, err)
	}
}

// wantUsage checks a usage error of backup-standalone: the message, then
// the usage text.
func wantUsage(t *testing.T, o outcome, message string) {
	t.Helper()
	wantUsageOf(t, o, message, standaloneUsage)
}

// wantBackupUsage checks a usage error of backup.
func wantBackupUsage(t *testing.T, o outcome, message string) {
	t.Helper()
	wantUsageOf(t, o, message, backupUsage)
}

func wantUsageOf(t *testing.T, o outcome, message, text string) {
	t.Helper()
	if o.code != exitUsage || o.stdout != "" || o.stderr != "bw-takeout: "+message+"\n"+text {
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

// Scenario "Input flag given to the backup command" (formerly "Account
// flag with a target flag"), for every input flag. The file is not read:
// it does not exist.
func TestInputFlagGivenToBackup(t *testing.T) {
	s := newSandbox(t)
	message := func(flag string) string {
		return flag + " belongs to backup-standalone; backup takes its inputs from the configuration file"
	}
	for flag, value := range map[string]string{
		"--server": "https://vault.example.org", "--target": s.target, "--recipients-file": s.recipients,
		"--bw": fakeBW(t), "--ca": s.recipients, "--organization": flagOrgA, "--email": accountEmail,
	} {
		wantBackupUsage(t, runCommand(t, s.env, "backup", flag, value), message(flag))
		wantBackupUsage(t, runCommand(t, s.env, "backup", flag, value, "home"), message(flag))
	}
	// Review fix 7.2 of named-accounts (C7): a flag with an invalid value
	// is named as well.
	for flag, value := range map[string]string{"--organization": "nope", "--email": "nope", "--server": "http://x"} {
		wantBackupUsage(t, runCommand(t, s.env, "backup", flag, value), message(flag))
	}
	// An empty value counts as a given flag.
	wantBackupUsage(t, runCommand(t, s.env, "backup", "--bw", ""), message("--bw"))
	s.wantNoProfile(t)
}

// Scenario "Former account flag" (formerly "Account flag twice"): the
// message shows the names as arguments, also of a repeated flag, and wins
// over an input flag.
func TestFormerAccountFlag(t *testing.T) {
	s := newSandbox(t)
	writeConfig(t, s.defaultConfig(), s.account("https://vault.example.org"))
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--account", "home"}, "bw-takeout backup home"},
		{[]string{"--account", "home", "--account", "club"}, "bw-takeout backup home club"},
		{[]string{"--account", "home", "--account", "home"}, "bw-takeout backup home"},
		{[]string{"--account", "", "--account", "home"}, "bw-takeout backup <name> home"},
		{[]string{"--account", "a.b\x1b[31m"}, "bw-takeout backup <name>"},
		{[]string{"--account", "home", "--server", "https://vault.example.org"}, "bw-takeout backup home"},
		{[]string{"--account", "home", "--config", s.defaultConfig()}, "bw-takeout backup home"},
		// Review fix 8.5: names given as arguments are shown as well, and
		// a name that starts with "-" needs "--".
		{[]string{"--account", "home", "club"}, "bw-takeout backup home club"},
		{[]string{"--account", "-x"}, "bw-takeout backup -- -x"},
		{[]string{"--account", "home", "--", "-x"}, "bw-takeout backup -- home -x"},
		// Review of 10 December 2026, C1: a flag after a name is no name.
		{[]string{"--account", "home", "club", "--config", s.defaultConfig()}, "bw-takeout backup home club"},
	} {
		wantBackupUsage(t, runCommand(t, s.env, append([]string{"backup"}, c.args...)...), "account names are arguments now: "+c.want)
	}
	s.wantNoProfile(t)
}

// Scenario "Configuration flag given to the standalone command" (formerly
// "Configuration flag without an account").
func TestConfigFlagGivenToStandalone(t *testing.T) {
	s := newSandbox(t)
	path := writeConfig(t, filepath.Join(s.config, "c.toml"), s.account("https://vault.example.org"))
	const message = "--config belongs to backup; backup-standalone reads no configuration file"
	wantUsage(t, runCommand(t, s.env, s.args("--server", "https://vault.example.org", "--bw", fakeBW(t), "--config", path)...), message)
	wantUsage(t, runCommand(t, s.env, "backup-standalone", "--config", path), message)
	s.wantNoProfile(t)
}

// Scenario "Account name given to the standalone command".
func TestAccountNameGivenToStandalone(t *testing.T) {
	s := newSandbox(t)
	writeConfig(t, s.defaultConfig(), s.account("https://vault.example.org"))
	const message = "backup-standalone takes no account name; to back up accounts of the configuration file, use bw-takeout backup <account>"
	o := runCommand(t, s.env, s.args("--server", "https://vault.example.org", "--bw", fakeBW(t), "home")...)
	wantUsage(t, o, message)
	s.wantNoProfile(t)
}

func TestEmptyConfigFlag(t *testing.T) {
	s := newSandbox(t)
	wantBackupUsage(t, runCommand(t, s.env, "backup", "--config", ""), "--config is empty")
	wantBackupUsage(t, runCommand(t, s.env, "backup", "--config", "", "home"), "--config is empty")
	s.wantNoProfile(t)
}

// Scenario "Name given twice".
func TestNameGivenTwice(t *testing.T) {
	s := newSandbox(t)
	writeConfig(t, s.defaultConfig(), s.account("https://vault.example.org")+"bw = '"+fakeBW(t)+"'\n")
	wantBackupUsage(t, runCommand(t, s.env, "backup", "home", "home"), "account home is named twice")
	wantBackupUsage(t, runCommand(t, s.env, "backup", "home", "club", "home"), "account home is named twice")
	s.wantNoProfile(t)
}

// Scenario "Flag after a name".
func TestFlagAfterAName(t *testing.T) {
	s := newSandbox(t)
	path := writeConfig(t, s.defaultConfig(), s.account("https://vault.example.org")+"bw = '"+fakeBW(t)+"'\n")
	for _, args := range [][]string{
		{"home", "--config", path},
		{"home", "-config", path},
		{"home", "--server", "https://vault.example.org"},
		{"home", "-"},
	} {
		wantBackupUsage(t, runCommand(t, s.env, append([]string{"backup"}, args...)...), "flags come before the account names")
	}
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

// Scenario "No file at the default location", with and without a name.
func TestNoFileAtTheDefaultLocation(t *testing.T) {
	s := newSandbox(t)
	for _, args := range [][]string{{"backup", "home"}, {"backup"}} {
		o := runCommand(t, s.env, args...)
		wantFileError(t, o, s.defaultConfig(), "does not exist", "bw-takeout backup-standalone")
	}
	s.wantNoProfile(t)
}

// The errors of the file end the command before any bw process: the file
// names the fake bw, and no profile appears.
func TestErrorsOfTheFile(t *testing.T) {
	s := newSandbox(t)
	valid := s.account("https://vault.example.org") + "bw = '" + fakeBW(t) + "'\n"
	for _, c := range []struct {
		name     string
		content  string
		accounts []string
		parts    []string
	}{
		{"unknown key", valid + "tagret = \"x\"\n", []string{"home"}, []string{"account.home.tagret"}},
		{"duplicate section", valid + "[account.home]\n", []string{"home"}, []string{"account.home"}},
		{"unknown account", valid, []string{"work"}, []string{`"work"`}},
		// Scenario "Unknown account": no bw process, also not for home.
		{"unknown account after a known one", valid, []string{"home", "work"}, []string{`"work"`}},
		{"invalid account name", valid, []string{"a.b"}, []string{"account name argument"}},
		{"server not HTTPS", strings.Replace(valid, "https://", "http://", 1), []string{"home"}, []string{"account.home.server"}},
		{"organization twice", valid + "organizations = [\"" + flagOrgA + "\", \"" + flagOrgA + "\"]\n", []string{"home"}, []string{"account.home.organizations"}},
		{"target in the defaults", valid + "[defaults]\ntarget = \"x\"\n", []string{"home"}, []string{"defaults.target"}},
		{"unsupported prefix", valid + "ca = \"~bob/ca\"\n", []string{"home"}, []string{"account.home.ca"}},
		{"error in another account", valid + "[account.club]\ntagret = 1\n", []string{"home"}, []string{"account.club.tagret"}},
		{"error in an account without names", valid + "[account.club]\ntagret = 1\n", nil, []string{"account.club.tagret"}},
		// Scenario "File without accounts".
		{"file without accounts", "[defaults]\nbw = '" + fakeBW(t) + "'\n", nil, []string{"no section [account.<name>]"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			path := writeConfig(t, s.defaultConfig(), c.content)
			o := runCommand(t, s.env, append([]string{"backup"}, c.accounts...)...)
			wantFileError(t, o, path, c.parts...)
			s.wantNoProfile(t)
		})
	}
}

// Scenarios "Default location on Linux" and "File given by flag", with the
// header and the setup lines of the file. The fake bw has no scenario in
// the new profile, so the run ends at the version query, after the setup
// lines.
func TestAccountFromTheFile(t *testing.T) {
	bw := fakeBW(t)
	for _, byFlag := range []bool{false, true} {
		s := newSandbox(t)
		content := s.account("https://vault.example.org") + "bw = '" + bw + "'\norganizations = [\"" + flagOrgA + "\"]\n"
		args := []string{"backup"}
		var path string
		if byFlag {
			// The file at the default location must not be read.
			writeConfig(t, s.defaultConfig(), "not TOML")
			path = writeConfig(t, filepath.Join(s.config, "other", "backup.toml"), content)
			args = append(args, "--config", path)
		} else {
			path = writeConfig(t, s.defaultConfig(), content)
		}
		o := runCommand(t, s.env, append(args, "home")...)
		if o.code != exitFailed {
			t.Fatal(o)
		}
		const header = "Account 1 of 1: home, " + accountEmail + " on https://vault.example.org\n"
		for _, line := range []string{
			header + "Config:      " + path + "\nAccount:     home\nVersion:     ",
			versionLines(t, o.stdout) + "bw:          " + bw + "\n",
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
		// Standard output is no terminal here.
		if o.stderr != header {
			t.Errorf("standard error %q, want the header", o.stderr)
		}
		if strings.Contains(o.stdout, "Summary:") {
			t.Errorf("a call over one account shows a summary\n%s", o)
		}
	}
}

// A target that the file names but that does not exist is a failed check,
// not a usage error (design D9 of named-accounts). The account is
// skipped.
func TestMissingTargetOfTheFile(t *testing.T) {
	s := newSandbox(t)
	writeConfig(t, s.defaultConfig(), strings.Replace(s.account("https://vault.example.org"), s.target, filepath.Join(s.target, "missing"), 1))
	o := runCommand(t, s.env, "backup", "home")
	if o.code != exitFailed || !strings.Contains(o.stdout, "Failed:      checks: target is not an existing directory") || o.stderr != "" {
		t.Fatal(o)
	}
	s.wantNoProfile(t)
}

// Scenario "File present, flags given": backup-standalone reads no file,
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

// Review fix 7.1 of named-accounts (S4, C4): without a home directory, xdg:
// is a usage error like ~, never a path below /.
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
	o := runCommand(t, env, "backup", "--config", path, "home")
	wantFileError(t, o, path, "account.home.target", "cannot be determined")
	s.wantNoProfile(t)
}

// Review fix 8.1 (C2): a valid account name that starts with "-" can be
// named after "--", and a flag-like argument before it still cannot.
func TestNameAfterTheTerminator(t *testing.T) {
	s := newSandbox(t)
	path := writeConfig(t, s.defaultConfig(), s.namedAccount("-x", "https://vault.example.org")+"bw = '"+fakeBW(t)+"'\n"+
		s.namedAccount("home", "https://vault.example.org")+"bw = '"+fakeBW(t)+"'\n")
	cfgs, err := backupArgs([]string{"--config", path, "--", "-x", "home"})
	if err != nil {
		t.Fatal(err)
	}
	if got := accountsOf(cfgs); !reflect.DeepEqual(got, []string{"-x", "home"}) {
		t.Errorf("accounts %v", got)
	}
	o := runCommand(t, s.env, "backup", "--", "-x")
	if o.code != exitFailed || !strings.Contains(o.stdout, "Account 1 of 1: -x, ") {
		t.Errorf("the account -x was not backed up\n%s", o)
	}
	wantBackupUsage(t, runCommand(t, s.env, "backup", "home", "--", "-x"), "flags come before the account names")
}

// Review fix 8.2 (C3): an invalid name given twice is not repeated in the
// message, as an invalid name given once is not.
func TestRepeatedInvalidNameIsNotRepeated(t *testing.T) {
	s := newSandbox(t)
	writeConfig(t, s.defaultConfig(), s.account("https://vault.example.org"))
	o := runCommand(t, s.env, "backup", "SENTINEL x", "SENTINEL x")
	if o.code != exitUsage || strings.Contains(o.stderr, "SENTINEL") || !strings.Contains(o.stderr, "account name argument") {
		t.Errorf("want the error of an invalid name without its value\n%s", o)
	}
	s.wantNoProfile(t)
}
