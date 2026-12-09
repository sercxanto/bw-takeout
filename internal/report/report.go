package report

import (
	"errors"
	"strconv"
	"strings"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/collect"
	"github.com/sercxanto/bw-takeout/internal/profile"
	"github.com/sercxanto/bw-takeout/internal/publish"
	"github.com/sercxanto/bw-takeout/internal/run"
	"github.com/sercxanto/bw-takeout/internal/verify"
)

// Exit statuses of a backup (design D7). 0, 1, 2 and 3 mean the same as
// for verify.
const (
	ExitVerified   = 0
	ExitFailed     = 1
	ExitUsage      = 2
	ExitUnverified = 3
	// ExitIncompleteTeardown: a generation is published, but the logout
	// did not succeed or the profile could not be removed.
	ExitIncompleteTeardown = 4
)

// ExitStatus is the exit status of a run (design D7).
func ExitStatus(o *run.Outcome) int {
	switch {
	case o.Published == nil:
		return ExitFailed
	case !o.TeardownComplete():
		return ExitIncompleteTeardown
	case o.Published.Verdict == publish.VerdictVerified:
		return ExitVerified
	case o.Published.Verdict == publish.VerdictUnverified:
		return ExitUnverified
	}
	// Publish gives a final name only to these two verdicts.
	return ExitFailed
}

// Final writes the part of the report that follows the progress lines:
// the verdict in full, the login attempts, the generation, a failure that
// ended the run, the logout and the profile (design D8).
func (w *Writer) Final(o *run.Outcome) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.failedCheck(o)
	if o.Verification != nil {
		w.verdict(o.Verification)
	}
	w.ending(o)
	w.teardown(o)
}

// checkLabels are the labels of the setup lines, for the inputs a failed
// check can name.
var checkLabels = map[run.CheckInput]string{
	run.CheckTarget:     "Target:      ",
	run.CheckRecipients: "Recipients:  from ",
	run.CheckBW:         "bw:          ",
	run.CheckCA:         "CA:          ",
}

// failedCheck names the configuration file, the account and the path of the
// input for a run from a file that failed a check. Such a run has no setup
// lines, and the file may give a path only in a short form (design D8 of
// named-accounts).
func (w *Writer) failedCheck(o *run.Outcome) {
	if o.Setup.ConfigFile == "" || o.Failure == nil || o.Failure.Phase != run.PhaseChecks {
		return
	}
	w.line("Config:      %s", clean(o.Setup.ConfigFile))
	w.line("Account:     %s", clean(o.Setup.Account))
	var ce *run.CheckError
	if errors.As(o.Failure.Err, &ce) && ce.Path != "" {
		w.line("%s%s", checkLabels[ce.Input], clean(ce.Path))
	}
}

func (w *Writer) verdict(r *verify.Result) {
	w.line("Verdict:     %s", clean(string(r.Verdict)))
	w.line("Scope:       %s", clean(r.Scope.Statement))
	limits := make([]string, len(r.StandingLimits))
	for i, l := range r.StandingLimits {
		limits[i] = clean(string(l))
	}
	if len(limits) == 0 {
		w.line("Limits:      none")
	} else {
		w.line("Limits:      %s", strings.Join(limits, ", "))
	}
	w.line("Findings:    %d", len(r.Findings))
	for _, f := range r.Findings {
		w.line("  %s", Finding(f))
	}
	w.line("Warnings:    %d", len(r.Warnings))
	for _, f := range r.Warnings {
		w.line("  %s", Finding(f))
	}
}

// Finding renders one finding or warning: severity, reason and each field
// that is set. These are IDs, positions, counts and codes only (design D10
// of capture-verification). A finding that an organization changed during
// the capture ends with a hint to run again (design D10 of
// organization-export).
func Finding(f verify.Finding) string {
	parts := []string{clean(string(f.Severity)), clean(string(f.Reason))}
	add := func(name, value string) {
		if value != "" {
			parts = append(parts, name+"="+clean(value))
		}
	}
	addInt := func(name string, v *int) {
		if v != nil {
			parts = append(parts, name+"="+strconv.Itoa(*v))
		}
	}
	add("document", f.Document)
	add("organization", f.OrganizationID)
	add("item", f.ItemID)
	add("attachment", f.AttachmentID)
	addInt("passkey", f.Passkey)
	add("field", f.Field)
	addInt("item_type", f.ItemType)
	addInt("expected", f.Expected)
	addInt("found", f.Found)
	addInt("count", f.Count)
	line := strings.Join(parts, " ")
	if f.Reason == verify.OrganizationChangedDuringCapture {
		line += " (run the backup again)"
	}
	return line
}

// ending writes the number of login attempts of a run that made more than
// one (design D5 of the change login-retry), the generation line and the
// line of what ended the run.
func (w *Writer) ending(o *run.Outcome) {
	if o.LoginAttempts > 1 {
		w.line("Login:       %d attempts", o.LoginAttempts)
	}
	switch {
	case o.Published != nil:
		w.line("Generation:  %s", clean(o.Published.Path))
		if o.PublishWarning != nil {
			w.line("Warning:     %s", errText(o.PublishWarning))
		}
	case o.Failure == nil && o.Verification != nil && o.Verification.Verdict == verify.Failed:
		w.line("Generation:  none published, the verdict is failed")
	default:
		w.line("Generation:  none published")
	}
	// A failure after the first signal is replaced by the interrupt line,
	// because the class of the last bw command says nothing about an
	// interrupt the run recorded itself (design D6). A failure that ended
	// the run before the signal is still named (review of 18 November
	// 2026, second round).
	if f := o.Failure; f != nil && !(o.Interrupted && f.AfterInterrupt) {
		w.line("Failed:      %s: %s", clean(string(f.Phase)), failureText(f.Err))
	}
	if o.Interrupted {
		w.line("Interrupted during %s.", clean(string(o.InterruptedIn)))
	}
	if o.PartialLeft {
		w.line("             The partial generation stays in the target. The next run lists it as a leftover.")
	}
}

// failureText is the text of the failure that ended a run. A failed account
// check names both addresses (design D8 of named-accounts). A refused
// organization is named by its ID and the reason in words, and a failed
// organization command by its operation, class and organization ID
// (design D10 of organization-export). Every other failure is errText.
func failureText(err error) string {
	var ae *collect.AccountError
	if errors.As(err, &ae) {
		reported := "no address"
		if ae.Reported != "" {
			reported = clean(ae.Reported)
		}
		return "account: status reports " + reported + ", expected " + clean(ae.Expected)
	}
	var oe *collect.OrganizationError
	if errors.As(err, &oe) {
		return "organization " + clean(oe.ID) + ": " + organizationReason(oe.Reason)
	}
	var be *bwcli.Error
	if errors.As(err, &be) && be.OrganizationID != "" {
		plain := *be
		plain.OrganizationID = ""
		return errText(&plain) + ", organization=" + clean(be.OrganizationID)
	}
	return errText(err)
}

// organizationReason says in words why a chosen organization was refused.
func organizationReason(r collect.OrganizationReason) string {
	switch r {
	case collect.OrganizationNotMember:
		return "the account is not a member"
	case collect.OrganizationNotConfirmed:
		return "the membership of the account is not confirmed"
	case collect.OrganizationRole:
		return "the account is neither owner nor admin"
	}
	return clean(string(r))
}

// errText is the cleaned text of err on one line. errors.Join separates
// its parts by line breaks, which become "; " here.
func errText(err error) string {
	return clean(strings.ReplaceAll(err.Error(), "\n", "; "))
}

func (w *Writer) teardown(o *run.Outcome) {
	if !o.ProfileOpened {
		return
	}
	l := o.Logout
	switch l.Result {
	case run.LogoutNotNeeded:
		w.line("Logout:      not needed, no login was started")
	case run.LogoutOK:
		w.line("Logout:      ok (%s)", Seconds(l.Duration))
	case run.LogoutNotLoggedIn:
		w.line("Logout:      not needed, bw reported no login (%s)", Seconds(l.Duration))
	case run.LogoutFailed:
		w.line("Logout:      failed (%s) (%s)", clean(string(l.Class)), Seconds(l.Duration))
	case run.LogoutLimit:
		w.line("Logout:      stopped at the limit (%s)", Seconds(l.Duration))
	case run.LogoutSkipped:
		w.line("Logout:      skipped by the interrupt (%s)", Seconds(l.Duration))
	}
	switch {
	case o.ProfileKept:
		w.line("Profile:     kept")
		return
	case o.RemoveErr == nil:
		w.line("Profile:     removed")
		return
	}
	var re *profile.RemoveError
	if errors.As(o.RemoveErr, &re) {
		w.line("Profile:     not removed, remove %s by hand", clean(re.Path))
		return
	}
	w.line("Profile:     not removed")
}
