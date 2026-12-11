package run

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/capture"
	"github.com/sercxanto/bw-takeout/internal/crashdump"
	"github.com/sercxanto/bw-takeout/internal/manifest"
	"github.com/sercxanto/bw-takeout/internal/profile"
	"github.com/sercxanto/bw-takeout/internal/publish"
	"github.com/sercxanto/bw-takeout/internal/verify"
)

// DefaultLogoutLimit bounds the logout in teardown (design D5, maintainer
// decision of 18 November 2026). A local logout does not need the minute
// of the short time limit of bwcli, and an interrupted user should not
// wait that long.
const DefaultLogoutLimit = 10 * time.Second

// Config holds the inputs of one run, as the flags or the configuration
// file give them (design D2, and D1 of named-accounts).
type Config struct {
	// Server is the HTTPS address of the server.
	Server string
	// Target is the directory that receives the generation.
	Target string
	// RecipientsFile is the file of age recipients (design D10).
	RecipientsFile string
	// BW is the path of the bw executable. Empty looks bw up on the
	// program search path.
	BW string
	// CAFile is an optional certificate authority file.
	CAFile string
	// Organizations are the chosen organization IDs, lowercase and in the
	// order given. The command line or the configuration file checks them
	// before the run
	// (design D1 of organization-export). Without one, the run backs up
	// the personal vault only.
	Organizations []string
	// Email is the address of the account, checked with
	// bwcli.ValidEmailAddress. The login passes it to bw, and the
	// collection accepts the status only when it reports this address.
	// Empty lets bw prompt for it and compares nothing (design D6 and D7
	// of named-accounts).
	Email string
	// ConfigFile and Account name the configuration file and the account
	// of the run, for the report. Both are empty for a run from flags.
	ConfigFile string
	Account    string
}

// Publisher publishes a generation. *publish.Publisher implements it.
// Tests wrap it to hold a run between the write and the commit.
type Publisher interface {
	Publish(target string, write publish.WriteFunc) (*publish.Published, error)
}

// Progress receives the lines that appear while the run goes on (design
// D1). Interrupted is called from the goroutine that reads the signals, so
// an implementation must be safe for concurrent use.
type Progress interface {
	// Setup is called once the profile is ready for the login: after the
	// version query and, for a kept profile, its status and a logout of a
	// login left behind. It is also called when one of these steps failed.
	Setup(Setup)
	// Leftovers is called after Setup.
	Leftovers(Leftovers)
	// Snapshot is called once the snapshot is complete.
	Snapshot(source manifest.Source, planned int)
	// Attachment is called for each download result, in the order of the
	// plan, once all downloads have ended. collect returns the results
	// only then. position counts from 1.
	Attachment(position, total int, d capture.Download)
	// Interrupted is called for the first signal, and once more when a
	// signal cancels the logout.
	Interrupted(Interrupt)
}

// Interrupt is the notice of design D6.
type Interrupt struct {
	// LogoutSkipped is true when the signal cancelled the logout.
	LogoutSkipped bool
	// LogoutLimit is the limit of the logout that follows.
	LogoutLimit time.Duration
}

// Deps are the parts of the environment a run uses. Tests replace them.
type Deps struct {
	// OpenProfile opens the kept profile of the server under its lock and
	// creates it when it is missing (design D4 of the change
	// reuse-cli-profile). Nil takes the Open method of a zero
	// profile.Store.
	OpenProfile func(server string) (*profile.Profile, error)
	// Leftovers lists the profiles of the per-run form of earlier
	// versions. Nil takes the Leftovers method of a zero profile.Store.
	Leftovers func() ([]profile.Leftover, error)
	// Terminal, Stdin and Stderr are given to the login, and Stdin and
	// Stderr also carry the question after a refused one. Nil takes the
	// defaults of bwcli.
	Terminal      bwcli.Terminal
	Stdin, Stderr *os.File
	// Signals delivers the interrupts. Nil delivers none.
	Signals <-chan os.Signal
	// Now is the clock of the freshness check and of the ages of partial
	// generations. Nil takes time.Now.
	Now func() time.Time
	// Wait waits between download attempts. Nil waits with a timer.
	Wait func(ctx context.Context, d time.Duration) error
	// Publisher publishes the generation. Nil takes a zero
	// publish.Publisher.
	Publisher Publisher
	// LogoutLimit bounds the logout. Zero takes DefaultLogoutLimit.
	LogoutLimit time.Duration
	// Progress receives the lines while the run goes on. Nil drops them.
	Progress Progress
	// LimitCrashDumps limits the crash dumps of the process, the first
	// step of the checks (design D2 of the change memory-hardening). Nil
	// takes crashdump.Limit.
	LimitCrashDumps func() (crashdump.Protection, error)
}

// Phase names the step of a run in which it ended.
type Phase string

// The phases of design D4.
const (
	PhaseChecks  Phase = "checks"
	PhaseProfile Phase = "profile"
	PhaseVersion Phase = "version"
	// PhaseProfileStatus is the status query of a kept profile and the
	// logout of a login left behind (design D5 of the change
	// reuse-cli-profile).
	PhaseProfileStatus Phase = "profile_status"
	PhaseServer        Phase = "server"
	PhaseLogin         Phase = "login"
	PhaseSnapshot      Phase = "snapshot"
	PhaseBegin         Phase = "begin"
	PhaseArchive       Phase = "archive"
	PhaseAttachments   Phase = "attachments"
	PhaseVerification  Phase = "verification"
	PhaseCommit        Phase = "commit"
	PhaseTeardown      Phase = "teardown"
)

// Errors of the checks before the first bw process (design D3). They
// carry no content of the files they name.
var (
	ErrTarget         = errors.New("target is not an existing directory")
	ErrRecipientsOpen = errors.New("recipients file cannot be opened")
	ErrBWNotFound     = errors.New("bw executable not found or not a regular file")
	ErrCAFile         = errors.New("certificate authority file cannot be opened or is not a regular file")
	ErrTargetList     = errors.New("target directory cannot be listed")
	// ErrEmailForShell and ErrServerForShell: on Windows the address would
	// be read by the command shell of a bw that is a batch file (design D6
	// of named-accounts).
	ErrEmailForShell  = errors.New(`the email address holds one of & | < > ^ " %, which Windows would run as a command with a bw that is not an .exe file`)
	ErrServerForShell = errors.New(`the server address holds one of & | < > ^ " %, which Windows would run as a command with a bw that is not an .exe file`)
	// ErrInterrupted ends a run that was interrupted between two steps.
	ErrInterrupted = errors.New("interrupted")
	// ErrInternal replaces a panic of a step. The value of the panic is
	// dropped, because it could hold vault content.
	ErrInternal = errors.New("internal error")
)

// CheckInput names the input a failed check was about.
type CheckInput string

// The inputs that name a file or a directory.
const (
	CheckTarget     CheckInput = "target"
	CheckRecipients CheckInput = "recipients-file"
	CheckBW         CheckInput = "bw"
	CheckCA         CheckInput = "ca"
)

// CheckError is a check that failed on a file or a directory. Its text is
// that of Err and does not name Path: the report names it for a run from a
// configuration file, where the file gave only a short form of it (design
// D8 of named-accounts).
type CheckError struct {
	Input CheckInput
	// Path is empty when bw was looked up on the search path in vain.
	Path string
	Err  error
}

func (e *CheckError) Error() string { return e.Err.Error() }

func (e *CheckError) Unwrap() error { return e.Err }

// Setup is what the report names before the login (design D8).
type Setup struct {
	// ConfigFile and Account name the configuration file and the account
	// of the run, empty for a run from flags (design D8 of named-accounts).
	ConfigFile, Account string
	// Version is the version of the program, from version.Tool. The
	// manifest of the generation stores the same string.
	Version string
	// BWPath is the absolute path of bw.
	BWPath string
	// BWVersion and BWSHA256 are empty when the version query failed.
	BWVersion, BWSHA256 string
	Server              string
	Target              string
	// RecipientsFile is the path of the recipients file. The report names
	// it for a run from a configuration file, where it was resolved.
	RecipientsFile string
	Recipients     int
	// CAFile is the certificate authority file, empty without one. The
	// report names it for a run from a configuration file.
	CAFile string
	// Organizations are the chosen organization IDs, in order.
	Organizations []string
	// CrashDumps is the crash dump protection of the run.
	CrashDumps crashdump.Protection
	// Profile is the state of the profile before the login. Its Path is
	// empty until the profile was opened.
	Profile ProfileSetup
}

// ProfileSetup is the state of the profile before the login (design D9 of
// the change reuse-cli-profile).
type ProfileSetup struct {
	// Path is the absolute path of the profile directory.
	Path string
	// State is new, reused or replaced.
	State profile.State
	// Reason is the reason of a replacement.
	Reason profile.Reason
	// FoundLoggedIn is set when the kept profile was not unauthenticated
	// before the login, and LoggedOutFirst when the logout before the
	// login left it unauthenticated.
	FoundLoggedIn, LoggedOutFirst bool
}

// Leftovers are the profiles of the per-run form of earlier versions and
// the partial generations in the target. Neither is modified.
type Leftovers struct {
	Profiles []profile.Leftover
	// ProfilesErr is set when a profile location could not be listed.
	// Profiles still holds the leftovers of the other one.
	ProfilesErr error
	// Partials are named relative to Target.
	Partials []publish.Leftover
	Target   string
}

// Failure is what ended a run.
type Failure struct {
	Phase Phase
	// Err is a *bwcli.Error, an error of the step, or ErrInterrupted. Its
	// text holds no text bw wrote.
	Err error
	// AfterInterrupt is set when the first signal had arrived before the
	// failure was recorded. The interrupt then counts as its cause (design
	// D6), whatever the class.
	AfterInterrupt bool
}

// LogoutResult is the outcome of the logout (design D5).
type LogoutResult string

// The six logout outcomes.
const (
	// LogoutNotNeeded: no login was started, so no logout ran.
	LogoutNotNeeded LogoutResult = "not_needed"
	LogoutOK        LogoutResult = "ok"
	LogoutFailed    LogoutResult = "failed"
	LogoutLimit     LogoutResult = "stopped_at_limit"
	LogoutSkipped   LogoutResult = "skipped"
	// LogoutNotLoggedIn: the logout ran and failed with the class not
	// logged in, so bw reported that no login was left. It counts as not
	// needed (design D3 and D4 of the change logout-when-logged-out).
	LogoutNotLoggedIn LogoutResult = "not_logged_in"
)

// loggedOut reports whether a logout left bw logged out.
func (r LogoutResult) loggedOut() bool { return r == LogoutOK || r == LogoutNotLoggedIn }

// Logout is the logout of teardown.
type Logout struct {
	Result LogoutResult
	// Class is the class of a failed logout.
	Class    bwcli.Class
	Duration time.Duration
	// SessionForgotten reports that the client holds no session key after
	// teardown.
	SessionForgotten bool
}

// Outcome is everything the report and the exit status are computed from
// (design D7).
type Outcome struct {
	Setup     Setup
	Leftovers Leftovers
	// Source is set once the snapshot is complete.
	Source *manifest.Source
	// Planned is the number of planned attachments.
	Planned int
	// Downloads are the download results, in the order of the plan.
	Downloads []capture.Download
	// Verification is set when a result was computed, also for a failed
	// verdict.
	Verification *verify.Result
	// Published is the published generation, if any.
	Published *publish.Published
	// PublishWarning is set when the generation was published but the
	// target directory could not be flushed afterwards.
	PublishWarning error
	// PartialLeft is set when the partial directory of this run stays in
	// the target, because a commit step or its removal failed.
	PartialLeft bool
	// Failure is what ended the run, if anything did. A failed verdict
	// is not a failure: Verification shows it.
	Failure *Failure
	// Interrupted is set when a signal arrived, whatever ended the run.
	// InterruptedIn is the phase the first signal arrived in.
	Interrupted   bool
	InterruptedIn Phase
	// ProfileOpened is set once the run holds the lock of its profile.
	ProfileOpened bool
	// LoginAttempts is the number of login attempts: 0 when the run did
	// not reach the login, and at most 3 (design D4 and D5 of the change
	// login-retry).
	LoginAttempts int
	Logout        Logout
	// ProfileKept is set when teardown kept the profile for the next run.
	ProfileKept bool
	// RemoveErr is a *profile.RemoveError when the profile had to be
	// removed and could not be.
	RemoveErr error
	// Skipped is set by RunAll for an account that failed the checks
	// before the first run of its call. It was not backed up, and no run
	// of it started (design D3 of the change multiple-accounts).
	Skipped bool
}

// TeardownComplete reports whether the logout was not needed, succeeded or
// found that bw held no login, and the profile was kept or removed without
// an error (design D7 of the changes interactive-backup-run and
// reuse-cli-profile).
func (o *Outcome) TeardownComplete() bool {
	switch o.Logout.Result {
	case LogoutNotNeeded, LogoutOK, LogoutNotLoggedIn:
		return o.RemoveErr == nil
	}
	return false
}
