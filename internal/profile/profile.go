// Package profile holds the CLI profile of a run: the kept profile of the
// server, with one directory for the CLI data and one empty working
// directory for bw processes. A run opens the profile of its server under
// an exclusive lock, creates it when it is missing, keeps it after a
// logout that left bw logged out and removes it otherwise. Profile
// directories of earlier versions, one per run, are listed as leftovers and
// never touched. See the design of the change reuse-cli-profile, decisions
// D2 to D8, and the specification bw-profile.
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
	"regexp"
	"runtime"
	"sort"
	"sync"
	"time"
)

// Names inside a profile and the profile location.
const (
	// NamePrefix starts the name of a profile of the per-run form of
	// earlier versions.
	NamePrefix = "profile-"
	// DataDirName is the directory for the CLI data inside a profile.
	DataDirName = "data"
	// WorkDirName is the working directory of bw processes inside a
	// profile.
	WorkDirName = "work"
	// LockSuffix ends the name of the lock file beside a profile
	// directory.
	LockSuffix = ".lock"
	timeLayout = "20060102T150405Z"
)

// dirMode is the mode of the location, the profile and its subdirectories.
const dirMode fs.FileMode = 0o700

var perRunPattern = regexp.MustCompile(`^` + NamePrefix + `(\d{8}T\d{6}Z)-[0-9a-f]{8}$`)

// Errors of the package.
var (
	// ErrInUse is returned by Open when another run holds the lock of
	// the profile.
	ErrInUse = errors.New("another run is using the profile of this server")
	// ErrReplaced is returned by Replace for a profile that was replaced
	// once already in this run.
	ErrReplaced = errors.New("the profile was replaced once already")
	// ErrForeignEntry is returned by Open for a kept profile that holds an
	// entry that is not the user's own: owned by another user, a link,
	// or a file with a second hard link. The run then ends before bw.
	ErrForeignEntry = errors.New("profile entry not owned by this user alone")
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

// ParseName returns the creation time in the name of a profile of the
// per-run form. ok is false for any other name.
func ParseName(name string) (created time.Time, ok bool) {
	m := perRunPattern.FindStringSubmatch(name)
	if m == nil {
		return time.Time{}, false
	}
	t, err := time.Parse(timeLayout, m[1])
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// FormerLocation returns bw-takeout/profiles under the user cache
// directory of the system, where earlier versions created one profile per
// run.
func FormerLocation() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("former profile location: %w", err)
	}
	return filepath.Join(dir, "bw-takeout", "profiles"), nil
}

// Store opens the kept profiles of servers and lists leftovers. The zero
// value uses the default locations and the system clock.
type Store struct {
	// Location is the directory that holds the kept profiles. Empty
	// takes DefaultLocation.
	Location string
	// FormerLocation is the directory in which earlier versions created
	// one profile per run. Empty takes the function FormerLocation.
	FormerLocation string
	// Now returns the time against which the age of a leftover is
	// measured. Nil takes time.Now.
	Now func() time.Time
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

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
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

func (s *Store) formerLocation() (string, error) {
	loc := s.FormerLocation
	if loc == "" {
		var err error
		if loc, err = FormerLocation(); err != nil {
			return "", err
		}
	}
	abs, err := filepath.Abs(loc)
	if err != nil {
		return "", fmt.Errorf("former profile location: %w", err)
	}
	return abs, nil
}

// State says how a run came to its profile.
type State string

// The states of a profile before the login (design D9).
const (
	// StateNew: the run created the profile.
	StateNew State = "new"
	// StateReused: the run uses the profile an earlier run kept.
	StateReused State = "reused"
	// StateReplaced: the run removed the kept profile and created a new
	// one with the same name.
	StateReplaced State = "replaced"
)

// Reason says why a kept profile was replaced (design D8).
type Reason string

// The reasons of a replacement.
const (
	ReasonIncomplete    Reason = "the profile directory was incomplete"
	ReasonWorkDir       Reason = "the working directory was not empty"
	ReasonVersion       Reason = "the version query failed with it"
	ReasonStatus        Reason = "the status query failed with it"
	ReasonStillLoggedIn Reason = "it stayed logged in after the logout"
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
	// Reason is the reason of a replacement.
	Reason Reason

	store *Store
	mu    sync.Mutex
	lock  *os.File
	// removeFailed is set when a removal of the replacement failed. The
	// directory is then in an unknown state and is not kept.
	removeFailed bool
}

// Open takes the lock of the profile of server and opens the profile
// (design D4 and D8). It creates the profile location when it is missing,
// with mode 0700. A missing profile is created with an empty data
// directory and an empty working directory, each with mode 0700. A kept
// profile keeps its data directory; one whose working directory is not
// empty or that lacks one of its directories is replaced. A lock that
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
		return p.Replace(ReasonIncomplete)
	}
	empty, err := emptyDir(p.WorkDir)
	if err != nil {
		return fmt.Errorf("open profile: %w", err)
	}
	p.State = StateReused
	if !empty {
		return p.Replace(ReasonWorkDir)
	}
	if err := checkOwned(p.Path); err != nil {
		return err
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

// Replace removes the profile directory with everything in it and creates
// a new, empty one with the same name, while the lock is held (design D8).
// The lock file stays. A profile is replaced at most once: a second call
// returns ErrReplaced and changes nothing. A failed removal is a
// *RemoveError that names the directory.
func (p *Profile) Replace(reason Reason) error {
	p.mu.Lock()
	locked := p.lock != nil
	p.mu.Unlock()
	if !locked {
		return ErrReleased
	}
	if p.State == StateReplaced {
		return ErrReplaced
	}
	p.State, p.Reason = StateReplaced, reason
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
// then releases the lock (design D7). The caller passes nil when no login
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

// Leftover is a profile directory of the per-run form of an earlier
// version.
type Leftover struct {
	Name string
	// Path is the absolute path of the directory.
	Path string
	// Age is the time since the creation time in the name.
	Age time.Duration
}

// Leftovers returns the profile directories of the per-run form in the
// profile location and in the former location, with their age, sorted by
// name and then by path. Kept profiles, lock files and any other entry are
// not listed. A missing location gives no leftovers. The listing reads only
// the directory entries and changes nothing. An error names the location
// that could not be listed; the leftovers of the other one are still
// returned.
func (s *Store) Leftovers() ([]Leftover, error) {
	var locs []string
	var errs []error
	for _, f := range []func() (string, error){s.location, s.formerLocation} {
		loc, err := f()
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if len(locs) == 1 && locs[0] == loc {
			// On Windows the former location is the profile location.
			continue
		}
		locs = append(locs, loc)
	}
	now := s.now()
	var out []Leftover
	for _, loc := range locs {
		entries, err := os.ReadDir(loc)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("list profile location %s: %w", loc, err))
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			created, ok := ParseName(e.Name())
			if !ok {
				continue
			}
			out = append(out, Leftover{Name: e.Name(), Path: filepath.Join(loc, e.Name()), Age: now.Sub(created)})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Path < out[j].Path
	})
	return out, errors.Join(errs...)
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
