package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/archive/archivetest"
	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
)

// sandbox is the environment of a backup command run: a program search
// path that holds no bw, user cache and state directories that must stay
// empty, so that a profile would show up there, and an own user
// configuration directory.
type sandbox struct {
	env        []string
	cache      string
	config     string
	target     string
	recipients string
}

// defaultConfig is where the command looks for the configuration file
// inside the sandbox. On macOS the user configuration directory follows the
// home directory.
func (s sandbox) defaultConfig() string {
	if runtime.GOOS == "darwin" {
		return filepath.Join(s.cache, "Library", "Application Support", "bw-takeout", "config.toml")
	}
	return filepath.Join(s.config, "bw-takeout", "config.toml")
}

func newSandbox(t *testing.T) sandbox {
	t.Helper()
	root := t.TempDir()
	s := sandbox{cache: filepath.Join(root, "cache"), config: filepath.Join(root, "config"), target: filepath.Join(root, "target"), recipients: filepath.Join(root, "recipients.txt")}
	for _, d := range []string{s.cache, s.target, filepath.Join(root, "path")} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(s.recipients, []byte(archivetest.NewKey(t).Recipient().String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		switch strings.ToUpper(name) {
		case "PATH", "HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME", "LOCALAPPDATA", "XDG_CONFIG_HOME", "APPDATA":
			continue
		}
		s.env = append(s.env, kv)
	}
	s.env = append(s.env, "PATH="+filepath.Join(root, "path"), "HOME="+s.cache, "XDG_CACHE_HOME="+s.cache, "XDG_STATE_HOME="+s.cache, "LocalAppData="+s.cache,
		"XDG_CONFIG_HOME="+s.config, "AppData="+s.config)
	return s
}

// wantNoProfile checks that no profile location was created. The only
// thing that may be below the cache directory is a configuration file that
// the test wrote there, with its directories.
func (s sandbox) wantNoProfile(t *testing.T) {
	t.Helper()
	err := filepath.WalkDir(s.cache, func(path string, _ os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path != s.cache && !strings.HasPrefix(s.defaultConfig()+string(filepath.Separator), path+string(filepath.Separator)) {
			t.Errorf("the cache directory holds %s", path)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Error(err)
	}
}

func (s sandbox) args(extra ...string) []string {
	return append([]string{"backup-standalone", "--target", s.target, "--recipients-file", s.recipients}, extra...)
}

func TestServerFlagMissing(t *testing.T) {
	s := newSandbox(t)
	o := runCommand(t, s.env, s.args()...)
	if o.code != exitUsage || o.stdout != "" || !strings.Contains(o.stderr, "usage: bw-takeout backup-standalone") {
		t.Fatal(o)
	}
	s.wantNoProfile(t)
}

func TestServerAddressNotHTTPS(t *testing.T) {
	s := newSandbox(t)
	for _, server := range []string{"http://vault.example.org", "https://", "https://user@vault.example.org"} {
		o := runCommand(t, s.env, s.args("--server", server)...)
		if o.code != exitUsage || o.stdout != "" || !strings.Contains(o.stderr, "usage: bw-takeout backup-standalone") {
			t.Fatalf("%s: %v", server, o)
		}
	}
	s.wantNoProfile(t)
}

func TestBackupUsageErrors(t *testing.T) {
	s := newSandbox(t)
	for name, args := range map[string][]string{
		"unknown flag":           s.args("--server", "https://vault.example.org", "--passphrase", "x"),
		"extra argument":         s.args("--server", "https://vault.example.org", "extra"),
		"target missing":         {"backup-standalone", "--server", "https://vault.example.org", "--recipients-file", s.recipients},
		"recipients missing":     {"backup-standalone", "--server", "https://vault.example.org", "--target", s.target},
		"flag after an argument": {"backup-standalone", "extra", "--server", "https://vault.example.org", "--target", s.target, "--recipients-file", s.recipients},
	} {
		t.Run(name, func(t *testing.T) {
			o := runCommand(t, s.env, args...)
			if o.code != exitUsage || o.stdout != "" || !strings.Contains(o.stderr, "usage: bw-takeout backup-standalone") {
				t.Fatal(o)
			}
		})
	}
	s.wantNoProfile(t)
}

// A target that does not exist ends the run before any bw is needed: the
// search path holds none.
func TestBackupTargetMissingWithoutBW(t *testing.T) {
	s := newSandbox(t)
	o := runCommand(t, s.env, "backup-standalone", "--server", "https://vault.example.org",
		"--target", filepath.Join(s.target, "missing"), "--recipients-file", s.recipients)
	if o.code != exitFailed || !strings.Contains(o.stdout, "Failed:      checks: target is not an existing directory") {
		t.Fatal(o)
	}
	if strings.Contains(o.stdout, "bw:") || o.stderr != "" {
		t.Errorf("setup lines or standard error\n%s", o)
	}
	s.wantNoProfile(t)
}

func TestBackupBWNotFound(t *testing.T) {
	s := newSandbox(t)
	o := runCommand(t, s.env, s.args("--server", "https://vault.example.org")...)
	if o.code != exitFailed || !strings.Contains(o.stdout, "Failed:      checks: bw executable not found") {
		t.Fatal(o)
	}
	s.wantNoProfile(t)
}

// The usage text without a command lists every command (requirement "Two
// backup commands").
func TestUsageNamesEveryCommand(t *testing.T) {
	o := runCommand(t, nil)
	if o.code != exitUsage || o.stderr != usage {
		t.Fatal(o)
	}
	for _, want := range []string{"usage: bw-takeout backup [", "usage: bw-takeout backup-standalone ", "usage: bw-takeout verify ", "usage: bw-takeout --version"} {
		if !strings.Contains(o.stderr, want) {
			t.Errorf("usage lacks %q\n%s", want, o)
		}
	}
}

// Requirement: Organizations are chosen by flag.

const (
	flagOrgA = "0c000000-0000-4000-8000-00000000000a"
	flagOrgB = "0c000000-0000-4000-8000-00000000000b"
)

func TestTwoOrganizations(t *testing.T) {
	cfg, err := standaloneFlags([]string{"--server", "https://vault.example.org", "--target", "t", "--recipients-file", "r",
		"--organization", strings.ToUpper(flagOrgB), "--organization", flagOrgA})
	if err != nil {
		t.Fatal("flags refused:", err)
	}
	if !slices.Equal(cfg.Organizations, []string{flagOrgB, flagOrgA}) {
		t.Errorf("organizations %q, want both in the order given and lowercase", cfg.Organizations)
	}
}

// fakeBW builds the fake bw, so that a usage error is shown to start no
// bw process: the fake records each start in the data directory of a
// profile, and no profile may exist.
func fakeBW(t *testing.T) string {
	t.Helper()
	path, err := bwclitest.Build(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOrganizationIDNotAUUID(t *testing.T) {
	s := newSandbox(t)
	bw := fakeBW(t)
	for _, id := range []string{"../x", "-" + flagOrgA[1:], "", flagOrgA[:35], "--server"} {
		o := runCommand(t, s.env, s.args("--server", "https://vault.example.org", "--bw", bw, "--organization", id)...)
		if o.code != exitUsage || o.stdout != "" || !strings.Contains(o.stderr, "usage: bw-takeout backup-standalone") {
			t.Fatalf("%q: %v", id, o)
		}
	}
	s.wantNoProfile(t)
}

func TestSameOrganizationTwice(t *testing.T) {
	s := newSandbox(t)
	bw := fakeBW(t)
	for _, second := range []string{flagOrgA, strings.ToUpper(flagOrgA)} {
		o := runCommand(t, s.env, s.args("--server", "https://vault.example.org", "--bw", bw,
			"--organization", flagOrgA, "--organization", flagOrgB, "--organization", second)...)
		if o.code != exitUsage || o.stdout != "" || !strings.Contains(o.stderr, "usage: bw-takeout backup-standalone") {
			t.Fatalf("%s: %v", second, o)
		}
	}
	s.wantNoProfile(t)
}

func TestNoOrganizationFlag(t *testing.T) {
	cfg, err := standaloneFlags([]string{"--server", "https://vault.example.org", "--target", "t", "--recipients-file", "r"})
	if err != nil || cfg.Organizations != nil {
		t.Fatalf("config %+v", cfg)
	}
}

// Review fix C1 of the change reuse-cli-profile: the address of the US
// Cloud that bw stores as no address is a usage error, and the usage text
// names the address to use instead.
func TestServerAddressOfTheCloudWithoutHost(t *testing.T) {
	s := newSandbox(t)
	for _, server := range []string{"https://bitwarden.com", "https://bitwarden.com/", "https://BITWARDEN.com:443"} {
		o := runCommand(t, s.env, s.args("--server", server)...)
		if o.code != exitUsage || o.stdout != "" || !strings.Contains(o.stderr, "https://vault.bitwarden.com") {
			t.Fatalf("%s: %v", server, o)
		}
	}
	s.wantNoProfile(t)
}
