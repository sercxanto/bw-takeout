package run

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/sercxanto/bw-takeout/internal/archive"
	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/capture"
	"github.com/sercxanto/bw-takeout/internal/collect"
	"github.com/sercxanto/bw-takeout/internal/crashdump"
	"github.com/sercxanto/bw-takeout/internal/manifest"
	"github.com/sercxanto/bw-takeout/internal/profile"
	"github.com/sercxanto/bw-takeout/internal/publish"
	"github.com/sercxanto/bw-takeout/internal/verify"
)

// The causes that tell the two ends of a cancelled logout apart (design
// D5). The class of the bwcli failure is cancelled in both cases.
var (
	errLogoutLimit   = errors.New("logout limit reached")
	errLogoutSkipped = errors.New("logout skipped by an interrupt")
)

// loginAttempts is the largest number of login attempts of a run (design D4
// of the change login-retry).
const loginAttempts = 3

// system is the operating system of the run. The tests of this package
// replace it.
var system = runtime.GOOS

// snapshotTaken lets the tests of this package see the snapshot, to check
// that its documents were wiped.
var snapshotTaken = func(*collect.Snapshot) {}

// logoutReturned lets the tests of this package act between the end of the
// logout and the removal of the profile.
var logoutReturned = func(*runner) {}

// Run makes one backup and returns its outcome. It never panics on a
// failure of a step and always tears down what it created.
func Run(cfg Config, d Deps) *Outcome {
	d = d.withDefaults()
	r := &runner{cfg: cfg, d: d, o: &Outcome{}}
	r.ctx, r.cancelRun = context.WithCancel(context.Background())
	r.teardownBase, r.cancelTeardown = context.WithCancelCause(context.Background())
	stop := r.watchSignals()
	r.run()
	stop()
	r.cancelRun()
	r.cancelTeardown(nil)
	r.mu.Lock()
	r.o.Interrupted, r.o.InterruptedIn = r.interrupted, r.interruptedIn
	r.mu.Unlock()
	return r.o
}

func (d Deps) withDefaults() Deps {
	if d.OpenProfile == nil || d.Leftovers == nil {
		s := &profile.Store{}
		if d.OpenProfile == nil {
			d.OpenProfile = s.Open
		}
		if d.Leftovers == nil {
			d.Leftovers = s.Leftovers
		}
	}
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Publisher == nil {
		d.Publisher = &publish.Publisher{}
	}
	// The question after a refused login uses the streams of the login, so
	// they have the defaults of bwcli.
	if d.Stdin == nil {
		d.Stdin = os.Stdin
	}
	if d.Stderr == nil {
		d.Stderr = os.Stderr
	}
	if d.LogoutLimit <= 0 {
		d.LogoutLimit = DefaultLogoutLimit
	}
	if d.Progress == nil {
		d.Progress = discard{}
	}
	if d.LimitCrashDumps == nil {
		d.LimitCrashDumps = crashdump.Limit
	}
	return d
}

type runner struct {
	cfg Config
	d   Deps
	o   *Outcome

	ctx            context.Context
	cancelRun      context.CancelFunc
	teardownBase   context.Context
	cancelTeardown context.CancelCauseFunc

	// mu guards the fields the signal goroutine shares.
	mu            sync.Mutex
	phase         Phase
	interrupted   bool
	interruptedIn Phase
	inTeardown    bool
	logoutDone    bool
	logoutSkipped bool

	recipients []string
	bwPath     string
	caFile     string

	// loginLeft is set while the kept profile may hold a login that an
	// earlier run left behind. Teardown then removes the profile.
	loginLeft bool
}

// watchSignals starts the goroutine of design D6 and returns the function
// that stops it.
func (r *runner) watchSignals() (stop func()) {
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		signals := r.d.Signals
		for {
			select {
			case <-done:
				return
			case _, ok := <-signals:
				if !ok {
					signals = nil
					continue
				}
				r.signal()
			}
		}
	}()
	return func() {
		close(done)
		wg.Wait()
	}
}

// signal handles one signal (design D6).
func (r *runner) signal() {
	r.mu.Lock()
	defer r.mu.Unlock()
	first := !r.interrupted
	if first {
		r.interruptedIn = r.phase
	}
	r.interrupted = true
	r.cancelRun()
	if first && !r.inTeardown {
		r.d.Progress.Interrupted(Interrupt{LogoutLimit: r.d.LogoutLimit})
		return
	}
	// A logout that has ended, or none at all, cannot be skipped.
	if !r.logoutSkipped && !r.logoutDone {
		r.logoutSkipped = true
		r.cancelTeardown(errLogoutSkipped)
		r.d.Progress.Interrupted(Interrupt{LogoutSkipped: true, LogoutLimit: r.d.LogoutLimit})
	}
}

// at records the phase the run has reached.
func (r *runner) at(p Phase) {
	r.mu.Lock()
	r.phase = p
	r.mu.Unlock()
}

func (r *runner) current() Phase {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.phase
}

func (r *runner) fail(phase Phase, err error) {
	r.mu.Lock()
	after := r.interrupted
	r.mu.Unlock()
	r.o.Failure = &Failure{Phase: phase, Err: err, AfterInterrupt: after}
}

func (r *runner) run() {
	// A panic is recorded without its value, which could hold vault
	// content. After the profile exists, the deferred teardown below
	// recovers it first and still tears down.
	defer func() {
		if recover() != nil {
			r.fail(r.current(), ErrInternal)
		}
	}()
	r.at(PhaseChecks)
	if err := r.check(); err != nil {
		r.fail(PhaseChecks, err)
		return
	}
	if r.ctx.Err() != nil {
		r.fail(PhaseChecks, ErrInterrupted)
		return
	}
	// The lock comes before anything of the profile is read or changed,
	// and a lock held by another run ends the run before any bw process
	// (design D4 and D5 of the change reuse-cli-profile).
	r.at(PhaseProfile)
	p, err := r.d.OpenProfile(r.cfg.Server)
	if err != nil {
		r.fail(PhaseProfile, err)
		return
	}
	r.o.ProfileOpened = true
	r.o.Leftovers.Profiles, r.o.Leftovers.ProfilesErr = r.d.Leftovers()

	var client *bwcli.Client
	loginStarted := false
	defer func() {
		// Recorded before teardown changes the phase.
		if recover() != nil {
			r.fail(r.current(), ErrInternal)
		}
		r.teardown(p, client, loginStarted)
	}()
	var phase Phase
	client, phase, err = r.prepare(p)
	ps := &r.o.Setup.Profile
	ps.Path, ps.State, ps.Reason = p.Path, p.State, p.Reason
	r.d.Progress.Setup(r.o.Setup)
	r.d.Progress.Leftovers(r.o.Leftovers)
	if err != nil {
		r.fail(phase, err)
		return
	}
	r.session(client, &loginStarted)
}

// prepare makes the profile ready for the login (design D5, D6 and D8 of
// the change reuse-cli-profile): the version query, and for a kept
// profile the status query that confirms the server, a logout of a login
// left behind and a replacement of a profile that bw cannot use or that
// stays logged in. A profile is replaced at most once; a new or replaced
// profile needs only the version query. It returns the client of the
// profile, also on a failure, and the phase of a failure.
func (r *runner) prepare(p *profile.Profile) (*bwcli.Client, Phase, error) {
	for {
		kept := p.State == profile.StateReused
		cfg := bwcli.Config{
			Executable: r.bwPath, DataDir: p.DataDir, WorkDir: p.WorkDir, CAFile: r.caFile, Email: r.cfg.Email,
			Stdin: r.d.Stdin, Stderr: r.d.Stderr, Terminal: r.d.Terminal,
		}
		if kept {
			cfg.KeptServer = r.cfg.Server
		}
		client, err := bwcli.New(cfg)
		if err != nil {
			return nil, PhaseVersion, err
		}
		r.at(PhaseVersion)
		id, err := client.Version(r.ctx)
		r.o.Setup.BWVersion, r.o.Setup.BWSHA256 = id.Version, id.SHA256
		if err != nil {
			if kept && r.replaceable(err) {
				if err := r.replace(p, profile.ReasonVersion); err != nil {
					return client, PhaseProfile, err
				}
				continue
			}
			return client, PhaseVersion, err
		}
		if !kept {
			return client, "", nil
		}

		r.at(PhaseProfileStatus)
		st, err := client.ConfirmKeptProfile(r.ctx)
		if err != nil {
			if bwcli.ClassOf(err) != bwcli.ClassProfileNotUsed && r.replaceable(err) {
				if err := r.replace(p, profile.ReasonStatus); err != nil {
					return client, PhaseProfile, err
				}
				continue
			}
			return client, PhaseProfileStatus, err
		}
		if st.State == bwcli.StateUnauthenticated {
			return client, "", nil
		}
		// Only a run that was killed after its login leaves a kept
		// profile logged in. Its session key is not known and not
		// needed: the logout runs with the limit and the classes of the
		// logout of teardown.
		r.o.Setup.Profile.FoundLoggedIn = true
		r.loginLeft = true
		r.logoutLeft(client)
		if r.ctx.Err() != nil {
			return client, PhaseProfileStatus, ErrInterrupted
		}
		after, err := client.Status(r.ctx)
		if err == nil && after.State == bwcli.StateUnauthenticated {
			r.loginLeft = false
			r.o.Setup.Profile.LoggedOutFirst = true
			return client, "", nil
		}
		if r.ctx.Err() != nil {
			return client, PhaseProfileStatus, ErrInterrupted
		}
		if err := r.replace(p, profile.ReasonStillLoggedIn); err != nil {
			return client, PhaseProfile, err
		}
		r.loginLeft = false
	}
}

// logoutLeft logs out a login that an earlier run left in the kept
// profile, bounded by the logout limit. Its result is judged by the status
// query that follows.
func (r *runner) logoutLeft(client *bwcli.Client) {
	ctx, cancel := context.WithTimeoutCause(r.ctx, r.d.LogoutLimit, errLogoutLimit)
	defer cancel()
	_ = client.Logout(ctx)
}

// replaceable reports whether a failure with a kept profile lets the run
// replace it: the run was not interrupted and did not end the command
// itself, and bw started, so that it could have read the profile. A bw
// that cannot start fails with a new profile as well (review of 6
// December 2026, finding C3).
func (r *runner) replaceable(err error) bool {
	switch bwcli.ClassOf(err) {
	case bwcli.ClassCancelled, bwcli.ClassStart:
		return false
	}
	return r.ctx.Err() == nil
}

// replace replaces the kept profile once (design D8 of the change
// reuse-cli-profile).
func (r *runner) replace(p *profile.Profile, reason profile.Reason) error {
	r.at(PhaseProfile)
	return p.Replace(reason)
}

// check runs the checks of design D3. It starts no process and creates
// nothing. Crash dumps are limited first, so that no later check runs with
// them enabled (design D2 of the change memory-hardening).
func (r *runner) check() error {
	// First, so that the report of every failed check can name them.
	r.o.Setup.ConfigFile, r.o.Setup.Account = r.cfg.ConfigFile, r.cfg.Account
	protection, err := r.d.LimitCrashDumps()
	if err != nil {
		return err
	}
	r.o.Setup.CrashDumps = protection
	r.o.Setup.Server = r.cfg.Server
	if info, err := os.Stat(r.cfg.Target); err != nil || !info.IsDir() {
		return &CheckError{Input: CheckTarget, Path: r.cfg.Target, Err: ErrTarget}
	}
	r.o.Setup.Target = r.cfg.Target
	f, err := os.Open(r.cfg.RecipientsFile)
	if err != nil {
		return &CheckError{Input: CheckRecipients, Path: r.cfg.RecipientsFile, Err: ErrRecipientsOpen}
	}
	r.recipients, err = archive.ParseRecipientFile(f)
	f.Close()
	if err != nil {
		return &CheckError{Input: CheckRecipients, Path: r.cfg.RecipientsFile, Err: err}
	}
	r.o.Setup.RecipientsFile = r.cfg.RecipientsFile
	r.o.Setup.Recipients = len(r.recipients)
	r.o.Setup.Organizations = append([]string(nil), r.cfg.Organizations...)

	r.bwPath, err = resolveBW(r.cfg.BW)
	if err != nil {
		return &CheckError{Input: CheckBW, Path: r.cfg.BW, Err: err}
	}
	r.o.Setup.BWPath = r.bwPath
	if shellReads(system, r.bwPath, r.cfg.Server) {
		return &CheckError{Input: CheckBW, Path: r.bwPath, Err: ErrServerForShell}
	}
	if shellReads(system, r.bwPath, r.cfg.Email) {
		return &CheckError{Input: CheckBW, Path: r.bwPath, Err: ErrEmailForShell}
	}

	if r.cfg.CAFile != "" {
		r.caFile, err = regularFile(r.cfg.CAFile)
		if err != nil {
			return &CheckError{Input: CheckCA, Path: r.cfg.CAFile, Err: ErrCAFile}
		}
		r.o.Setup.CAFile = r.caFile
	}
	partials, err := publish.ListPartial(r.cfg.Target, r.d.Now())
	if err != nil {
		return &CheckError{Input: CheckTarget, Path: r.cfg.Target, Err: ErrTargetList}
	}
	r.o.Leftovers.Partials, r.o.Leftovers.Target = partials, r.cfg.Target
	return nil
}

// resolveBW returns the absolute path of bw: the given path, or the one
// found on the program search path. It must be a regular file after
// following links. A given relative path is taken relative to the working
// directory, never looked up on the search path.
func resolveBW(given string) (string, error) {
	path := given
	if path == "" {
		found, err := exec.LookPath("bw")
		if err != nil {
			return "", ErrBWNotFound
		}
		path = found
	}
	abs, err := regularFile(path)
	if err != nil {
		return "", ErrBWNotFound
	}
	return abs, nil
}

// shellReads reports whether a command shell would take characters of an
// argument of bw, the server or the email address, for its own (design D6 of named-accounts). Windows starts a batch
// file, such as the bw.cmd that npm installs, through its shell, also when
// it is named without the ending. Only an .exe file is started directly.
func shellReads(goos, bw, argument string) bool {
	return goos == "windows" && !strings.EqualFold(filepath.Ext(bw), ".exe") && strings.ContainsAny(argument, `&|<>^"%`)
}

// regularFile returns the absolute form of path when it opens and is a
// regular file after following links.
func regularFile(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	f, err := os.Open(abs)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("not a regular file")
	}
	return abs, nil
}

// session runs the steps from the server address to the published
// generation (design D4).
func (r *runner) session(client *bwcli.Client, loginStarted *bool) {
	r.at(PhaseServer)
	if err := client.SetServer(r.ctx, r.cfg.Server); err != nil {
		r.fail(PhaseServer, err)
		return
	}
	r.at(PhaseLogin)
	*loginStarted = true
	if err := r.login(client); err != nil {
		r.fail(PhaseLogin, err)
		return
	}

	r.at(PhaseSnapshot)
	collector := &collect.Collector{Now: r.d.Now, Wait: r.d.Wait, Organizations: r.cfg.Organizations, Email: r.cfg.Email}
	snap, err := collector.Snapshot(r.ctx, client)
	if err != nil {
		r.fail(PhaseSnapshot, err)
		return
	}
	defer snap.Wipe()
	snapshotTaken(snap)
	source := snap.Source
	r.o.Source = &source
	r.o.Planned = len(snap.Plan)
	r.d.Progress.Snapshot(source, len(snap.Plan))

	tool := manifest.Tool{Name: "bw-takeout", Version: toolVersion()}
	bw := manifest.BW{Version: r.o.Setup.BWVersion}
	r.at(PhaseBegin)
	var writeErr error
	written := false
	write := func(w io.Writer, created time.Time) (v []byte, err error) {
		defer func() {
			// A panic must not skip the abort of the partial directory.
			if recover() != nil {
				v, err = nil, ErrInternal
			}
			writeErr, written = err, err == nil
			if written {
				r.at(PhaseCommit)
			}
		}()
		return r.write(w, created, collector, client, snap, tool, bw)
	}
	pub, err := r.d.Publisher.Publish(r.cfg.Target, write)
	if pub != nil {
		// The generation has its final name. An error then concerns only
		// the flush of the target directory.
		r.o.Published, r.o.PublishWarning = pub, err
		return
	}
	switch {
	case err == nil:
		r.fail(PhaseCommit, errors.New("no generation returned"))
	case writeErr != nil:
		r.fail(r.current(), err)
		// Publish returns the write error itself after a successful abort.
		r.o.PartialLeft = err != writeErr
	case !written:
		r.fail(PhaseBegin, err)
	case err == publish.ErrFailedCapture:
		// The verdict decided, and the partial directory was removed.
		// Verification holds the verdict.
	case err == publish.ErrUnknownVerdict:
		r.fail(PhaseCommit, err)
	default:
		// A commit step failed, or the abort after a refused verdict.
		r.fail(PhaseCommit, err)
		r.o.PartialLeft = true
	}
}

// login logs in and offers a new attempt after a refused one (design D1, D2
// and D4 of the change login-retry). The logout comes after the answer, so
// teardown keeps every path that ends the run. It returns the error of the
// last attempt; teardown then logs out as after any other login.
func (r *runner) login(client *bwcli.Client) error {
	for {
		r.o.LoginAttempts++
		err := client.Login(r.ctx)
		if err == nil || !refusedByBW(err) || r.o.LoginAttempts == loginAttempts {
			return err
		}
		if !askRetry(r.ctx, r.d.Stdin, r.d.Stderr) || !r.logoutRefused(client) || r.ctx.Err() != nil {
			return err
		}
	}
}

// refusedByBW reports whether bw ended the login with an error of its own,
// the only failure that is tried again. A bw that a signal ended has the
// class exit but no exit code: bw 2026.11.1 ends itself with an interrupt
// signal at Ctrl-C at one of its prompts, where the user wants to stop.
func refusedByBW(err error) bool {
	var e *bwcli.Error
	return errors.As(err, &e) && e.Class == bwcli.ClassExit && e.ExitCode > 0
}

// logoutRefused logs out after a refused attempt, before the next one,
// bounded by the logout limit and ended by an interrupt. It reports whether
// the logout left bw logged out; the next login needs that (design D2 of
// the change login-retry).
func (r *runner) logoutRefused(client *bwcli.Client) bool {
	ctx, cancel := context.WithTimeoutCause(r.ctx, r.d.LogoutLimit, errLogoutLimit)
	defer cancel()
	err := client.Logout(ctx)
	result, _ := logoutResult(err, context.Cause(ctx))
	return result.loggedOut()
}

// write is the write function of the publishing step.
func (r *runner) write(w io.Writer, created time.Time, collector *collect.Collector, client *bwcli.Client,
	snap *collect.Snapshot, tool manifest.Tool, bw manifest.BW) ([]byte, error) {
	r.at(PhaseArchive)
	aw, err := archive.NewWriter(w, r.recipients, created, snap.Documents())
	if err != nil {
		return nil, err
	}
	r.at(PhaseAttachments)
	downloads, err := collector.Attachments(r.ctx, client, snap, aw.AddAttachment)
	if err != nil {
		return nil, err
	}
	r.o.Downloads = downloads
	for i, dl := range downloads {
		r.d.Progress.Attachment(i+1, len(downloads), dl)
	}
	r.at(PhaseVerification)
	c := capture.Parse(snap.Input(downloads))
	snap.Wipe()
	result := verify.Verify(c, nil)
	r.o.Verification = result
	verification, err := result.JSON()
	if err != nil {
		return nil, err
	}
	r.at(PhaseArchive)
	if r.ctx.Err() != nil {
		return nil, ErrInterrupted
	}
	out, err := aw.Finish(archive.Meta{Source: snap.Source, Tool: tool, BW: bw, Verification: verification,
		OrganizationNames: snap.OrganizationNames()})
	if err != nil {
		return nil, err
	}
	// The generation is not committed yet, so an interrupt still aborts
	// it.
	if r.ctx.Err() != nil {
		return nil, ErrInterrupted
	}
	return out, nil
}

// teardown logs out after every login attempt, within the logout limit,
// and keeps the profile after a logout that left bw logged out or removes
// it otherwise (design D5, and D7 of the change reuse-cli-profile). A
// profile in which a login of an earlier run may be left is removed as
// well.
func (r *runner) teardown(p *profile.Profile, client *bwcli.Client, loginStarted bool) {
	r.mu.Lock()
	r.inTeardown = true
	r.logoutDone = !loginStarted
	r.phase = PhaseTeardown
	r.mu.Unlock()

	var logout func() bool
	ctx, cancel := context.WithTimeoutCause(r.teardownBase, r.d.LogoutLimit, errLogoutLimit)
	defer cancel()
	switch {
	case loginStarted:
		logout = func() bool {
			start := time.Now()
			err := client.Logout(ctx)
			r.o.Logout.Duration = time.Since(start)
			// The cause as it stood when the logout returned. A signal
			// or the deadline during the removal of the profile does not
			// change the result of a logout that has ended.
			r.o.Logout.Result, r.o.Logout.Class = logoutResult(err, context.Cause(ctx))
			r.mu.Lock()
			r.logoutDone = true
			r.mu.Unlock()
			logoutReturned(r)
			return r.o.Logout.Result.loggedOut()
		}
	case r.loginLeft:
		// The login of an earlier run may still be in the profile.
		logout = func() bool { return false }
	}
	r.o.ProfileKept, r.o.RemoveErr = p.Teardown(logout)
	if !loginStarted {
		r.o.Logout.Result = LogoutNotNeeded
	}
	if client != nil {
		r.o.Logout.SessionForgotten = !client.LoggedIn()
	}
}

// logoutResult classifies the logout by the cause of the end of its
// context first (design D6): on Windows the console also sends the
// interrupt to bw, which can end on its own before the context ends. Only
// then the class counts, and only the class not logged in changes the
// result: bw reported that no login was left (design D3 and D4 of the change
// logout-when-logged-out).
func logoutResult(err, cause error) (LogoutResult, bwcli.Class) {
	switch {
	case err == nil:
		return LogoutOK, ""
	case errors.Is(cause, errLogoutSkipped):
		return LogoutSkipped, ""
	case errors.Is(cause, errLogoutLimit):
		return LogoutLimit, ""
	}
	class := bwcli.ClassOf(err)
	if class == bwcli.ClassNotLoggedIn {
		return LogoutNotLoggedIn, ""
	}
	return LogoutFailed, class
}

// toolVersion is the version of the main module, "(devel)" for a local
// build.
func toolVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

type discard struct{}

func (discard) Setup(Setup)                           {}
func (discard) Leftovers(Leftovers)                   {}
func (discard) Snapshot(manifest.Source, int)         {}
func (discard) Attachment(int, int, capture.Download) {}
func (discard) Interrupted(Interrupt)                 {}

// String names the phase and the error, for logs of tests.
func (f *Failure) String() string { return fmt.Sprintf("%s: %v", f.Phase, f.Err) }
