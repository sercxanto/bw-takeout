package main

import (
	"strings"
	"testing"
	"time"
)

func testMeta() Meta {
	return Meta{
		Date:    time.Date(2026, 12, 14, 18, 30, 0, 0, time.UTC),
		GOOS:    "windows",
		GOARCH:  "amd64",
		Program: "bw-takeout v0.1.0-rc.1 (commit abc, go1.27.3, windows/amd64)",
		Server:  "https://vault.bitwarden.com",
	}
}

func recordRounds() [2]Round {
	r := goodRounds()
	r[0].Run.BWVersion = "2026.11.1"
	r[0].Run.BWSHA256 = "5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3"
	return r
}

func TestRecordNamesTheResults(t *testing.T) {
	rounds := recordRounds()
	cs := evaluate(rounds, Expect{Items: -1, Attachments: -1})
	out := renderRecord(testMeta(), rounds, nil, cs)
	for _, want := range []string{
		"### Cloud and Windows exercise of 14 December 2026",
		"windows/amd64",
		"bw-takeout v0.1.0-rc.1 (commit abc, go1.27.3, windows/amd64)",
		"https://vault.bitwarden.com",
		"2026.11.1",
		"5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3",
		"new, the server will list a new device",
		"4 items, 2 attachments",
		"| round 2: profile reused | pass |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("record lacks %q:\n%s", want, out)
		}
	}
}

func TestRecordShowsAFailedCheck(t *testing.T) {
	rounds := recordRounds()
	rounds[1].Run.ProfileState = "new, the server will list a new device"
	cs := evaluate(rounds, Expect{Items: -1, Attachments: -1})
	out := renderRecord(testMeta(), rounds, nil, cs)
	if !strings.Contains(out, "| round 2: profile reused | fail |") {
		t.Fatalf("no failed row:\n%s", out)
	}
}

// The record is pasted into the repository, so it must hold none of the
// account address, the account ID, a path, or an ID of an item.
func TestRecordHoldsNoSecret(t *testing.T) {
	report := verifiedRun + "Findings:    1\n  failed passkey_count_mismatch item=ITEM-ID-123 expected=1 found=0\n" +
		"Failed:      export: bw wrote something about alice@example.org\n"
	run := parseRun(report)
	run.Generation = `C:\Users\alice\backup\bw-takeout-20261214T100000Z-1a2b3c4d`
	verify := parseVerify("Tool:        bw-takeout v0.1.0-rc.1\nAccount:     alice@example.org (11111111-2222-3333-4444-555555555555)\nItems:       4\nAttachments: 2\nArchive:     intact, 7 entries match the manifest\nVerdict:     verified\n")
	rounds := [2]Round{{Run: run, Verify: verify}, {Run: run, Verify: verify}}
	interrupt := Round{Run: run}
	cs := append(evaluate(rounds, Expect{Items: -1, Attachments: -1}), evaluateInterrupt(interrupt)...)
	out := renderRecord(testMeta(), rounds, &interrupt, cs)
	for _, secret := range []string{
		"alice", "example.org", "11111111-2222", "ITEM-ID-123", `C:\Users`, "/home/u", "/backup/", "1a2b3c4d", "something about",
	} {
		if strings.Contains(out, secret) {
			t.Errorf("record holds %q:\n%s", secret, out)
		}
	}
	if !strings.Contains(out, "failed passkey_count_mismatch") {
		t.Errorf("record lacks the kind of the finding:\n%s", out)
	}
}

func TestRecordWithInterruptRound(t *testing.T) {
	rounds := recordRounds()
	interrupt := goodInterrupt()
	cs := append(evaluate(rounds, Expect{Items: -1, Attachments: -1}), evaluateInterrupt(interrupt)...)
	with := renderRecord(testMeta(), rounds, &interrupt, cs)
	without := renderRecord(testMeta(), rounds, nil, evaluate(rounds, Expect{Items: -1, Attachments: -1}))
	if !strings.Contains(with, "interrupted during export") {
		t.Errorf("record lacks the interrupt round:\n%s", with)
	}
	if strings.Contains(without, "interrupt round") {
		t.Errorf("record without an interrupt round mentions it:\n%s", without)
	}
}
