package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Round is what one backup round and the verify of its generation gave.
type Round struct {
	Run        RunReport
	RunExit    int
	Verify     VerifyReport
	VerifyExit int
	// NotRun marks a round that did not start because round 1 published no
	// generation.
	NotRun bool
}

// Expect holds the counts the maintainer expects in the vault. A negative
// value means that the count was not given.
type Expect struct {
	Items       int
	Attachments int
}

// Check is one row of the record.
type Check struct {
	Name   string
	Pass   bool
	Detail string
}

var releaseCandidate = regexp.MustCompile(`^v\d+\.\d+\.\d+-rc\.\d+$`)

func check(name string, pass bool, detail string) Check {
	return Check{Name: name, Pass: pass, Detail: detail}
}

// evaluate checks the two rounds of the exercise.
func evaluate(rounds [2]Round, exp Expect) []Check {
	var cs []Check
	for i, r := range rounds {
		n := i + 1
		cs = append(cs,
			check(fmt.Sprintf("round %d: exit status 0", n), r.RunExit == 0, fmt.Sprintf("exit status %d", r.RunExit)),
			// Warnings never lower the verdict (ADR 0007), so they do not fail
			// a check. The record lists their kinds.
			check(fmt.Sprintf("round %d: verdict verified, no findings", n),
				r.Run.Verdict == "verified" && r.Run.Findings == 0,
				fmt.Sprintf("verdict %q, %d findings, %d warnings", r.Run.Verdict, r.Run.Findings, r.Run.Warnings)),
			check(fmt.Sprintf("round %d: all downloads ok", n),
				r.Run.DownloadsFailed == 0 && r.Run.DownloadsOK == r.Run.Planned,
				fmt.Sprintf("%d planned, %d ok, %d failed", r.Run.Planned, r.Run.DownloadsOK, r.Run.DownloadsFailed)),
			check(fmt.Sprintf("round %d: logout ok", n), strings.HasPrefix(r.Run.Logout, "ok"), fmt.Sprintf("logout %q", r.Run.Logout)),
			check(fmt.Sprintf("round %d: verify intact and verified, no findings", n),
				r.VerifyExit == 0 && r.Verify.Intact && r.Verify.Verdict == "verified" && r.Verify.Findings == 0,
				fmt.Sprintf("exit status %d, intact %v, verdict %q, %d findings, %d warnings", r.VerifyExit, r.Verify.Intact, r.Verify.Verdict, r.Verify.Findings, r.Verify.Warnings)),
		)
	}
	state1 := rounds[0].Run.ProfileState
	cs = append(cs,
		check("round 1: profile new or reused", strings.HasPrefix(state1, "new") || strings.HasPrefix(state1, "reused"),
			fmt.Sprintf("profile %q", state1)),
		check("round 2: profile reused", rounds[1].Run.ProfileState == "reused", fmt.Sprintf("profile %q", rounds[1].Run.ProfileState)),
	)
	a, b := rounds[0].Verify, rounds[1].Verify
	cs = append(cs, check("rounds agree on items and attachments", a.Items == b.Items && a.Attachments == b.Attachments,
		fmt.Sprintf("round 1: %d items, %d attachments; round 2: %d items, %d attachments", a.Items, a.Attachments, b.Items, b.Attachments)))
	if exp.Items >= 0 || exp.Attachments >= 0 {
		ok := true
		for _, v := range []VerifyReport{a, b} {
			ok = ok && (exp.Items < 0 || v.Items == exp.Items) && (exp.Attachments < 0 || v.Attachments == exp.Attachments)
		}
		cs = append(cs, check("expected counts", ok, fmt.Sprintf("expected items %d, attachments %d (negative: not given); found %d and %d", exp.Items, exp.Attachments, a.Items, a.Attachments)))
	}
	v1, v2 := rounds[0].Run.Version, rounds[1].Run.Version
	cs = append(cs,
		check("version is a release candidate", releaseCandidate.MatchString(v1) && releaseCandidate.MatchString(v2), fmt.Sprintf("version %q", v1)),
		check("verify names the version of the run",
			a.Tool == "bw-takeout "+v1 && b.Tool == "bw-takeout "+v2, fmt.Sprintf("verify names %q, the run %q", a.Tool, "bw-takeout "+v1)),
	)
	return cs
}

// evaluateInterrupt checks the optional round in which the maintainer
// presses Ctrl-C.
func evaluateInterrupt(r Round) []Check {
	return []Check{
		check("interrupt round: exit status 1", r.RunExit == 1, fmt.Sprintf("exit status %d", r.RunExit)),
		check("interrupt round: interrupted", r.Run.InterruptedIn != "", fmt.Sprintf("interrupted during %q", r.Run.InterruptedIn)),
		check("interrupt round: logout reported", r.Run.Logout != "", fmt.Sprintf("logout %q", r.Run.Logout)),
		check("interrupt round: no generation published", strings.HasPrefix(r.Run.Generation, "none published"), "the report names no published generation"),
	}
}
