package run_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/archive"
	"github.com/sercxanto/bw-takeout/internal/archive/archivetest"
	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/offline"
	"github.com/sercxanto/bw-takeout/internal/report"
)

// The tests of this file belong to the change hybrid-age-recipients.

// writeRecipients replaces the recipients file of the env.
func (e *env) writeRecipients(lines ...string) {
	e.t.Helper()
	if err := os.WriteFile(e.recipients, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		e.t.Fatal(err)
	}
}

// Scenario "Both kinds in one file" of backup-run: the run refuses the file
// in the checks, before any bw process and before a profile, and the report
// names both line numbers and no key.
func TestBothKindsInOneFile(t *testing.T) {
	native := archivetest.NewKey(t).Recipient().String()
	hybrid := archivetest.NewHybridKey(t).Recipient().String()
	for name, tc := range map[string]struct {
		lines []string
		want  string
	}{
		"native on line 2, hybrid on line 4": {
			[]string{"# keys", native, "", hybrid},
			"recipients file: line 2 is a native age X25519 recipient and line 4 is a hybrid post-quantum recipient; a file holds one kind",
		},
		"hybrid on line 2, native on line 4": {
			[]string{"# keys", hybrid, "", native},
			"recipients file: line 2 is a hybrid post-quantum recipient and line 4 is a native age X25519 recipient; a file holds one kind",
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t, scenarioOf(t, ct.Intact(t)))
			e.writeRecipients(tc.lines...)
			r := e.runReported()
			wantCheckFailure(t, e, r.o, archive.ErrRecipientFile)
			for _, dir := range []string{e.location, e.former} {
				if _, err := os.Stat(dir); !os.IsNotExist(err) {
					t.Errorf("profile location %s exists: %v", dir, err)
				}
			}
			if r.status != offline.ExitFailed || r.status != report.ExitStatus(r.o) {
				t.Errorf("exit status %d, want %d", r.status, offline.ExitFailed)
			}
			if !strings.Contains(r.stdout, "Failed:      checks: "+tc.want+"\n") {
				t.Errorf("report does not name the lines:\n%s", r.stdout)
			}
			for _, text := range []string{r.stdout, r.stderr} {
				for _, key := range []string{native, hybrid} {
					for i := 0; i+16 <= len(key); i += 16 {
						if strings.Contains(text, key[i:i+16]) {
							t.Fatalf("report holds a part of a key:\n%s", text)
						}
					}
				}
			}
		})
	}
}

// A run to a hybrid recipients file publishes a generation that verify opens
// with the hybrid identity, and with a mixed identity file whose first line
// is a native identity that does not match (scenarios "Hybrid recipients"
// of backup-run and "Archive written to a hybrid recipient" and "Mixed
// identity file" of offline-verification).
func TestBackupToHybridRecipients(t *testing.T) {
	a, b := archivetest.NewHybridKey(t), archivetest.NewHybridKey(t)
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	e.writeRecipients("# post-quantum keys", a.Recipient().String(), b.Recipient().String())
	o := e.run()
	if o.Published == nil {
		t.Fatalf("no generation: %v", o.Failure)
	}
	if o.Setup.Recipients != 2 {
		t.Errorf("%d recipients", o.Setup.Recipients)
	}
	dir := t.TempDir()
	other := archivetest.NewKey(t)
	for name, content := range map[string]string{
		"first hybrid identity":  "# age-keygen -pq\n" + a.String() + "\n",
		"second hybrid identity": b.String() + "\n",
		"mixed identity file":    other.String() + "\n" + a.String() + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dir, strings.ReplaceAll(name, " ", "-")+".txt")
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := offline.Run([]string{"--identity", path, o.Published.Path}, &stdout, &stderr)
			if code != offline.ExitVerified || stderr.Len() != 0 {
				t.Fatalf("exit %d\n%s%s", code, stdout.String(), stderr.String())
			}
			f := ct.Intact(t)
			for _, want := range []string{
				fmt.Sprintf("Items:       %d\n", len(f.Reference.Items)),
				fmt.Sprintf("Attachments: %d\n", len(f.Attachments)),
				"Verdict:     verified\n",
			} {
				if !strings.Contains(stdout.String(), want) {
					t.Errorf("%q missing in\n%s", want, stdout.String())
				}
			}
		})
	}
	for name, id := range map[string]fmt.Stringer{
		"native identity alone":          other,
		"hybrid identity of another key": archivetest.NewHybridKey(t),
	} {
		t.Run(name, func(t *testing.T) {
			wantNoMatch(t, filepath.Join(dir, strings.ReplaceAll(name, " ", "-")+".txt"), id.String(), o.Published.Path)
		})
	}
}

// wantNoMatch checks that verify reports no match for a file at path that
// holds only the given identity, against the generation in dir (review fix
// 7.4 of the change).
func wantNoMatch(t *testing.T, path, identity, dir string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(identity+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := offline.Run([]string{"--identity", path, dir}, &stdout, &stderr)
	if code != offline.ExitFailed || !strings.Contains(stderr.String(), "no identity in the identity file matches the archive") {
		t.Fatalf("exit %d\n%s%s", code, stdout.String(), stderr.String())
	}
}
