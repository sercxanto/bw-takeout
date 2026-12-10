package run_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/collect"
	"github.com/sercxanto/bw-takeout/internal/crashdump"
	"github.com/sercxanto/bw-takeout/internal/run"
	"github.com/sercxanto/bw-takeout/internal/version"
)

// The tests of this file belong to the change named-accounts.

// A status with another address ends the run before any document, without a
// generation and without the question of a refused login, and teardown logs
// out (design D7).
func TestAnotherAccountEndsTheRun(t *testing.T) {
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	e.cfg.Email = "alice@example.test"
	e.cfg.Organizations = []string{"0c000000-0000-4000-8000-00000000000a"}
	e.answers("y\n")
	r := e.runReported()

	if f := r.o.Failure; f == nil || f.Phase != run.PhaseSnapshot || !errors.Is(f.Err, collect.ErrAccount) {
		t.Fatalf("failure %v\n%s", r.o.Failure, r.stdout)
	}
	if r.o.Published != nil || len(e.targetEntries()) != 0 || r.status != 1 {
		t.Errorf("published %v, target %v, status %d", r.o.Published, e.targetEntries(), r.status)
	}
	if n := e.questions(); n != 0 || r.o.LoginAttempts != 1 {
		t.Errorf("%d questions, %d attempts", n, r.o.LoginAttempts)
	}
	want := []string{cmdVersion, cmdServer, "login alice@example.test --raw", cmdSync, cmdStatus, cmdLogout}
	if got := e.commands(); !slices.Equal(got, want) {
		t.Errorf("commands %q, want %q", got, want)
	}
	r.want(t, "Failed:      snapshot: account: status reports "+fakeEmail+", expected alice@example.test\n", "Logout:      ok")
	e.wantProfileKept()
}

// The address in another case is the same account.
func TestAccountInAnotherCase(t *testing.T) {
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	e.cfg.Email = strings.ToUpper(fakeEmail)
	r := e.runReported()
	if r.status != 0 || r.o.Published == nil {
		t.Fatalf("status %d\n%s", r.status, r.stdout)
	}
}

// The setup of a run from a configuration file names the file, the account
// and the recipients file.
func TestSetupNamesTheConfigurationFile(t *testing.T) {
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	e.cfg.Email, e.cfg.Account, e.cfg.ConfigFile = fakeEmail, "home", "/etc/example/config.toml"
	defer version.Replace(&debug.BuildInfo{Main: debug.Module{Version: "v0.1.0"}})()
	r := e.runReported()
	if r.status != 0 {
		t.Fatalf("status %d\n%s", r.status, r.stdout)
	}
	r.want(t, "Config:      /etc/example/config.toml\nAccount:     home\nVersion:     v0.1.0\nbw:          ",
		"Recipients:  1 from "+e.recipients+"\n")
}

// named copies the fake bw to a file of this name and makes it the bw of
// the run.
func (e *env) named(name string) string {
	e.t.Helper()
	data, err := os.ReadFile(fakePath)
	if err != nil {
		e.t.Fatal(err)
	}
	path := filepath.Join(e.t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o700); err != nil {
		e.t.Fatal(err)
	}
	e.cfg.BW = path
	return path
}

// Review fix 7.11 (S1): on Windows a bw that is not an .exe file is run by
// the command shell, which would take these characters of the address for
// its own. The run ends before the first bw process.
func TestAddressThatTheWindowsShellWouldRead(t *testing.T) {
	t.Cleanup(run.SetSystem("windows"))
	var addresses []string
	for _, c := range `&|<>^"%` {
		addresses = append(addresses, "a"+string(c)+"b@example.test")
	}
	for _, name := range []string{"bw.cmd", "BW.BAT", "bw"} {
		for _, address := range addresses {
			e := newEnv(t, scenarioOf(t, ct.Intact(t)))
			path := e.named(name)
			e.cfg.Email = address
			o := e.run()
			wantCheckFailure(t, e, o, run.ErrEmailForShell)
			var ce *run.CheckError
			if !errors.As(o.Failure.Err, &ce) || ce.Input != run.CheckBW || ce.Path != path {
				t.Errorf("%s, %q: failure %#v", name, address, o.Failure.Err)
			}
		}
	}
}

// Without such a character, with an .exe file, or on another system, the
// address is passed to bw.
func TestAddressThatBWReceives(t *testing.T) {
	for _, c := range []struct{ system, name, address string }{
		{"windows", "bw.cmd", fakeEmail},
		{"windows", "bw.exe", "a&b@example.test"},
		{"linux", "bw.cmd", "a&b@example.test"},
	} {
		t.Run(c.system+" "+c.name, func(t *testing.T) {
			t.Cleanup(run.SetSystem(c.system))
			e := newEnv(t, scenarioOf(t, ct.Intact(t)))
			e.named(c.name)
			e.cfg.Email = c.address
			o := e.run()
			if want := "login " + c.address + " --raw"; !slices.Contains(e.commands(), want) {
				t.Errorf("no %q: %q, failure %v", want, e.commands(), o.Failure)
			}
		})
	}
}

// Review fix 7.12 (C8): a failed check of a run from a configuration file
// names the file, the account and the path the check was about.
func TestFailedCheckNamesThePath(t *testing.T) {
	for _, c := range []struct {
		name   string
		broken func(e *env) string
		label  string
	}{
		{"target", func(e *env) string { e.cfg.Target = filepath.Join(e.root, "missing"); return e.cfg.Target }, "Target:      "},
		{"recipients", func(e *env) string {
			e.cfg.RecipientsFile = filepath.Join(e.root, "missing.txt")
			return e.cfg.RecipientsFile
		}, "Recipients:  from "},
		{"recipients content", func(e *env) string {
			if err := os.WriteFile(e.recipients, nil, 0o600); err != nil {
				e.t.Fatal(err)
			}
			return e.recipients
		}, "Recipients:  from "},
		{"bw", func(e *env) string { e.cfg.BW = filepath.Join(e.root, "no-bw"); return e.cfg.BW }, "bw:          "},
		{"ca", func(e *env) string { e.cfg.CAFile = filepath.Join(e.root, "no-ca.pem"); return e.cfg.CAFile }, "CA:          "},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t, scenarioOf(t, ct.Intact(t)))
			e.cfg.Account, e.cfg.ConfigFile = "home", "/etc/example/config.toml"
			path := c.broken(e)
			r := e.runReported()
			r.want(t, "Config:      /etc/example/config.toml\nAccount:     home\n"+c.label+path+"\nGeneration:  none published\nFailed:      checks: ")
		})
	}
}

// Review fix 7.13 (S2): a run from a configuration file names the
// certificate authority file it sets.
func TestSetupNamesTheCertificateAuthority(t *testing.T) {
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	ca := filepath.Join(e.root, "ca.pem")
	if err := os.WriteFile(ca, []byte("synthetic"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.cfg.Email, e.cfg.Account, e.cfg.ConfigFile, e.cfg.CAFile = fakeEmail, "home", "/etc/example/config.toml", ca
	r := e.runReported()
	r.want(t, "\nCA:          "+ca+"\nTarget:      ")
}

// Review fix 8.2 (second round, C2 and S2): also the first check names the
// configuration file and the account.
func TestFailedCrashDumpLimitNamesTheAccount(t *testing.T) {
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	e.cfg.Account, e.cfg.ConfigFile = "home", "/etc/example/config.toml"
	e.deps.LimitCrashDumps = func() (crashdump.Protection, error) {
		return crashdump.Protection{}, errors.New("limit failed")
	}
	r := e.runReported()
	r.want(t, "Config:      /etc/example/config.toml\nAccount:     home\nGeneration:  none published\nFailed:      checks: limit failed\n")
}

// Review fix 8.4 (second round, S1): the server address is an argument of
// bw as well, with and without an email address.
func TestServerAddressThatTheWindowsShellWouldRead(t *testing.T) {
	t.Cleanup(run.SetSystem("windows"))
	for _, c := range `&|<>^"%` {
		for _, name := range []string{"bw.cmd", "bw.bat", "bw"} {
			e := newEnv(t, scenarioOf(t, ct.Intact(t)))
			path := e.named(name)
			e.cfg.Server = "https://vault.example.test/" + string(c) + "calc"
			o := e.run()
			wantCheckFailure(t, e, o, run.ErrServerForShell)
			var ce *run.CheckError
			if !errors.As(o.Failure.Err, &ce) || ce.Input != run.CheckBW || ce.Path != path {
				t.Errorf("%s, %q: failure %#v", name, c, o.Failure.Err)
			}
		}
	}
}

func TestServerAddressThatBWReceives(t *testing.T) {
	for _, c := range []struct{ system, name string }{{"windows", "bw.exe"}, {"linux", "bw.cmd"}} {
		t.Run(c.system+" "+c.name, func(t *testing.T) {
			t.Cleanup(run.SetSystem(c.system))
			e := newEnv(t, scenarioOf(t, ct.Intact(t)))
			e.named(c.name)
			e.cfg.Server = "https://vault.example.test/a&b"
			o := e.run()
			if want := "config server " + e.cfg.Server; !slices.Contains(e.commands(), want) {
				t.Errorf("no %q: %q, failure %v", want, e.commands(), o.Failure)
			}
		})
	}
}
