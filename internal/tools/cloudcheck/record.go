package main

import (
	"fmt"
	"strings"
	"time"
)

// Meta holds what the record says about the system and the program.
type Meta struct {
	Date    time.Time
	GOOS    string
	GOARCH  string
	Program string
	Server  string
}

// renderRecord writes the Markdown block for the test strategy. It reads
// only the structured fields of the reports, so no account address, account
// ID, path or item ID can reach it.
func renderRecord(m Meta, rounds [2]Round, interrupt *Round, checks []Check) string {
	var b strings.Builder
	line := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }

	line("### Cloud and Windows exercise of %s", m.Date.Format("2 January 2006"))
	line("")
	line("| | |")
	line("|---|---|")
	line("| System | %s/%s |", m.GOOS, m.GOARCH)
	line("| Program | %s |", m.Program)
	line("| Server | %s |", m.Server)
	line("| `bw` | %s, sha256 %s |", rounds[0].Run.BWVersion, rounds[0].Run.BWSHA256)
	line("")
	line("| Round | Profile at the start | Counts in `verify` | Logout | Profile at the end | Login attempts |")
	line("|---|---|---|---|---|---|")
	for i, r := range rounds {
		attempts := r.Run.LoginAttempts
		if attempts == 0 {
			attempts = 1
		}
		line("| %d | %s | %d items, %d attachments | %s | %s | %d |",
			i+1, r.Run.ProfileState, r.Verify.Items, r.Verify.Attachments, r.Run.Logout, r.Run.ProfileEnd, attempts)
	}
	if interrupt != nil {
		line("")
		line("Interrupt round: interrupted during %s, logout %s, exit status %d.", interrupt.Run.InterruptedIn, interrupt.Run.Logout, interrupt.RunExit)
	}
	for i, r := range rounds {
		if r.NotRun {
			line("")
			line("Round %d did not run because round 1 published no generation.", i+1)
		}
		if r.Run.FailedPhase != "" {
			line("")
			line("Round %d ended with a failure in the phase %s.", i+1, r.Run.FailedPhase)
		}
		if len(r.Run.FindingKinds) > 0 {
			line("")
			line("Findings and warnings of round %d: %s.", i+1, strings.Join(r.Run.FindingKinds, ", "))
		}
	}
	line("")
	line("| Check | Result | Detail |")
	line("|---|---|---|")
	for _, c := range checks {
		result := "fail"
		if c.Pass {
			result = "pass"
		}
		line("| %s | %s | %s |", c.Name, result, c.Detail)
	}
	return b.String()
}
