package main

import "testing"

func goodRound(state string) Round {
	return Round{
		Run: RunReport{
			Version:      "v0.1.0-rc.1",
			BWVersion:    "2026.11.1",
			ProfileState: state,
			Verdict:      "verified",
			Logout:       "ok (0.5 s)",
			ProfileEnd:   "kept",
			Generation:   "/g",
			Planned:      2,
			DownloadsOK:  2,
		},
		Verify: VerifyReport{Tool: "bw-takeout v0.1.0-rc.1", Verdict: "verified", Items: 4, Attachments: 2, Intact: true},
	}
}

func goodRounds() [2]Round {
	return [2]Round{goodRound("new, the server will list a new device"), goodRound("reused")}
}

func find(t *testing.T, cs []Check, name string) Check {
	t.Helper()
	for _, c := range cs {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no check named %q in %v", name, cs)
	return Check{}
}

func TestEvaluatePasses(t *testing.T) {
	none := Expect{Items: -1, Attachments: -1}
	for _, c := range []struct {
		name   string
		change func(*[2]Round)
		exp    Expect
		exists string // a check that must exist
		absent string // a check that must not exist
	}{
		{name: "intact", exp: none, absent: "expected counts"},
		// A warning about an export key that this project does not know, as
		// bw 2026.11.2 gives for httpAuthenticationEnabled, never lowers the
		// verdict (ADR 0007), so it must not fail the exercise. The record
		// shows it.
		{name: "warnings", exp: none, change: func(r *[2]Round) {
			for i := range r {
				r[i].Run.Warnings = 1
				r[i].Verify.Warnings = 1
			}
		}},
		{name: "round 1 reused", exp: none, exists: "round 1: profile new or reused", change: func(r *[2]Round) {
			r[0].Run.ProfileState = "reused"
		}},
		{name: "expected counts given", exp: Expect{Items: 4, Attachments: 2}, exists: "expected counts"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := goodRounds()
			if c.change != nil {
				c.change(&r)
			}
			cs := evaluate(r, c.exp)
			if len(cs) < 10 {
				t.Fatalf("only %d checks", len(cs))
			}
			for _, ch := range cs {
				if !ch.Pass {
					t.Errorf("check %q failed: %s", ch.Name, ch.Detail)
				}
				if ch.Name == c.absent {
					t.Errorf("check %q exists", c.absent)
				}
			}
			if c.exists != "" {
				find(t, cs, c.exists)
			}
		})
	}
}

func TestEvaluateFailsOneCheck(t *testing.T) {
	none := Expect{Items: -1, Attachments: -1}
	withVersion := func(v string) func(*[2]Round) {
		return func(r *[2]Round) {
			for i := range r {
				r[i].Run.Version = v
				r[i].Verify.Tool = "bw-takeout " + v
			}
		}
	}
	for _, c := range []struct {
		name   string
		change func(*[2]Round)
		exp    Expect
		check  string
	}{
		{"failed verdict", func(r *[2]Round) { r[0].Run.Verdict = "unverified" }, none, "round 1: verdict verified, no findings"},
		{"findings in the run", func(r *[2]Round) { r[1].Run.Findings = 1 }, none, "round 2: verdict verified, no findings"},
		{"findings in verify", func(r *[2]Round) { r[1].Verify.Findings = 1 }, none, "round 2: verify intact and verified, no findings"},
		{"failed download", func(r *[2]Round) { r[0].Run.DownloadsOK = 1; r[0].Run.DownloadsFailed = 1 }, none, "round 1: all downloads ok"},
		{"exit status", func(r *[2]Round) { r[0].RunExit = 3 }, none, "round 1: exit status 0"},
		{"round 2 new profile", func(r *[2]Round) { r[1].Run.ProfileState = "new, the server will list a new device" }, none, "round 2: profile reused"},
		{"logout failed", func(r *[2]Round) { r[1].Run.Logout = "failed (bw is still logged in) (1 s)" }, none, "round 2: logout ok"},
		{"verify not intact", func(r *[2]Round) { r[0].VerifyExit = 1; r[0].Verify.Intact = false }, none, "round 1: verify intact and verified, no findings"},
		{"counts differ", func(r *[2]Round) { r[1].Verify.Items = 5 }, none, "rounds agree on items and attachments"},
		{"expected counts wrong", nil, Expect{Items: 5, Attachments: 2}, "expected counts"},
		{"not a candidate: devel", withVersion("(devel)"), none, "version is a release candidate"},
		{"not a candidate: release", withVersion("v0.1.0"), none, "version is a release candidate"},
		{"not a candidate: pseudo-version", withVersion("v0.1.1-0.20261214-abc"), none, "version is a release candidate"},
		{"verify tool mismatch", func(r *[2]Round) { r[0].Verify.Tool = "bw-takeout v0.1.0-rc.2" }, none, "verify names the version of the run"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := goodRounds()
			if c.change != nil {
				c.change(&r)
			}
			if find(t, evaluate(r, c.exp), c.check).Pass {
				t.Errorf("check %q passed", c.check)
			}
		})
	}
}

func goodInterrupt() Round {
	return Round{
		Run:     RunReport{Version: "v0.1.0-rc.1", InterruptedIn: "export", Logout: "ok (0.4 s)", Generation: "none published"},
		RunExit: 1,
	}
}

func TestEvaluateInterrupt(t *testing.T) {
	for _, c := range evaluateInterrupt(goodInterrupt()) {
		if !c.Pass {
			t.Errorf("check %q failed: %s", c.Name, c.Detail)
		}
	}
	late := goodInterrupt()
	late.RunExit = 0
	late.Run.InterruptedIn = ""
	late.Run.Generation = "/g"
	cs := evaluateInterrupt(late)
	for _, name := range []string{"interrupt round: exit status 1", "interrupt round: interrupted", "interrupt round: no generation published"} {
		if find(t, cs, name).Pass {
			t.Errorf("late interrupt passed %q", name)
		}
	}
}
