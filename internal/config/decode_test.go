package config_test

import "testing"

// The library lets keys be added below a key that holds an array and drops
// the array without an error, so that a value could replace another one
// unnoticed. The reader refuses such a section.
func TestASectionIsNeverBuiltFromAnArray(t *testing.T) {
	const rest = `
[account.z]
email = "zoe@example.org"
server = "https://vault.example.org"
target = "backup"
recipients-file = "recipients.txt"
`
	for name, c := range map[string]struct{ content, key string }{
		"key twice below an array": {`
defaults = []
defaults.server = "https://a.example.org"
defaults.server = "https://b.example.org"
` + rest, "defaults"},
		"value dropped by an array": {`
defaults.server = "https://a.example.org"
defaults = []
defaults.bw = "bw"
` + rest, "defaults"},
		"account dropped by an array": {`
account.home.email = "alice@example.org"
account.home = []
account.home.email = "bob@example.org"
account.home.server = "https://vault.example.org"
account.home.target = "backup"
account.home.recipients-file = "recipients.txt"
`, "account.home"},
		"all accounts dropped by an array": {`
account.home.email = "alice@example.org"
account = []
account.z.email = "zoe@example.org"
account.z.server = "https://vault.example.org"
account.z.target = "backup"
account.z.recipients-file = "recipients.txt"
`, "account"},
	} {
		t.Run(name, func(t *testing.T) {
			_, path, err := load(t, c.content, "z")
			wantError(t, path, err, c.key+": must be a section")
		})
	}
}

// A section that dotted keys or an inline table have made may be extended
// again without an error, because the library accepts these two spellings
// that TOML forbids and the documentation names them. No key can be given a
// second value that way.
func TestAKeyIsNeverGivenTwice(t *testing.T) {
	for name, content := range map[string]string{
		"dotted keys, then the section": "account.home.email = \"bob@example.org\"\n" + home,
		"section, then dotted keys":     home + "[account]\nhome.email = \"bob@example.org\"\n",
		"section, then inline table":    home + "[account]\nhome = { email = \"bob@example.org\" }\n",
		"inline table, then dotted":     "account.home = { email = \"bob@example.org\" }\naccount.home.email = \"carol@example.org\"\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, path, err := load(t, content, "home")
			wantError(t, path, err, "defined twice")
		})
	}
}

// A table written below a value was dropped by a later list for that value,
// and an empty one by any list. The reader refuses anything written below a
// value.
func TestNothingIsWrittenBelowAValue(t *testing.T) {
	const list = `organizations = ["` + orgA + `"]` + "\n"
	for name, c := range map[string]struct{ content, key string }{
		"key below the list, then the list": {home + "organizations.x = \"lost\"\n" + list, "account.home.organizations.x"},
		"key below, then an empty list":     {home + "organizations.target = \"/elsewhere\"\norganizations = []\n", "account.home.organizations.target"},
		"deeper key":                        {home + "organizations.a.b.c = 1\norganizations = []\n", "account.home.organizations.a.b.c"},
		"header below, then the list":       {"[account.home.organizations]\n" + home + list, "account.home.organizations"},
		"header below a default":            {"[defaults.bw]\n[defaults]\nbw = \"bw\"\n" + home, "defaults.bw"},
	} {
		t.Run(name, func(t *testing.T) {
			_, path, err := load(t, c.content, "home")
			wantError(t, path, err, c.key+": ")
		})
	}
}
