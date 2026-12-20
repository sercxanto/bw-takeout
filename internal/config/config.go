// Package config reads the configuration file of the backup command: TOML
// with a section [defaults] and one section [account.<name>] per account.
// The whole file is read strictly and checked before the first bw process,
// also the accounts a run does not use (design D2 to D5 of the change
// named-accounts, ADR 0010). Without account names, every account is used
// in the order of the file (design D2 of the change multiple-accounts).
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"

	"github.com/BurntSushi/toml"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/printable"
	"github.com/sercxanto/bw-takeout/internal/vaultid"
)

// Account holds the values of one account, completed from [defaults], with
// every path resolved.
type Account struct {
	// File is the absolute path of the configuration file.
	File string
	Name string

	Email          string
	Server         string
	Target         string
	RecipientsFile string
	BW             string // empty for bw on the search path
	CAFile         string
	// Organizations are the chosen organization IDs in the order of the
	// list, lowercased.
	Organizations []string
}

// Error is a configuration file that cannot be used. Its text names the
// file, the line and the key where known, and never repeats a value of the
// file.
type Error struct {
	File   string
	Line   int    // 0 when not known
	Key    string // empty when the error is not about one key
	Reason string
}

func (e *Error) Error() string {
	msg := e.Reason
	if e.Key != "" {
		msg = e.Key + ": " + msg
	}
	if e.Line > 0 {
		msg = "line " + strconv.Itoa(e.Line) + ": " + msg
	}
	// A quoted key of the file can hold any character.
	return printable.Clean(e.File + ": " + msg)
}

// section is a section of the file. A nil value is a key that is absent.
type section struct {
	Email          *string  `toml:"email"`
	Server         *string  `toml:"server"`
	Target         *string  `toml:"target"`
	RecipientsFile *string  `toml:"recipients-file"`
	BW             *string  `toml:"bw"`
	CA             *string  `toml:"ca"`
	Organizations  []string `toml:"organizations"`
}

type document struct {
	Defaults section            `toml:"defaults"`
	Account  map[string]section `toml:"account"`
}

// The keys of an account section and of [defaults] (design D3).
var (
	accountKeys = []string{"email", "server", "target", "recipients-file", "bw", "ca", "organizations"}
	defaultKeys = []string{"server", "recipients-file", "bw", "ca"}
)

// namePattern is the form of an account name. The first character is a
// letter or a digit, so that no argument that starts with "-" is a name.
var namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

const badName = `invalid account name: 1 to 64 ASCII letters, digits, "-" and "_", starting with a letter or a digit`

// standalone ends the message about a file that cannot be read: the flags
// of the standalone command need none (requirement "The configuration file
// has a default location").
const standalone = "; to back up without one, use bw-takeout backup-standalone"

// ValidName reports whether name has the form of an account name.
func ValidName(name string) bool { return namePattern.MatchString(name) }

// Load reads the file at path and returns the account name. Every error is
// an *Error. dirs are the user directories that ~ and xdg: stand for.
func Load(path, name string, dirs Dirs) (*Account, error) {
	accounts, err := LoadAll(path, []string{name}, dirs)
	if err != nil {
		return nil, err
	}
	return accounts[0], nil
}

// LoadAll reads the file at path and returns the accounts names in the order
// given, or, without names, every account of the file in the order in which
// its sections appear (design D2 of the change multiple-accounts). The whole
// file is checked either way. Every error is an *Error. dirs are the user
// directories that ~ and xdg: stand for.
func LoadAll(path string, names []string, dirs Dirs) ([]*Account, error) {
	// The file is read as given, so that the system decides what it names.
	data, err := os.ReadFile(path)
	file := nameOf(path)
	fail := func(e *Error) ([]*Account, error) {
		e.File = file
		return nil, e
	}
	// The names come first: a flag typed after a name arrives here as a
	// name, and a message about the file would hide that.
	for _, name := range names {
		if !namePattern.MatchString(name) {
			// The name is not repeated: it can hold any character.
			return fail(&Error{Reason: "account name argument: " + badName})
		}
	}
	if errors.Is(err, fs.ErrNotExist) {
		return fail(&Error{Reason: "the configuration file does not exist" + standalone})
	}
	if err != nil {
		var pe *fs.PathError
		if errors.As(err, &pe) {
			err = pe.Err
		}
		return fail(&Error{Reason: fmt.Sprintf("cannot read the configuration file: %v", err) + standalone})
	}
	doc, md, e := decode(string(data))
	if e != nil {
		return fail(e)
	}
	accounts, e := doc.accounts(filepath.Dir(file), dirs)
	if e != nil {
		return fail(e)
	}
	if len(names) == 0 {
		names = fileOrder(md)
		if len(names) == 0 {
			return fail(&Error{Reason: "the file holds no section [account.<name>]"})
		}
	}
	chosen := make([]*Account, 0, len(names))
	for _, name := range names {
		account, ok := accounts[name]
		if !ok {
			return fail(&Error{Reason: fmt.Sprintf("no account %q: the file holds no section [account.%s]", name, name)})
		}
		account.File = file
		chosen = append(chosen, account)
	}
	return chosen, nil
}

// fileOrder returns the account names in the order of the file: the first
// key below account.<name>, a header or a dotted key, fixes the position of
// <name>.
func fileOrder(md toml.MetaData) []string {
	var names []string
	for _, key := range md.Keys() {
		if len(key) >= 2 && key[0] == "account" && !slices.Contains(names, key[1]) {
			names = append(names, key[1])
		}
	}
	return names
}

// nameOf returns the absolute name of the file that path names, without
// resolving symbolic links (design D4). filepath.Abs removes ".." from the
// text, which names another directory where ".." follows a symbolic link,
// also one through which the working directory was entered. Only then are
// the links of the directory resolved. The last element stays as given.
func nameOf(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	// Split, unlike Dir, leaves the text of the directory as it is.
	dir, base := filepath.Split(path)
	if dir == "" {
		return abs
	}
	given, givenErr := os.Stat(dir)
	short, shortErr := os.Stat(filepath.Dir(abs))
	if givenErr != nil || shortErr == nil && os.SameFile(given, short) {
		return abs
	}
	if !filepath.IsAbs(dir) {
		wd, err := os.Getwd()
		if err == nil {
			wd, err = filepath.EvalSymlinks(wd)
		}
		if err != nil {
			return path
		}
		// Not Join, which would remove ".." from the text again.
		dir = wd + string(filepath.Separator) + dir
	}
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return path
	}
	return filepath.Join(resolved, base)
}

// decode parses the file in two passes. The library matches the names of a
// struct without regard to case, so that TARGET would silently replace
// target, and takes an array of tables for an empty map. The first pass
// therefore checks every key by its exact name; the second decodes into the
// fixed structs, which rejects a value of the wrong type (design D2). No
// message of the library is passed on, because they quote values.
func decode(text string) (*document, toml.MetaData, *Error) {
	var raw map[string]any
	md, err := toml.Decode(text, &raw)
	if err != nil {
		return nil, md, syntaxError(err)
	}
	if e := checkKeys(raw); e != nil {
		return nil, md, e
	}
	if e := checkWritten(md); e != nil {
		return nil, md, e
	}
	doc := &document{}
	if _, err := toml.Decode(text, doc); err != nil {
		return nil, md, typeError(err)
	}
	return doc, md, nil
}

var (
	duplicatePattern = regexp.MustCompile(`^Key '(.*)' has already been defined\.$`)
	// The library gives the line and the key of a wrong type only in the
	// text of the error.
	typePattern = regexp.MustCompile(`^toml: (?:line (\d+) )?\(last key "((?:[^"\\]|\\.)*)"\): `)
)

func syntaxError(err error) *Error {
	var pe toml.ParseError
	if !errors.As(err, &pe) {
		return &Error{Reason: "not valid TOML"}
	}
	if m := duplicatePattern.FindStringSubmatch(pe.Message); m != nil {
		return &Error{Line: pe.Position.Line, Key: m[1], Reason: "defined twice"}
	}
	return &Error{Line: pe.Position.Line, Key: pe.LastKey, Reason: "not valid TOML"}
}

func typeError(err error) *Error {
	e := &Error{Reason: "a value has the wrong type"}
	if m := typePattern.FindStringSubmatch(err.Error()); m != nil {
		e.Line, _ = strconv.Atoi(m[1])
		e.Key, e.Reason = m[2], "wrong type of value"
	}
	return e
}

// checkKeys checks the sections, the account names and the keys of the file.
func checkKeys(raw map[string]any) *Error {
	for _, top := range slices.Sorted(maps.Keys(raw)) {
		switch top {
		case "defaults":
			if e := checkSection(toml.Key{top}, raw[top], defaultKeys); e != nil {
				return e
			}
		case "account":
			accounts, ok := raw[top].(map[string]any)
			if !ok {
				return &Error{Key: top, Reason: "must hold one section [account.<name>] per account"}
			}
			for _, name := range slices.Sorted(maps.Keys(accounts)) {
				key := toml.Key{top, name}
				if !namePattern.MatchString(name) {
					return &Error{Key: key.String(), Reason: badName}
				}
				if e := checkSection(key, accounts[name], accountKeys); e != nil {
					return e
				}
			}
		default:
			return &Error{Key: toml.Key{top}.String(), Reason: "unknown key or section"}
		}
	}
	return nil
}

// checkWritten checks what was written, which the decoded result does not
// show: the library lets a table and an array replace each other below the
// same key and drops the earlier one without an error. So every section must
// have been written as a table, nothing may be written below a value, and no
// key may be written twice. It runs after checkKeys, so that every key of
// one part is a section.
func checkWritten(md toml.MetaData) *Error {
	written := map[string]bool{}
	for _, key := range md.Keys() {
		sectionParts := 1
		if key[0] == "account" {
			sectionParts = 2
		}
		switch name := key.String(); {
		case len(key) <= sectionParts && md.Type(key...) != "Hash":
			return &Error{Key: name, Reason: "must be a section"}
		case len(key) > sectionParts+1:
			return &Error{Key: name, Reason: "unknown key"}
		case written[name]:
			return &Error{Key: name, Reason: "defined twice"}
		default:
			written[name] = true
		}
	}
	return nil
}

func checkSection(at toml.Key, value any, allowed []string) *Error {
	table, ok := value.(map[string]any)
	if !ok {
		return &Error{Key: at.String(), Reason: "must be a section"}
	}
	for _, key := range slices.Sorted(maps.Keys(table)) {
		if slices.Contains(allowed, key) {
			continue
		}
		reason := "unknown key"
		if at[0] == "defaults" && slices.Contains(accountKeys, key) {
			reason = "not allowed in [defaults]"
		}
		return &Error{Key: append(slices.Clone(at), key).String(), Reason: reason}
	}
	return nil
}

// accounts checks every value of every section and returns the accounts,
// completed from [defaults], with their paths resolved against dir.
func (d *document) accounts(dir string, dirs Dirs) (map[string]*Account, *Error) {
	var defaults Account
	if e := defaults.take("defaults", d.Defaults, dir, dirs); e != nil {
		return nil, e
	}
	accounts := make(map[string]*Account, len(d.Account))
	for _, name := range slices.Sorted(maps.Keys(d.Account)) {
		a := defaults
		a.Name = name
		at := "account." + name
		if e := a.take(at, d.Account[name], dir, dirs); e != nil {
			return nil, e
		}
		for _, required := range []struct{ key, value string }{
			{"email", a.Email}, {"server", a.Server}, {"target", a.Target}, {"recipients-file", a.RecipientsFile},
		} {
			if required.value == "" {
				return nil, &Error{Key: at + "." + required.key, Reason: "missing"}
			}
		}
		accounts[name] = &a
	}
	return accounts, nil
}

// take checks the values that s holds, as the flags are checked, and puts
// them into a, replacing what a has from [defaults].
func (a *Account) take(at string, s section, dir string, dirs Dirs) *Error {
	invalid := func(key, reason string) *Error { return &Error{Key: at + "." + key, Reason: reason} }
	if s.Email != nil {
		if !bwcli.ValidEmailAddress(*s.Email) {
			return invalid("email", "not an email address")
		}
		a.Email = *s.Email
	}
	if s.Server != nil {
		if !bwcli.ValidServerAddress(*s.Server) {
			return invalid("server", "not an HTTPS address with a host and without user information; for Bitwarden Cloud (US) use https://vault.bitwarden.com")
		}
		a.Server = *s.Server
	}
	for _, p := range []struct {
		key   string
		value *string
		into  *string
	}{
		{"target", s.Target, &a.Target},
		{"recipients-file", s.RecipientsFile, &a.RecipientsFile},
		{"bw", s.BW, &a.BW},
		{"ca", s.CA, &a.CAFile},
	} {
		if p.value == nil {
			continue
		}
		resolved, err := resolve(*p.value, dir, dirs)
		if err != nil {
			return invalid(p.key, err.Error())
		}
		*p.into = resolved
	}
	for _, value := range s.Organizations {
		var err error
		if a.Organizations, err = vaultid.AppendOrganizationID(a.Organizations, value); err != nil {
			return invalid("organizations", err.Error())
		}
	}
	return nil
}
