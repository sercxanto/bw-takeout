package bwcli

import (
	"slices"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
)

// Requirement "The login receives a given email address" of the change
// named-accounts: the address is the only argument besides the options of
// the login, and no secret is one (design D6).
func TestLoginArguments(t *testing.T) {
	for _, c := range []struct {
		name  string
		email string
		want  []string
	}{
		{"with an address", "alice@example.org", []string{"login", "alice@example.org", "--raw"}},
		{"without an address", "", []string{"login", "--raw"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newLoginFixture(t, bwclitest.Behavior{Prompt: testPrompt, ReadLine: true, Stdout: testKey}, testPassword+"\n",
				func(cfg *Config) { cfg.Email = c.email })
			if err := f.client.Login(bg); err != nil {
				t.Fatal(err)
			}
			recs := f.loginRecords()
			if len(recs) != 1 || !slices.Equal(recs[0].Args, c.want) {
				t.Fatalf("login processes %+v, want one with the arguments %q", recs, c.want)
			}
			// The password was typed at the terminal.
			if recs[0].Line != testPassword {
				t.Errorf("standard input line %q", recs[0].Line)
			}
		})
	}
}

// New refuses an address that could read as an option, so that no caller
// can pass one to bw unchecked.
func TestNewRefusesAnInvalidAddress(t *testing.T) {
	dir := t.TempDir()
	for _, email := range []string{"--apikey", "--apikey@example.org", "alice", "a b@example.org"} {
		cfg := Config{Executable: dir + "/bw", DataDir: dir + "/data", WorkDir: dir + "/work", Email: email}
		if c, err := New(cfg); err == nil || c != nil {
			t.Errorf("address %q accepted", email)
		}
	}
}
