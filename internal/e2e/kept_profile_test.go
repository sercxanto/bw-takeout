//go:build vaultwarden && linux

package e2e

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/profile"
)

// Scenarios of the kept profile: two backup runs of one account against
// one server use one kept profile, and the server lists one device for
// them; a profile left logged in by a killed run is replaced, and the
// server lists one new device.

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

// leaveLoggedIn logs in with the real bw in the kept profile of the server
// under state and leaves it logged in, as a run that was killed after its
// login does. The session key is dropped and never printed.
func leaveLoggedIn(t *testing.T, s *vaultServer, a *account, state string) {
	t.Helper()
	name, err := profile.Name(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(state, "bw-takeout", "profiles", name, profile.DataDirName)
	b := &seedBW{
		bw:      bwPath(t),
		profile: data,
		env: []string{
			"PATH=" + os.Getenv("PATH"),
			"HOME=" + t.TempDir(),
			"BITWARDENCLI_APPDATA_DIR=" + data,
			"NODE_EXTRA_CA_CERTS=" + s.CAFile,
			"BW_NOINTERACTION=true",
			seedPasswordVar + "=" + a.Password,
		},
	}
	session, err := b.run(nil, "login", a.Email, "--passwordenv", seedPasswordVar, "--raw")
	if err != nil {
		t.Fatal(err)
	}
	keepOutOfLog("session key", string(session))
	if len(session) != 88 {
		t.Fatalf("login in the kept profile: a session key of %d bytes, want 88", len(session))
	}
}

func TestProfileLeftLoggedInByAKilledRun(t *testing.T) {
	s, a, _ := seededServer(t)
	api, err := a.login(s.Client, s.URL)
	if err != nil {
		t.Fatal(err)
	}

	first := runBackup(t, s, a, nil)
	if first.ExitCode != 0 {
		t.Fatalf("first run: exit status %d\n%s", first.ExitCode, first.redacted(a))
	}
	afterFirst := api.deviceIDs(t)

	leaveLoggedIn(t, s, a, first.State)

	second := runBackupIn(t, s, a, nil, backupLimit, bwPath(t), first.State)
	if second.ExitCode != 0 {
		t.Fatalf("second run: exit status %d\n%s", second.ExitCode, second.redacted(a))
	}
	if v, _ := second.reportLine("Verdict:"); v != "verified" {
		t.Errorf("second run: verdict %q", v)
	}
	if p, _ := second.reportLine("Profile:"); !strings.HasSuffix(p, "(replaced, the kept profile could not be used, the server will list a new device)") {
		t.Errorf("second run: profile line %q, want the replaced profile", p)
	}
	if p := lastReportLine(second.Report, "Profile:"); p != "kept" {
		t.Errorf("second run: last profile line %q, want kept", p)
	}
	second.wantKeptProfile(t, s)
	if n := len(added(afterFirst, api.deviceIDs(t))); n != 1 {
		t.Errorf("the second run added %d devices, want 1", n)
	}
}
