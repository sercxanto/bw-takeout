package vaultid_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/vaultid"
)

const (
	item       = "11111111-2222-4333-8444-555555555555"
	attachment = "f00dfeed0123456789abcdef"
)

func TestValidIDs(t *testing.T) {
	if !vaultid.ValidItemID(item) || !vaultid.ValidItemID(strings.ToUpper(item)) {
		t.Fatal("valid item ID refused")
	}
	if !vaultid.ValidAttachmentID(attachment) || !vaultid.ValidAttachmentID(strings.Repeat("Z", 64)) {
		t.Fatal("valid attachment ID refused")
	}
}

func TestInvalidIDs(t *testing.T) {
	bad := map[string]string{
		"empty":            "",
		"leading dash":     "-" + item[1:],
		"path separator":   "11111111/2222-4333-8444-555555555555",
		"backslash":        `11111111\2222-4333-8444-555555555555`,
		"parent reference": "..",
		"line break":       "11111111-2222-4333-8444-55555555555\n",
		"space":            " 1111111-2222-4333-8444-555555555555",
		"short":            item[:35],
		"long":             item + "0",
	}
	for name, id := range bad {
		if vaultid.ValidItemID(id) {
			t.Errorf("item ID %s accepted", name)
		}
		if vaultid.ValidAttachmentID(id) {
			t.Errorf("attachment ID %s accepted", name)
		}
	}
	if vaultid.ValidAttachmentID(strings.Repeat("a", 65)) {
		t.Error("attachment ID of 65 characters accepted")
	}
	if vaultid.ValidItemID("11111111-2222-4333-8444-55555555555g") {
		t.Error("item ID with a non-hexadecimal digit accepted")
	}
}

func TestOrganizationIDs(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   string
		ok   bool
	}{
		{"lowercase", item, true},
		{"uppercase", strings.ToUpper(item), true},
		{"leading dash", "-" + item[1:], false},
		{"parent reference", "../x", false},
		{"empty", "", false},
		{"35 characters", item[:35], false},
	} {
		if got := vaultid.ValidOrganizationID(tc.id); got != tc.ok {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.ok)
		}
	}
}

// The list of chosen organizations of the flag and of the configuration
// file: UUID form, lowercased, no duplicate, order kept.
func TestAppendOrganizationID(t *testing.T) {
	const a, b = "0C000000-0000-4000-8000-00000000000A", "0c000000-0000-4000-8000-00000000000b"
	ids, err := vaultid.AppendOrganizationID(nil, a)
	if err != nil {
		t.Fatal(err)
	}
	ids, err = vaultid.AppendOrganizationID(ids, b)
	if err != nil || !slices.Equal(ids, []string{strings.ToLower(a), b}) {
		t.Fatalf("ids %v, %v", ids, err)
	}
	for value, want := range map[string]error{
		strings.ToLower(a): vaultid.ErrOrganizationTwice,
		"club":             vaultid.ErrOrganizationForm,
	} {
		got, err := vaultid.AppendOrganizationID(ids, value)
		if !errors.Is(err, want) || !slices.Equal(got, ids) {
			t.Errorf("%q: %v, %v, want %v", value, got, err, want)
		}
	}
}
