package profile

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	testServer  = "https://vault.example.org"
	otherServer = "https://other.example.org"
)

// snapshot maps every path under root to "dir" or the SHA-256 of the file.
func snapshot(t *testing.T, root string) map[string]string {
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

// unchanged checks that the tree under root is the one of before, entry by
// entry and byte for byte.
func unchanged(t *testing.T, root string, before map[string]string) {
	t.Helper()
	after := snapshot(t, root)
	for path, sum := range before {
		if after[path] != sum {
			t.Errorf("%s changed or vanished", path)
		}
	}
	if len(after) != len(before) {
		t.Errorf("%d entries before, %d after", len(before), len(after))
	}
}

func testStore(t *testing.T) *Store {
	t.Helper()
	root := t.TempDir()
	return &Store{Location: filepath.Join(root, "state")}
}

func mustOpen(t *testing.T, s *Store, server string) *Profile {
	t.Helper()
	p, err := s.Open(server)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Release)
	return p
}

func gone(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("%s still exists: %v", path, err)
	}
}

func exists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); err != nil {
		t.Errorf("%s: %v", path, err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func emptyDirs(t *testing.T, dirs ...string) {
	t.Helper()
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Errorf("%s holds %d entries", dir, len(entries))
		}
	}
}

// blockRemoval makes the removal of the profile directory fail: on Unix
// the directory loses its write permission, on Windows a file inside it
// stays open. The cleanup undoes both.
func blockRemoval(t *testing.T, p *Profile) {
	t.Helper()
	if runtime.GOOS == "windows" {
		f, err := os.Create(filepath.Join(p.DataDir, "held-open"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return
	}
	if err := os.Chmod(p.Path, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(p.Path, 0o700) })
}

// Task 1.1: the name of a kept profile.

func TestSameServerWrittenDifferently(t *testing.T) {
	want, err := Name("https://vault.example.org")
	if err != nil {
		t.Fatal(err)
	}
	for _, address := range []string{
		"https://Vault.Example.org/",
		"https://vault.example.org:443",
		"https://VAULT.EXAMPLE.ORG:443/",
		"HTTPS://vault.example.org//",
	} {
		got, err := Name(address)
		if err != nil || got != want {
			t.Errorf("%s: got %q, %v, want %q", address, got, err, want)
		}
	}
}

func TestTwoServers(t *testing.T) {
	base, err := Name("https://vault.example.org")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{base: "https://vault.example.org"}
	for _, address := range []string{
		"https://vault.example.org:8443",
		"https://vault.example.org/vault",
		"https://vault.example.org/Vault",
		"https://other.example.org",
		"http://vault.example.org",
	} {
		got, err := Name(address)
		if err != nil {
			t.Fatalf("%s: %v", address, err)
		}
		if prev, ok := seen[got]; ok {
			t.Errorf("%s and %s share the name %s", address, prev, got)
		}
		seen[got] = address
	}
}

func TestNameForm(t *testing.T) {
	for _, address := range []string{
		"https://vault.example.org",
		"https://[::1]:8443/",
		"https://127.0.0.1",
		"https://xn--bcher-kva.example",
		"https://under_score.example:8443/a/b",
		"https://" + strings.Repeat("a", 200) + ".example",
	} {
		name, err := Name(address)
		if err != nil {
			t.Fatalf("%s: %v", address, err)
		}
		if !IsKeptName(name) {
			t.Errorf("%s: %q is not of the kept form", address, name)
		}
		for _, c := range name {
			// The characters that are valid in a file name on Linux,
			// macOS and Windows alike, and no trailing dot.
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '-' || c == '_') {
				t.Errorf("%s: %q holds %q", address, name, c)
			}
		}
		if strings.HasSuffix(name, ".") || len(name) > maxHostLength+1+hashDigits {
			t.Errorf("%s: %q", address, name)
		}
	}
	name, _ := Name("https://Vault.Example.org:8443/")
	if !strings.HasPrefix(name, "vault.example.org-") || len(name) != len("vault.example.org-")+hashDigits {
		t.Errorf("got %q", name)
	}
	if name, _ := Name("https://[::1]"); !strings.HasPrefix(name, "__1-") {
		t.Errorf("IPv6 host gives %q", name)
	}
}

func TestNormalizeServer(t *testing.T) {
	for in, want := range map[string]string{
		"https://Vault.Example.org/":     "https://vault.example.org",
		"https://vault.example.org:443":  "https://vault.example.org",
		"https://vault.example.org:8443": "https://vault.example.org:8443",
		"https://vault.example.org/a/":   "https://vault.example.org/a",
		"https://[::1]:443/":             "https://[::1]",
		"https://[::1]:8443":             "https://[::1]:8443",
	} {
		got, err := NormalizeServer(in)
		if err != nil || got != want {
			t.Errorf("%s: got %q, %v, want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "vault.example.org", "https://", "mailto:x@example.org", "://x"} {
		if _, err := NormalizeServer(bad); !errors.Is(err, ErrServer) {
			t.Errorf("%q: %v", bad, err)
		}
		if _, err := Name(bad); !errors.Is(err, ErrServer) {
			t.Errorf("name of %q: %v", bad, err)
		}
	}
	if !SameServer("https://vault.example.org/", "https://Vault.example.org:443") || SameServer(testServer, otherServer) || SameServer("", "") {
		t.Error("SameServer")
	}
}

// Task 1.2: the location. The default paths are tested per platform in
// the location_*_test.go files.

func TestPermissionsOnLinuxAndMacOS(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipped: Windows has no POSIX permissions, and access control lists are not set (non-goal)")
	}
	s := testStore(t)
	s.Location = filepath.Join(t.TempDir(), "state", "bw-takeout", "profiles")
	p := mustOpen(t, s, testServer)
	for _, dir := range []string{s.Location, filepath.Dir(s.Location), p.Path, p.DataDir, p.WorkDir} {
		fi, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0o700 {
			t.Errorf("%s has mode %v", dir, fi.Mode().Perm())
		}
	}
	fi, err := os.Stat(p.LockPath)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("lock file %v, %v", fi, err)
	}
}

// Task 1.4: open, keep and replace.

func TestFirstRunAgainstAServer(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	name, _ := Name(testServer)
	if p.Name != name || p.Path != filepath.Join(s.Location, name) || p.State != StateNew || p.Reason != "" {
		t.Fatalf("got %+v", p)
	}
	if p.DataDir != filepath.Join(p.Path, DataDirName) || p.WorkDir != filepath.Join(p.Path, WorkDirName) {
		t.Errorf("directories %s and %s", p.DataDir, p.WorkDir)
	}
	if p.LockPath != filepath.Join(s.Location, name+LockSuffix) {
		t.Errorf("lock %s", p.LockPath)
	}
	emptyDirs(t, p.DataDir, p.WorkDir)
	entries, err := os.ReadDir(p.Path)
	if err != nil || len(entries) != 2 {
		t.Errorf("profile holds %v, %v", entries, err)
	}
}

func TestSecondRunAgainstTheSameServer(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	writeFile(t, filepath.Join(p.DataDir, "data.json"), `{"appId":"x"}`)
	if kept, err := p.Teardown(func() bool { return true }); !kept || err != nil {
		t.Fatalf("kept %v, %v", kept, err)
	}
	before := snapshot(t, p.Path)
	q := mustOpen(t, s, "https://Vault.Example.org:443/")
	if q.Path != p.Path || q.State != StateReused {
		t.Fatalf("got %+v", q)
	}
	unchanged(t, q.Path, before)
	if b, err := os.ReadFile(filepath.Join(q.DataDir, "data.json")); err != nil || string(b) != `{"appId":"x"}` {
		t.Errorf("data file %q, %v", b, err)
	}
}

func TestTwoServersHaveTwoProfiles(t *testing.T) {
	s := testStore(t)
	a := mustOpen(t, s, testServer)
	b := mustOpen(t, s, otherServer)
	if a.Path == b.Path || a.LockPath == b.LockPath {
		t.Fatalf("same profile %s", a.Path)
	}
	exists(t, a.Path)
	exists(t, b.Path)
}

func TestFileLeftInTheWorkingDirectory(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	writeFile(t, filepath.Join(p.DataDir, "data.json"), "{}")
	p.Release()
	stray := filepath.Join(p.WorkDir, "core")
	writeFile(t, stray, "core file")
	q := mustOpen(t, s, testServer)
	if q.State != StateReplaced || q.Reason != ReasonWorkDir || q.Path != p.Path {
		t.Fatalf("got %+v", q)
	}
	gone(t, stray)
	emptyDirs(t, q.DataDir, q.WorkDir)
	exists(t, q.LockPath)
}

func TestIncompleteProfileIsReplaced(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	p.Release()
	if err := os.Remove(p.DataDir); err != nil {
		t.Fatal(err)
	}
	q := mustOpen(t, s, testServer)
	if q.State != StateReplaced || q.Reason != ReasonIncomplete {
		t.Fatalf("got %+v", q)
	}
	emptyDirs(t, q.DataDir, q.WorkDir)
}

func TestReplaceOnce(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	writeFile(t, filepath.Join(p.DataDir, "data.json"), "{}")
	if err := p.Replace(ReasonVersion); err != nil {
		t.Fatal(err)
	}
	if p.State != StateReplaced || p.Reason != ReasonVersion {
		t.Fatalf("got %+v", p)
	}
	emptyDirs(t, p.DataDir, p.WorkDir)
	writeFile(t, filepath.Join(p.DataDir, "data.json"), "{}")
	before := snapshot(t, p.Path)
	if err := p.Replace(ReasonStatus); !errors.Is(err, ErrReplaced) {
		t.Fatalf("second replacement: %v", err)
	}
	unchanged(t, p.Path, before)
	if p.Reason != ReasonVersion {
		t.Errorf("reason %s", p.Reason)
	}
	// The lock is still held after the replacement.
	if _, err := s.Open(testServer); !errors.Is(err, ErrInUse) {
		t.Errorf("open during the run: %v", err)
	}
}

func TestReplacementRemovalFails(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	writeFile(t, filepath.Join(p.DataDir, "data.json"), "{}")
	blockRemoval(t, p)
	err := p.Replace(ReasonVersion)
	var re *RemoveError
	if !errors.As(err, &re) || re.Path != p.Path || !strings.Contains(err.Error(), p.Path) {
		t.Fatalf("got %v", err)
	}
}

func TestOpenWithAProfileThatCannotBeRemoved(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	p.Release()
	writeFile(t, filepath.Join(p.WorkDir, "stray"), "x")
	blockRemoval(t, p)
	_, err := s.Open(testServer)
	var re *RemoveError
	if !errors.As(err, &re) || re.Path != p.Path {
		t.Fatalf("got %v", err)
	}
	// The lock was released with the failure.
	lockFree(t, p.LockPath)
}

func TestCreatedHook(t *testing.T) {
	s := testStore(t)
	var seen []State
	s.Created = func(p *Profile) error {
		seen = append(seen, p.State)
		return nil
	}
	p := mustOpen(t, s, testServer)
	if err := p.Replace(ReasonStatus); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || seen[0] != StateNew || seen[1] != StateReplaced {
		t.Errorf("hook saw %v", seen)
	}
	errHook := errors.New("hook")
	s.Created = func(*Profile) error { return errHook }
	if _, err := s.Open(otherServer); !errors.Is(err, errHook) {
		t.Errorf("got %v", err)
	}
	// The lock of the failed open was released.
	s.Created = nil
	mustOpen(t, s, otherServer)
}

func TestReplaceAfterRelease(t *testing.T) {
	p := mustOpen(t, testStore(t), testServer)
	p.Release()
	p.Release()
	if err := p.Replace(ReasonVersion); !errors.Is(err, ErrReleased) {
		t.Errorf("got %v", err)
	}
	exists(t, p.Path)
}

// Task 1.5: teardown.

// fillProfile writes what bw leaves in a profile after a run.
func fillProfile(t *testing.T, p *Profile) {
	t.Helper()
	writeFile(t, filepath.Join(p.DataDir, "data.json"), `{"tokens":"x"}`)
	if err := os.MkdirAll(filepath.Join(p.DataDir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(p.DataDir, "sub", "cache"), "cache")
}

func TestTeardownAfterASuccessfulRun(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	fillProfile(t, p)
	before := snapshot(t, p.Path)
	calls := 0
	kept, err := p.Teardown(func() bool {
		calls++
		return true
	})
	if !kept || err != nil || calls != 1 {
		t.Fatalf("kept %v, %v, %d logouts", kept, err, calls)
	}
	unchanged(t, p.Path, before)
	// The lock was released.
	mustOpen(t, s, testServer)
}

func TestTeardownLogoutFails(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	fillProfile(t, p)
	kept, err := p.Teardown(func() bool {
		// The logout runs while the profile still exists.
		exists(t, filepath.Join(p.DataDir, "data.json"))
		return false
	})
	if kept || err != nil {
		t.Fatalf("kept %v, %v", kept, err)
	}
	gone(t, p.Path)
	exists(t, s.Location)
	exists(t, p.LockPath)
	mustOpen(t, s, testServer)
}

func TestTeardownRemovalFails(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	fillProfile(t, p)
	blockRemoval(t, p)
	kept, err := p.Teardown(func() bool { return false })
	var re *RemoveError
	if kept || !errors.As(err, &re) || re.Path != p.Path || !strings.Contains(err.Error(), p.Path) {
		t.Fatalf("kept %v, %v", kept, err)
	}
}

func TestTeardownWithoutLogin(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	fillProfile(t, p)
	before := snapshot(t, p.Path)
	kept, err := p.Teardown(nil)
	if !kept || err != nil {
		t.Fatalf("kept %v, %v", kept, err)
	}
	unchanged(t, p.Path, before)
}

func TestTeardownWithAStrayFile(t *testing.T) {
	for _, logout := range []func() bool{nil, func() bool { return true }} {
		p := mustOpen(t, testStore(t), testServer)
		writeFile(t, filepath.Join(p.WorkDir, "core"), "core file")
		kept, err := p.Teardown(logout)
		if kept || err != nil {
			t.Fatalf("kept %v, %v", kept, err)
		}
		gone(t, p.Path)
	}
}

func TestNewProfile(t *testing.T) {
	p := mustOpen(t, testStore(t), testServer)
	if p.DataDir == p.WorkDir || filepath.Dir(p.DataDir) != p.Path || filepath.Dir(p.WorkDir) != p.Path {
		t.Fatalf("directories %s and %s", p.DataDir, p.WorkDir)
	}
	emptyDirs(t, p.DataDir, p.WorkDir)
}

// Review fix of 6 December 2026: a profile whose replacement could not be
// removed is not kept by teardown.
func TestTeardownAfterAFailedReplacement(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	errRemove := errors.New("injected removal error")
	s.RemoveAll = func(string) error { return errRemove }
	if err := p.Replace(ReasonVersion); !errors.Is(err, errRemove) {
		t.Fatalf("replace: %v", err)
	}
	kept, err := p.Teardown(nil)
	var re *RemoveError
	if kept || !errors.As(err, &re) || re.Path != p.Path {
		t.Fatalf("kept %v, %v", kept, err)
	}
}

// Review fix S1: a reused profile is set back to mode 0700 before it is
// used, and a profile whose mode cannot be set ends the open with its path.
func TestReusedProfileIsReadableByTheOwnerOnly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipped: Windows has no POSIX permissions, and access control lists are not set (non-goal)")
	}
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	writeFile(t, filepath.Join(p.DataDir, "data.json"), "{}")
	p.Release()
	for dir, mode := range map[string]fs.FileMode{p.Path: 0o755, p.DataDir: 0o777, p.WorkDir: 0o750} {
		if err := os.Chmod(dir, mode); err != nil {
			t.Fatal(err)
		}
	}
	q := mustOpen(t, s, testServer)
	if q.State != StateReused {
		t.Fatalf("state %s", q.State)
	}
	for _, dir := range []string{q.Path, q.DataDir, q.WorkDir} {
		fi, err := os.Stat(dir)
		if err != nil || fi.Mode().Perm() != 0o700 {
			t.Errorf("%s: %v, %v", dir, fi.Mode().Perm(), err)
		}
	}
	q.Release()

	errChmod := errors.New("injected chmod error")
	s.chmod = func(string, fs.FileMode) error { return errChmod }
	_, err := s.Open(testServer)
	if !errors.Is(err, errChmod) || !strings.Contains(err.Error(), p.Path) {
		t.Fatalf("got %v", err)
	}
	lockFree(t, p.LockPath)
}

// Review fix S1 of the second round: a reused profile in which an entry
// is not owned by the user, is a link or has a second hard link ends the
// open with the path of the entry, before bw starts. A profile in which
// every entry is the user's own opens as before.
func TestReusedProfileWithAForeignEntry(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipped: Windows has no POSIX owners and link counts are not checked (non-goal)")
	}
	for name, plant := range map[string]func(t *testing.T, p *Profile) string{
		"hard link": func(t *testing.T, p *Profile) string {
			data := filepath.Join(p.DataDir, "data.json")
			if err := os.Link(data, filepath.Join(t.TempDir(), "kept-by-another")); err != nil {
				t.Fatal(err)
			}
			return data
		},
		"symbolic link": func(t *testing.T, p *Profile) string {
			link := filepath.Join(p.DataDir, "cache.json")
			target := filepath.Join(t.TempDir(), "elsewhere")
			writeFile(t, target, "{}")
			if err := os.Symlink(target, link); err != nil {
				t.Fatal(err)
			}
			return link
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := testStore(t)
			p := mustOpen(t, s, testServer)
			writeFile(t, filepath.Join(p.DataDir, "data.json"), "{}")
			p.Release()
			path := plant(t, p)
			before := snapshot(t, p.Path)
			_, err := s.Open(testServer)
			if !errors.Is(err, ErrForeignEntry) || !strings.Contains(err.Error(), path) {
				t.Fatalf("got %v", err)
			}
			unchanged(t, p.Path, before)
			lockFree(t, p.LockPath)
		})
	}
	// Subdirectories and files of the user pass.
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	fillProfile(t, p)
	p.Release()
	if q := mustOpen(t, s, testServer); q.State != StateReused {
		t.Errorf("state %s", q.State)
	}
}

// Review fix C3 of the second round: a host whose first label is a
// reserved device name of Windows gets a leading underscore, so that the
// profile name and its lock file are valid file names on every Windows
// version. Other hosts keep their name.
func TestNameOfAHostWithAReservedWindowsName(t *testing.T) {
	for address, prefix := range map[string]string{
		"https://con.example.org":   "_con.example.org-",
		"https://NUL.lan:8443":      "_nul.lan-",
		"https://aux":               "_aux-",
		"https://com1.corp.example": "_com1.corp.example-",
		"https://lpt9.example":      "_lpt9.example-",
		"https://prn.example":       "_prn.example-",
		"https://console.example":   "console.example-",
		"https://com10.example":     "com10.example-",
		"https://my.con.example":    "my.con.example-",
	} {
		name, err := Name(address)
		if err != nil || !strings.HasPrefix(name, prefix) || !IsKeptName(name) {
			t.Errorf("%s: got %q, %v, want the prefix %q", address, name, err, prefix)
		}
	}
}
