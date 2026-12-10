//go:build vaultwarden && linux

package e2e

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"filippo.io/age"

	"github.com/sercxanto/bw-takeout/internal/profile"
)

// backupLimit bounds one backup under the pseudo-terminal (design D6).
const backupLimit = 3 * time.Minute

// backupRun is what one bw-takeout backup or backup-standalone left
// behind.
type backupRun struct {
	ExitCode int
	Report   string   // standard output, which holds no vault content
	Prompts  []string // names of the prompts bw showed
	// Sequence holds the headers of the accounts and the prompts in the
	// order they appeared on the terminal.
	Sequence []string
	Target   string
	Cache    string // XDG_CACHE_HOME of the run, the former profile location
	State    string // XDG_STATE_HOME of the run, which holds the kept profile
	Identity string // age identity file, mode 0600
	Duration time.Duration
	// others are the addresses of further accounts of the call, which
	// redacted replaces as well.
	others []string
}

// runBackup runs the built bw-takeout backup-standalone against the server with the
// answers at the prompts of bw (design D6), by default the address and the
// password of the account (design D3). The age identity is
// generated for the run, and the profile location is isolated under a
// temporary XDG_STATE_HOME, the former one under a temporary
// XDG_CACHE_HOME.
func runBackup(t *testing.T, s *vaultServer, a *account, answers map[string]answerFunc) *backupRun {
	t.Helper()
	return runBackupLimit(t, s, a, answers, backupLimit)
}

// runBackupLimit is runBackup with its own time limit.
func runBackupLimit(t *testing.T, s *vaultServer, a *account, answers map[string]answerFunc, limit time.Duration) *backupRun {
	t.Helper()
	return runBackupWith(t, s, a, answers, limit, bwPath(t))
}

// runBackupWith is runBackupLimit with a bw executable of its own and
// extra flags, such as --organization.
func runBackupWith(t *testing.T, s *vaultServer, a *account, answers map[string]answerFunc, limit time.Duration, bw string, extra ...string) *backupRun {
	t.Helper()
	return runBackupIn(t, s, a, answers, limit, bw, "", extra...)
}

// runBackupIn is runBackupWith with a given XDG_STATE_HOME, so that a
// later run finds the profile an earlier one kept. An empty state takes a
// new temporary directory.
func runBackupIn(t *testing.T, s *vaultServer, a *account, answers map[string]answerFunc, limit time.Duration, bw, state string, extra ...string) *backupRun {
	t.Helper()
	flags := func(_ string, r *backupRun, recipients string) []string {
		return append([]string{
			"backup-standalone",
			"--server", s.URL,
			"--ca", s.CAFile,
			"--bw", bw,
			"--target", r.Target,
			"--recipients-file", recipients,
		}, extra...)
	}
	return runBackupArgs(t, a, answers, limit, state, flags)
}

// configAccount is the account name in the configuration file of
// runBackupFromFile.
const configAccount = "home"

// runBackupFromFile runs bw-takeout backup of an account of a
// configuration file, named as an argument: the file lies in a directory
// of its own and names the recipients file next to it by a relative path
// (changes named-accounts and multiple-accounts). It returns the path of
// the file.
func runBackupFromFile(t *testing.T, s *vaultServer, a *account, answers map[string]answerFunc) (*backupRun, string) {
	t.Helper()
	var file string
	r := runBackupArgs(t, a, answers, backupLimit, "", func(root string, r *backupRun, recipients string) []string {
		dir := filepath.Join(root, "config")
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(recipients, filepath.Join(dir, "recipients.txt")); err != nil {
			t.Fatal(err)
		}
		content := fmt.Sprintf(`[defaults]
server = %q
recipients-file = "recipients.txt"
ca = %q
bw = %q

[account.%s]
email = %q
target = %q
`, s.URL, s.CAFile, bwPath(t), configAccount, a.Email, r.Target)
		file = filepath.Join(dir, "config.toml")
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return []string{"backup", "--config", file, configAccount}
	})
	return r, file
}

// runBackupArgs runs bw-takeout with the command and the arguments that
// flags returns for the temporary directory, the run and its recipients
// file.
func runBackupArgs(t *testing.T, a *account, answers map[string]answerFunc, limit time.Duration, state string,
	flags func(root string, r *backupRun, recipients string) []string) *backupRun {
	t.Helper()
	return runBackupOf(t, a, nil, answers, limit, state, flags)
}

// runBackupOf is runBackupArgs for a call over the account a and the
// further accounts others, whose addresses the report shows as well.
func runBackupOf(t *testing.T, a *account, others []*account, answers map[string]answerFunc, limit time.Duration, state string,
	flags func(root string, r *backupRun, recipients string) []string) *backupRun {
	t.Helper()
	root := t.TempDir()
	r := &backupRun{
		Target:   filepath.Join(root, "target"),
		Cache:    filepath.Join(root, "cache"),
		State:    state,
		Identity: filepath.Join(root, "identity.txt"),
	}
	for _, o := range others {
		r.others = append(r.others, o.Email)
	}
	dirs := []string{r.Target, r.Cache}
	if r.State == "" {
		r.State = filepath.Join(root, "state")
		dirs = append(dirs, r.State)
	}
	home := filepath.Join(root, "home")
	for _, d := range append(dirs, home) {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	id, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(r.Identity, []byte(id.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	recipients := filepath.Join(root, "recipients.txt")
	if err := os.WriteFile(recipients, []byte(id.Recipient().String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(takeout, flags(root, r, recipients)...)
	cmd.Dir = root
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + home,
		"XDG_CACHE_HOME=" + r.Cache,
		"XDG_STATE_HOME=" + r.State,
	}
	if answers == nil {
		answers = map[string]answerFunc{
			"Email address":   fixed(a.Email),
			"Master password": fixed(a.Password),
		}
	}
	start := time.Now()
	term, err := runWithPrompts(cmd, answers, limit)
	r.Duration = time.Since(start)
	if term != nil {
		r.Prompts = term.Prompts
		r.Sequence = term.Sequence
		r.Report = string(term.Stdout)
		r.ExitCode = term.ExitCode
	}
	if err != nil {
		// The report holds no vault content (backup-run spec), so it may
		// be shown. The terminal text is not.
		t.Fatalf("backup: %v\nreport:\n%s", err, r.redacted(a))
	}
	t.Logf("backup: exit %d in %v, prompts: %s", r.ExitCode, r.Duration.Round(time.Millisecond), promptNames(r.Prompts))
	return r
}

// redacted is the report with the address of the account replaced. The
// report names the account, and the address is what was typed at the
// prompt (design D9).
func (r *backupRun) redacted(a *account) string {
	text := redactAddress(r.Report, a.Email)
	for _, email := range r.others {
		text = redactAddress(text, email)
	}
	return text
}

// redactAddress replaces the address in text that bw-takeout printed, such
// as the Account line of the backup report or of verify.
func redactAddress(text, email string) string {
	return strings.ReplaceAll(text, email, "<address>")
}

// reportLine returns the value of the report line with the given label,
// such as "Verdict:", and whether it is there.
func (r *backupRun) reportLine(label string) (string, bool) {
	for _, l := range strings.Split(r.Report, "\n") {
		if v, ok := strings.CutPrefix(l, label); ok {
			return strings.TrimSpace(v), true
		}
	}
	return "", false
}

// lastReportLine returns the value of the last line of the report with
// the given label, or "". The report has two lines "Profile:", the state
// before the login and the end.
func lastReportLine(report, label string) string {
	var last string
	for _, l := range strings.Split(report, "\n") {
		if v, ok := strings.CutPrefix(l, label); ok {
			last = strings.TrimSpace(v)
		}
	}
	return last
}

// decryptionErrorCount returns the count of the finding
// "unverified document_decryption_errors" for the personal document, and
// whether the report holds it (design D3 of the change bw-version-2026-11).
func (r *backupRun) decryptionErrorCount(document string) (int, bool) {
	prefix := "  unverified document_decryption_errors document=" + document + " count="
	for _, l := range strings.Split(r.Report, "\n") {
		if v, ok := strings.CutPrefix(l, prefix); ok {
			n, err := strconv.Atoi(v)
			return n, err == nil
		}
	}
	return 0, false
}

// exportKeyReasons are the warnings of the change bw-version-2026-11 about
// export keys and item types this project does not know.
var exportKeyReasons = []string{"export_key_unknown", "export_key_unknown_omitted", "export_item_type_unknown"}

// wantNoUnknownExportKeys fails for every report line with one of the
// exportKeyReasons. Such a line names a key path and holds no vault
// content, so it is logged.
func (r *backupRun) wantNoUnknownExportKeys(t *testing.T) {
	t.Helper()
	for _, l := range strings.Split(r.Report, "\n") {
		fields := strings.Fields(l)
		if len(fields) >= 2 && fields[0] == "warning" && slices.Contains(exportKeyReasons, fields[1]) {
			t.Errorf("the export holds a key or item type this project does not know: %s", l)
		}
	}
}

// wantKeptProfile checks that the profile location under the temporary
// XDG_STATE_HOME of the run holds exactly the kept profile of the server
// and its lock file, and that nothing was created in the former location
// under the temporary XDG_CACHE_HOME (change reuse-cli-profile).
func (r *backupRun) wantKeptProfile(t *testing.T, s *vaultServer) {
	t.Helper()
	if err := profileLocationError(r.State, r.Cache, s.URL); err != nil {
		t.Error(err)
	}
}

// profileLocationError checks the profile location under state and the
// former one under cache. The run creates the location and leaves it in
// place, so a missing location means that the run did not use the
// isolated one (review of 21 November 2026, R2).
func profileLocationError(state, cache, server string) error {
	name, err := profile.Name(server)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(state, "bw-takeout", "profiles"))
	if errors.Is(err, os.ErrNotExist) {
		return errors.New("the run did not use the profile location under the temporary XDG_STATE_HOME")
	}
	if err != nil {
		return err
	}
	want := map[string]bool{name: true, name + profile.LockSuffix: false}
	for _, e := range entries {
		isDir, ok := want[e.Name()]
		if !ok || isDir != e.IsDir() {
			return fmt.Errorf("the profile location holds the unexpected entry %q", e.Name())
		}
		delete(want, e.Name())
	}
	if len(want) != 0 {
		return fmt.Errorf("the profile location lacks the kept profile %s or its lock file", name)
	}
	if _, err := os.Lstat(filepath.Join(cache, "bw-takeout")); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("the run created bw-takeout under the temporary XDG_CACHE_HOME (%v)", err)
	}
	return nil
}
