package archivetest_test

import (
	"strings"
	"testing"

	"filippo.io/age"

	"github.com/sercxanto/bw-takeout/internal/archive/archivetest"
)

// TestNewHybridKey checks that the helper generates a fresh hybrid key pair
// on every call, so that no key comes from a file or from the repository.
func TestNewHybridKey(t *testing.T) {
	a, b := archivetest.NewHybridKey(t), archivetest.NewHybridKey(t)
	if r := a.Recipient().String(); !strings.HasPrefix(r, "age1pq1") {
		t.Errorf("recipient starts with %q", r[:min(len(r), 7)])
	}
	if _, err := age.ParseHybridIdentity(a.String()); err != nil {
		t.Errorf("identity does not parse: %v", err)
	}
	if a.String() == b.String() || a.Recipient().String() == b.Recipient().String() {
		t.Error("two calls returned the same key pair")
	}
}
