//go:build vaultwarden && linux

package e2e

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/profile"
)

// Tests of the helpers that keep the output and the profile location of
// the suite clean.

// TestRedactAddressInVerifyOutput checks that the output of verify, which
// names the account like the backup report, can be redacted.
func TestRedactAddressInVerifyOutput(t *testing.T) {
	const email = "e2e-0011223344556677@example.invalid"
	out := "Generation:  /tmp/x\nAccount:     " + email + " (15659bfa-b954-498d-b0b7-bd5c9a657fef)\nItems:       3\n"
	got := redactAddress(out, email)
	if strings.Contains(got, email) || !strings.Contains(got, "Account:     <address> (") {
		t.Fatalf("redacted output:\n%s", got)
	}
}

// TestProfileLocationHoldsTheKeptProfile checks that a missing profile location
// fails, one with exactly the kept profile and its lock file passes, one with
// another entry or without the lock file fails, and so does a former location
// under the cache.
func TestProfileLocationHoldsTheKeptProfile(t *testing.T) {
	const server = "https://127.0.0.1:8443"
	state, cache := t.TempDir(), t.TempDir()
	if err := profileLocationError(state, cache, server); err == nil {
		t.Fatal("a missing profile location passed")
	}
	name, err := profile.Name(server)
	if err != nil {
		t.Fatal(err)
	}
	loc := filepath.Join(state, "bw-takeout", "profiles")
	if err := os.MkdirAll(filepath.Join(loc, name), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := profileLocationError(state, cache, server); err == nil {
		t.Fatal("a profile location without the lock file passed")
	}
	if err := os.WriteFile(filepath.Join(loc, name+profile.LockSuffix), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := profileLocationError(state, cache, server); err != nil {
		t.Fatalf("the kept profile failed: %v", err)
	}
	if err := os.Mkdir(filepath.Join(loc, "left"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := profileLocationError(state, cache, server); err == nil {
		t.Fatal("a profile location with another entry passed")
	}
	if err := os.Remove(filepath.Join(loc, "left")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(cache, "bw-takeout", "profiles"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := profileLocationError(state, cache, server); err == nil {
		t.Fatal("a former location under the cache passed")
	}
}

// TestPackageFilesAreTaggedTests checks that, outside testdata, every Go
// file of the package is a test file with the build constraint
// vaultwarden && linux, so that the package stays invisible without the
// tag.
func TestPackageFilesAreTaggedTests(t *testing.T) {
	err := filepath.WalkDir(".", func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(p) != ".go" {
			return nil
		}
		if !strings.HasSuffix(p, "_test.go") {
			t.Errorf("%s is not a test file", p)
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		first, _ := bufio.NewReader(f).ReadString('\n')
		if strings.TrimSpace(first) != "//go:build vaultwarden && linux" {
			t.Errorf("%s does not start with the build constraint", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
