package bwclitest_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
)

var fakePath string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "fakebw-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fakePath, err = bwclitest.Build(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type result struct {
	exit           int
	stdout, stderr string
	records        []bwclitest.Record
	data, work     string
}

// runFake starts the fake directly with a minimal environment of its own
// plus extra entries, in a fresh data and working directory.
func runFake(t *testing.T, s bwclitest.Scenario, stdin string, extra []string, args ...string) result {
	t.Helper()
	data, work := t.TempDir(), t.TempDir()
	if err := bwclitest.WriteScenario(data, s); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(fakePath, args...)
	cmd.Dir = work
	cmd.Env = append([]string{"BITWARDENCLI_APPDATA_DIR=" + data}, extra...)
	if runtime.GOOS == "windows" {
		cmd.Env = append(cmd.Env, "SystemRoot="+os.Getenv("SystemRoot"))
	}
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		t.Fatal(err)
	}
	recs, err := bwclitest.ReadRecords(data)
	if err != nil {
		t.Fatal(err)
	}
	return result{exit: cmd.ProcessState.ExitCode(), stdout: stdout.String(), stderr: stderr.String(), records: recs, data: data, work: work}
}

func one(cmd string, b bwclitest.Behavior) bwclitest.Scenario {
	return bwclitest.Scenario{Commands: map[string]bwclitest.Behavior{cmd: b}}
}

var noInteraction = []string{"BW_NOINTERACTION=true"}

func TestFakeRecordsEachStart(t *testing.T) {
	r := runFake(t, one("status", bwclitest.Behavior{Stdout: "{}"}), "", append(noInteraction, "SYNTHETIC_MARKER=1"), "status")
	if r.exit != 0 || r.stdout != "{}" {
		t.Fatalf("exit %d, stdout %q", r.exit, r.stdout)
	}
	if len(r.records) != 1 {
		t.Fatalf("%d records", len(r.records))
	}
	rec := r.records[0]
	if len(rec.Args) != 1 || rec.Args[0] != "status" {
		t.Errorf("args %q", rec.Args)
	}
	if v, ok := rec.Lookup("SYNTHETIC_MARKER"); !ok || v != "1" {
		t.Error("environment not recorded")
	}
	if !sameDir(t, rec.Dir, r.work) {
		t.Errorf("working directory %q, want %q", rec.Dir, r.work)
	}
	if rec.StdinEmpty == nil || !*rec.StdinEmpty {
		t.Error("empty standard input not recorded")
	}
	if rec.PID == 0 {
		t.Error("process ID not recorded")
	}
	if want := ownCoreLimit(t); (want == nil) != (rec.CoreLimit == nil) || (want != nil && *want != *rec.CoreLimit) {
		t.Errorf("core limit %v, want %v", rec.CoreLimit, want)
	}
	if _, err := os.Stat(filepath.Join(r.data, bwclitest.DataFile)); err != nil {
		t.Errorf("data file not created: %v", err)
	}
}

func sameDir(t *testing.T, a, b string) bool {
	t.Helper()
	ai, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	bi, err := os.Stat(b)
	if err != nil {
		t.Fatal(err)
	}
	return os.SameFile(ai, bi)
}

func TestFakeStdinNotEmpty(t *testing.T) {
	r := runFake(t, one("*", bwclitest.Behavior{}), "x", noInteraction, "status")
	if r.records[0].StdinEmpty == nil || *r.records[0].StdinEmpty {
		t.Error("standard input with content recorded as empty")
	}
}

func TestFakeWithoutDataDirectoryVariable(t *testing.T) {
	cmd := exec.Command(fakePath, "status")
	cmd.Env = []string{"BW_NOINTERACTION=true"}
	err := cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 97 {
		t.Fatalf("got %v, want exit code 97", err)
	}
}

func TestFakeLoginOutputs(t *testing.T) {
	key := strings.Repeat("A", 86) + "=="
	for name, stdout := range map[string]string{
		"empty":          "",
		"key":            key,
		"key and ending": key + "\n",
		"extra text":     "You are logged in!\n" + key,
	} {
		t.Run(name, func(t *testing.T) {
			r := runFake(t, one("login --raw", bwclitest.Behavior{Stdout: stdout}), "", nil, "login", "--raw")
			if r.exit != 0 || r.stdout != stdout {
				t.Errorf("exit %d, stdout %q", r.exit, r.stdout)
			}
			if r.records[0].StdinEmpty != nil {
				t.Error("login looked at standard input")
			}
		})
	}
}

func TestFakeLoginPromptAndLine(t *testing.T) {
	b := bwclitest.Behavior{Prompt: "? Master password: ", ReadLine: true, Stdout: "key"}
	r := runFake(t, one("login --raw", b), "synthetic-answer\n", nil, "login", "--raw")
	if r.exit != 0 || r.stdout != "key" {
		t.Fatalf("exit %d, stdout %q", r.exit, r.stdout)
	}
	if r.stderr != b.Prompt {
		t.Errorf("stderr %q", r.stderr)
	}
	if r.records[0].Line != "synthetic-answer" {
		t.Errorf("line %q", r.records[0].Line)
	}
}

func TestFakeCleanExit(t *testing.T) {
	s := one("sync --force --raw", bwclitest.Behavior{Exit: 1, Stderr: "You are not logged in."})
	if r := runFake(t, s, "", noInteraction, "sync", "--force", "--raw"); r.exit != 1 {
		t.Errorf("without BW_CLEANEXIT: exit %d", r.exit)
	}
	if r := runFake(t, s, "", append(noInteraction, "BW_CLEANEXIT=false"), "sync", "--force", "--raw"); r.exit != 0 {
		t.Errorf("with BW_CLEANEXIT=false: exit %d", r.exit)
	}
}

func TestFakeNeedsNoInteraction(t *testing.T) {
	s := one("*", bwclitest.Behavior{Stdout: "{}"})
	for _, extra := range [][]string{nil, {"BW_NOINTERACTION=1"}} {
		r := runFake(t, s, "", extra, "list", "items", "--raw")
		if r.exit != 1 || r.stdout != "" || !strings.Contains(r.stderr, "?") {
			t.Errorf("%v: exit %d, stdout %q", extra, r.exit, r.stdout)
		}
	}
	if r := runFake(t, s, "", nil, "login", "--raw"); r.exit != 0 {
		t.Errorf("login without BW_NOINTERACTION: exit %d", r.exit)
	}
}

func TestFakeFailureSentences(t *testing.T) {
	for _, sentence := range []string{"You are not logged in.", "Vault is locked.", "Premium status is required to use this feature."} {
		r := runFake(t, one("*", bwclitest.Behavior{Exit: 1, Stderr: sentence}), "", noInteraction, "list", "items", "--raw")
		if r.exit != 1 || r.stderr != sentence {
			t.Errorf("%q: exit %d, stderr %q", sentence, r.exit, r.stderr)
		}
	}
}

func TestFakeDecryptionErrorLines(t *testing.T) {
	lines := "ERROR bitwarden_crypto::store::context: error=The decryption operation failed\n" +
		"ERROR bitwarden_crypto::traits::decryptable: error=The decryption operation failed\n" +
		"ERROR bitwarden_crypto::traits::decryptable: error=The decryption operation failed\n"
	r := runFake(t, one("*", bwclitest.Behavior{Stdout: "{}", Stderr: lines}), "", noInteraction, "export", "--format", "json", "--raw")
	if r.exit != 0 || r.stdout != "{}" || strings.Count(r.stderr, "ERROR bitwarden_crypto::") != 3 {
		t.Errorf("exit %d, stdout %q, stderr %q", r.exit, r.stdout, r.stderr)
	}
}

func TestFakeStatusDocuments(t *testing.T) {
	for _, doc := range []string{
		`{"serverUrl":null,"lastSync":null,"status":"unauthenticated"}`,
		`{"serverUrl":"https://localhost:8087","lastSync":"2026-11-14T09:06:29.835Z","userEmail":"a@example.invalid","userId":"11111111-2222-4333-8444-555555555555","status":"unlocked"}`,
		`{"serverUrl":null,"lastSync":null,"status":"something-else"}`,
	} {
		r := runFake(t, one("status", bwclitest.Behavior{Stdout: doc}), "", noInteraction, "status")
		if r.exit != 0 || r.stdout != doc {
			t.Errorf("exit %d, stdout %q", r.exit, r.stdout)
		}
	}
}

func TestFakeSentinel(t *testing.T) {
	const sentinel = "SENTINEL-name-of-a-file"
	r := runFake(t, one("*", bwclitest.Behavior{Exit: 1, Stdout: sentinel, Stderr: sentinel}), "", noInteraction, "get", "attachment")
	if r.exit != 1 || r.stdout != sentinel || r.stderr != sentinel {
		t.Errorf("exit %d, stdout %q, stderr %q", r.exit, r.stdout, r.stderr)
	}
}

func TestFakeHang(t *testing.T) {
	data, work := t.TempDir(), t.TempDir()
	if err := bwclitest.WriteScenario(data, one("*", bwclitest.Behavior{Hang: true})); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(fakePath, "sync", "--force", "--raw")
	cmd.Dir = work
	cmd.Env = []string{"BITWARDENCLI_APPDATA_DIR=" + data, "BW_NOINTERACTION=true", "SystemRoot=" + os.Getenv("SystemRoot")}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		t.Fatalf("fake ended: %v", err)
	case <-time.After(500 * time.Millisecond):
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-done
}

func TestFakeLargeOutput(t *testing.T) {
	r := runFake(t, one("*", bwclitest.Behavior{Stdout: "0123456789abcdef", StdoutRepeat: 65536, Stderr: "x\n", StderrRepeat: 100000}), "", noInteraction, "export", "--format", "json", "--raw")
	if r.exit != 0 || len(r.stdout) != 16*65536 || len(r.stderr) != 200000 {
		t.Errorf("exit %d, %d bytes stdout, %d bytes stderr", r.exit, len(r.stdout), len(r.stderr))
	}
}

func TestFakeWritesFileIntoWorkingDirectory(t *testing.T) {
	r := runFake(t, one("*", bwclitest.Behavior{WriteFile: "bitwarden_export.json"}), "", noInteraction, "export", "--format", "json")
	if _, err := os.Stat(filepath.Join(r.work, "bitwarden_export.json")); err != nil {
		t.Errorf("file not written: %v", err)
	}
}

func TestFakeLeavesDataDirectoryWithoutDataFile(t *testing.T) {
	r := runFake(t, one("*", bwclitest.Behavior{SkipData: true, Stdout: "2026.10.1\n"}), "", noInteraction, "--version")
	if _, err := os.Stat(filepath.Join(r.data, bwclitest.DataFile)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("data file: %v", err)
	}
}

func TestFakeDataFileMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		return // no POSIX permissions; the file is checked for existence above
	}
	r := runFake(t, one("*", bwclitest.Behavior{}), "", noInteraction, "--version")
	fi, err := os.Stat(filepath.Join(r.data, bwclitest.DataFile))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", fi.Mode().Perm())
	}
}

func TestFakeInterrupt(t *testing.T) {
	r := runFake(t, one("login --raw", bwclitest.Behavior{Prompt: "? Master password: ", ReadLine: true, Interrupt: true, Stdout: "key"}), "x\n", nil, "login", "--raw")
	if r.stdout != "" {
		t.Errorf("stdout %q", r.stdout)
	}
	if !endedByInterrupt(t, r.exit) {
		t.Errorf("exit code %d", r.exit)
	}
}

func endedByInterrupt(t *testing.T, code int) bool {
	t.Helper()
	if runtime.GOOS == "windows" {
		return uint32(code) == 0xC000013A
	}
	// ExitCode reports -1 for a process ended by a signal.
	return code == -1
}

func TestFakeSpawnsChild(t *testing.T) {
	r := runFake(t, one("*", bwclitest.Behavior{SpawnChild: true}), "", noInteraction, "status")
	pid := r.records[0].ChildPID
	if pid == 0 {
		t.Fatal("child process ID not recorded")
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Kill(); err != nil {
		t.Errorf("child not running: %v", err)
	}
}

func TestFakeUnknownCommand(t *testing.T) {
	r := runFake(t, one("status", bwclitest.Behavior{}), "", noInteraction, "list", "items")
	if r.exit != 96 {
		t.Errorf("exit %d", r.exit)
	}
}

// After an answer with LogOut, the fake answers as bw without a session:
// status is unauthenticated and every other vault command fails, while the
// version query still answers.
func TestFakeLogsOutAfterAnAnswer(t *testing.T) {
	s := bwclitest.Scenario{Commands: map[string]bwclitest.Behavior{
		bwclitest.OrganizationExport("aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"): {Exit: 1, LogOut: true},
		"status":    {Stdout: `{"status":"unlocked"}`},
		"--version": {Stdout: "2026.10.1\n"},
		"*":         {Stdout: "[]"},
	}}
	data, work := t.TempDir(), t.TempDir()
	if err := bwclitest.WriteScenario(data, s); err != nil {
		t.Fatal(err)
	}
	start := func(args ...string) (int, string, string) {
		cmd := exec.Command(fakePath, args...)
		cmd.Dir = work
		cmd.Env = []string{"BITWARDENCLI_APPDATA_DIR=" + data, "BW_NOINTERACTION=true"}
		if runtime.GOOS == "windows" {
			cmd.Env = append(cmd.Env, "SystemRoot="+os.Getenv("SystemRoot"))
		}
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		_ = cmd.Run()
		return cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()
	}
	if code, out, _ := start("list", "items", "--raw"); code != 0 || out != "[]" {
		t.Fatalf("before the logout: %d %q", code, out)
	}
	if code, _, _ := start(strings.Fields(bwclitest.OrganizationExport("aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"))...); code != 1 {
		t.Fatalf("export exit code %d", code)
	}
	if code, out, errText := start("list", "items", "--raw"); code != 1 || out != "" || errText != bwclitest.NotLoggedInLine {
		t.Errorf("after the logout: %d %q %q", code, out, errText)
	}
	if code, out, _ := start("status"); code != 0 || out != bwclitest.StatusUnauthenticated {
		t.Errorf("status after the logout: %d %q", code, out)
	}
	if code, out, _ := start("--version"); code != 0 || out != "2026.10.1\n" {
		t.Errorf("version after the logout: %d %q", code, out)
	}
}

// A login with LogOut leaves the fake as bw is after a refused login: the
// logout is refused with the sentence and exit code 1 of bw without an
// account, and the status is unauthenticated, whatever the scenario says
// for both (design D7 of the change logout-when-logged-out).
func TestFakeRefusesTheLogoutAfterALoginThatLogsOut(t *testing.T) {
	s := bwclitest.Scenario{Commands: map[string]bwclitest.Behavior{
		"login --raw": {Exit: 1, LogOut: true},
		"logout":      {Stdout: "You have logged out.\n"},
		"status":      {Stdout: `{"status":"unlocked"}`},
	}}
	data, work := t.TempDir(), t.TempDir()
	if err := bwclitest.WriteScenario(data, s); err != nil {
		t.Fatal(err)
	}
	start := func(args ...string) (int, string, string) {
		cmd := exec.Command(fakePath, args...)
		cmd.Dir = work
		cmd.Env = []string{"BITWARDENCLI_APPDATA_DIR=" + data, "BW_NOINTERACTION=true"}
		if runtime.GOOS == "windows" {
			cmd.Env = append(cmd.Env, "SystemRoot="+os.Getenv("SystemRoot"))
		}
		cmd.Stdin = strings.NewReader("")
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		_ = cmd.Run()
		return cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()
	}
	if code, _, _ := start("login", "--raw"); code != 1 {
		t.Fatalf("login exit code %d", code)
	}
	if code, out, errText := start("logout"); code != 1 || out != "" || errText != bwclitest.NotLoggedInLine {
		t.Errorf("logout after the login: %d %q %q", code, out, errText)
	}
	if code, out, _ := start("status"); code != 0 || out != bwclitest.StatusUnauthenticated {
		t.Errorf("status after the login: %d %q", code, out)
	}
}

// NoSession replaces the behavior only when the environment holds no
// session key.
func TestFakeBehaviorWithoutASessionKey(t *testing.T) {
	b := bwclitest.Behavior{Stdout: "with", NoSession: &bwclitest.Behavior{Stdout: "without", Exit: 1}}
	if r := runFake(t, one("status", b), "", append([]string{"BW_SESSION=x"}, noInteraction...), "status"); r.stdout != "with" || r.exit != 0 {
		t.Errorf("with a session key: %d %q", r.exit, r.stdout)
	}
	if r := runFake(t, one("status", b), "", noInteraction, "status"); r.stdout != "without" || r.exit != 1 {
		t.Errorf("without a session key: %d %q", r.exit, r.stdout)
	}
}

// starter starts the fake in a fixed data and working directory, as the
// runs of a kept profile do.
func starter(t *testing.T, data, work string) func(session bool, args ...string) (int, string) {
	return func(session bool, args ...string) (int, string) {
		t.Helper()
		cmd := exec.Command(fakePath, args...)
		cmd.Dir = work
		cmd.Env = []string{"BITWARDENCLI_APPDATA_DIR=" + data, "BW_NOINTERACTION=true"}
		if session {
			cmd.Env = append(cmd.Env, "BW_SESSION=x")
		}
		if runtime.GOOS == "windows" {
			cmd.Env = append(cmd.Env, "SystemRoot="+os.Getenv("SystemRoot"))
		}
		cmd.Stdin = strings.NewReader("")
		var stdout bytes.Buffer
		cmd.Stdout = &stdout
		_ = cmd.Run()
		return cmd.ProcessState.ExitCode(), stdout.String()
	}
}

const (
	keptUnauthenticated = `{"serverUrl":"https://vault.example.test","status":"unauthenticated"}`
	keptLocked          = `{"serverUrl":"https://vault.example.test","status":"locked"}`
	keptUnlocked        = `{"serverUrl":"https://vault.example.test","status":"unlocked"}`
)

// keptScenario answers the status by the login state, as bw does for a
// kept profile.
func keptScenario(version string) bwclitest.Scenario {
	return bwclitest.Scenario{Commands: map[string]bwclitest.Behavior{
		"--version": {Stdout: version + "\n"},
		"login":     {Stdout: "key"},
		"logout":    {Stdout: "You have logged out.\n"},
		"status": {Stdout: keptUnlocked,
			NoSession: &bwclitest.Behavior{Stdout: keptLocked},
			LoggedOut: &bwclitest.Behavior{Stdout: keptUnauthenticated}},
	}}
}

// A second run in the same data directory sees the login state the first
// left, logged in or logged out, takes the scenario written for it, and
// finds data.json as it was.
func TestFakeKeepsTheLoginStateAcrossRuns(t *testing.T) {
	data, work := t.TempDir(), t.TempDir()
	dataFile := filepath.Join(data, bwclitest.DataFile)
	if err := os.WriteFile(dataFile, []byte(`{"appId":"kept"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(dataFile)
	if err != nil {
		t.Fatal(err)
	}
	start := starter(t, data, work)

	// First run: logged out before the login, logged in after it, logged
	// out after the logout.
	if err := bwclitest.WriteScenario(data, keptScenario("2026.11.1")); err != nil {
		t.Fatal(err)
	}
	steps := []struct {
		session bool
		args    []string
		want    string
	}{
		{false, []string{"--version"}, "2026.11.1\n"},
		{false, []string{"status"}, keptUnauthenticated},
		{false, []string{"login", "--raw"}, "key"},
		{true, []string{"status"}, keptUnlocked},
		{false, []string{"status"}, keptLocked},
		{true, []string{"logout"}, "You have logged out.\n"},
		{false, []string{"status"}, keptUnauthenticated},
	}
	for _, s := range steps {
		if code, out := start(s.session, s.args...); code != 0 || out != s.want {
			t.Fatalf("first run, %v: %d %q, want %q", s.args, code, out, s.want)
		}
	}

	// Second run with a new scenario: still logged out.
	if err := bwclitest.WriteScenario(data, keptScenario("2026.12.0")); err != nil {
		t.Fatal(err)
	}
	if code, out := start(false, "--version"); code != 0 || out != "2026.12.0\n" {
		t.Fatalf("second run takes the old scenario: %d %q", code, out)
	}
	if code, out := start(false, "status"); code != 0 || out != keptUnauthenticated {
		t.Fatalf("second run before the login: %d %q", code, out)
	}
	// The second run is killed after its login.
	if code, _ := start(false, "login", "--raw"); code != 0 {
		t.Fatal("login failed")
	}

	// Third run: the profile is still logged in, and bw reports it locked
	// without the session key.
	if err := bwclitest.WriteScenario(data, keptScenario("2026.12.0")); err != nil {
		t.Fatal(err)
	}
	if code, out := start(false, "status"); code != 0 || out != keptLocked {
		t.Fatalf("third run before the login: %d %q", code, out)
	}
	// A failed logout keeps the login.
	failing := keptScenario("2026.12.0")
	failing.Commands["logout"] = bwclitest.Behavior{Exit: 1}
	if err := bwclitest.WriteScenario(data, failing); err != nil {
		t.Fatal(err)
	}
	if code, _ := start(false, "logout"); code != 1 {
		t.Fatalf("failing logout exit code %d", code)
	}
	if _, out := start(false, "status"); out != keptLocked {
		t.Fatalf("status after a failed logout: %q", out)
	}

	after, err := os.Stat(dataFile)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dataFile); string(b) != `{"appId":"kept"}` || !os.SameFile(before, after) {
		t.Errorf("data.json recreated or changed: %q", b)
	}
}

// A login that the server refused records no login, and a later login
// ends the state of a LogOut behavior.
func TestFakeLoginStateAfterARefusedLogin(t *testing.T) {
	data, work := t.TempDir(), t.TempDir()
	start := starter(t, data, work)
	s := keptScenario("2026.11.1")
	s.Commands["login"] = bwclitest.Behavior{Exit: 1}
	if err := bwclitest.WriteScenario(data, s); err != nil {
		t.Fatal(err)
	}
	start(false, "login", "--raw")
	if _, out := start(false, "status"); out != keptUnauthenticated {
		t.Fatalf("status after a refused login: %q", out)
	}
	s.Commands["login"] = bwclitest.Behavior{Stdout: "key"}
	s.Commands["list"] = bwclitest.Behavior{Exit: 1, LogOut: true}
	if err := bwclitest.WriteScenario(data, s); err != nil {
		t.Fatal(err)
	}
	start(false, "login", "--raw")
	start(true, "list", "items")
	if _, out := start(true, "status"); out != bwclitest.StatusUnauthenticated {
		t.Fatalf("status after LogOut: %q", out)
	}
	start(false, "login", "--raw")
	if _, out := start(true, "status"); out != keptUnlocked {
		t.Fatalf("status after a new login: %q", out)
	}
}
