package collect_test

import (
	"context"
	"errors"
	"testing"

	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/collect"
)

// Requirement "The account is confirmed after the status" of the spec
// capture-collection.

func TestAccountAccepted(t *testing.T) {
	for _, c := range []struct {
		name     string
		expected string
		reported string
	}{
		{"same address", "alice@example.org", "alice@example.org"},
		{"same address in another case", "Alice@Example.org", "alice@example.org"},
		{"no expected address", "", "bob@example.org"},
		{"no expected and no reported address", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			st := freshStatus()
			st.UserEmail = c.reported
			v := snapshotVault(t, ct.Intact(t), st)
			col, _ := collector()
			col.Email = c.expected
			s, err := col.Snapshot(context.Background(), v)
			if err != nil {
				t.Fatal(err)
			}
			// The source still comes from the status.
			if s.Source.AccountEmail != c.reported {
				t.Errorf("source address %q, want %q", s.Source.AccountEmail, c.reported)
			}
			wantCalls(t, v, snapshotCalls...)
		})
	}
}

// Another account, or no address, ends the collection before the
// organization list and before any document.
func TestAccountRefused(t *testing.T) {
	for _, c := range []struct {
		name     string
		reported string
	}{
		{"another account", "bob@example.org"},
		{"no address", ""},
		{"address with a suffix", "alice@example.org.evil.test"},
		{"address with a space", "alice@example.org "},
	} {
		for _, organizations := range [][]string{nil, {"0c000000-0000-4000-8000-00000000000a"}} {
			t.Run(c.name, func(t *testing.T) {
				st := freshStatus()
				st.UserEmail = c.reported
				v := newVault(t).on(mSync, answer{}).on(mStatus, answer{status: st})
				col, _ := collector()
				col.Email, col.Organizations = "alice@example.org", organizations
				s, err := col.Snapshot(context.Background(), v)
				var refused *collect.AccountError
				if s != nil || !errors.As(err, &refused) || !errors.Is(err, collect.ErrAccount) {
					t.Fatalf("snapshot %v, error %v, want an AccountError", s, err)
				}
				if refused.Expected != "alice@example.org" || refused.Reported != c.reported {
					t.Errorf("error %+v", refused)
				}
				wantCalls(t, v, mSync, mStatus)
			})
		}
	}
}

// The status is accepted first: a stale snapshot is reported as such, not
// as another account.
func TestAccountCheckAfterTheFreshness(t *testing.T) {
	st := freshStatus()
	st.LastSync = nil
	st.UserEmail = "bob@example.org"
	v := newVault(t).on(mSync, answer{}).on(mStatus, answer{status: st})
	col, _ := collector()
	col.Email = "alice@example.org"
	if _, err := col.Snapshot(context.Background(), v); !errors.Is(err, collect.ErrNotFresh) {
		t.Errorf("error %v, want ErrNotFresh", err)
	}
}
