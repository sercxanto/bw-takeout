package run_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/printable"
)

// leaks returns every secret value that appears in the two output streams
// of the run.
func (r reported) leaks(f *ct.Fixture) []string {
	output := r.stdout + r.stderr
	var found []string
	for _, s := range append(f.Sensitive(), ct.Marker, stderrSentinel, fakeKey, ct.AttachmentFileName, "AGE-SECRET-KEY") {
		if strings.Contains(output, s) {
			found = append(found, s)
		}
	}
	return found
}

func TestSentinelsInTheVaultAndInBWOutput(t *testing.T) {
	failedVerdict := func(t *testing.T) *ct.Fixture { return ct.VariantByName(t, ct.MissingItem).Build(t) }
	for name, c := range map[string]struct {
		fixture func(t *testing.T) *ct.Fixture
		change  func(s *bwclitest.Scenario)
		signal  string
		// answers is the terminal input of the run.
		answers string
		// email is the expected address of the run.
		email string
	}{
		"verified":       {fixture: func(t *testing.T) *ct.Fixture { return ct.Intact(t) }},
		"failed verdict": {fixture: failedVerdict},
		"failed download": {fixture: func(t *testing.T) *ct.Fixture { return ct.Intact(t) }, change: func(s *bwclitest.Scenario) {
			s.Commands[secondAttachment] = bwclitest.Behavior{Exit: 1, Stdout: ct.Marker + "-stdout-of-bw", Stderr: stderrSentinel}
		}},
		"failed logout": {fixture: func(t *testing.T) *ct.Fixture { return ct.Intact(t) }, change: func(s *bwclitest.Scenario) {
			s.Commands[cmdLogout] = bwclitest.Behavior{Exit: 1, Stdout: ct.Marker + "-stdout-of-bw", Stderr: stderrSentinel}
		}},
		"interrupted": {fixture: func(t *testing.T) *ct.Fixture { return ct.Intact(t) }, change: func(s *bwclitest.Scenario) {
			s.Commands[secondAttachment] = bwclitest.Behavior{Hang: true, Stderr: stderrSentinel}
		}, signal: secondAttachment},
		// An unknown answer and the answer yes, both with a sentinel in
		// the line.
		"login retried": {fixture: func(t *testing.T) *ct.Fixture { return ct.Intact(t) }, change: func(s *bwclitest.Scenario) {
			s.Commands["login"] = bwclitest.Behavior{Stdout: fakeKey, First: []bwclitest.Behavior{refused}}
		}, answers: ct.Marker + "-answer\ny\n"},
		"another account": {fixture: func(t *testing.T) *ct.Fixture { return ct.Intact(t) }, email: "alice@example.test"},
	} {
		t.Run(name, func(t *testing.T) {
			f := c.fixture(t)
			s := scenarioOf(t, f)
			if c.change != nil {
				c.change(&s)
			}
			e := newEnv(t, s)
			e.cfg.Email = c.email
			// The profile path holds a control character, where the file
			// system allows one, so that the search also covers the
			// profile lines of the report.
			if runtime.GOOS != "windows" {
				e.location = filepath.Join(e.root, "pro\x1b[2Jfiles")
				e.store.Location = e.location
			}
			if c.answers != "" {
				e.answers(c.answers)
			}
			if c.signal != "" {
				go func() {
					e.waitForCommand(c.signal)
					e.signals <- os.Interrupt
				}()
			}
			r := e.runReported()
			if c.answers != "" {
				// The question goes to the standard error of the login.
				prompted, err := os.ReadFile(e.deps.Stderr.Name())
				if err != nil {
					t.Fatal(err)
				}
				if e.questions() != 2 || strings.Contains(string(prompted), ct.Marker+"-answer") {
					t.Errorf("standard error of the login:\n%s", prompted)
				}
				r.want(t, "Login:       2 attempts\n")
			}
			if len(f.Sensitive()) < 10 || !strings.Contains(r.stdout, "Logout:") {
				t.Fatalf("precondition: %d sentinels\n%s", len(f.Sensitive()), r.stdout)
			}
			if found := r.leaks(f); len(found) != 0 {
				t.Errorf("output contains %q\nstdout:\n%s\nstderr:\n%s", found, r.stdout, r.stderr)
			}
			if strings.ContainsAny(r.stdout+r.stderr, "\x1b") {
				t.Errorf("control character in the output\n%q", r.stdout)
			}
			r.want(t, "Profile:     "+printable.Clean(r.o.Setup.Profile.Path)+" (new, the server will list a new device)\n")
		})
	}
}

// Scenario "Key path of an unknown export key": an item carries a key that
// this project does not know, once as an identifier and once as a name that
// is no identifier, both names and values sentinels. Neither reaches the
// output, the report holds no warning about them, and the verdict is the
// one of the run without them.
func TestKeyPathOfAnUnknownExportKey(t *testing.T) {
	base := newEnv(t, scenarioOf(t, ct.Intact(t))).runReported()
	identifierKey := ct.Marker + "IdentifierKey"
	otherKey := ct.Marker + " key of a user @ example.invalid"
	f := ct.Intact(t)
	for _, raw := range f.PlaintextItems() {
		item := raw.(map[string]any)
		if item["id"] != ct.ItemNote {
			continue
		}
		item[identifierKey] = ct.Marker + "-value-of-a-new-key"
		item[otherKey] = ct.Marker + "-value-of-a-key-that-is-no-identifier"
	}
	e := newEnv(t, scenarioOf(t, f))
	r := e.runReported()
	if found := r.leaks(f); len(found) != 0 {
		t.Errorf("output contains %q\nstdout:\n%s\nstderr:\n%s", found, r.stdout, r.stderr)
	}
	output := r.stdout + r.stderr
	for _, s := range []string{identifierKey, "key of a user", "export_key_unknown", "field="} {
		if strings.Contains(output, s) {
			t.Errorf("output holds %q:\n%s", s, r.stdout)
		}
	}
	if r.o.Verification == nil || base.o.Verification == nil {
		t.Fatal("precondition: a run without a verification result")
	}
	if got, want := r.o.Verification.Verdict, base.o.Verification.Verdict; got != want {
		t.Errorf("verdict %s, want %s as without the key", got, want)
	}
	if got, want := len(r.o.Verification.Warnings), len(base.o.Verification.Warnings); got != want {
		t.Errorf("%d warnings, want %d as without the key", got, want)
	}
	if r.status != base.status {
		t.Errorf("exit status %d, want %d as without the key", r.status, base.status)
	}
}

func TestControlCharactersInTheAccountAddress(t *testing.T) {
	s := scenarioOf(t, ct.Intact(t))
	s.Commands[cmdStatus] = statusBehavior(fakeLastSync, fakeServer+"/\x1b[2J", "user\x1b]0;title\x07@example.test")
	e := newEnv(t, s)
	r := e.runReported()
	if r.o.Source == nil || !strings.Contains(r.o.Source.AccountEmail, "\x1b") {
		t.Fatalf("precondition: source %+v", r.o.Source)
	}
	if strings.ContainsAny(r.stdout+r.stderr, "\x1b\x07") {
		t.Errorf("control characters in the output\n%q", r.stdout)
	}
	r.want(t, "Account:     user?]0;title?@example.test (", "Synced from: "+fakeServer+"/?[2J\n")
}
