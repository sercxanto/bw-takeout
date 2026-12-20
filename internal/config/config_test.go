package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/config"
)

const (
	orgA = "0c000000-0000-4000-8000-00000000000a"
	orgB = "0c000000-0000-4000-8000-00000000000b"
)

// home is a complete account section.
const home = `
[account.home]
email = "alice@example.org"
server = "https://vault.example.org"
target = "backup"
recipients-file = "recipients.txt"
`

// testDirs returns user directories below a temporary directory.
func testDirs(t *testing.T) config.Dirs {
	t.Helper()
	root := filepath.Join(t.TempDir(), "alice")
	return config.Dirs{
		Home:      root,
		Documents: filepath.Join(root, "Papers"),
		Downloads: filepath.Join(root, "Incoming"),
		Desktop:   filepath.Join(root, "Top"),
	}
}

// write puts content into a configuration file and returns its path.
func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func load(t *testing.T, content, name string) (*config.Account, string, error) {
	t.Helper()
	path := write(t, content)
	a, err := config.Load(path, name, testDirs(t))
	return a, path, err
}

func mustLoad(t *testing.T, content, name string) (*config.Account, string) {
	t.Helper()
	a, path, err := load(t, content, name)
	if err != nil {
		t.Fatal(err)
	}
	return a, path
}

// wantError checks that err is an error of the file that names it and holds
// every part.
func wantError(t *testing.T, path string, err error, parts ...string) {
	t.Helper()
	var e *config.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v, want a *config.Error", err)
	}
	msg := err.Error()
	if !strings.HasPrefix(msg, path+": ") {
		t.Errorf("message %q does not start with the file %q", msg, path)
	}
	for _, part := range parts {
		if !strings.Contains(msg, part) {
			t.Errorf("message %q does not hold %q", msg, part)
		}
	}
	if strings.ContainsAny(msg, "\r\n") {
		t.Errorf("message %q has more than one line", msg)
	}
}

type errorCase struct {
	name    string
	content string
	account string
	parts   []string
}

func runErrorCases(t *testing.T, cases []errorCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			name := c.account
			if name == "" {
				name = "home"
			}
			a, path, err := load(t, c.content, name)
			if a != nil {
				t.Errorf("account returned: %+v", a)
			}
			wantError(t, path, err, c.parts...)
		})
	}
}

// Requirement "The file is TOML and read strictly".
func TestFileIsReadStrictly(t *testing.T) {
	runErrorCases(t, []errorCase{
		{name: "unknown key", content: home + `tagret = "x"`, parts: []string{"account.home.tagret", "unknown key"}},
		{name: "duplicate section", content: home + "[account.home]\n", parts: []string{"line 7", "account.home", "defined twice"}},
		{name: "duplicate key", content: home + `target = "other"`, parts: []string{"line 7", "account.home.target", "defined twice"}},
		{name: "duplicate through dotted keys", content: "account.home.target = \"a\"\n" + home, parts: []string{"account.home.target", "defined twice"}},
		{name: "wrong type of organizations", content: home + `organizations = "` + orgA + `"`, parts: []string{"line 7", "account.home.organizations", "wrong type"}},
		{name: "wrong type of a list entry", content: home + `organizations = [1]`, parts: []string{"account.home.organizations", "wrong type"}},
		{name: "wrong type of a string", content: home + `ca = 5`, parts: []string{"line 7", "account.home.ca", "wrong type"}},
		{name: "table instead of a string", content: home + `ca = {}`, parts: []string{"account.home.ca"}},
		{name: "error in an account that is not chosen", content: home + "[account.club]\ntagret = \"x\"\n", parts: []string{"account.club.tagret"}},
		{name: "wrong type in an account that is not chosen", content: home + "[account.club]\ntarget = 1\n", parts: []string{"account.club.target", "wrong type"}},
		{name: "unknown section", content: home + "[extra]\n", parts: []string{"extra", "unknown"}},
		{name: "unknown top-level key", content: "version = 1\n" + home, parts: []string{"version", "unknown"}},
		{name: "key in another case", content: home + `Target = "other"`, parts: []string{"account.home.Target", "unknown key"}},
		{name: "section in another case", content: home + "[Defaults]\n", parts: []string{"Defaults", "unknown"}},
		{name: "account table in another case", content: "[Account.home]\n", parts: []string{"Account", "unknown"}},
		{name: "section below an account", content: home + "[account.home.extra]\n", parts: []string{"account.home.extra", "unknown key"}},
		{name: "array of account tables", content: "[[account]]\n", parts: []string{"account", "section"}},
		{name: "array of tables for one account", content: "[[account.home]]\n", parts: []string{"account.home", "section"}},
		{name: "account is not a table", content: "account = 5\n", parts: []string{"account", "section"}},
		{name: "one account is not a table", content: "account.home = \"x\"\n", parts: []string{"account.home", "section"}},
		{name: "defaults is not a table", content: "defaults = \"x\"\n" + home, parts: []string{"defaults", "section"}},
		{name: "does not parse", content: home + "ca =\n", parts: []string{"line 7", "not valid TOML"}},
	})
}

// No message repeats a value of the file, also not through the messages of
// the TOML library (requirement "The file is TOML and read strictly").
func TestMessagesRepeatNoValue(t *testing.T) {
	const sentinel = "SENTINEL"
	for name, line := range map[string]string{
		"unquoted value":          `ca = SENTINEL`,
		"bad escape":              `ca = "C:\Users\SENTINEL"`,
		"unterminated string":     `ca = "SENTINEL`,
		"text after a value":      `ca = "x" SENTINEL`,
		"number out of range":     `ca = 99999999999999999999`,
		"invalid date":            `ca = 2020-13-45`,
		"wrong type":              `organizations = "SENTINEL"`,
		"unknown key":             `tagret = "SENTINEL"`,
		"duplicate key":           `email = "SENTINEL"`,
		"invalid organization ID": `organizations = ["SENTINEL"]`,
		"unsupported path prefix": `ca = "~SENTINEL"`,
		"unsupported xdg name":    `ca = "xdg:SENTINEL"`,
	} {
		t.Run(name, func(t *testing.T) {
			_, path, err := load(t, home+line, "home")
			wantError(t, path, err)
			msg := strings.TrimPrefix(err.Error(), path)
			for _, value := range []string{sentinel, "99999999999999999999", "2020-13-45", "alice@example.org"} {
				if strings.Contains(msg, value) {
					t.Errorf("message %q repeats %q", msg, value)
				}
			}
		})
	}
	for name, content := range map[string]string{
		"invalid server": strings.Replace(home, "https://vault.example.org", "http://SENTINEL.example.org", 1),
		"invalid email":  strings.Replace(home, "alice@example.org", "SENTINEL", 1),
	} {
		t.Run(name, func(t *testing.T) {
			_, path, err := load(t, content, "home")
			wantError(t, path, err)
			if strings.Contains(err.Error(), sentinel) {
				t.Errorf("message %q repeats the value", err)
			}
		})
	}
}

// A key from the file cannot steer the terminal through an error message.
func TestMessagesArePrintable(t *testing.T) {
	_, path, err := load(t, home+`"\u001b[31mx" = 1`, "home")
	wantError(t, path, err)
	if strings.Contains(err.Error(), "\x1b") {
		t.Errorf("message %q holds a control character", err)
	}
}

// Requirement "Accounts are sections with restricted names".
func TestAccountsAreSections(t *testing.T) {
	club := strings.NewReplacer("account.home", "account.club", "backup", "club-backup").Replace(home)
	a, path := mustLoad(t, home+club, "club")
	if a.Name != "club" || a.Target != filepath.Join(filepath.Dir(path), "club-backup") {
		t.Errorf("chosen account %+v", a)
	}
	if a.File != path {
		t.Errorf("file %q, want %q", a.File, path)
	}

	long := strings.Repeat("a", 64)
	mustLoad(t, strings.Replace(home, "account.home", "account."+long, 1), long)
	mustLoad(t, strings.Replace(home, "account.home", "account.A-z_0", 1), "A-z_0")

	runErrorCases(t, []errorCase{
		{name: "unknown account", content: home, account: "work", parts: []string{`"work"`}},
		{name: "names compare with case", content: home, account: "Home", parts: []string{`"Home"`}},
		{name: "no account at all", content: "", parts: []string{`"home"`}},
		{name: "name with a dot", content: home + "[account.\"home.private\"]\n", parts: []string{"home.private", "account name"}},
		{name: "name with a space", content: home + "[account.\"a b\"]\n", parts: []string{"a b", "account name"}},
		{name: "non-ASCII name", content: home + "[account.\"büro\"]\n", parts: []string{"account name"}},
		{name: "empty name", content: home + "[account.\"\"]\n", parts: []string{"account name"}},
		{name: "name of 65 characters", content: home + "[account." + long + "a]\n", parts: []string{"account name"}},
		{name: "invalid name on the command line", content: home, account: "home private", parts: []string{"account name"}},
		{name: "control character as the name on the command line", content: home, account: "\x00", parts: []string{"account name"}},
	})
}

// Scenario "Name that starts with a hyphen or an underscore": the first
// character is a letter or a digit, in the file and on the command line.
func TestNameThatStartsWithAHyphenOrAnUnderscore(t *testing.T) {
	runErrorCases(t, []errorCase{
		{name: "section name that starts with a hyphen", content: home + "[account.-x]\n", parts: []string{"account.-x", "account name"}},
		{name: "section name that starts with an underscore", content: home + "[account._x]\n", parts: []string{"account._x", "account name"}},
		{name: "argument that starts with a hyphen", content: home, account: "-x", parts: []string{"account name argument"}},
		{name: "argument that starts with an underscore", content: home, account: "_x", parts: []string{"account name argument"}},
	})
	mustLoad(t, strings.Replace(home, "account.home", "account.0-_", 1), "0-_")

	// The names are checked before the file is read.
	path := filepath.Join(t.TempDir(), "missing.toml")
	_, err := config.Load(path, "--config", testDirs(t))
	wantError(t, path, err, "account name argument")
	if strings.Contains(err.Error(), "does not exist") {
		t.Errorf("message about the file: %v", err)
	}
}

// Dotted keys under [account] decode like a section (design D3).
func TestDottedKeysAreASection(t *testing.T) {
	a, _ := mustLoad(t, `
[account]
home.email = "alice@example.org"
home.server = "https://vault.example.org"
home.target = "backup"
home.recipients-file = "recipients.txt"
`, "home")
	if a.Email != "alice@example.org" {
		t.Errorf("account %+v", a)
	}
}

// Requirement "An account names its address, server, target and
// recipients".
func TestAccountValues(t *testing.T) {
	a, path := mustLoad(t, home+`
bw = "tools/bw"
ca = "ca.pem"
organizations = ["`+strings.ToUpper(orgB)+`", "`+orgA+`"]
`, "home")
	dir := filepath.Dir(path)
	want := config.Account{
		File:           path,
		Name:           "home",
		Email:          "alice@example.org",
		Server:         "https://vault.example.org",
		Target:         filepath.Join(dir, "backup"),
		RecipientsFile: filepath.Join(dir, "recipients.txt"),
		BW:             filepath.Join(dir, "tools", "bw"),
		CAFile:         filepath.Join(dir, "ca.pem"),
		Organizations:  []string{orgB, orgA},
	}
	if !slices.Equal(a.Organizations, want.Organizations) {
		t.Errorf("organizations %v, want %v", a.Organizations, want.Organizations)
	}
	got := *a
	got.Organizations, want.Organizations = nil, nil
	if got.File != want.File || got.Name != want.Name || got.Email != want.Email || got.Server != want.Server ||
		got.Target != want.Target || got.RecipientsFile != want.RecipientsFile || got.BW != want.BW || got.CAFile != want.CAFile {
		t.Errorf("account %+v, want %+v", got, want)
	}

	plain, _ := mustLoad(t, home, "home")
	if plain.BW != "" || plain.CAFile != "" || len(plain.Organizations) != 0 {
		t.Errorf("optional values of an account without them: %+v", plain)
	}

	without := func(key string) string {
		var kept []string
		for _, line := range strings.Split(home, "\n") {
			if !strings.HasPrefix(line, key+" ") {
				kept = append(kept, line)
			}
		}
		return strings.Join(kept, "\n")
	}
	with := func(key, value string) string { return without(key) + key + " = " + value + "\n" }
	club := strings.Replace(home, "account.home", "account.club", 1)

	runErrorCases(t, []errorCase{
		{name: "missing email", content: without("email"), parts: []string{"account.home.email", "missing"}},
		{name: "missing target", content: without("target"), parts: []string{"account.home.target", "missing"}},
		{name: "missing server", content: without("server"), parts: []string{"account.home.server", "missing"}},
		{name: "missing recipients file", content: without("recipients-file"), parts: []string{"account.home.recipients-file", "missing"}},
		{name: "missing email in another account", content: home + strings.Replace(club, `email = "alice@example.org"`, "", 1), parts: []string{"account.club.email", "missing"}},
		{name: "server not HTTPS", content: with("server", `"http://vault.example.org"`), parts: []string{"account.home.server"}},
		{name: "server of the Cloud without a host", content: with("server", `"https://bitwarden.com"`), parts: []string{"account.home.server", "https://vault.bitwarden.com"}},
		{name: "empty server", content: with("server", `""`), parts: []string{"account.home.server"}},
		{name: "invalid email", content: with("email", `"alice.example.org"`), parts: []string{"account.home.email"}},
		{name: "email that reads as an option", content: with("email", `"--apikey@example.org"`), parts: []string{"account.home.email"}},
		{name: "empty email", content: with("email", `""`), parts: []string{"account.home.email"}},
		{name: "empty target", content: with("target", `""`), parts: []string{"account.home.target", "empty"}},
		{name: "empty recipients file", content: with("recipients-file", `""`), parts: []string{"account.home.recipients-file", "empty"}},
		{name: "empty bw", content: home + `bw = ""`, parts: []string{"account.home.bw", "empty"}},
		{name: "empty ca", content: home + `ca = ""`, parts: []string{"account.home.ca", "empty"}},
		{name: "organization ID is no UUID", content: home + `organizations = ["club"]`, parts: []string{"account.home.organizations", "UUID"}},
		{name: "organization ID twice", content: home + `organizations = ["` + orgA + `", "` + orgA + `"]`, parts: []string{"account.home.organizations", "twice"}},
		{name: "organization ID twice in another case", content: home + `organizations = ["` + orgA + `", "` + strings.ToUpper(orgA) + `"]`, parts: []string{"account.home.organizations", "twice"}},
		{name: "invalid value in another account", content: home + strings.Replace(club, "https://", "http://", 1), parts: []string{"account.club.server"}},
	})
}

// Requirement "Defaults complete an account".
func TestDefaultsCompleteAnAccount(t *testing.T) {
	const account = `
[account.home]
email = "alice@example.org"
target = "backup"
`
	const defaults = `
[defaults]
server = "https://default.example.org"
recipients-file = "shared.txt"
bw = "bw"
ca = "ca.pem"
`
	a, path := mustLoad(t, defaults+account, "home")
	dir := filepath.Dir(path)
	if a.Server != "https://default.example.org" || a.RecipientsFile != filepath.Join(dir, "shared.txt") ||
		a.BW != filepath.Join(dir, "bw") || a.CAFile != filepath.Join(dir, "ca.pem") {
		t.Errorf("values of the defaults: %+v", a)
	}

	b, path := mustLoad(t, defaults+account+`
server = "https://own.example.org"
recipients-file = "own.txt"
bw = "own-bw"
ca = "own.pem"
`, "home")
	dir = filepath.Dir(path)
	if b.Server != "https://own.example.org" || b.RecipientsFile != filepath.Join(dir, "own.txt") ||
		b.BW != filepath.Join(dir, "own-bw") || b.CAFile != filepath.Join(dir, "own.pem") {
		t.Errorf("values of the account: %+v", b)
	}

	runErrorCases(t, []errorCase{
		{name: "target in the defaults", content: "[defaults]\ntarget = \"x\"\n" + home, parts: []string{"defaults.target", "not allowed in [defaults]"}},
		{name: "email in the defaults", content: "[defaults]\nemail = \"a@example.org\"\n" + home, parts: []string{"defaults.email", "not allowed in [defaults]"}},
		{name: "organizations in the defaults", content: "[defaults]\norganizations = []\n" + home, parts: []string{"defaults.organizations", "not allowed in [defaults]"}},
		{name: "unknown key in the defaults", content: "[defaults]\nrecipient = \"x\"\n" + home, parts: []string{"defaults.recipient", "unknown key"}},
		{name: "invalid default that every account replaces", content: "[defaults]\nserver = \"http://x.example.org\"\n" + home, parts: []string{"defaults.server"}},
		{name: "invalid path in the defaults", content: "[defaults]\nca = \"~bob/ca\"\n" + home, parts: []string{"defaults.ca"}},
		{name: "wrong type in the defaults", content: "[defaults]\nca = 1\n" + home, parts: []string{"line 2", "defaults.ca", "wrong type"}},
	})
}
