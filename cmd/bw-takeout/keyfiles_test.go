package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sercxanto/bw-takeout/internal/archive/archivetest"
	"github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/publish"
	"github.com/sercxanto/bw-takeout/internal/verify"
)

// The tests of this file belong to the specs backup-run and
// offline-verification.

// holdsPartOf reports whether text holds a piece of 16 characters of value.
func holdsPartOf(text, value string) bool {
	for i := 0; i+16 <= len(value); i += 16 {
		if strings.Contains(text, value[i:i+16]) {
			return true
		}
	}
	return false
}

// A recipients file with hybrid recipients passes the checks of
// backup-standalone: the run goes on to bw, which the fake answers without
// a scenario, so it ends at the version query.
func TestHybridRecipientsFileAccepted(t *testing.T) {
	s := newSandbox(t)
	content := "# made with age-keygen -pq\n" + archivetest.NewHybridKey(t).Recipient().String() + "\n" +
		archivetest.NewHybridKey(t).Recipient().String() + "\n"
	if err := os.WriteFile(s.recipients, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	o := runCommand(t, s.env, s.args("--server", "https://vault.example.org", "--bw", fakeBW(t), "--email", accountEmail)...)
	if o.code != exitFailed || !strings.Contains(o.stdout, "Failed:      version:") || !strings.Contains(o.stdout, "Recipients:  2") {
		t.Fatal(o)
	}
}

// The commands of the usage page make a recipients file that
// backup-standalone accepts. It runs age-keygen as the page writes it and
// skips when age-keygen is not in the search path.
func TestUsagePageHybridKeyCommands(t *testing.T) {
	keygen, err := exec.LookPath("age-keygen")
	if err != nil {
		t.Skip("skipped: the age-keygen command is not in the search path")
	}
	s := newSandbox(t)
	identity := filepath.Join(t.TempDir(), "identity.txt")
	if out, err := exec.Command(keygen, "-pq", "-o", identity).CombinedOutput(); err != nil {
		t.Fatalf("age-keygen -pq: %v\n%s", err, out)
	}
	recipient, err := exec.Command(keygen, "-y", identity).Output()
	if err != nil {
		t.Fatalf("age-keygen -y: %v", err)
	}
	if !strings.HasPrefix(string(recipient), "age1pq1") {
		t.Fatal("age-keygen -y printed no hybrid recipient")
	}
	if err := os.WriteFile(s.recipients, recipient, 0o600); err != nil {
		t.Fatal(err)
	}
	o := runCommand(t, s.env, s.args("--server", "https://vault.example.org", "--bw", fakeBW(t), "--email", accountEmail)...)
	if o.code != exitFailed || !strings.Contains(o.stdout, "Failed:      version:") || !strings.Contains(o.stdout, "Recipients:  1") {
		t.Fatal(o)
	}
}

// Scenario "Both kinds in one file" through the built command: the run
// ends in the checks, no bw starts and no profile is created.
func TestBothKindsInTheRecipientsFile(t *testing.T) {
	s := newSandbox(t)
	native := archivetest.NewKey(t).Recipient().String()
	hybrid := archivetest.NewHybridKey(t).Recipient().String()
	if err := os.WriteFile(s.recipients, []byte("# keys\n"+native+"\n\n"+hybrid+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	o := runCommand(t, s.env, s.args("--server", "https://vault.example.org", "--bw", fakeBW(t), "--email", accountEmail)...)
	want := "Failed:      checks: recipients file: line 2 is a native age X25519 recipient and line 4 is a hybrid post-quantum recipient; a file holds one kind\n"
	if o.code != exitFailed || !strings.Contains(o.stdout, want) {
		t.Fatal(o)
	}
	if holdsPartOf(o.stdout+o.stderr, native) || holdsPartOf(o.stdout+o.stderr, hybrid) {
		t.Errorf("output holds a part of a key\n%s", o)
	}
	if entries, err := os.ReadDir(s.target); err != nil || len(entries) != 0 {
		t.Errorf("target holds %d entries, %v", len(entries), err)
	}
	s.wantNoProfile(t)
}

// Scenario "Line that is no identity": verify names line 2 and prints no
// part of it.
func TestIdentityFileWithALineThatIsNoIdentity(t *testing.T) {
	f, v := fixtureFor(t, verify.Verified)
	id := archivetest.NewHybridKey(t)
	target := t.TempDir()
	pub, err := (&publish.Publisher{}).Publish(target, func(w io.Writer, _ time.Time) ([]byte, error) {
		return archivetest.WriteTo(t, w, f, v, id.Recipient().String()), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, line2 := range map[string]string{
		"damaged hybrid identity": id.String()[:len(id.String())-5],
		"sentinel":                capturetest.Marker + "-identity-line",
		"hybrid recipient":        id.Recipient().String(),
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "identity.txt")
			if err := os.WriteFile(path, []byte(id.String()+"\n"+line2+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			o := runCommand(t, nil, "verify", "--identity", path, pub.Path)
			if o.code != exitFailed || o.stdout != "" || !strings.Contains(o.stderr, "identity file: line 2 is not an unencrypted age identity") {
				t.Fatal(o)
			}
			if holdsPartOf(o.stderr, line2) || holdsPartOf(o.stderr, id.String()) || strings.Contains(o.stderr, capturetest.Marker) {
				t.Errorf("output holds a part of the file\n%s", o)
			}
		})
	}
}
