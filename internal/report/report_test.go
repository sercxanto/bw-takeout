package report_test

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/capture"
	"github.com/sercxanto/bw-takeout/internal/collect"
	"github.com/sercxanto/bw-takeout/internal/crashdump"
	"github.com/sercxanto/bw-takeout/internal/manifest"
	"github.com/sercxanto/bw-takeout/internal/profile"
	"github.com/sercxanto/bw-takeout/internal/publish"
	"github.com/sercxanto/bw-takeout/internal/report"
	"github.com/sercxanto/bw-takeout/internal/run"
	"github.com/sercxanto/bw-takeout/internal/verify"
)

const (
	exampleItem         = "8c1e0000-0000-4000-8000-0000000000aa"
	exampleOrganization = "0c000000-0000-4000-8000-0000000000bb"
	exampleAttachment   = "att00000000000000000000000000002"
	exampleHash         = "3f9a000000000000000000000000000000000000000000000000000000e1c0"
)

// keptPath is the kept profile of the examples.
const keptPath = "/home/u/.local/state/bw-takeout/profiles/vault.example.org-0123456789abcdef"

// exampleOutcome is the example of design D8 as an outcome, with the
// profile lines of design D9 of the change reuse-cli-profile.
func exampleOutcome() *run.Outcome {
	source := manifest.Source{ServerURL: "https://vault.example.org", AccountEmail: "user@example.org", AccountID: "8c1e0000-0000-4000-8000-000000000001"}
	return &run.Outcome{
		Setup: run.Setup{
			Version: "v0.1.0-rc.1",
			BWPath:  "/usr/local/bin/bw", BWVersion: "2026.10.1", BWSHA256: exampleHash,
			Server: "https://vault.example.org", Target: "/mnt/backup", Recipients: 2,
			CrashDumps: crashdump.Protection{CoreLimit: true, NotDumpable: true},
			Profile:    run.ProfileSetup{Path: keptPath, State: profile.StateReused},
		},
		Leftovers: run.Leftovers{
			Profiles: []profile.Leftover{{Name: "profile-x", Path: "/home/u/.cache/bw-takeout/profiles/profile-x", Age: 76 * time.Hour}},
			Partials: []publish.Leftover{{Name: "bw-takeout-20261118T090300Z-00000001.partial", Age: 72 * time.Minute}},
			Target:   "/mnt/backup",
		},
		Source:  &source,
		Planned: 3,
		Downloads: []capture.Download{
			{ItemID: exampleItem, AttachmentID: "att00000000000000000000000000001"},
			{ItemID: exampleItem, AttachmentID: exampleAttachment, Error: capture.ErrorStatus},
			{ItemID: exampleItem, AttachmentID: "att00000000000000000000000000003"},
		},
		Verification: &verify.Result{
			Verdict:        verify.Unverified,
			Scope:          verify.Scope{Code: verify.ScopeCode, Statement: verify.ScopeStatement},
			StandingLimits: []verify.Limit{verify.LimitAttachmentInventory, verify.LimitServerCompleteness},
			Findings: []verify.Finding{{
				Severity: verify.SeverityUnverified, Reason: verify.AttachmentDownloadFailed,
				ItemID: exampleItem, AttachmentID: exampleAttachment,
			}},
		},
		Published:     &publish.Published{Name: "bw-takeout-20261118T101500Z-4f2a91c0.unverified", Path: "/mnt/backup/bw-takeout-20261118T101500Z-4f2a91c0.unverified", Verdict: publish.VerdictUnverified},
		ProfileOpened: true,
		ProfileKept:   true,
		Logout:        run.Logout{Result: run.LogoutOK, Duration: 1400 * time.Millisecond, SessionForgotten: true},
	}
}

// render writes the progress lines of an outcome and the final part, as a
// run does.
func render(o *run.Outcome) (stdout, stderr string) {
	var out, errOut bytes.Buffer
	w := report.New(&out, &errOut)
	if o.ProfileOpened {
		w.Setup(o.Setup)
		w.Leftovers(o.Leftovers)
	}
	if o.Source != nil {
		w.Snapshot(*o.Source, o.Planned)
	}
	for i, d := range o.Downloads {
		w.Attachment(i+1, len(o.Downloads), d)
	}
	w.Final(o)
	return out.String(), errOut.String()
}

func TestReportOfTheDesignExample(t *testing.T) {
	stdout, stderr := render(exampleOutcome())
	want := `Version:     v0.1.0-rc.1
Note:        ` + report.PreReleaseNote + `
bw:          /usr/local/bin/bw
bw version:  2026.10.1, sha256 ` + exampleHash + `
Server:      https://vault.example.org
Target:      /mnt/backup
Recipients:  2
Crash dumps: core limit 0, process not dumpable
Profile:     ` + keptPath + ` (reused)
Leftover profile:  /home/u/.cache/bw-takeout/profiles/profile-x (age 3d4h)
Leftover partial:  ` + filepath.Join("/mnt/backup", "bw-takeout-20261118T090300Z-00000001.partial") + ` (age 1h12m)
Sync:        fresh
Synced from: https://vault.example.org
Account:     user@example.org (8c1e0000-0000-4000-8000-000000000001)
Attachments: 3 planned
  1/3 ok
  2/3 failed (status), item ` + exampleItem + `, attachment ` + exampleAttachment + `
  3/3 ok
Verdict:     unverified
Scope:       ` + verify.ScopeStatement + `
Limits:      attachment_inventory_single_source, server_completeness_not_checked
Findings:    1
  unverified attachment_download_failed item=` + exampleItem + ` attachment=` + exampleAttachment + `
Warnings:    0
Generation:  /mnt/backup/bw-takeout-20261118T101500Z-4f2a91c0.unverified
Logout:      ok (1.4 s)
Profile:     kept
`
	if stdout != want {
		t.Errorf("report differs\n--- got\n%s\n--- want\n%s", stdout, want)
	}
	if stderr != "" {
		t.Errorf("standard error %q", stderr)
	}
}

// A run with one chosen organization: the setup line follows the
// recipients, the scope and the limit name the organization, and a finding
// names it (design D10 of organization-export).
func TestReportWithOneOrganization(t *testing.T) {
	o := exampleOutcome()
	o.Setup.Organizations = []string{exampleOrganization}
	o.Verification = &verify.Result{
		Verdict: verify.Failed,
		Scope: verify.Scope{Code: verify.ScopeCodeWithOrganizations, Statement: verify.ScopeStatementWithOrganizations,
			Organizations: []string{exampleOrganization}},
		StandingLimits: []verify.Limit{verify.LimitOrganizationExportsSeparateReads, verify.LimitServerCompleteness},
		Findings: []verify.Finding{{
			Severity: verify.SeverityFailed, Reason: verify.OrganizationChangedDuringCapture,
			OrganizationID: exampleOrganization, ItemID: exampleItem,
		}},
	}
	o.Published = nil
	o.Downloads = o.Downloads[:1]
	o.Planned = 1
	stdout, _ := render(o)
	want := `Version:     v0.1.0-rc.1
Note:        ` + report.PreReleaseNote + `
bw:          /usr/local/bin/bw
bw version:  2026.10.1, sha256 ` + exampleHash + `
Server:      https://vault.example.org
Target:      /mnt/backup
Recipients:  2
Organizations: ` + exampleOrganization + `
Crash dumps: core limit 0, process not dumpable
Profile:     ` + keptPath + ` (reused)
Leftover profile:  /home/u/.cache/bw-takeout/profiles/profile-x (age 3d4h)
Leftover partial:  ` + filepath.Join("/mnt/backup", "bw-takeout-20261118T090300Z-00000001.partial") + ` (age 1h12m)
Sync:        fresh
Synced from: https://vault.example.org
Account:     user@example.org (8c1e0000-0000-4000-8000-000000000001)
Attachments: 1 planned
  1/1 ok
Verdict:     failed
Scope:       ` + verify.ScopeStatementWithOrganizations + `
Limits:      organization_exports_separate_server_reads, server_completeness_not_checked
Findings:    1
  failed organization_changed_during_capture organization=` + exampleOrganization + ` item=` + exampleItem + ` (run the backup again)
Warnings:    0
Generation:  none published, the verdict is failed
Logout:      ok (1.4 s)
Profile:     kept
`
	if stdout != want {
		t.Errorf("report differs\n--- got\n%s\n--- want\n%s", stdout, want)
	}
}

// The failure lines of an organization: a refused organization with each
// reason, and a failed organization command with its operation, class and
// organization ID.
func TestOrganizationFailureLines(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{&collect.OrganizationError{ID: exampleOrganization, Reason: collect.OrganizationNotMember},
			"Failed:      snapshot: organization " + exampleOrganization + ": the account is not a member"},
		{&collect.OrganizationError{ID: exampleOrganization, Reason: collect.OrganizationNotConfirmed},
			"Failed:      snapshot: organization " + exampleOrganization + ": the membership of the account is not confirmed"},
		{&collect.OrganizationError{ID: exampleOrganization, Reason: collect.OrganizationRole},
			"Failed:      snapshot: organization " + exampleOrganization + ": the account is neither owner nor admin"},
		{&bwcli.Error{Op: bwcli.OpExportOrganizationEncrypted, Class: bwcli.ClassNotLoggedIn, ExitCode: 1, OrganizationID: exampleOrganization},
			"Failed:      snapshot: bw export_organization_encrypted_json failed: not_logged_in, exit code 1, organization=" + exampleOrganization},
		{&bwcli.Error{Op: bwcli.OpListOrganizations, Class: bwcli.ClassOutput, ExitCode: 0},
			"Failed:      snapshot: bw list_organizations failed: output, exit code 0"},
	} {
		o := exampleOutcome()
		o.Published, o.Verification, o.Source, o.Downloads = nil, nil, nil, nil
		o.Failure = &run.Failure{Phase: run.PhaseSnapshot, Err: tc.err}
		stdout, _ := render(o)
		if !strings.Contains(stdout, "\n"+tc.want+"\n") {
			t.Errorf("report lacks %q\n%s", tc.want, stdout)
		}
	}
}

func intp(n int) *int { return &n }

func TestFindingLineNamesEverySetField(t *testing.T) {
	f := verify.Finding{
		Severity: verify.SeverityFailed, Reason: verify.PasskeyCountMismatch,
		Document: "organization_plaintext_export", OrganizationID: exampleOrganization,
		ItemID: exampleItem, AttachmentID: exampleAttachment,
		Passkey: intp(1), Field: "keyValue", ItemType: intp(9), Expected: intp(2), Found: intp(1), Count: intp(3),
	}
	want := "failed passkey_count_mismatch document=organization_plaintext_export organization=" + exampleOrganization +
		" item=" + exampleItem + " attachment=" + exampleAttachment + " passkey=1 field=keyValue item_type=9 expected=2 found=1 count=3"
	if got := report.Finding(f); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if got := report.Finding(verify.Finding{Severity: verify.SeverityFailed, Reason: verify.DuplicateItemID, Passkey: intp(0)}); got != "failed duplicate_item_id passkey=0" {
		t.Errorf("got %s", got)
	}
}

// The warnings of the change bw-version-2026-11 name the document, the
// organization where it applies, the key path or the item type, and the
// count (design D6).
func TestFindingLinesOfUnknownExportKeys(t *testing.T) {
	for _, tc := range []struct {
		f    verify.Finding
		want string
	}{
		{
			verify.Finding{Severity: verify.SeverityWarning, Reason: verify.ExportKeyUnknown,
				Document: "organization_plaintext_export", OrganizationID: exampleOrganization,
				Field: "items[].login.fido2Credentials[].newKey", Count: intp(1)},
			"warning export_key_unknown document=organization_plaintext_export organization=" + exampleOrganization +
				" field=items[].login.fido2Credentials[].newKey count=1",
		},
		{
			verify.Finding{Severity: verify.SeverityWarning, Reason: verify.ExportKeyUnknown,
				Document: "plaintext_export", Field: "items[].<other>", Count: intp(3)},
			"warning export_key_unknown document=plaintext_export field=items[].<other> count=3",
		},
		{
			verify.Finding{Severity: verify.SeverityWarning, Reason: verify.ExportKeyUnknownOmitted,
				Document: "encrypted_export", Count: intp(8)},
			"warning export_key_unknown_omitted document=encrypted_export count=8",
		},
		{
			verify.Finding{Severity: verify.SeverityWarning, Reason: verify.ExportItemTypeUnknown,
				Document: "plaintext_export", ItemType: intp(9), Count: intp(2)},
			"warning export_item_type_unknown document=plaintext_export item_type=9 count=2",
		},
	} {
		if got := report.Finding(tc.f); got != tc.want {
			t.Errorf("got  %s\nwant %s", got, tc.want)
		}
	}
}

// The finding that an organization changed names the organization and the
// item and tells the user to run again.
func TestFindingLineOfAChangedOrganization(t *testing.T) {
	f := verify.Finding{Severity: verify.SeverityFailed, Reason: verify.OrganizationChangedDuringCapture,
		OrganizationID: exampleOrganization, ItemID: exampleItem}
	want := "failed organization_changed_during_capture organization=" + exampleOrganization + " item=" + exampleItem +
		" (run the backup again)"
	if got := report.Finding(f); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestExitStatusTable(t *testing.T) {
	published := func(verdict string) *publish.Published {
		return &publish.Published{Name: "g", Path: "/t/g", Verdict: verdict}
	}
	removeErr := &profile.RemoveError{Path: "/p", Err: errors.New("busy")}
	logouts := []run.LogoutResult{run.LogoutNotNeeded, run.LogoutOK, run.LogoutNotLoggedIn, run.LogoutFailed, run.LogoutLimit, run.LogoutSkipped}
	for _, pub := range []*publish.Published{nil, published(publish.VerdictVerified), published(publish.VerdictUnverified)} {
		for _, l := range logouts {
			for _, rerr := range []error{nil, removeErr} {
				o := &run.Outcome{Published: pub, Logout: run.Logout{Result: l}, RemoveErr: rerr, ProfileOpened: true}
				complete := (l == run.LogoutNotNeeded || l == run.LogoutOK || l == run.LogoutNotLoggedIn) && rerr == nil
				var want int
				switch {
				case pub == nil:
					want = 1
				case !complete:
					want = 4
				case pub.Verdict == publish.VerdictVerified:
					want = 0
				default:
					want = 3
				}
				name := fmt.Sprintf("published=%v logout=%s removed=%v", pub != nil, l, rerr == nil)
				if pub != nil {
					name += " verdict=" + pub.Verdict
				}
				if got := report.ExitStatus(o); got != want {
					t.Errorf("%s: status %d, want %d", name, got, want)
				}
			}
		}
	}
	if report.ExitUsage != 2 || report.ExitVerified != 0 || report.ExitFailed != 1 || report.ExitUnverified != 3 || report.ExitIncompleteTeardown != 4 {
		t.Error("exit constants differ from design D7")
	}
}

func TestEndingLines(t *testing.T) {
	failed := exampleOutcome()
	failed.Published = nil
	failed.Verification.Verdict = verify.Failed
	interrupted := exampleOutcome()
	interrupted.Published, interrupted.Verification = nil, nil
	interrupted.Interrupted, interrupted.InterruptedIn = true, run.PhaseAttachments
	interrupted.Failure = &run.Failure{Phase: run.PhaseAttachments, Err: &bwcli.Error{Op: bwcli.OpAttachment, Class: bwcli.ClassExit, ExitCode: 1}, AfterInterrupt: true}
	// Review fix 9.9: a refused login, then a signal during the logout.
	loginThenInterrupt := exampleOutcome()
	loginThenInterrupt.Source, loginThenInterrupt.Downloads, loginThenInterrupt.Verification, loginThenInterrupt.Published = nil, nil, nil, nil
	loginThenInterrupt.Failure = &run.Failure{Phase: run.PhaseLogin, Err: &bwcli.Error{Op: bwcli.OpLogin, Class: bwcli.ClassOutput, ExitCode: 0}}
	loginThenInterrupt.Interrupted, loginThenInterrupt.InterruptedIn = true, run.PhaseTeardown
	loginThenInterrupt.Logout = run.Logout{Result: run.LogoutSkipped}
	interrupted.Logout = run.Logout{Result: run.LogoutSkipped, Duration: 200 * time.Millisecond}
	login := exampleOutcome()
	login.Source, login.Downloads, login.Verification, login.Published = nil, nil, nil, nil
	login.Failure = &run.Failure{Phase: run.PhaseLogin, Err: &bwcli.Error{Op: bwcli.OpLogin, Class: bwcli.ClassOutput, ExitCode: 0}}
	commit := exampleOutcome()
	commit.Published = nil
	commit.Failure = &run.Failure{Phase: run.PhaseCommit, Err: errors.New("rename failed")}
	commit.PartialLeft = true
	unknown := exampleOutcome()
	unknown.Published = nil
	unknown.Failure = &run.Failure{Phase: run.PhaseCommit, Err: publish.ErrUnknownVerdict}
	abortFailed := exampleOutcome()
	abortFailed.Published = nil
	abortFailed.Verification.Verdict = verify.Failed
	abortFailed.Failure = &run.Failure{Phase: run.PhaseCommit, Err: errors.Join(publish.ErrFailedCapture, errors.New("remove partial directory"))}
	abortFailed.PartialLeft = true
	notFlushed := exampleOutcome()
	notFlushed.PublishWarning = errors.New("generation g is complete, but the target directory could not be flushed")
	kept := exampleOutcome()
	kept.ProfileKept = false
	kept.RemoveErr = &profile.RemoveError{Path: keptPath, Err: errors.New("busy")}
	kept.Logout = run.Logout{Result: run.LogoutFailed, Class: bwcli.ClassExit, Duration: time.Second}
	checks := &run.Outcome{Failure: &run.Failure{Phase: run.PhaseChecks, Err: run.ErrTarget}}
	hang := exampleOutcome()
	hang.Logout = run.Logout{Result: run.LogoutLimit, Duration: 10 * time.Second}
	noLogin := exampleOutcome()
	noLogin.Logout = run.Logout{Result: run.LogoutNotNeeded}

	for name, c := range map[string]struct {
		o         *run.Outcome
		want, not []string
	}{
		"failed verdict": {failed, []string{"Verdict:     failed", "Findings:    1", "Generation:  none published, the verdict is failed"}, []string{"Failed:"}},
		"interrupted": {interrupted, []string{"Generation:  none published\n", "Interrupted during attachments.\n", "Logout:      skipped by the interrupt (0.2 s)"},
			[]string{"exit, exit code", "Failed:", "Verdict:"}},
		"login refused":   {login, []string{"Failed:      login: bw login failed: output, exit code 0", "Generation:  none published"}, []string{"Interrupted", "Sync:"}},
		"commit failed":   {commit, []string{"Failed:      commit: rename failed", "The partial generation stays in the target"}, nil},
		"unknown verdict": {unknown, []string{"Failed:      commit: verification result has no known verdict"}, []string{"stays in the target"}},
		"abort failed": {abortFailed, []string{"Verdict:     failed", "Generation:  none published",
			"Failed:      commit: capture failed verification, generation not published; remove partial directory\n", "The partial generation stays in the target"}, []string{"?remove"}},
		"failure before the interrupt": {loginThenInterrupt, []string{"Failed:      login: bw login failed: output, exit code 0\nInterrupted during teardown.\n", "Logout:      skipped by the interrupt"}, nil},
		"not flushed":                  {notFlushed, []string{"Generation:  /mnt/backup/bw-takeout-20261118T101500Z-4f2a91c0.unverified\nWarning:     generation g is complete, but the target directory could not be flushed\n"}, []string{"none published", "stays in the target"}},
		"profile not removed":          {kept, []string{"Logout:      failed (exit) (1 s)", "Profile:     not removed, remove " + keptPath + " by hand"}, nil},
		"checks":                       {checks, []string{"Generation:  none published\nFailed:      checks: target is not an existing directory\n"}, []string{"Logout:", "Profile:", "bw:"}},
		"logout at the limit":          {hang, []string{"Logout:      stopped at the limit (10 s)"}, nil},
		"no login":                     {noLogin, []string{"Logout:      not needed, no login was started"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			stdout, _ := render(c.o)
			for _, w := range c.want {
				if !strings.Contains(stdout, w) {
					t.Errorf("lacks %q\n%s", w, stdout)
				}
			}
			for _, n := range c.not {
				if strings.Contains(stdout, n) {
					t.Errorf("contains %q\n%s", n, stdout)
				}
			}
		})
	}
}

// Every logout result has its own line, compared exactly (design D5 of the
// change logout-when-logged-out). The line of a run that started no login is
// not the line of a run in which bw reported no login.
func TestLogoutLines(t *testing.T) {
	for _, c := range []struct {
		l    run.Logout
		want string
	}{
		{run.Logout{Result: run.LogoutNotNeeded}, "Logout:      not needed, no login was started\n"},
		{run.Logout{Result: run.LogoutOK, Duration: 1400 * time.Millisecond}, "Logout:      ok (1.4 s)\n"},
		{run.Logout{Result: run.LogoutNotLoggedIn, Duration: 600 * time.Millisecond}, "Logout:      not needed, bw reported no login (0.6 s)\n"},
		{run.Logout{Result: run.LogoutFailed, Class: bwcli.ClassLocked, Duration: time.Second}, "Logout:      failed (locked) (1 s)\n"},
		{run.Logout{Result: run.LogoutLimit, Duration: 10 * time.Second}, "Logout:      stopped at the limit (10 s)\n"},
		{run.Logout{Result: run.LogoutSkipped, Duration: 200 * time.Millisecond}, "Logout:      skipped by the interrupt (0.2 s)\n"},
	} {
		o := exampleOutcome()
		o.Logout = c.l
		stdout, _ := render(o)
		var got string
		for _, line := range strings.SplitAfter(stdout, "\n") {
			if strings.HasPrefix(line, "Logout:") {
				got += line
			}
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.l.Result, got, c.want)
		}
	}
}

// A run with more than one login attempt names their number before the
// generation. A run with one attempt keeps its lines (design D5 of the
// change login-retry).
func TestLoginAttemptsLine(t *testing.T) {
	for _, c := range []struct {
		attempts int
		want     string
	}{
		{0, ""},
		{1, ""},
		{2, "Login:       2 attempts\n"},
		{3, "Login:       3 attempts\n"},
	} {
		o := exampleOutcome()
		o.LoginAttempts = c.attempts
		stdout, _ := render(o)
		var got string
		for _, line := range strings.SplitAfter(stdout, "\n") {
			if strings.HasPrefix(line, "Login:") {
				got += line
			}
		}
		if got != c.want {
			t.Errorf("%d attempts: got %q, want %q", c.attempts, got, c.want)
		}
		if c.want != "" && !strings.Contains(stdout, c.want+"Generation:  ") {
			t.Errorf("%d attempts: the line is not before the generation\n%s", c.attempts, stdout)
		}
	}
}

func TestStatusWithoutServerAddressUsesTheFlag(t *testing.T) {
	o := exampleOutcome()
	o.Source.ServerURL = ""
	stdout, _ := render(o)
	if !strings.Contains(stdout, "Synced from: https://vault.example.org\n") {
		t.Errorf("server of the flags missing\n%s", stdout)
	}
}

func TestValuesAreCleaned(t *testing.T) {
	o := exampleOutcome()
	o.Source.AccountEmail = "user\x1b]0;title\x07@example.org"
	o.Setup.Target = "/mnt/back\nup"
	stdout, _ := render(o)
	if strings.ContainsAny(stdout, "\x1b\x07") || !strings.Contains(stdout, "Account:     user?]0;title?@example.org (") || !strings.Contains(stdout, "Target:      /mnt/back?up\n") {
		t.Errorf("control characters not replaced\n%q", stdout)
	}
}

func TestInterruptMessages(t *testing.T) {
	if got := report.InterruptMessage(run.Interrupt{LogoutLimit: 10 * time.Second}); got != "Interrupted. Logging out, at most 10 s. Press Ctrl-C again to skip the logout." {
		t.Errorf("got %q", got)
	}
	if got := report.InterruptMessage(run.Interrupt{LogoutSkipped: true, LogoutLimit: 10 * time.Second}); got != "Interrupted. Skipping the logout." {
		t.Errorf("got %q", got)
	}
	var out, errOut bytes.Buffer
	report.New(&out, &errOut).Interrupted(run.Interrupt{LogoutLimit: 200 * time.Millisecond})
	if out.Len() != 0 || errOut.String() != "Interrupted. Logging out, at most 0.2 s. Press Ctrl-C again to skip the logout.\n" {
		t.Errorf("stdout %q, stderr %q", out.String(), errOut.String())
	}
}

func TestAge(t *testing.T) {
	for d, want := range map[time.Duration]string{
		-time.Second:                "0s",
		40 * time.Second:            "40s",
		5*time.Minute + time.Second: "5m",
		72 * time.Minute:            "1h12m",
		76 * time.Hour:              "3d4h",
	} {
		if got := report.Age(d); got != want {
			t.Errorf("Age(%v) = %q, want %q", d, got, want)
		}
	}
}

// Scenarios "Run on Linux" and "Run on macOS" of "Report names the crash
// dump protection", and the Windows line with the protection of the stub.
func TestCrashDumpLine(t *testing.T) {
	cases := map[string]struct {
		p    crashdump.Protection
		want string
	}{
		"Run on Linux":   {crashdump.Protection{CoreLimit: true, NotDumpable: true}, "Crash dumps: core limit 0, process not dumpable"},
		"Run on macOS":   {crashdump.Protection{CoreLimit: true}, "Crash dumps: core limit 0"},
		"Run on Windows": {crashdump.Protection{}, "Crash dumps: not limited on this platform"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			o := exampleOutcome()
			o.Setup.CrashDumps = c.p
			stdout, _ := render(o)
			if !strings.Contains(stdout, "Recipients:  2\n"+c.want+"\n") {
				t.Errorf("setup lines lack %q after the recipients\n%s", c.want, stdout)
			}
		})
	}
}

// Requirement "Report names the state of the profile" (design D9 of the
// change reuse-cli-profile): the setup line of each state and the last line
// of each end, compared exactly.
func TestProfileLines(t *testing.T) {
	newDevice := ", the server will list a new device)\n"
	for name, c := range map[string]struct {
		setup run.ProfileSetup
		want  string
	}{
		"Reused profile": {run.ProfileSetup{Path: keptPath, State: profile.StateReused}, "Profile:     " + keptPath + " (reused)\n"},
		"New profile":    {run.ProfileSetup{Path: keptPath, State: profile.StateNew}, "Profile:     " + keptPath + " (new" + newDevice},
		"Replaced profile": {run.ProfileSetup{Path: keptPath, State: profile.StateReplaced, Reason: profile.ReasonWorkDir},
			"Profile:     " + keptPath + " (replaced, the working directory was not empty" + newDevice},
		"Replaced after the logout": {run.ProfileSetup{Path: keptPath, State: profile.StateReplaced, Reason: profile.ReasonStillLoggedIn, FoundLoggedIn: true},
			"Profile:     " + keptPath + " (replaced, it stayed logged in after the logout" + newDevice},
		"Logged out first": {run.ProfileSetup{Path: keptPath, State: profile.StateReused, FoundLoggedIn: true, LoggedOutFirst: true},
			"Profile:     " + keptPath + " (reused, found logged in and logged out first)\n"},
		"Found logged in": {run.ProfileSetup{Path: keptPath, State: profile.StateReused, FoundLoggedIn: true},
			"Profile:     " + keptPath + " (reused, found logged in)\n"},
		"Control character": {run.ProfileSetup{Path: "/home/u/pro\x1b[2Jfiles/v-0123456789abcdef", State: profile.StateReused},
			"Profile:     /home/u/pro?[2Jfiles/v-0123456789abcdef (reused)\n"},
	} {
		t.Run(name, func(t *testing.T) {
			o := exampleOutcome()
			o.Setup.Profile = c.setup
			stdout, _ := render(o)
			if got := profileLines(stdout); got != c.want+"Profile:     kept\n" {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
	for name, c := range map[string]struct {
		kept bool
		err  error
		want string
	}{
		"Profile kept":        {true, nil, "Profile:     kept\n"},
		"Profile removed":     {false, nil, "Profile:     removed\n"},
		"Profile not removed": {false, &profile.RemoveError{Path: keptPath, Err: errors.New("busy")}, "Profile:     not removed, remove " + keptPath + " by hand\n"},
	} {
		t.Run(name, func(t *testing.T) {
			o := exampleOutcome()
			o.ProfileKept, o.RemoveErr = c.kept, c.err
			stdout, _ := render(o)
			if got := profileLines(stdout); got != "Profile:     "+keptPath+" (reused)\n"+c.want {
				t.Errorf("got %q", got)
			}
		})
	}
	// Without an opened profile, no profile line.
	o := &run.Outcome{Failure: &run.Failure{Phase: run.PhaseProfile, Err: &profile.InUseError{Server: "https://vault.example.org"}}}
	stdout, _ := render(o)
	if profileLines(stdout) != "" || !strings.Contains(stdout, "\nFailed:      profile: another run is using the profile of server https://vault.example.org\n") {
		t.Errorf("report of a refused lock\n%s", stdout)
	}
}

// profileLines returns the lines that start with "Profile:".
func profileLines(stdout string) string {
	var got string
	for _, line := range strings.SplitAfter(stdout, "\n") {
		if strings.HasPrefix(line, "Profile:") {
			got += line
		}
	}
	return got
}
