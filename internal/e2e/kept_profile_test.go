//go:build vaultwarden && linux

package e2e

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

// Scenario of the change reuse-cli-profile, task 5.2: two backup runs of
// one account against one server use one kept profile, and the server
// lists one device for them.

// deviceIDs reads the identifiers of the devices of the account over the
// API, sorted.
func (s *apiSession) deviceIDs(t *testing.T) []string {
	t.Helper()
	var list struct {
		Data []struct {
			Identifier string `json:"identifier"`
		} `json:"data"`
	}
	if err := s.do(http.MethodGet, "/api/devices", nil, &list); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, d := range list.Data {
		ids = append(ids, d.Identifier)
	}
	slices.Sort(ids)
	return ids
}

// added returns the identifiers in after that are not in before.
func added(before, after []string) []string {
	var out []string
	for _, id := range after {
		if !slices.Contains(before, id) {
			out = append(out, id)
		}
	}
	return out
}

func TestTwoBackupsKeepOneDevice(t *testing.T) {
	s, a, _ := seededServer(t)
	// The devices of the seed profile and of this API login.
	api, err := a.login(s.Client, s.URL)
	if err != nil {
		t.Fatal(err)
	}
	before := api.deviceIDs(t)
	t.Logf("%d devices before the first run", len(before))

	first := runBackup(t, s, a, nil)
	if first.ExitCode != 0 {
		t.Fatalf("first run: exit status %d\n%s", first.ExitCode, first.redacted(a))
	}
	if v, _ := first.reportLine("Verdict:"); v != "verified" {
		t.Errorf("first run: verdict %q", v)
	}
	if p, _ := first.reportLine("Profile:"); !strings.HasSuffix(p, "(new, the server will list a new device)") {
		t.Errorf("first run: profile line %q", p)
	}
	afterFirst := added(before, api.deviceIDs(t))
	if len(afterFirst) != 1 {
		t.Fatalf("the first run added %d devices, want 1", len(afterFirst))
	}

	second := runBackupIn(t, s, a, nil, backupLimit, bwPath(t), first.State)
	if second.ExitCode != 0 {
		t.Fatalf("second run: exit status %d\n%s", second.ExitCode, second.redacted(a))
	}
	if v, _ := second.reportLine("Verdict:"); v != "verified" {
		t.Errorf("second run: verdict %q", v)
	}
	if p, _ := second.reportLine("Profile:"); !strings.HasSuffix(p, "(reused)") {
		t.Errorf("second run: profile line %q, want the reused profile", p)
	}
	if p := lastReportLine(second.Report, "Profile:"); p != "kept" {
		t.Errorf("second run: last profile line %q, want kept", p)
	}
	afterSecond := added(before, api.deviceIDs(t))
	if len(afterSecond) != 1 || afterSecond[0] != afterFirst[0] {
		t.Errorf("after the second run the runs hold %d devices, want the one of the first run", len(afterSecond))
	}
	second.wantKeptProfile(t, s)
}
