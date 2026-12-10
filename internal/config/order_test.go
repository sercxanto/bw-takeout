package config_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/config"
)

// section returns a complete account section of the given name.
func section(name string) string {
	return strings.Replace(home, "account.home", "account."+name, 1)
}

func names(accounts []*config.Account) []string {
	var got []string
	for _, a := range accounts {
		got = append(got, a.Name)
	}
	return got
}

// Requirements "Without names every account is backed up in the order of
// the file" and "Accounts are sections with restricted names".
func TestLoadAllOrder(t *testing.T) {
	for _, c := range []struct {
		name    string
		content string
		args    []string
		want    []string
	}{
		{name: "two accounts, no name", content: section("home") + section("club"), want: []string{"home", "club"}},
		{name: "order of the file, not of the alphabet", content: section("work") + section("club"), want: []string{"work", "club"}},
		{name: "b before a keeps that order", content: section("b") + section("a"), want: []string{"b", "a"}},
		{name: "defaults first", content: "[defaults]\nca = \"ca.pem\"\n" + section("work") + section("club"), want: []string{"work", "club"}},
		{
			name: "section partly with dotted keys keeps the position of its first key",
			content: "[account]\nclub.email = \"alice@example.org\"\n" + section("home") + `
[account.club]
server = "https://vault.example.org"
target = "club"
recipients-file = "recipients.txt"
`,
			want: []string{"club", "home"},
		},
		{
			name: "accounts written with dotted keys only",
			content: `
[account]
work.email = "alice@example.org"
work.server = "https://vault.example.org"
work.target = "work"
work.recipients-file = "recipients.txt"
club.email = "alice@example.org"
club.server = "https://vault.example.org"
club.target = "club"
club.recipients-file = "recipients.txt"
`,
			want: []string{"work", "club"},
		},
		{name: "chosen account", content: section("home") + section("club"), args: []string{"club"}, want: []string{"club"}},
		{name: "names in the order given", content: section("home") + section("club"), args: []string{"club", "home"}, want: []string{"club", "home"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			path := write(t, c.content)
			accounts, err := config.LoadAll(path, c.args, testDirs(t))
			if err != nil {
				t.Fatal(err)
			}
			if got := names(accounts); !slices.Equal(got, c.want) {
				t.Errorf("accounts %v, want %v", got, c.want)
			}
			for _, a := range accounts {
				if a.File != path {
					t.Errorf("account %s: file %q, want %q", a.Name, a.File, path)
				}
			}
		})
	}
}

func TestLoadAllErrors(t *testing.T) {
	for _, c := range []struct {
		name    string
		content string
		args    []string
		parts   []string
	}{
		{name: "file without accounts", content: "[defaults]\nserver = \"https://vault.example.org\"\n", parts: []string{"no section [account.<name>]"}},
		{name: "empty file", content: "", parts: []string{"no section [account.<name>]"}},
		{name: "unknown account", content: section("home"), args: []string{"home", "work"}, parts: []string{`"work"`}},
		{name: "unknown account in a file without accounts", content: "[defaults]\n", args: []string{"home"}, parts: []string{`"home"`}},
		{name: "name with a dot", content: section("home") + "[account.\"home.private\"]\n", parts: []string{"home.private", "account name"}},
		{name: "invalid name as an argument", content: section("home"), args: []string{"home", "a.b"}, parts: []string{"account name"}},
		{name: "error in an account that is not named", content: section("home") + "[account.club]\ntagret = \"x\"\n", args: []string{"home"}, parts: []string{"account.club.tagret"}},
		{name: "error in an account without names", content: section("home") + "[account.club]\ntagret = \"x\"\n", parts: []string{"account.club.tagret"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			path := write(t, c.content)
			accounts, err := config.LoadAll(path, c.args, testDirs(t))
			if accounts != nil {
				t.Errorf("accounts returned: %v", names(accounts))
			}
			wantError(t, path, err, c.parts...)
		})
	}
}

// An invalid name given as an argument is not repeated: it can hold any
// character.
func TestLoadAllDoesNotRepeatAnInvalidName(t *testing.T) {
	path := write(t, section("home"))
	_, err := config.LoadAll(path, []string{"SENTINEL\x1b[31m"}, testDirs(t))
	wantError(t, path, err, "account name")
	if strings.Contains(err.Error(), "SENTINEL") {
		t.Errorf("message %q repeats the name", err)
	}
}
