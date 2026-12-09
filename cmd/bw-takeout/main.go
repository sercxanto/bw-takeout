// Command bw-takeout backs up a personal Bitwarden vault with the
// official CLI and checks a backup offline:
//
//	bw-takeout backup --account <name> [--config <file>]
//	bw-takeout backup --server <https-url> --target <dir> --recipients-file <file> [--email <address>] [--bw <path>] [--ca <file>] [--organization <id>]...
//	bw-takeout verify --identity <file> <generation-directory>
//
// backup runs in package run and reports through package report (design
// of the change interactive-backup-run). verify needs no network, no bw and
// no other program; it lives in package offline (design D10 of the change
// archive-generation, D9 of interactive-backup-run). This package only
// parses flags, reads the configuration file through package config, wires
// signals and returns the exit status.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/config"
	"github.com/sercxanto/bw-takeout/internal/offline"
	"github.com/sercxanto/bw-takeout/internal/report"
	"github.com/sercxanto/bw-takeout/internal/run"
	"github.com/sercxanto/bw-takeout/internal/vaultid"
)

// Exit statuses (design D10 of archive-generation, D7 of
// interactive-backup-run).
const (
	exitVerified           = offline.ExitVerified
	exitFailed             = offline.ExitFailed
	exitUsage              = offline.ExitUsage
	exitUnverified         = offline.ExitUnverified
	exitIncompleteTeardown = report.ExitIncompleteTeardown
)

const backupUsage = `usage: bw-takeout backup --account <name> [--config <file>]
       bw-takeout backup --server <https-url> --target <dir> --recipients-file <file>
                         [--email <address>] [--bw <path>] [--ca <file>]
                         [--organization <id>]...

Backs up one account interactively. The login and its two-step code are
typed at the terminal. The inputs come either from an account of the
configuration file or from the other flags, never from both.

Flags:
  --account <name>          account of the configuration file, given once;
                            only --config may be given with it
  --config <file>           configuration file to read instead of
                            bw-takeout/config.toml in the user configuration
                            directory
  --server <https-url>      HTTPS address of the server (required without
                            --account); for Bitwarden Cloud (US)
                            https://vault.bitwarden.com
  --target <dir>            existing directory for the generation (required
                            without --account)
  --recipients-file <file>  age recipients, one per line (required without
                            --account)
  --email <address>         address of the account; bw then does not ask for
                            it, and the backup ends if another account is
                            logged in
  --bw <path>               bw executable (default: bw on the search path)
  --ca <file>               additional certificate authority file
  --organization <id>       organization to back up as well, by its ID; the
                            account must be its owner or admin; repeatable

Exit status:
  0  generation published, capture verified, teardown complete
  3  generation published, capture unverified, teardown complete
  4  generation published, but the logout or the profile removal failed
  1  no generation
  2  usage error
`

const usage = backupUsage + "\n" + offline.Usage

func main() {
	os.Exit(dispatch(os.Args[1:], os.Stdout, os.Stderr))
}

func dispatch(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "verify":
			return offline.Run(args[1:], stdout, stderr)
		case "backup":
			return runBackup(args[1:], stdout, stderr)
		}
	}
	fmt.Fprint(stderr, usage)
	return exitUsage
}

// errUsage is a usage error that only the usage text answers.
var errUsage = errors.New("usage")

// backupFlags parses the flags of the backup command (design D2, and D1 and
// D9 of named-accounts). With --account every input comes from the
// configuration file, otherwise every input from the flags and no file is
// read. The error is errUsage, a message about the flags, or a
// *config.Error about the file.
func backupFlags(args []string) (*run.Config, error) {
	fl := flag.NewFlagSet("backup", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	cfg := &run.Config{}
	// Collected, so that a second --account does not replace the first one
	// unnoticed: one run backs up one account.
	var accounts listFlag
	fl.Var(&accounts, "account", "")
	file := fl.String("config", "", "")
	fl.StringVar(&cfg.Server, "server", "", "")
	fl.StringVar(&cfg.Target, "target", "", "")
	fl.StringVar(&cfg.RecipientsFile, "recipients-file", "", "")
	fl.StringVar(&cfg.Email, "email", "", "")
	fl.StringVar(&cfg.BW, "bw", "", "")
	fl.StringVar(&cfg.CAFile, "ca", "", "")
	// The organization IDs are checked after the two ways were told apart,
	// so that a flag next to --account is named also with a wrong value.
	var organizations listFlag
	fl.Var(&organizations, "organization", "")
	if err := fl.Parse(args); err != nil || fl.NArg() != 0 {
		return nil, errUsage
	}
	// A flag counts as given also with an empty value. Visit goes by name,
	// so the same call always names the same flag.
	given := map[string]bool{}
	var input string
	fl.Visit(func(f *flag.Flag) {
		given[f.Name] = true
		if input == "" && f.Name != "account" && f.Name != "config" {
			input = f.Name
		}
	})
	switch {
	case given["account"] && input != "":
		return nil, fmt.Errorf("--%s cannot be combined with --account", input)
	case len(accounts) > 1:
		return nil, errors.New("--account may be given only once")
	case given["account"] && given["config"] && *file == "":
		return nil, errors.New("--config is empty")
	case given["account"]:
		return fromFile(*file, accounts[0])
	case given["config"]:
		return nil, errors.New("--config needs --account")
	}
	if cfg.Server == "" || cfg.Target == "" || cfg.RecipientsFile == "" || !bwcli.ValidServerAddress(cfg.Server) {
		return nil, errUsage
	}
	for _, value := range organizations {
		var err error
		if cfg.Organizations, err = vaultid.AppendOrganizationID(cfg.Organizations, value); err != nil {
			return nil, errUsage
		}
	}
	if given["email"] && !bwcli.ValidEmailAddress(cfg.Email) {
		return nil, errors.New("--email is not an email address")
	}
	return cfg, nil
}

// fromFile returns the inputs of the account name of the configuration
// file, the one at the default location when path is empty.
func fromFile(path, name string) (*run.Config, error) {
	if path == "" {
		var err error
		if path, err = config.DefaultPath(); err != nil {
			return nil, err
		}
	}
	a, err := config.Load(path, name, config.SystemDirs())
	if err != nil {
		return nil, err
	}
	return &run.Config{
		Server: a.Server, Target: a.Target, RecipientsFile: a.RecipientsFile, BW: a.BW, CAFile: a.CAFile,
		Organizations: a.Organizations, Email: a.Email, ConfigFile: a.File, Account: a.Name,
	}, nil
}

// reportUsage writes a usage error of the backup command. An error of the
// configuration file is one line; the usage text would not help with it
// (design D9 of named-accounts).
func reportUsage(stderr io.Writer, err error) {
	var fileError *config.Error
	if errors.As(err, &fileError) {
		fmt.Fprintf(stderr, "bw-takeout: %v\n", fileError)
		return
	}
	if !errors.Is(err, errUsage) {
		fmt.Fprintf(stderr, "bw-takeout: %v\n", err)
	}
	fmt.Fprint(stderr, backupUsage)
}

// listFlag collects the values of a repeatable flag in their order.
type listFlag []string

func (f *listFlag) String() string { return strings.Join(*f, ",") }

func (f *listFlag) Set(value string) error {
	*f = append(*f, value)
	return nil
}

func runBackup(args []string, stdout, stderr io.Writer) int {
	cfg, err := backupFlags(args)
	if err != nil {
		reportUsage(stderr, err)
		return exitUsage
	}
	keepRunningOnBrokenPipe()
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, interruptSignals...)
	defer signal.Stop(signals)

	w := report.New(stdout, stderr)
	o := run.Run(*cfg, run.Deps{
		Stdin:    os.Stdin,
		Stderr:   os.Stderr,
		Signals:  signals,
		Progress: w,
	})
	w.Final(o)
	return report.ExitStatus(o)
}
