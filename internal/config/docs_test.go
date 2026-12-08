package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/config"
)

// The example file of the configuration page is read by the reader, so that
// the page cannot drift from the format.
func TestExampleOfTheConfigurationPage(t *testing.T) {
	page, err := os.ReadFile("../../docs/user/configuration.md")
	if err != nil {
		t.Fatal(err)
	}
	// Git on the Windows runners checks text files out with CRLF.
	parts := strings.Split(strings.ReplaceAll(string(page), "\r\n", "\n"), "```toml\n")
	if len(parts) != 2 {
		t.Fatalf("%d TOML examples on the page", len(parts)-1)
	}
	example, _, _ := strings.Cut(parts[1], "```")
	dirs := testDirs(t)
	path := write(t, example)
	home, err := config.Load(path, "home", dirs)
	if err != nil {
		t.Fatal(err)
	}
	if home.Server != "https://vault.example.org" || home.Target != filepath.Join(dirs.Home, "backup", "bw-home") ||
		home.RecipientsFile != filepath.Join(filepath.Dir(path), "recipients.txt") || len(home.Organizations) != 0 {
		t.Errorf("account home %+v", home)
	}
	club, err := config.Load(path, "club", dirs)
	if err != nil {
		t.Fatal(err)
	}
	if club.Server != "https://vault.bitwarden.com" || club.Target != filepath.Join(dirs.Documents, "bw-club") || len(club.Organizations) != 1 {
		t.Errorf("account club %+v", club)
	}
}
