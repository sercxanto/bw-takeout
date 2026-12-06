package run_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"filippo.io/age"

	"github.com/sercxanto/bw-takeout/internal/archive"
	"github.com/sercxanto/bw-takeout/internal/archive/archivetest"
	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
	"github.com/sercxanto/bw-takeout/internal/capture"
	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/crashdump"
	"github.com/sercxanto/bw-takeout/internal/manifest"
	"github.com/sercxanto/bw-takeout/internal/profile"
	"github.com/sercxanto/bw-takeout/internal/publish"
	"github.com/sercxanto/bw-takeout/internal/run"
)

// The tests run the real bwcli.Client against the fake bw of package
// bwclitest (design D11). The fake answers each command with one fixed
// behavior.

// fakePath is the fake bw, built once per package run.
var fakePath string

func TestMain(m *testing.M) {
	// A re-executed child of crashdump_test.go uses the fake of its
	// parent.
	if p := os.Getenv(helperFakeEnv); p != "" {
		fakePath = p
		os.Exit(m.Run())
	}
	dir, err := os.MkdirTemp("", "run-fake-")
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

const (
	// fakeKey is a synthetic session key of 88 base64 characters.
	fakeKey = "c3ludGhldGljLXNlc3Npb24ta2V5LXN5bnRoZXRpYy1zZXNzaW9uLWtleS1zeW50aGV0aWMtc2Vzc2lvbi0wMQ=="

	fakeServer  = "https://vault.example.test"
	fakeEmail   = "backup-user@example.test"
	fakeUser    = "a0000000-0000-4000-8000-000000000001"
	fakeVersion = "2026.10.1"

	// The fake writes this last sync time. The clock of the run reads
	// fakeSyncStart, 40 milliseconds earlier.
	fakeLastSync = "2026-11-17T10:00:00.040Z"
	// staleLastSync lies before fakeSyncStart.
	staleLastSync = "2026-11-17T09:59:59.000Z"

	premiumSentence = "Premium status is required to use this feature.\n"

	cmdVersion = "--version"
	cmdServer  = "config server " + fakeServer
	cmdLogin   = "login --raw"
	cmdSync    = "sync --force --raw"
	cmdStatus  = "status"
	cmdLogout  = "logout"
)

var fakeSyncStart = time.Date(2026, 11, 17, 10, 0, 0, 0, time.UTC)

// stderrSentinel is a sentinel value every fake command except the login
// writes to standard error. It contains the fixture marker.
var stderrSentinel = ct.Marker + "-stderr-of-bw"

func statusBehavior(lastSync, server, email string) bwclitest.Behavior {
	return bwclitest.Behavior{Stdout: `{"serverUrl":` + jsonString(server) + `,"lastSync":"` + lastSync +
		`","userEmail":` + jsonString(email) + `,"userId":"` + fakeUser + `","status":"unlocked"}`,
		Stderr: stderrSentinel}
}

func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func attachmentCommand(itemID, attachmentID string) string {
	return "get attachment " + attachmentID + " --itemid " + itemID + " --raw"
}

// scenarioOf answers every command of a run with the documents and the
// attachments of the fixture.
func scenarioOf(t *testing.T, f *ct.Fixture) bwclitest.Scenario {
	t.Helper()
	in := f.Input(t)
	s := bwclitest.Scenario{Commands: map[string]bwclitest.Behavior{
		cmdVersion:                             {Stdout: fakeVersion + "\n", Stderr: stderrSentinel},
		"config":                               {Stdout: "Saved setting `config`.\n", Stderr: stderrSentinel},
		"login":                                {Stdout: fakeKey},
		cmdSync:                                {Stdout: "Syncing complete.\n", Stderr: stderrSentinel},
		cmdStatus:                              statusBehavior(fakeLastSync, fakeServer, fakeEmail),
		"export --format json --raw":           {Stdout: string(in.PlaintextExport), Stderr: stderrSentinel},
		"export --format encrypted_json --raw": {Stdout: string(in.EncryptedExport), Stderr: stderrSentinel},
		"list items --raw":                     {Stdout: string(in.ItemList), Stderr: stderrSentinel},
		"list items --archived --raw":          {Stdout: string(in.ArchivedItemList), Stderr: stderrSentinel},
		cmdLogout:                              {Stdout: "You have logged out.\n", Stderr: stderrSentinel},
	}}
	for _, a := range f.Attachments {
		s.Commands[attachmentCommand(a.ItemID, a.AttachmentID)] = bwclitest.Behavior{Stdout: string(a.Content), Stderr: stderrSentinel}
	}
	return s
}

type fakeTerminal struct{}

func (fakeTerminal) IsTerminal() bool    { return true }
func (fakeTerminal) SaveState() error    { return nil }
func (fakeTerminal) RestoreState() error { return nil }

// call is one call of the recording progress.
type call struct {
	kind      string
	setup     run.Setup
	leftovers run.Leftovers
	source    manifest.Source
	planned   int
	position  int
	total     int
	download  capture.Download
	interrupt run.Interrupt
}

// recorder is a Progress that records its calls.
type recorder struct {
	mu    sync.Mutex
	calls []call
	// on is called after each recorded call, outside the lock.
	on func(call)
}

func (r *recorder) add(c call) {
	r.mu.Lock()
	r.calls = append(r.calls, c)
	on := r.on
	r.mu.Unlock()
	if on != nil {
		on(c)
	}
}

// waitFor waits until n calls of kind were recorded.
func (r *recorder) waitFor(t *testing.T, kind string, n int) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if len(r.all(kind)) >= n {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Errorf("fewer than %d %s calls", n, kind)
}

func (r *recorder) Setup(s run.Setup)         { r.add(call{kind: "setup", setup: s}) }
func (r *recorder) Leftovers(l run.Leftovers) { r.add(call{kind: "leftovers", leftovers: l}) }
func (r *recorder) Snapshot(s manifest.Source, planned int) {
	r.add(call{kind: "snapshot", source: s, planned: planned})
}
func (r *recorder) Attachment(position, total int, d capture.Download) {
	r.add(call{kind: "attachment", position: position, total: total, download: d})
}
func (r *recorder) Interrupted(i run.Interrupt) { r.add(call{kind: "interrupted", interrupt: i}) }

func (r *recorder) all(kind string) []call {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []call
	for _, c := range r.calls {
		if c.kind == kind {
			out = append(out, c)
		}
	}
	return out
}

// env is the environment of runs against the fake: a profile location, a
// target, a recipients file with the test identity, and the dependencies
// of the run. Several runs in one env share the profile location, so the
// later ones find the profile the earlier ones kept.
type env struct {
	t          *testing.T
	root       string
	location   string
	former     string
	store      *profile.Store
	target     string
	recipients string
	id         *age.X25519Identity
	scenario   bwclitest.Scenario
	// replacement, if set, is the scenario of a profile that a run
	// replaces. Without it, the replacement gets scenario.
	replacement *bwclitest.Scenario
	progress    *recorder
	signals     chan os.Signal
	cfg         run.Config
	deps        run.Deps

	mu sync.Mutex
	// profiles holds the profile of each run that opened one.
	profiles []*profile.Profile
	// dataDirs are the data directories the runs used, each once.
	dataDirs []string
	// archived are the directories that hold the record files of the
	// fake moved out of a profile before its removal, in order.
	archived []string
	// onProfile is called with each new or replaced profile once the
	// scenario is written.
	onProfile func(p *profile.Profile)
	// limitCalls counts the calls of the recording LimitCrashDumps, and
	// limitErr is what it returns.
	limitCalls int
	limitErr   error
}

func newEnv(t *testing.T, s bwclitest.Scenario) *env {
	t.Helper()
	root := t.TempDir()
	e := &env{
		t: t, root: root,
		location:   filepath.Join(root, "profiles"),
		former:     filepath.Join(root, "cache", "profiles"),
		target:     filepath.Join(root, "target"),
		recipients: filepath.Join(root, "recipients.txt"),
		id:         archivetest.NewKey(t),
		scenario:   s,
		progress:   &recorder{},
		signals:    make(chan os.Signal, 4),
	}
	if err := os.Mkdir(e.target, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(e.recipients, []byte("# test recipient\n"+e.id.Recipient().String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { null.Close() })
	loginErr, err := os.Create(filepath.Join(root, "login-stderr"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { loginErr.Close() })
	e.store = &profile.Store{Location: e.location, FormerLocation: e.former, Now: func() time.Time { return fakeSyncStart },
		RemoveAll: e.removeAll, Created: e.created}
	e.cfg = run.Config{Server: fakeServer, Target: e.target, RecipientsFile: e.recipients, BW: fakePath}
	e.deps = run.Deps{
		OpenProfile: e.openProfile,
		Leftovers:   e.store.Leftovers,
		Terminal:    fakeTerminal{},
		Stdin:       null,
		Stderr:      loginErr,
		Signals:     e.signals,
		Now:         func() time.Time { return fakeSyncStart },
		Wait:        func(ctx context.Context, d time.Duration) error { return ctx.Err() },
		LogoutLimit: 5 * time.Second,
		Progress:    e.progress,
		// No in-process test lowers the limits of the test binary. The
		// real path runs in a child process (crashdump_test.go).
		LimitCrashDumps: e.recordLimit,
	}
	return e
}

// recordLimit is the recording LimitCrashDumps of the in-process tests. It
// returns the protection the real function gives on this platform, or
// limitErr.
func (e *env) recordLimit() (crashdump.Protection, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.limitCalls++
	if e.limitErr != nil {
		return crashdump.Protection{}, e.limitErr
	}
	return platformProtection(), nil
}

// platformProtection is what crashdump.Limit gives on this platform when it
// succeeds.
func platformProtection() crashdump.Protection {
	return crashdump.Protection{CoreLimit: runtime.GOOS != "windows", NotDumpable: runtime.GOOS == "linux"}
}

// openProfile opens the profile through the store. A reused profile gets
// the scenario of this run; a new or replaced one got it from created.
func (e *env) openProfile(server string) (*profile.Profile, error) {
	p, err := e.store.Open(server)
	if err != nil {
		return nil, err
	}
	if p.State == profile.StateReused {
		if err := e.useDataDir(p, e.scenario); err != nil {
			p.Release()
			return nil, err
		}
	}
	e.mu.Lock()
	e.profiles = append(e.profiles, p)
	e.mu.Unlock()
	return p, nil
}

// created writes the scenario into a new or replaced profile.
func (e *env) created(p *profile.Profile) error {
	s := e.scenario
	if p.State == profile.StateReplaced && e.replacement != nil {
		s = *e.replacement
	}
	if err := e.useDataDir(p, s); err != nil {
		return err
	}
	if e.onProfile != nil {
		e.onProfile(p)
	}
	return nil
}

func (e *env) useDataDir(p *profile.Profile, s bwclitest.Scenario) error {
	if err := bwclitest.WriteScenario(p.DataDir, s); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, d := range e.dataDirs {
		if d == p.DataDir {
			return nil
		}
	}
	e.dataDirs = append(e.dataDirs, p.DataDir)
	return nil
}

// removeAll moves the record file of the fake out of the profile before
// it removes the profile, so that the records survive the removal.
func (e *env) removeAll(path string) error {
	rec := filepath.Join(path, profile.DataDirName, bwclitest.RecordFile)
	if _, err := os.Stat(rec); err == nil {
		e.mu.Lock()
		dst := filepath.Join(e.root, fmt.Sprintf("records-%d", len(e.archived)))
		e.archived = append(e.archived, dst)
		e.mu.Unlock()
		if err := os.Mkdir(dst, 0o700); err != nil {
			return err
		}
		if err := os.Rename(rec, filepath.Join(dst, bwclitest.RecordFile)); err != nil {
			return err
		}
	}
	return os.RemoveAll(path)
}

// records returns the records of the fake: those of removed profiles,
// then those of the data directories that still exist.
func (e *env) records() []bwclitest.Record {
	e.t.Helper()
	e.mu.Lock()
	dirs := append(append([]string(nil), e.archived...), e.dataDirs...)
	e.mu.Unlock()
	var out []bwclitest.Record
	for _, d := range dirs {
		recs, err := bwclitest.ReadRecords(d)
		if err != nil {
			e.t.Fatal(err)
		}
		out = append(out, recs...)
	}
	return out
}

func (e *env) run() *run.Outcome {
	e.t.Helper()
	o := run.Run(e.cfg, e.deps)
	if o.Failure != nil {
		e.t.Logf("run ended in %s", o.Failure)
	}
	return o
}

// profile returns the only profile of the runs.
func (e *env) profile() *profile.Profile {
	e.t.Helper()
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.profiles) != 1 {
		e.t.Fatalf("%d profiles opened, want 1", len(e.profiles))
	}
	return e.profiles[0]
}

// commands returns the argument lists of the fake starts, joined by
// spaces. No data directory means no start.
func (e *env) commands() []string {
	e.t.Helper()
	var out []string
	for _, r := range e.records() {
		out = append(out, strings.Join(r.Args, " "))
	}
	return out
}

// waitForCommand waits until the fake has recorded the start of cmd.
func (e *env) waitForCommand(cmd string) {
	e.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		e.mu.Lock()
		dirs := append([]string(nil), e.dataDirs...)
		e.mu.Unlock()
		for _, d := range dirs {
			recs, _ := bwclitest.ReadRecords(d)
			for _, r := range recs {
				if strings.Join(r.Args, " ") == cmd {
					return
				}
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	e.t.Errorf("the fake never started %q", cmd)
}

func countOf(cmds []string, cmd string) int {
	n := 0
	for _, c := range cmds {
		if c == cmd {
			n++
		}
	}
	return n
}

// wantNoProcessNoProfile checks that no bw was started and no profile was
// opened or created.
func (e *env) wantNoProcessNoProfile() {
	e.t.Helper()
	if cmds := e.commands(); len(cmds) != 0 {
		e.t.Errorf("bw started: %v", cmds)
	}
	e.mu.Lock()
	n := len(e.profiles)
	e.mu.Unlock()
	if n != 0 {
		e.t.Errorf("%d profiles opened", n)
	}
	entries, err := os.ReadDir(e.location)
	if err == nil && len(entries) != 0 {
		e.t.Errorf("profile location holds %d entries", len(entries))
	}
}

// lastProfile returns the profile of the last run that opened one.
func (e *env) lastProfile() *profile.Profile {
	e.t.Helper()
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.profiles) == 0 {
		e.t.Fatal("no profile opened")
	}
	return e.profiles[len(e.profiles)-1]
}

func (e *env) wantProfileRemoved() {
	e.t.Helper()
	p := e.lastProfile()
	if _, err := os.Lstat(p.Path); !os.IsNotExist(err) {
		e.t.Errorf("profile directory %s still exists (%v)", p.Path, err)
	}
}

// wantProfileKept checks that the profile directory of the runs still
// exists with its data file, and that its lock is free.
func (e *env) wantProfileKept() {
	e.t.Helper()
	p := e.lastProfile()
	if _, err := os.Stat(filepath.Join(p.DataDir, bwclitest.DataFile)); err != nil {
		e.t.Errorf("profile %s not kept: %v", p.Path, err)
	}
	e.wantUnlocked()
}

// wantUnlocked checks that no run holds the lock of the profile of the
// server.
func (e *env) wantUnlocked() {
	e.t.Helper()
	p, err := (&profile.Store{Location: e.location, FormerLocation: e.former}).Open(fakeServer)
	if errors.Is(err, profile.ErrInUse) {
		e.t.Error("profile still locked")
		return
	}
	if err == nil {
		p.Release()
	}
}

// targetEntries lists the names in the target directory.
func (e *env) targetEntries() []string {
	e.t.Helper()
	entries, err := os.ReadDir(e.target)
	if err != nil {
		e.t.Fatal(err)
	}
	var names []string
	for _, x := range entries {
		names = append(names, x.Name())
	}
	return names
}

// open reads the published archive with the test identity.
func (e *env) open(p *publish.Published) (*manifest.Manifest, map[string][]byte) {
	e.t.Helper()
	raw, err := os.ReadFile(filepath.Join(p.Path, publish.ArchiveName))
	if err != nil {
		e.t.Fatal(err)
	}
	got := map[string][]byte{}
	m, err := archive.Read(bytes.NewReader(raw), []age.Identity{e.id}, func(path string, r io.Reader) error {
		c, err := io.ReadAll(r)
		got[path] = c
		return err
	})
	if err != nil {
		e.t.Fatalf("read archive: %v", err)
	}
	return m, got
}

// hashTree hashes every file below root, as the tests of cmd/bw-takeout
// do.
func hashTree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			out[rel] = "dir"
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		out[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sameTree(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// emptyTempDir points the temporary directory of the process at a new
// empty directory and returns it.
func emptyTempDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "tmp")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, dir)
	}
	return dir
}

func fileSHA256(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestSetupSmoke(t *testing.T) {
	e := newEnv(t, scenarioOf(t, ct.Intact(t)))
	p, err := e.deps.OpenProfile(fakeServer)
	if err != nil {
		t.Fatal(err)
	}
	c, err := bwcli.New(bwcli.Config{Executable: fakePath, DataDir: p.DataDir, WorkDir: p.WorkDir})
	if err != nil {
		t.Fatal(err)
	}
	id, err := c.Version(context.Background())
	if err != nil || id.Version != fakeVersion || id.SHA256 != fileSHA256(t, fakePath) {
		t.Fatalf("version %+v, %v", id, err)
	}
	if cmds := e.commands(); len(cmds) != 1 || cmds[0] != cmdVersion {
		t.Fatalf("commands %v", cmds)
	}
	if _, err := p.Teardown(nil); err != nil {
		t.Fatal(err)
	}
	if e.archived != nil {
		t.Errorf("records archived: %v", e.archived)
	}
}
