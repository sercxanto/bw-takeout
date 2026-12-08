package bwcli_test

import (
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
)

// Requirement "The email flag names the login address" of the change
// named-accounts: the one check for the flag and the configuration file
// (design D6).
func TestValidEmailAddress(t *testing.T) {
	// 244 + len("@example.org") = 256 bytes.
	longest := strings.Repeat("a", 244) + "@example.org"
	cases := []struct {
		name    string
		address string
		want    bool
	}{
		{"valid address", "alice@example.org", true},
		{"upper case and plus", "Alice+Bw@Example.org", true},
		{"non-ASCII letters", "jürgen@example.org", true},
		{"256 bytes", longest, true},
		{"without an at sign", "alice.example.org", false},
		{"reads as an option", "--apikey@example.org", false},
		{"single leading dash", "-a@example.org", false},
		{"empty", "", false},
		{"only an at sign", "@", false},
		{"leading at sign", "@example.org", false},
		{"trailing at sign", "alice@", false},
		{"space", "alice @example.org", false},
		{"leading space", " alice@example.org", false},
		{"trailing line break", "alice@example.org\n", false},
		{"tab", "alice\t@example.org", false},
		{"no-break space", "alice @example.org", false},
		{"control character", "alice\x01@example.org", false},
		{"C1 control character", "alice\u009b@example.org", false},
		{"NUL", "alice@example.org\x00", false},
		{"257 bytes", "a" + longest, false},
	}
	if len(longest) != 256 {
		t.Fatalf("longest address has %d bytes", len(longest))
	}
	for _, c := range cases {
		if got := bwcli.ValidEmailAddress(c.address); got != c.want {
			t.Errorf("%s: ValidEmailAddress(%q) = %v, want %v", c.name, c.address, got, c.want)
		}
	}
}
