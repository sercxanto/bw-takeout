package main

import (
	"strings"
	"testing"
)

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

func TestEvaluateAllPass(t *testing.T) {
	cs := evaluate(goodRounds(), Expect{Items: -1, Attachments: -1})
	for _, c := range cs {
		if !c.Pass {
			t.Errorf("check %q failed: %s", c.Name, c.Detail)
		}
	}
	if len(cs) < 10 {
		t.Fatalf("only %d checks", len(cs))
	}
}

func TestEvaluateFailedVerdict(t *testing.T) {
	r := goodRounds()
	r[0].Run.Verdict = "unverified"
	c := find(t, evaluate(r, Expect{Items: -1, Attachments: -1}), "round 1: verdict verified, no findings")
	if c.Pass {
		t.Fatal("unverified verdict passed")
	}
}

func TestEvaluateFindingsFail(t *testing.T) {
	r := goodRounds()
	r[1].Run.Findings = 1
	if find(t, evaluate(r, Expect{Items: -1, Attachments: -1}), "round 2: verdict verified, no findings").Pass {
		t.Fatal("a finding passed")
	}
	r = goodRounds()
	r[1].Verify.Findings = 1
	if find(t, evaluate(r, Expect{Items: -1, Attachments: -1}), "round 2: verify intact and verified, no findings").Pass {
		t.Fatal("a finding of verify passed")
	}
}

// A warning about an export key that this project does not know, as
// bw 2026.11.2 gives for httpAuthenticationEnabled, never lowers the verdict
// (ADR 0007), so it must not fail the exercise. The record shows it.
func TestEvaluateWarningsAreNotFailures(t *testing.T) {
	r := goodRounds()
	for i := range r {
		r[i].Run.Warnings = 1
		r[i].Verify.Warnings = 1
	}
	for _, c := range evaluate(r, Expect{Items: -1, Attachments: -1}) {
		if !c.Pass {
			t.Errorf("check %q failed on a warning: %s", c.Name, c.Detail)
		}
	}
}

func TestEvaluateFailedDownload(t *testing.T) {
	r := goodRounds()
	r[0].Run.DownloadsOK = 1
	r[0].Run.DownloadsFailed = 1
	if find(t, evaluate(r, Expect{Items: -1, Attachments: -1}), "round 1: all downloads ok").Pass {
		t.Fatal("a failed download passed")
	}
}

func TestEvaluateExitStatus(t *testing.T) {
	r := goodRounds()
	r[0].RunExit = 3
	c := find(t, evaluate(r, Expect{Items: -1, Attachments: -1}), "round 1: exit status 0")
	if c.Pass || !strings.Contains(c.Detail, "3") {
		t.Fatalf("exit 3: %+v", c)
	}
}

func TestEvaluateRound2ProfileNew(t *testing.T) {
	r := goodRounds()
	r[1].Run.ProfileState = "new, the server will list a new device"
	c := find(t, evaluate(r, Expect{Items: -1, Attachments: -1}), "round 2: profile reused")
	if c.Pass || !strings.Contains(c.Detail, "new") {
		t.Fatalf("new profile in round 2: %+v", c)
	}
}

func TestEvaluateRound1ProfileReusedIsFine(t *testing.T) {
	r := goodRounds()
	r[0].Run.ProfileState = "reused"
	c := find(t, evaluate(r, Expect{Items: -1, Attachments: -1}), "round 1: profile new or reused")
	if !c.Pass {
		t.Fatalf("reused in round 1 failed: %+v", c)
	}
}

func TestEvaluateLogoutNotOk(t *testing.T) {
	r := goodRounds()
	r[1].Run.Logout = "failed (bw is still logged in) (1 s)"
	if find(t, evaluate(r, Expect{Items: -1, Attachments: -1}), "round 2: logout ok").Pass {
		t.Fatal("failed logout passed")
	}
}

func TestEvaluateVerifyNotIntact(t *testing.T) {
	r := goodRounds()
	r[0].VerifyExit = 1
	r[0].Verify.Intact = false
	if find(t, evaluate(r, Expect{Items: -1, Attachments: -1}), "round 1: verify intact and verified, no findings").Pass {
		t.Fatal("failed verify passed")
	}
}

func TestEvaluateCountsDiffer(t *testing.T) {
	r := goodRounds()
	r[1].Verify.Items = 5
	if find(t, evaluate(r, Expect{Items: -1, Attachments: -1}), "rounds agree on items and attachments").Pass {
		t.Fatal("different counts passed")
	}
}

func TestEvaluateExpectedCounts(t *testing.T) {
	if !find(t, evaluate(goodRounds(), Expect{Items: 4, Attachments: 2}), "expected counts").Pass {
		t.Fatal("matching expected counts failed")
	}
	if find(t, evaluate(goodRounds(), Expect{Items: 5, Attachments: 2}), "expected counts").Pass {
		t.Fatal("expected 5 items passed with 4")
	}
	for _, c := range evaluate(goodRounds(), Expect{Items: -1, Attachments: -1}) {
		if c.Name == "expected counts" {
			t.Fatal("expected counts checked although none were given")
		}
	}
}

func TestEvaluateVersionNotCandidate(t *testing.T) {
	for _, tc := range []struct {
		version string
		pass    bool
	}{{"v0.1.0-rc.2", true}, {"v0.1.0-rc.10", true}, {"(devel)", false}, {"v0.1.0", false}, {"v0.1.1-0.20261214-abc", false}} {
		r := goodRounds()
		r[0].Run.Version = tc.version
		r[1].Run.Version = tc.version
		r[0].Verify.Tool = "bw-takeout " + tc.version
		r[1].Verify.Tool = "bw-takeout " + tc.version
		got := find(t, evaluate(r, Expect{Items: -1, Attachments: -1}), "version is a release candidate").Pass
		if got != tc.pass {
			t.Errorf("version %q: pass = %v", tc.version, got)
		}
	}
}

func TestEvaluateVerifyToolMismatch(t *testing.T) {
	r := goodRounds()
	r[0].Verify.Tool = "bw-takeout v0.1.0-rc.2"
	if find(t, evaluate(r, Expect{Items: -1, Attachments: -1}), "verify names the version of the run").Pass {
		t.Fatal("version mismatch passed")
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
