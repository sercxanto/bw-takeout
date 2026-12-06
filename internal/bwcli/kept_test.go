package bwcli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
)

// Requirement: Every process uses the run's data directory, for a kept
// profile (design D6 of the change reuse-cli-profile).

const keptServer = "https://vault.example.test"

// keptFixture is a client of a kept data directory: data.json exists
// before the first start, and the status reports the given document.
func keptFixture(t *testing.T, status string) *fixture {
	t.Helper()
	f := newFixture(t, scenario(
		"--version", bwclitest.Behavior{Stdout: "2026.11.1\n"},
		"status", bwclitest.Behavior{Stdout: status},
		"login", bwclitest.Behavior{Stdout: testKey},
	), func(c *Config) { c.KeptServer = keptServer })
	if err := os.WriteFile(filepath.Join(f.data, dataFile), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.term.terminal = true
	return f
}

func (f *fixture) logins() int {
	f.t.Helper()
	n := 0
	for _, r := range f.records() {
		if len(r.Args) > 0 && r.Args[0] == "login" {
			n++
		}
	}
	return n
}

func TestKeptProfileReportsAnotherServer(t *testing.T) {
	f := keptFixture(t, `{"serverUrl":"https://other.example.test","status":"unauthenticated"}`)
	if _, err := f.client.Version(bg); err != nil {
		t.Fatal(err)
	}
	_, err := f.client.ConfirmKeptProfile(bg)
	e := wantClass(t, err, ClassProfileNotUsed)
	if e.Op != OpStatus {
		t.Errorf("operation %s", e.Op)
	}
	wantClass(t, f.client.Login(bg), ClassProfileNotUsed)
	if n := f.logins(); n != 0 {
		t.Errorf("%d logins started", n)
	}
}

func TestKeptProfileReportsNoServer(t *testing.T) {
	f := keptFixture(t, `{"serverUrl":null,"lastSync":null,"status":"unauthenticated"}`)
	if _, err := f.client.Version(bg); err != nil {
		t.Fatal(err)
	}
	_, err := f.client.ConfirmKeptProfile(bg)
	if e := wantClass(t, err, ClassOutput); e.Op != OpStatus {
		t.Errorf("operation %s", e.Op)
	}
	wantClass(t, f.client.Login(bg), ClassProfileNotUsed)
	if n := f.logins(); n != 0 {
		t.Errorf("%d logins started", n)
	}
}

func TestKeptProfileReportsTheServerInAnotherForm(t *testing.T) {
	for _, server := range []string{keptServer + "/", "https://Vault.Example.test:443"} {
		f := keptFixture(t, `{"serverUrl":"`+server+`","status":"locked"}`)
		if _, err := f.client.Version(bg); err != nil {
			t.Fatal(err)
		}
		st, err := f.client.ConfirmKeptProfile(bg)
		if err != nil || st.State != StateLocked || st.ServerURL != server {
			t.Fatalf("%s: got %+v, %v", server, st, err)
		}
		if err := f.client.Login(bg); err != nil {
			t.Fatalf("%s: login %v", server, err)
		}
		if n := f.logins(); n != 1 {
			t.Errorf("%d logins started", n)
		}
	}
}

// For a kept profile, the version query alone does not confirm the data
// directory, and the confirmation needs the version query first.
func TestKeptProfileNeedsTheStatus(t *testing.T) {
	f := keptFixture(t, `{"serverUrl":"`+keptServer+`","status":"unauthenticated"}`)
	if _, err := f.client.ConfirmKeptProfile(bg); ClassOf(err) != ClassProfileNotUsed {
		t.Errorf("confirmation before the version query: %v", err)
	}
	if len(f.records()) != 0 {
		t.Error("bw started before the version query")
	}
	if _, err := f.client.Version(bg); err != nil {
		t.Fatal(err)
	}
	if f.client.profileUsed {
		t.Error("data directory confirmed by the version query alone")
	}
	wantClass(t, f.client.Login(bg), ClassProfileNotUsed)
	if _, err := f.client.ConfirmKeptProfile(bg); err != nil {
		t.Fatal(err)
	}
	if !f.client.profileUsed {
		t.Error("data directory not confirmed")
	}
}

// A kept data directory in which bw does not find data.json fails as a
// new one does.
func TestKeptProfileWithoutDataFile(t *testing.T) {
	f := keptFixture(t, `{"serverUrl":"`+keptServer+`","status":"unauthenticated"}`)
	if err := os.Remove(filepath.Join(f.data, dataFile)); err != nil {
		t.Fatal(err)
	}
	if err := bwclitest.WriteScenario(f.data, scenario("--version", bwclitest.Behavior{Stdout: "2026.11.1\n", SkipData: true})); err != nil {
		t.Fatal(err)
	}
	_, err := f.client.Version(bg)
	wantClass(t, err, ClassProfileNotUsed)
	if _, err := f.client.ConfirmKeptProfile(bg); ClassOf(err) != ClassProfileNotUsed {
		t.Errorf("confirmation without data.json: %v", err)
	}
}

// A new profile is confirmed by the version query alone, and
// ConfirmKeptProfile refuses for it.
func TestNewProfileIsConfirmedByTheVersionQuery(t *testing.T) {
	f := newFixture(t, scenario("--version", bwclitest.Behavior{Stdout: "2026.11.1\n"}, "status", bwclitest.Behavior{Stdout: `{"serverUrl":"` + keptServer + `","status":"unauthenticated"}`}))
	if _, err := f.client.Version(bg); err != nil {
		t.Fatal(err)
	}
	if !f.client.profileUsed {
		t.Error("new profile not confirmed")
	}
	if _, err := f.client.ConfirmKeptProfile(bg); ClassOf(err) != ClassProfileNotUsed {
		t.Errorf("confirmation of a new profile: %v", err)
	}
	if len(f.records()) != 1 {
		t.Error("status started for a new profile")
	}
}

// Review fix C1: bw stores https://bitwarden.com as no address, so the
// address is refused before a process starts.
func TestAddressThatBwStoresAsNoAddress(t *testing.T) {
	for _, address := range []string{"https://bitwarden.com", "https://bitwarden.com/", "https://BITWARDEN.COM:443"} {
		f := newFixture(t, scenario("*", bwclitest.Behavior{}))
		wantClass(t, f.client.SetServer(bg, address), ClassInvalidArgument)
		wantNoProcess(t, f)
	}
}
