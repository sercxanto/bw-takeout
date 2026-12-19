package main

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/archive"
)

var flagPattern = regexp.MustCompile(`--[a-z][a-z-]*`)

// flagsIn returns the sorted set of long flags in text.
func flagsIn(text string) []string {
	found := flagPattern.FindAllString(text, -1)
	slices.Sort(found)
	return slices.Compact(found)
}

// section returns the text of a level-two section of a Markdown page.
func section(t *testing.T, page, heading string) string {
	t.Helper()
	_, rest, ok := strings.Cut(page, "\n## "+heading+"\n")
	if !ok {
		t.Fatalf("no section %q", heading)
	}
	if i := strings.Index(rest, "\n## "); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

// codeBlocks returns the fenced code blocks of text with the given
// language.
func codeBlocks(text, lang string) []string {
	var out []string
	for _, part := range strings.Split(text, "```"+lang+"\n")[1:] {
		block, _, _ := strings.Cut(part, "```")
		out = append(out, block)
	}
	return out
}

// usagePage reads the usage page with line feeds only. Git on the Windows
// runners checks text files out with CRLF line endings.
func usagePage(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../../docs/user/usage.md")
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// subsection returns the text of a level-three section of a Markdown page.
func subsection(t *testing.T, text, heading string) string {
	t.Helper()
	_, rest, ok := strings.Cut(text, "\n### "+heading+"\n")
	if !ok {
		t.Fatalf("no subsection %q", heading)
	}
	if i := strings.Index(rest, "\n### "); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

// flagTable returns the flags of the flag table of text.
func flagTable(text string) []string {
	var table []string
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "| `--") {
			cell, _, _ := strings.Cut(strings.TrimPrefix(line, "| "), " |")
			table = append(table, flagsIn(cell)...)
		}
	}
	slices.Sort(table)
	return table
}

// wantPageMatchesUsage checks that the first command line and the flag
// table of text name the flags of the synopsis of the usage text, and that
// the flag list of the usage text names them as well.
func wantPageMatchesUsage(t *testing.T, text, usageText string, flags int) []string {
	t.Helper()
	blocks := codeBlocks(text, "sh")
	if len(blocks) == 0 {
		t.Fatal("no command line on the page")
	}
	synopsis, _, _ := strings.Cut(usageText, "\n\n")
	want := flagsIn(synopsis)
	if len(want) != flags {
		t.Fatalf("usage text names %v", want)
	}
	if got := flagsIn(blocks[0]); !slices.Equal(got, want) {
		t.Errorf("command line of the page names %v, usage text %v", got, want)
	}
	if got := flagTable(text); !slices.Equal(got, want) {
		t.Errorf("flag table of the page names %v, usage text %v", got, want)
	}
	_, flagList, _ := strings.Cut(usageText, "Flags:\n")
	flagList, _, _ = strings.Cut(flagList, "\n\n")
	if got := flagsIn(flagList); !slices.Equal(got, want) {
		t.Errorf("flag list of the usage text names %v, synopsis %v", got, want)
	}
	return want
}

// The command lines and the flag tables of the usage page match the usage
// texts of backup and backup-standalone.
func TestUsagePageMatchesBackupFlags(t *testing.T) {
	sec := section(t, usagePage(t), "Making a Backup")
	backupPart, _, _ := strings.Cut(sec, "\n### ")
	want := wantPageMatchesUsage(t, backupPart, backupUsage, 1)
	file := writeConfig(t, filepath.Join(t.TempDir(), "config.toml"),
		"[account.a]\nemail = \"a@example.org\"\nserver = \"https://vault.example.org\"\ntarget = \"t\"\nrecipients-file = \"r\"\n")
	account := []string{"--config", file, "a"}
	if _, err := backupArgs(account); err != nil {
		t.Errorf("account refused: %v", err)
	}
	if got := flagsIn(strings.Join(account, " ")); !slices.Equal(got, want) {
		t.Errorf("the test gives %v, the usage text names %v", got, want)
	}

	standalone := subsection(t, sec, "Backup Without a Configuration File")
	want = wantPageMatchesUsage(t, standalone, standaloneUsage, 7)
	// Every flag the usage text names is one the command accepts.
	flags := []string{"--server", "https://vault.example.org", "--target", "t", "--recipients-file", "r", "--bw", "b", "--ca", "c",
		"--organization", "0c000000-0000-4000-8000-00000000000a", "--email", "alice@example.org"}
	if _, err := standaloneFlags(flags); err != nil {
		t.Errorf("flags refused: %v", err)
	}
	if got := flagsIn(strings.Join(flags, " ")); !slices.Equal(got, want) {
		t.Errorf("the test gives %v, the usage text names %v", got, want)
	}
	// backup names each of them as belonging to backup-standalone.
	if got := append([]string(nil), inputFlags...); len(got) != len(want) {
		t.Errorf("backup refuses the input flags %v, backup-standalone has %v", got, want)
	}
	for _, f := range want {
		if !slices.Contains(inputFlags, strings.TrimPrefix(f, "--")) {
			t.Errorf("backup does not name %s as an input flag", f)
		}
	}
}

// Review fix 9.6 (S4): the example of the usage page holds placeholders
// that do not parse, so that a copied example is refused instead of
// encrypting to keys of unknown holders.
func TestUsagePageRecipientsExample(t *testing.T) {
	page := usagePage(t)
	blocks := codeBlocks(subsection(t, section(t, page, "Making a Backup"), "Recipients File"), "text")
	if len(blocks) != 1 {
		t.Fatalf("%d text blocks", len(blocks))
	}
	var keys int
	for _, line := range strings.Split(blocks[0], "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		keys++
		if _, err := archive.ParseRecipients([]string{line}); err == nil {
			t.Errorf("example line %q is a valid recipient", line)
		}
	}
	if keys != 2 {
		t.Errorf("example holds %d recipient lines, want 2", keys)
	}
	if _, err := archive.ParseRecipientFile(strings.NewReader(blocks[0])); !errors.Is(err, archive.ErrRecipientFile) {
		t.Errorf("example file accepted: %v", err)
	}
}

// The security page states that the verify command does not limit crash
// dumps, which only a backup run does (review of 19 November 2026 of the
// change memory-hardening, finding S1).
func TestSecurityPageNamesVerifyCrashDumps(t *testing.T) {
	data, err := os.ReadFile("../../docs/user/security.md")
	if err != nil {
		t.Fatal(err)
	}
	sec := section(t, strings.ReplaceAll(string(data), "\r\n", "\n"), "Swap, Hibernation and Core Dumps")
	if !strings.Contains(sec, "`bw-takeout verify` limits nothing") {
		t.Error("the section does not say that verify limits no crash dumps")
	}
}

// Review fixes 7.5 to 7.9 (C2, S2, S3, C5, C6): statements of the user pages
// that the configuration file would otherwise make wrong or leave out.
func TestUserPagesAboutTheConfigurationFile(t *testing.T) {
	for page, parts := range map[string][]string{
		"usage.md": {
			"Without `--organization` and without `organizations` in the configuration file",
			"or the one the run was given when the status names none",
		},
		"security.md": {
			"A run with `--organization`, or with `organizations` in its account",
			"which organizations are stored with it",
			"starts before the report names it",
			"the server, a certificate authority file, the target",
		},
		"recovery.md":    {"`organizations` in the configuration file"},
		"limitations.md": {"`organizations` in the configuration file"},
		"configuration.md": {
			"On every system, a variable",
			"On Windows an absolute path starts with a drive",
		},
	} {
		data, err := os.ReadFile("../../docs/user/" + page)
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range parts {
			if !strings.Contains(string(data), part) {
				t.Errorf("%s does not say %q", page, part)
			}
		}
	}
}

// Review fixes 7.1 and 7.2 of the change hybrid-age-recipients (C2, C3):
// the pages state what the code does with hybrid recipients, and the usage
// page does not lead a user with native recipients into a mixed file.
func TestPagesAboutHybridRecipients(t *testing.T) {
	read := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(strings.Fields(string(data)), " ")
	}
	for path, outdated := range map[string][]string{
		"../../docs/decisions/0003-age.md": {
			"What holds the project back is its own code",
			"A recipients file or a list with both kinds is refused before the first `bw` process",
			// Review fix 7.5.
			"The maintainer keeps this ADR proposed until",
		},
		"../../docs/development/architecture.md": {
			"ADR 0003 on age stays proposed until archives can be encrypted to hybrid post-quantum recipients",
			// Review fix 7.6: the lists of the checks name the one-kind rule.
			"the recipients file yields a recipient,",
		},
		"../../docs/development/releases.md": {
			// Review fix 7.5.
			"which `filippo.io/age` v1.4.0 supports and this project did not accept on that day;",
		},
		"../../internal/run/doc.go": {
			"the recipients file yields at least one recipient, bw",
		},
		"../../docs/user/usage.md": {
			">> <recipients-file>",
			"the recipients file holds at least one recipient, that",
		},
	} {
		text := read(path)
		for _, s := range outdated {
			if strings.Contains(text, s) {
				t.Errorf("%s still says %q", path, s)
			}
		}
	}
	sec := subsection(t, section(t, usagePage(t), "Making a Backup"), "Recipients File")
	if !strings.Contains(sec, "age-keygen -y <identity-file> > <recipients-file>") {
		t.Error("the usage page does not write a new recipients file")
	}
	if !strings.Contains(strings.Join(strings.Fields(sec), " "), "replace the native recipients") {
		t.Error("the usage page does not say that hybrid recipients replace native ones")
	}
}
