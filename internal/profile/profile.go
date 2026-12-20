// Package profile holds the CLI profile of a run: the kept profile of the
// server, with one directory for the CLI data and one empty working
// directory for bw processes. A run opens the profile of its server under
// an exclusive lock, creates it when it is missing, keeps it after a
// logout that left bw logged out and removes it otherwise. A kept profile
// is used only when both directories exist and the working directory is
// empty, and the run's version and status queries confirm it; in every
// other case it is replaced by a new one, once per run. See the
// specification bw-profile.
//
// The package knows nothing about bw. It receives the logout as a function
// and never reads the content of a profile.
package profile

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

// Names inside a profile and the profile location.
const (
	// DataDirName is the directory for the CLI data inside a profile.
	DataDirName = "data"
	// WorkDirName is the working directory of bw processes inside a
	// profile.
	WorkDirName = "work"
	// LockSuffix ends the name of the lock file beside a profile
	// directory.
	LockSuffix = ".lock"
)

// dirMode is the mode of the location, the profile and its subdirectories.
const dirMode fs.FileMode = 0o700

// Errors of the package.
var (
	// ErrInUse is returned by Open when another run holds the lock of
	// the profile.
	ErrInUse = errors.New("another run is using the profile of this server")
	// ErrReleased is returned for a profile whose lock was released.
	ErrReleased = errors.New("the profile is no longer locked by this run")
	errLocked   = errors.New("locked")
)

// InUseError is the error of Open for a profile that another run holds.
// It names the server the run was given.
type InUseError struct {
	Server string
}

func (e *InUseError) Error() string {
	return "another run is using the profile of server " + e.Server
}

// Is makes errors.Is(err, ErrInUse) true.
func (e *InUseError) Is(target error) bool { return target == ErrInUse }

// Store opens the kept profiles of servers. The zero value uses the
// default location.
type Store struct {
	// Location is the directory that holds the kept profiles. Empty
	// takes DefaultLocation.
	Location string
	// RemoveAll removes a profile directory. Nil takes os.RemoveAll.
	// Tests keep what the fake bw recorded with it.
	RemoveAll func(path string) error
	// Created is called after a profile directory was created, new or as
	// a replacement, while the lock is held. Nil does nothing. Tests write
	// the scenario of the fake bw with it. An error ends Open or Replace.
	Created func(p *Profile) error

	// chmod replaces os.Chmod in the tests of this package.
	chmod func(name string, mode fs.FileMode) error
}

func (s *Store) location() (string, error) {
	loc := s.Location
	if loc == "" {
		var err error
		if loc, err = DefaultLocation(); err != nil {
			return "", err
		}
	}
	abs, err := filepath.Abs(loc)
	if err != nil {
		return "", fmt.Errorf("profile location: %w", err)
	}
	return abs, nil
}

// State says how a run came to its profile.
type State string

// The states of a profile before the login.
const (
	// StateNew: the run created the profile.
	StateNew State = "new"
	// StateReused: the run uses the profile an earlier run kept.
	StateReused State = "reused"
	// StateReplaced: the kept profile could not be used, and the run
	// removed it and created a new one with the same name.
	StateReplaced State = "replaced"
)

// Profile is the profile of the server of one run. It holds the lock of
// the profile until Teardown or Release.
type Profile struct {
	// Name is the name of the profile directory.
	Name string
	// Path is the absolute path of the profile directory.
	Path string
	// DataDir is the CLI data directory, for BITWARDENCLI_APPDATA_DIR.
	DataDir string
	// WorkDir is the empty working directory of bw processes.
	WorkDir string
	// LockPath is the absolute path of the lock file beside the profile
	// directory.
	LockPath string
	// State is StateNew, StateReused or StateReplaced.
	State State

	store *Store
	mu    sync.Mutex
	lock  *os.File
	// removeFailed is set when a removal of the replacement failed. The
	// directory is then in an unknown state and is not kept.
	removeFailed bool
}

// Open takes the lock of the profile of server and opens the profile. It
// creates the profile location when it is missing, with mode 0700. A
// missing profile is created with an empty data directory and an empty
// working directory, each with mode 0700. A kept profile that lacks one of
// its directories or whose working directory is not empty cannot be used
// and is replaced; any other kept profile is set back to mode 0700 and
// opened in state StateReused, for the run to confirm with bw. A lock that
// another run holds gives an *InUseError at once, before anything in the
// profile is read or changed.
func (s *Store) Open(server string) (*Profile, error) {
	name, err := Name(server)
	if err != nil {
		return nil, err
	}
	loc, err := s.location()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(loc, dirMode); err != nil {
		return nil, fmt.Errorf("create profile location: %w", err)
	}
	path := filepath.Join(loc, name)
	p := &Profile{
		Name:     name,
		Path:     path,
		DataDir:  filepath.Join(path, DataDirName),
		WorkDir:  filepath.Join(path, WorkDirName),
		LockPath: path + LockSuffix,
		store:    s,
	}
	f, err := os.OpenFile(p.LockPath, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open profile lock: %w", err)
	}
	if err := tryLock(f); err != nil {
		f.Close()
		if errors.Is(err, errLocked) {
			return nil, &InUseError{Server: server}
		}
		return nil, fmt.Errorf("lock profile: %w", err)
	}
	p.lock = f
	if err := p.open(); err != nil {
		p.Release()
		return nil, err
	}
	return p, nil
}

// open creates a missing profile, replaces a kept one that cannot be used
// and resets the mode of a kept one that can.
func (p *Profile) open() error {
	fi, err := os.Lstat(p.Path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		p.State = StateNew
		return p.create()
	case err != nil:
		return fmt.Errorf("open profile: %w", err)
	case !fi.IsDir() || !isDir(p.DataDir) || !isDir(p.WorkDir):
		p.State = StateReused
		return p.Replace()
	}
	empty, err := emptyDir(p.WorkDir)
	if err != nil {
		return fmt.Errorf("open profile: %w", err)
	}
	p.State = StateReused
	if !empty {
		return p.Replace()
	}
	return p.restrict()
}

// restrict sets a reused profile back to mode 0700 on systems with POSIX
// permissions, because every login writes tokens into it and its mode may
// have been widened since it was created (review of 6 December 2026,
// finding S1). A mode that cannot be set ends the open with the path.
func (p *Profile) restrict() error {
	if runtime.GOOS == "windows" {
		return nil
	}
	chmod := p.store.chmod
	if chmod == nil {
		chmod = os.Chmod
	}
	for _, dir := range []string{p.Path, p.DataDir, p.WorkDir} {
		if err := chmod(dir, dirMode); err != nil {
			return fmt.Errorf("set mode of profile %s: %w", dir, err)
		}
	}
	return nil
}

// create creates the profile directory and its two directories. A profile
// directory that this call created is removed again on a failure.
func (p *Profile) create() error {
	if err := os.Mkdir(p.Path, dirMode); err != nil {
		return fmt.Errorf("create profile: %w", err)
	}
	for _, dir := range []string{p.DataDir, p.WorkDir} {
		if err := os.Mkdir(dir, dirMode); err != nil {
			_ = os.RemoveAll(p.Path)
			return fmt.Errorf("create profile: %w", err)
		}
	}
	if p.store.Created != nil {
		if err := p.store.Created(p); err != nil {
			return err
		}
	}
	return nil
}

// Replace removes a kept profile that cannot be used, with everything in
// it, and creates a new, empty one with the same name, while the lock is
// held. The lock file stays. Callers replace only a profile in state
// StateReused, so a run replaces its profile at most once. A failed
// removal is a *RemoveError that names the directory.
func (p *Profile) Replace() error {
	p.mu.Lock()
	locked := p.lock != nil
	p.mu.Unlock()
	if !locked {
		return ErrReleased
	}
	p.State = StateReplaced
	if err := p.remove(); err != nil {
		p.removeFailed = true
		return err
	}
	return p.create()
}

func (p *Profile) remove() error {
	remove := p.store.RemoveAll
	if remove == nil {
		remove = os.RemoveAll
	}
	if err := remove(p.Path); err != nil {
		return &RemoveError{Path: p.Path, Err: err}
	}
	return nil
}

// Release releases the lock of the profile. It is safe to call more than
// once.
func (p *Profile) Release() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.lock == nil {
		return
	}
	_ = unlock(p.lock)
	_ = p.lock.Close()
	p.lock = nil
}

// RemoveError reports a profile directory that could not be removed.
type RemoveError struct {
	Path string
	Err  error
}

func (e *RemoveError) Error() string {
	return fmt.Sprintf("remove profile %s: %v", e.Path, e.Err)
}

func (e *RemoveError) Unwrap() error { return e.Err }

// Teardown calls logout if it is not nil, keeps or removes the profile and
// then releases the lock. The caller passes nil when no login
// was started. logout reports whether bw is logged out afterwards: the
// logout succeeded or bw reported that no login was left. The profile is
// kept when logout is nil or reported true, and its working directory is
// empty; otherwise it is removed with everything in it. A profile whose
// replacement could not be removed is removed again and never kept. kept
// reports the result. A removal error is a *RemoveError that names the
// directory.
func (p *Profile) Teardown(logout func() (loggedOut bool)) (kept bool, removeErr error) {
	defer p.Release()
	clean := true
	if logout != nil {
		clean = logout()
	}
	if clean && !p.removeFailed {
		if empty, err := emptyDir(p.WorkDir); err == nil && empty {
			return true, nil
		}
	}
	return false, p.remove()
}

func isDir(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.IsDir()
}

// emptyDir reports whether the directory holds no entry.
func emptyDir(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	_, err = f.Readdirnames(1)
	if errors.Is(err, io.EOF) {
		return true, nil
	}
	return false, err
}
