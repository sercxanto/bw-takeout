package report_test

import (
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/collect"
	"github.com/sercxanto/bw-takeout/internal/report"
	"github.com/sercxanto/bw-takeout/internal/run"
)

// Scenario "Run with a configuration file" of the spec backup-run: the file
// and the account come before bw, and the recipients file is named with its
// resolved path.
func TestReportOfARunWithAConfigurationFile(t *testing.T) {
	o := exampleOutcome()
	o.Setup.ConfigFile = "/home/alice/.config/bw-takeout/config.toml"
	o.Setup.Account = "home"
	o.Setup.RecipientsFile = "/home/alice/.config/bw-takeout/recipients.txt"
	stdout, _ := render(o)
	want := `Config:      /home/alice/.config/bw-takeout/config.toml
Account:     home
Version:     v0.1.0-rc.1
Note:        ` + report.PreReleaseNote + `
bw:          /usr/local/bin/bw
bw version:  2026.10.1, sha256 ` + exampleHash + `
Server:      https://vault.example.org
Target:      /mnt/backup
Recipients:  2 from /home/alice/.config/bw-takeout/recipients.txt
`
	if !strings.HasPrefix(stdout, want) {
		t.Errorf("report starts differently\n--- got\n%s\n--- want\n%s", stdout, want)
	}
}

// Scenario "Run with flags only": no file, no account and no recipients
// file in the setup lines.
func TestReportOfARunFromFlags(t *testing.T) {
	o := exampleOutcome()
	o.Setup.RecipientsFile = "/home/alice/recipients.txt"
	stdout, _ := render(o)
	setup, _, ok := strings.Cut(stdout, "Sync:")
	if !ok {
		t.Fatalf("no sync line\n%s", stdout)
	}
	for _, part := range []string{"Config:", "Account:", "recipients.txt"} {
		if strings.Contains(setup, part) {
			t.Errorf("setup lines hold %q\n%s", part, setup)
		}
	}
	if !strings.Contains(setup, "Recipients:  2\n") {
		t.Errorf("recipients line changed\n%s", setup)
	}
}

// Scenarios "Another account logged in" and "Status without an address".
func TestAccountFailureLines(t *testing.T) {
	for _, c := range []struct {
		name     string
		reported string
		want     string
	}{
		{"another account", "bob@example.org", "Failed:      snapshot: account: status reports bob@example.org, expected alice@example.org\n"},
		{"no address", "", "Failed:      snapshot: account: status reports no address, expected alice@example.org\n"},
		{"control characters", "b\x1b[2J@example.org", "Failed:      snapshot: account: status reports b?[2J@example.org, expected alice@example.org\n"},
	} {
		o := exampleOutcome()
		o.Source, o.Downloads, o.Verification, o.Published = nil, nil, nil, nil
		o.Failure = &run.Failure{Phase: run.PhaseSnapshot, Err: &collect.AccountError{Expected: "alice@example.org", Reported: c.reported}}
		stdout, _ := render(o)
		if !strings.Contains(stdout, c.want) {
			t.Errorf("%s: report lacks %q\n%s", c.name, c.want, stdout)
		}
		if !strings.Contains(stdout, "Generation:  none published\n") {
			t.Errorf("%s: no generation line\n%s", c.name, stdout)
		}
	}
}

// A failed check of a run with a configuration file names the file, the
// account and the path. A run from flags keeps its two lines.
func TestFailedCheckLines(t *testing.T) {
	failed := func(configFile, path string) string {
		o := &run.Outcome{Failure: &run.Failure{Phase: run.PhaseChecks, Err: &run.CheckError{Input: run.CheckBW, Path: path, Err: run.ErrBWNotFound}}}
		if configFile != "" {
			o.Setup.ConfigFile, o.Setup.Account = configFile, "home"
		}
		stdout, _ := render(o)
		return stdout
	}
	const ending = "Generation:  none published\nFailed:      checks: bw executable not found or not a regular file\n"
	for _, c := range []struct{ name, got, want string }{
		{"from flags", failed("", "/opt/bw"), ending},
		{"from a file", failed("/c.toml", "/opt/bw"), "Config:      /c.toml\nAccount:     home\nbw:          /opt/bw\n" + ending},
		{"bw not on the search path", failed("/c.toml", ""), "Config:      /c.toml\nAccount:     home\n" + ending},
		{"control characters", failed("/c.toml", "/opt/\x1b[2Jbw"), "Config:      /c.toml\nAccount:     home\nbw:          /opt/?[2Jbw\n" + ending},
	} {
		if c.got != c.want {
			t.Errorf("%s:\n--- got\n%s--- want\n%s", c.name, c.got, c.want)
		}
	}
}

// The certificate authority line, only for a run from a configuration file:
// the certificate authority file decides which server bw trusts.
func TestCertificateAuthorityLine(t *testing.T) {
	o := exampleOutcome()
	o.Setup.CAFile = "/home/alice/ca.pem"
	if stdout, _ := render(o); strings.Contains(stdout, "CA:") {
		t.Errorf("a run from flags names the authority\n%s", stdout)
	}
	o.Setup.ConfigFile, o.Setup.Account = "/c.toml", "home"
	stdout, _ := render(o)
	if !strings.Contains(stdout, "Server:      https://vault.example.org\nCA:          /home/alice/ca.pem\nTarget:") {
		t.Errorf("no authority line\n%s", stdout)
	}
}
