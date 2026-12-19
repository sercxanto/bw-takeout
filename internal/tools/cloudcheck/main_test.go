package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
)

// stub answers the three calls of the program with canned output.
type stub struct {
	calls       [][]string
	interactive []bool
	backups     int
	// backup returns the report and the exit status of the n-th backup call.
	backup func(n int) (string, int)
	// versionErr and backupErr make the call fail to start.
	versionErr, backupErr error
}

const verifyOutput = "Tool:        bw-takeout v0.1.0-rc.1\nItems:       4\nAttachments: 2\nArchive:     intact, 7 entries match the manifest\nVerdict:     verified\nFindings:    0\nWarnings:    0\n"

func goodBackup(n int) (string, int) {
	state := "new, the server will list a new device"
	if n > 1 {
		state = "reused"
	}
	report := strings.Replace(verifiedRun, "(reused)", "("+state+")", 1)
	report = strings.Replace(report, "/backup/bw-takeout-20261214T100000Z-1a2b3c4d", fmt.Sprintf("/backup/gen-%d", n), 1)
	return report, 0
}

func (s *stub) start(exe string, args []string, stdout io.Writer, interactive bool) (int, error) {
	s.calls = append(s.calls, append([]string{exe}, args...))
	s.interactive = append(s.interactive, interactive)
	switch args[0] {
	case "--version":
		if s.versionErr != nil {
			return 0, s.versionErr
		}
		fmt.Fprintln(stdout, "bw-takeout v0.1.0-rc.1 (commit abc, go1.27.3, windows/amd64)")
		return 0, nil
	case "backup-standalone":
		if s.backupErr != nil {
			return 0, s.backupErr
		}
		s.backups++
		report, exit := s.backup(s.backups)
		fmt.Fprint(stdout, report)
		return exit, nil
	case "verify":
		fmt.Fprint(stdout, verifyOutput)
		return 0, nil
	}
	return 0, fmt.Errorf("unexpected call %v", args)
}

func (s *stub) backupCalls() [][]string {
	var out [][]string
	for _, c := range s.calls {
		if c[1] == "backup-standalone" {
			out = append(out, c)
		}
	}
	return out
}

func newStub() *stub { return &stub{backup: goodBackup} }

func fixedNow() time.Time { return time.Date(2026, 12, 14, 18, 30, 0, 0, time.UTC) }

func runWith(s *stub, args ...string) (status int, stdout, stderr string) {
	var out, errb bytes.Buffer
	status = run(args, &out, &errb, deps{start: s.start, now: fixedNow})
	return status, out.String(), errb.String()
}

func workPath(t *testing.T) string { return filepath.Join(t.TempDir(), "work") }

func TestRunPasses(t *testing.T) {
	s := newStub()
	work := workPath(t)
	status, stdout, stderr := runWith(s, "-takeout", "tk", "-work", work)
	if status != 0 {
		t.Fatalf("status %d\nstdout:\n%s\nstderr:\n%s", status, stdout, stderr)
	}
	if !strings.Contains(stdout, "### Cloud and Windows exercise of 14 December 2026") {
		t.Fatalf("no record:\n%s", stdout)
	}
	if _, err := os.Stat(work); !os.IsNotExist(err) {
		t.Fatalf("work directory still there: %v", err)
	}
	calls := s.backupCalls()
	if len(calls) != 2 {
		t.Fatalf("%d backup calls", len(calls))
	}
	joined := strings.Join(calls[0], " ")
	for _, want := range []string{"tk backup-standalone", "--server https://vault.bitwarden.com", "--target " + filepath.Join(work, "target"), "--recipients-file " + filepath.Join(work, "recipients.txt")} {
		if !strings.Contains(joined, want) {
			t.Errorf("backup call lacks %q: %s", want, joined)
		}
	}
	if strings.Contains(joined, "--email") || strings.Contains(joined, "--bw") {
		t.Errorf("flags that were not given are passed: %s", joined)
	}
}

func TestRunPassesTheOptionalFlags(t *testing.T) {
	s := newStub()
	status, _, stderr := runWith(s, "-takeout", "tk", "-work", workPath(t), "-email", "a@example.org", "-bw", "bwx", "-server", "https://vault.bitwarden.eu")
	if status != 0 {
		t.Fatalf("status %d: %s", status, stderr)
	}
	joined := strings.Join(s.backupCalls()[0], " ")
	for _, want := range []string{"--email a@example.org", "--bw bwx", "--server https://vault.bitwarden.eu"} {
		if !strings.Contains(joined, want) {
			t.Errorf("backup call lacks %q: %s", want, joined)
		}
	}
}

func TestRunStartsOnlyTheBackupsInteractively(t *testing.T) {
	s := newStub()
	runWith(s, "-takeout", "tk", "-work", workPath(t))
	for i, c := range s.calls {
		want := c[1] == "backup-standalone"
		if s.interactive[i] != want {
			t.Errorf("call %v interactive = %v", c[1:], s.interactive[i])
		}
	}
}

func TestRunVerifiesEveryGeneration(t *testing.T) {
	s := newStub()
	work := workPath(t)
	runWith(s, "-takeout", "tk", "-work", work)
	var verified []string
	for _, c := range s.calls {
		if c[1] == "verify" {
			if c[2] != "--identity" || c[3] != filepath.Join(work, "identity.txt") {
				t.Errorf("verify call %v", c)
			}
			verified = append(verified, c[len(c)-1])
		}
	}
	if strings.Join(verified, ",") != "/backup/gen-1,/backup/gen-2" {
		t.Fatalf("verified %v", verified)
	}
}

func TestRunShowsTheReportOnStandardError(t *testing.T) {
	_, stdout, stderr := runWith(newStub(), "-takeout", "tk", "-work", workPath(t))
	if !strings.Contains(stderr, "Verdict:     verified") {
		t.Errorf("the report of the run is not shown:\n%s", stderr)
	}
	if strings.Contains(stdout, "Account:") {
		t.Errorf("the report is on standard output, which holds the record:\n%s", stdout)
	}
	if !strings.Contains(stderr, "Round 1") || !strings.Contains(stderr, "Round 2") {
		t.Errorf("the rounds are not announced:\n%s", stderr)
	}
}

func TestRunKeepsTheWorkDirectory(t *testing.T) {
	work := workPath(t)
	status, _, stderr := runWith(newStub(), "-takeout", "tk", "-work", work, "-keep")
	if status != 0 {
		t.Fatalf("status %d: %s", status, stderr)
	}
	for _, name := range []string{"identity.txt", "recipients.txt", "target"} {
		if _, err := os.Stat(filepath.Join(work, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestThrowawayKey(t *testing.T) {
	work := workPath(t)
	runWith(newStub(), "-takeout", "tk", "-work", work, "-keep")
	idText, err := os.ReadFile(filepath.Join(work, "identity.txt"))
	if err != nil {
		t.Fatal(err)
	}
	id, err := age.ParseX25519Identity(strings.TrimSpace(string(idText)))
	if err != nil {
		t.Fatalf("identity: %v", err)
	}
	recText, err := os.ReadFile(filepath.Join(work, "recipients.txt"))
	if err != nil {
		t.Fatal(err)
	}
	rec, err := age.ParseX25519Recipient(strings.TrimSpace(string(recText)))
	if err != nil {
		t.Fatalf("recipient: %v", err)
	}
	if rec.String() != id.Recipient().String() {
		t.Fatal("the recipient is not the one of the identity")
	}
}

func TestRunFailsOnAFailedCheck(t *testing.T) {
	s := newStub()
	s.backup = func(n int) (string, int) {
		report, _ := goodBackup(n)
		if n == 2 {
			return strings.Replace(report, "verified", "unverified", 1), 3
		}
		return report, 0
	}
	status, stdout, _ := runWith(s, "-takeout", "tk", "-work", workPath(t))
	if status != 1 {
		t.Fatalf("status %d", status)
	}
	if !strings.Contains(stdout, "| round 2: exit status 0 | fail |") {
		t.Fatalf("the record does not show the failure:\n%s", stdout)
	}
}

func TestRunRefusesAnExistingWorkDirectory(t *testing.T) {
	s := newStub()
	existing := t.TempDir()
	status, stdout, stderr := runWith(s, "-takeout", "tk", "-work", existing)
	if status != 2 {
		t.Fatalf("status %d", status)
	}
	if len(s.backupCalls()) != 0 || stdout != "" {
		t.Fatalf("a round started or a record was printed: %v %q", s.backupCalls(), stdout)
	}
	if !strings.Contains(stderr, "exists") {
		t.Errorf("stderr does not say why: %s", stderr)
	}
	if _, err := os.Stat(existing); err != nil {
		t.Fatalf("the existing directory was removed: %v", err)
	}
}

func TestRunWhenTheProgramCannotStart(t *testing.T) {
	s := newStub()
	s.versionErr = fmt.Errorf("file not found")
	status, stdout, stderr := runWith(s, "-takeout", "tk", "-work", workPath(t))
	if status != 2 || stdout != "" {
		t.Fatalf("status %d, stdout %q", status, stdout)
	}
	if !strings.Contains(stderr, "file not found") {
		t.Errorf("stderr does not name the cause: %s", stderr)
	}
}

func TestRunWhenABackupCannotStart(t *testing.T) {
	s := newStub()
	s.backupErr = fmt.Errorf("cannot start")
	work := workPath(t)
	status, stdout, _ := runWith(s, "-takeout", "tk", "-work", work)
	if status != 2 || stdout != "" {
		t.Fatalf("status %d, stdout %q", status, stdout)
	}
	if _, err := os.Stat(work); !os.IsNotExist(err) {
		t.Fatalf("work directory still there: %v", err)
	}
}

func TestRunInterruptRound(t *testing.T) {
	s := newStub()
	s.backup = func(n int) (string, int) {
		if n == 3 {
			return "Interrupted during export.\nGeneration:  none published\nLogout:      ok (0.4 s)\nProfile:     kept\n", 1
		}
		return goodBackup(n)
	}
	status, stdout, stderr := runWith(s, "-takeout", "tk", "-work", workPath(t), "-interrupt")
	if status != 0 {
		t.Fatalf("status %d\n%s\n%s", status, stdout, stderr)
	}
	if len(s.backupCalls()) != 3 {
		t.Fatalf("%d backup calls", len(s.backupCalls()))
	}
	if !strings.Contains(stdout, "Interrupt round: interrupted during export") {
		t.Fatalf("no interrupt round in the record:\n%s", stdout)
	}
	if !strings.Contains(stderr, "Ctrl-C") {
		t.Errorf("the maintainer is not told to press Ctrl-C:\n%s", stderr)
	}
}

func TestRunUsageErrors(t *testing.T) {
	for _, args := range [][]string{{}, {"-takeout", "tk", "-nope"}} {
		s := newStub()
		status, _, _ := runWith(s, args...)
		if status != 2 || len(s.calls) != 0 {
			t.Errorf("args %v: status %d, calls %v", args, status, s.calls)
		}
	}
}

func TestRunExpectedCounts(t *testing.T) {
	status, stdout, _ := runWith(newStub(), "-takeout", "tk", "-work", workPath(t), "-expect-items", "5", "-expect-attachments", "2")
	if status != 1 || !strings.Contains(stdout, "| expected counts | fail |") {
		t.Fatalf("status %d:\n%s", status, stdout)
	}
}

// The helper process of TestRealStart: it prints a line and exits with 7.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("CLOUDCHECK_HELPER") != "1" {
		return
	}
	fmt.Println("from the helper")
	os.Exit(7)
}

func TestRealStartCopiesOutputAndReturnsTheExitStatus(t *testing.T) {
	t.Setenv("CLOUDCHECK_HELPER", "1")
	var buf bytes.Buffer
	exit, err := realStart(os.Args[0], []string{"-test.run=^TestHelperProcess$"}, &buf, false)
	if err != nil {
		t.Fatal(err)
	}
	if exit != 7 || !strings.Contains(buf.String(), "from the helper") {
		t.Fatalf("exit %d, output %q", exit, buf.String())
	}
}

func TestRealStartReportsAProgramThatCannotStart(t *testing.T) {
	_, err := realStart(filepath.Join(t.TempDir(), "missing"), nil, io.Discard, false)
	if err == nil {
		t.Fatal("no error for a missing program")
	}
}

// A round that publishes no generation, for example because a check before
// the login failed, ends the exercise, so that the maintainer is not asked
// for the password and the code again.
func TestRunStopsAfterARoundWithoutAGeneration(t *testing.T) {
	s := newStub()
	s.backup = func(n int) (string, int) {
		return "Generation:  none published\nFailed:      checks: bw executable not found\n", 1
	}
	status, stdout, _ := runWith(s, "-takeout", "tk", "-work", workPath(t), "-interrupt")
	if status != 1 {
		t.Fatalf("status %d", status)
	}
	if len(s.backupCalls()) != 1 {
		t.Fatalf("%d backup calls", len(s.backupCalls()))
	}
	if !strings.Contains(stdout, "Round 2 did not run") {
		t.Errorf("the record does not say that round 2 did not run:\n%s", stdout)
	}
	if strings.Contains(stdout, "interrupt round") || strings.Contains(stdout, "Interrupt round") {
		t.Errorf("the record holds an interrupt round that did not run:\n%s", stdout)
	}
}
