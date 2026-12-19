package main

import (
	"reflect"
	"strings"
	"testing"
)

const verifiedRun = `Version:     v0.1.0-rc.1
bw:          /usr/local/bin/bw
bw version:  2026.11.1, sha256 5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3
Server:      https://vault.bitwarden.com
Crash dumps: core limit 0, process not dumpable
Profile:     /home/u/.local/state/bw-takeout/abc (reused)
Leftovers:   none
Sync:        fresh
Synced from: https://vault.bitwarden.com
Account:     alice@example.org (11111111-2222-3333-4444-555555555555)
Attachments: 2 planned
  1/2 ok
  2/2 ok
Verdict:     verified
Scope:       something
Limits:      none
Findings:    0
Warnings:    0
Generation:  /backup/bw-takeout-20261214T100000Z-1a2b3c4d
Logout:      ok (0.5 s)
Profile:     removed
`

func TestParseRunVerified(t *testing.T) {
	got := parseRun(verifiedRun)
	want := RunReport{
		Version:      "v0.1.0-rc.1",
		BWVersion:    "2026.11.1",
		BWSHA256:     "5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3",
		Server:       "https://vault.bitwarden.com",
		ProfileState: "reused",
		Planned:      2,
		DownloadsOK:  2,
		Verdict:      "verified",
		Generation:   "/backup/bw-takeout-20261214T100000Z-1a2b3c4d",
		Logout:       "ok (0.5 s)",
		ProfileEnd:   "removed",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseRun:\n got %+v\nwant %+v", got, want)
	}
}

func TestParseRunNewProfileState(t *testing.T) {
	text := "Profile:     /p/x (new, the server will list a new device)\n"
	if got := parseRun(text).ProfileState; got != "new, the server will list a new device" {
		t.Fatalf("ProfileState = %q", got)
	}
}

func TestParseRunFindings(t *testing.T) {
	text := "Findings:    2\n" +
		"  failed passkey_count_mismatch item=ABC expected=1 found=0\n" +
		"  warning unknown_key field=items[].login.newKey\n" +
		"Warnings:    1\n" +
		"  warning unknown_item_type item_type=9\n" +
		"Generation:  none published\n"
	got := parseRun(text)
	if got.Findings != 2 || got.Warnings != 1 {
		t.Fatalf("counts = %d, %d", got.Findings, got.Warnings)
	}
	want := []string{"failed passkey_count_mismatch", "warning unknown_key", "warning unknown_item_type"}
	if !reflect.DeepEqual(got.FindingKinds, want) {
		t.Fatalf("FindingKinds = %q, want %q", got.FindingKinds, want)
	}
	for _, k := range got.FindingKinds {
		if strings.Contains(k, "ABC") || strings.Contains(k, "=") {
			t.Fatalf("kind %q keeps a value", k)
		}
	}
	if got.Generation != "none published" {
		t.Fatalf("Generation = %q", got.Generation)
	}
}

func TestParseRunFailedDownload(t *testing.T) {
	text := "Attachments: 2 planned\n  1/2 ok\n  2/2 failed (timeout), item X, attachment Y\n"
	got := parseRun(text)
	if got.Planned != 2 || got.DownloadsOK != 1 || got.DownloadsFailed != 1 {
		t.Fatalf("downloads = planned %d ok %d failed %d", got.Planned, got.DownloadsOK, got.DownloadsFailed)
	}
}

func TestParseRunInterrupted(t *testing.T) {
	text := "Interrupted during export.\nFailed:      login: something about bw\nLogin:       2 attempts\n"
	got := parseRun(text)
	if got.InterruptedIn != "export" {
		t.Fatalf("InterruptedIn = %q", got.InterruptedIn)
	}
	if got.FailedPhase != "login" {
		t.Fatalf("FailedPhase = %q", got.FailedPhase)
	}
	if got.LoginAttempts != 2 {
		t.Fatalf("LoginAttempts = %d", got.LoginAttempts)
	}
}

func TestParseRunPathWithParentheses(t *testing.T) {
	text := "Profile:     /tmp/a (b)/p (reused)\n"
	if got := parseRun(text).ProfileState; got != "reused" {
		t.Fatalf("ProfileState = %q", got)
	}
}

func TestParseRunKeptProfileEnd(t *testing.T) {
	text := "Profile:     /p/x (reused)\nProfile:     kept\n"
	got := parseRun(text)
	if got.ProfileState != "reused" || got.ProfileEnd != "kept" {
		t.Fatalf("state %q end %q", got.ProfileState, got.ProfileEnd)
	}
}

func TestParseVerify(t *testing.T) {
	text := `Generation:  bw-takeout-20261214T100000Z-1a2b3c4d
Created:     2026-12-14T10:00:00Z
Tool:        bw-takeout v0.1.0-rc.1
Server:      https://vault.bitwarden.com
Account:     alice@example.org (11111111-2222-3333-4444-555555555555)
Items:       4
Attachments: 2
Archive:     intact, 7 entries match the manifest
Verdict:     verified
Findings:    0
Warnings:    0
`
	got := parseVerify(text)
	want := VerifyReport{Tool: "bw-takeout v0.1.0-rc.1", Verdict: "verified", Items: 4, Attachments: 2, Intact: true}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseVerify:\n got %+v\nwant %+v", got, want)
	}
}
