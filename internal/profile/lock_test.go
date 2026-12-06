package profile

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The lock tests start the test binary again as a helper process. The
// helper is selected in TestMain, so that it is no test of its own and
// reports no skip.
const (
	helperEnv  = "BW_TAKEOUT_PROFILE_LOCK_HELPER"
	helperHold = "hold"
	helperTry  = "try"
)

// noWait bounds the time a refused lock may take.
const noWait = 2 * time.Second

func TestMain(m *testing.M) {
	if mode := os.Getenv(helperEnv); mode != "" {
		os.Exit(lockHelper(mode, os.Args[len(os.Args)-1]))
	}
	os.Exit(m.Run())
}

// lockHelper is the helper process. In hold mode it takes the lock of the
// path, prints "locked" and waits until it is killed. In try mode it tries
// the lock once and exits with 0 when it got it, 3 when another holder
// refused it and 4 on any other error.
func lockHelper(mode, path string) int {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return 4
	}
	err = tryLock(f)
	switch {
	case errors.Is(err, errLocked):
		return 3
	case err != nil:
		return 4
	}
	if mode == helperHold {
		fmt.Println("locked")
		for {
			time.Sleep(time.Hour)
		}
	}
	return 0
}

func helper(t *testing.T, mode, path string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^$", path)
	cmd.Env = append(os.Environ(), helperEnv+"="+mode)
	return cmd
}

// holdInChild starts a helper that holds the lock and returns it once it
// has the lock.
func holdInChild(t *testing.T, path string) *exec.Cmd {
	t.Helper()
	cmd := helper(t, helperHold, path)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil || strings.TrimSpace(line) != "locked" {
		t.Fatalf("helper did not lock: %q, %v", line, err)
	}
	return cmd
}

// tryInChild returns the exit code of a helper that tries the lock once.
func tryInChild(t *testing.T, path string) int {
	t.Helper()
	start := time.Now()
	err := helper(t, helperTry, path).Run()
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("child took %v", d)
	}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exitErr):
		return exitErr.ExitCode()
	}
	t.Fatal(err)
	return -1
}

// lockFree checks that the lock of path can be taken and releases it again.
func lockFree(t *testing.T, path string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := tryLock(f); err != nil {
		t.Fatalf("lock of %s not free: %v", path, err)
	}
	if err := unlock(f); err != nil {
		t.Fatal(err)
	}
}

func refusedAtOnce(t *testing.T, s *Store, server string) {
	t.Helper()
	start := time.Now()
	_, err := s.Open(server)
	var ie *InUseError
	if !errors.Is(err, ErrInUse) || !errors.As(err, &ie) || ie.Server != server {
		t.Fatalf("got %v", err)
	}
	if !strings.Contains(err.Error(), server) {
		t.Errorf("error %q does not name the server", err)
	}
	if d := time.Since(start); d > noWait {
		t.Errorf("refusal took %v", d)
	}
}

func TestSecondLockInTheSameProcess(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	writeFile(t, filepath.Join(p.DataDir, "data.json"), "{}")
	before := snapshot(t, s.Location)
	refusedAtOnce(t, s, testServer)
	refusedAtOnce(t, s, "https://VAULT.example.org/")
	unchanged(t, s.Location, before)
	p.Release()
	q := mustOpen(t, s, testServer)
	if q.State != StateReused {
		t.Errorf("state %s", q.State)
	}
}

func TestSecondLockInAChildProcess(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	if code := tryInChild(t, p.LockPath); code != 3 {
		t.Fatalf("child got exit code %d, want the refusal 3", code)
	}
	p.Release()
	if code := tryInChild(t, p.LockPath); code != 0 {
		t.Fatalf("child got exit code %d after the release", code)
	}
}

func TestLockHeldByAChildProcess(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	writeFile(t, filepath.Join(p.DataDir, "data.json"), "{}")
	p.Release()
	child := holdInChild(t, p.LockPath)
	before := snapshot(t, s.Location)
	refusedAtOnce(t, s, testServer)
	unchanged(t, s.Location, before)
	// The lock after a killed run.
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	child.Wait()
	q := mustOpen(t, s, testServer)
	if q.State != StateReused {
		t.Errorf("state %s", q.State)
	}
}

func TestLocksOfTwoServers(t *testing.T) {
	s := testStore(t)
	mustOpen(t, s, testServer)
	name, _ := Name(otherServer)
	holdInChild(t, filepath.Join(s.Location, name+LockSuffix))
	// Each server's lock is held, by this process and by the child; the
	// other server's lock is free for both.
	refusedAtOnce(t, s, otherServer)
	refusedAtOnce(t, s, testServer)
	s2 := testStore(t)
	a := mustOpen(t, s2, testServer)
	b := mustOpen(t, s2, otherServer)
	if a.LockPath == b.LockPath {
		t.Fatal("same lock")
	}
}

func TestLockReleasedByTeardown(t *testing.T) {
	s := testStore(t)
	p := mustOpen(t, s, testServer)
	if _, err := p.Teardown(nil); err != nil {
		t.Fatal(err)
	}
	if code := tryInChild(t, p.LockPath); code != 0 {
		t.Fatalf("child got exit code %d after teardown", code)
	}
	lockFree(t, p.LockPath)
}
