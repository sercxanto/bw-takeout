// Command bw-takeout backs up a personal Bitwarden vault with the
// official CLI and checks a backup offline:
//
//	bw-takeout backup [--config <file>] [<account>...]
//	bw-takeout backup-standalone --server <https-url> --target <dir> --recipients-file <file> [--email <address>] [--bw <path>] [--ca <file>] [--organization <id>]...
//	bw-takeout verify --identity <file> <generation-directory>
//	bw-takeout --version
//
// backup takes the accounts of the configuration file and backs them up one
// after the other in package run; backup-standalone backs up one account
// from its flags (design D1 and D2 of the change multiple-accounts). Both
// report through package report (design of the change
// interactive-backup-run). verify needs no network, no bw and no other
// program; it lives in package offline (design D10 of the change
// archive-generation, D9 of interactive-backup-run). This package only
// parses flags and arguments, reads the configuration file through package
// config, wires signals and returns the exit status. --version prints the
// line of package version and does nothing else (design D2 of the change
// first-release-candidate).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"

	"golang.org/x/term"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/config"
	"github.com/sercxanto/bw-takeout/internal/offline"
	"github.com/sercxanto/bw-takeout/internal/report"
	"github.com/sercxanto/bw-takeout/internal/run"
	"github.com/sercxanto/bw-takeout/internal/vaultid"
	"github.com/sercxanto/bw-takeout/internal/version"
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

const backupUsage = `usage: bw-takeout backup [--config <file>] [<account>...]

Backs up accounts of the configuration file interactively, one after the
other: the named accounts in the order given, or without a name every
account in the order of the file. Each login and its two-step code are
typed at the terminal. Every account is checked before the first login; one
that fails its checks is skipped.

Flags:
  --config <file>  configuration file to read instead of
                   bw-takeout/config.toml in the user configuration
                   directory

Flags come before the account names; put -- before a name that starts
with -. To back up without a configuration file, use bw-takeout
backup-standalone.

Exit status, the highest ranked status of the accounts, 1 before 4 before 3
before 0; a skipped account and one not started count as 1:
  0  generation published, capture verified, teardown complete
  3  generation published, capture unverified, teardown complete
  4  generation published, but the logout or the profile removal failed
  1  no generation
  2  usage error
`

const standaloneUsage = `usage: bw-takeout backup-standalone --server <https-url> --target <dir> --recipients-file <file>
                                  [--email <address>] [--bw <path>] [--ca <file>]
                                  [--organization <id>]...

Backs up one account interactively, with every input from the flags. No
configuration file is read. The login and its two-step code are typed at
the terminal.

Flags:
  --server <https-url>      HTTPS address of the server (required); for
                            Bitwarden Cloud (US) https://vault.bitwarden.com
  --target <dir>            existing directory for the generation (required)
  --recipients-file <file>  age recipients, one per line (required)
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

const versionUsage = `usage: bw-takeout --version

Prints the version, the commit, the Go version and the platform on one
line. A version other than a plain vX.Y.Z, such as v0.1.0-rc.1, is a
pre-release or development build.
`

const usage = backupUsage + "\n" + standaloneUsage + "\n" + offline.Usage + "\n" + versionUsage

func main() {
	os.Exit(dispatch(os.Args[1:], os.Stdout, os.Stderr))
}

func dispatch(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "--version":
			// Read first; it starts nothing and reads no file (design D2
			// of first-release-candidate).
			if len(args) != 1 {
				break
			}
			fmt.Fprintln(stdout, version.Line())
			return 0
		case "verify":
			return offline.Run(args[1:], stdout, stderr)
		case "backup":
			return runBackup(args[1:], stdout, stderr)
		case "backup-standalone":
			return runStandalone(args[1:], stdout, stderr)
		}
	}
	fmt.Fprint(stderr, usage)
	return exitUsage
}

// usageError is a usage error of one command: a message, or nil when only
// the usage text answers it.
type usageError struct {
	text    string
	message error
}

func (e *usageError) Error() string {
	if e.message == nil {
		return "usage"
	}
	return e.message.Error()
}

func backupError(message error) error { return &usageError{text: backupUsage, message: message} }
func standaloneError(message error) error {
	return &usageError{text: standaloneUsage, message: message}
}

// inputFlags are the flags of backup-standalone that give an input of a
// run. backup takes these inputs from the configuration file.
var inputFlags = []string{"server", "target", "recipients-file", "email", "bw", "ca", "organization"}

// backupArgs parses the flags and the account names of the backup command
// and returns the inputs of each account, in the order of the call (design
// D1 and D2 of the change multiple-accounts). The flags of
// backup-standalone and the former --account are defined only to name them
// in the error. The error is a *usageError or a *config.Error.
func backupArgs(args []string) ([]run.Config, error) {
	fl := flag.NewFlagSet("backup", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	file := fl.String("config", "", "")
	var accounts listFlag
	fl.Var(&accounts, "account", "")
	for _, name := range inputFlags {
		fl.Var(&listFlag{}, name, "")
	}
	if err := fl.Parse(args); err != nil {
		return nil, backupError(nil)
	}
	// Visit goes by name, so the same call always names the same flag.
	given := map[string]bool{}
	var input string
	fl.Visit(func(f *flag.Flag) {
		given[f.Name] = true
		if input == "" && f.Name != "account" && f.Name != "config" {
			input = f.Name
		}
	})
	names := fl.Args()
	// Go's flag parser stops at the first argument, so a flag after a name
	// would become a name. After a literal "--", which the parser takes
	// away, every argument is a name, also one that starts with "-"
	// (review of 9 December 2026, C2).
	terminated := len(names) < len(args) && args[len(args)-len(names)-1] == "--"
	switch {
	case given["account"]:
		// The hint shows the names, not a flag that follows them (review
		// of 10 December 2026, C1).
		shown := names
		if !terminated {
			if i := slices.IndexFunc(names, func(n string) bool { return strings.HasPrefix(n, "-") }); i >= 0 {
				shown = names[:i]
			}
		}
		return nil, backupError(fmt.Errorf("account names are arguments now: bw-takeout backup %s", formerAccounts(append(accounts, shown...))))
	case input != "":
		return nil, backupError(fmt.Errorf("--%s belongs to backup-standalone; backup takes its inputs from the configuration file", input))
	case given["config"] && *file == "":
		return nil, backupError(errors.New("--config is empty"))
	}
	for _, name := range names {
		if !terminated && strings.HasPrefix(name, "-") {
			return nil, backupError(errors.New("flags come before the account names"))
		}
	}
	// An invalid name fails in config without being repeated, so only a
	// valid one is named here (review of 9 December 2026, C3).
	for i, name := range names {
		if config.ValidName(name) && slices.Contains(names[:i], name) {
			return nil, backupError(fmt.Errorf("account %s is named twice", name))
		}
	}
	return fromFile(*file, names)
}

// formerAccounts shows the values of the former --account and the
// arguments after them as the arguments of the new form, each account
// once, with "--" before them when one starts with "-". A value that is no
// account name is shown as <name>; a literal "--" is left out (review of
// 9 December 2026, second round, C1).
func formerAccounts(values []string) string {
	var shown []string
	dash := false
	for _, v := range values {
		switch {
		case v == "--":
			continue
		case !config.ValidName(v):
			v = "<name>"
		case strings.HasPrefix(v, "-"):
			dash = true
		}
		if v == "<name>" || !slices.Contains(shown, v) {
			shown = append(shown, v)
		}
	}
	if dash {
		shown = append([]string{"--"}, shown...)
	}
	return strings.Join(shown, " ")
}

// standaloneFlags parses the flags of backup-standalone (design D2 of the
// change interactive-backup-run, and D1 of multiple-accounts). Every input
// comes from the flags and no file is read. --config is defined only to
// name it in the error. The error is a *usageError.
func standaloneFlags(args []string) (*run.Config, error) {
	fl := flag.NewFlagSet("backup-standalone", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	cfg := &run.Config{}
	fl.Var(&listFlag{}, "config", "")
	fl.StringVar(&cfg.Server, "server", "", "")
	fl.StringVar(&cfg.Target, "target", "", "")
	fl.StringVar(&cfg.RecipientsFile, "recipients-file", "", "")
	fl.StringVar(&cfg.Email, "email", "", "")
	fl.StringVar(&cfg.BW, "bw", "", "")
	fl.StringVar(&cfg.CAFile, "ca", "", "")
	var organizations listFlag
	fl.Var(&organizations, "organization", "")
	if err := fl.Parse(args); err != nil {
		return nil, standaloneError(nil)
	}
	given := map[string]bool{}
	fl.Visit(func(f *flag.Flag) { given[f.Name] = true })
	switch {
	case given["config"]:
		return nil, standaloneError(errors.New("--config belongs to backup; backup-standalone reads no configuration file"))
	case fl.NArg() != 0:
		return nil, standaloneError(errors.New("backup-standalone takes no account name; to back up accounts of the configuration file, use bw-takeout backup <account>"))
	}
	if cfg.Server == "" || cfg.Target == "" || cfg.RecipientsFile == "" || !bwcli.ValidServerAddress(cfg.Server) {
		return nil, standaloneError(nil)
	}
	for _, value := range organizations {
		var err error
		if cfg.Organizations, err = vaultid.AppendOrganizationID(cfg.Organizations, value); err != nil {
			return nil, standaloneError(nil)
		}
	}
	if given["email"] && !bwcli.ValidEmailAddress(cfg.Email) {
		return nil, standaloneError(errors.New("--email is not an email address"))
	}
	return cfg, nil
}

// fromFile returns the inputs of the named accounts of the configuration
// file, or of every account in the order of the file without a name. It
// reads the file at the default location when path is empty.
func fromFile(path string, names []string) ([]run.Config, error) {
	if path == "" {
		var err error
		if path, err = config.DefaultPath(); err != nil {
			return nil, err
		}
	}
	accounts, err := config.LoadAll(path, names, config.SystemDirs())
	if err != nil {
		return nil, err
	}
	cfgs := make([]run.Config, len(accounts))
	for i, a := range accounts {
		cfgs[i] = run.Config{
			Server: a.Server, Target: a.Target, RecipientsFile: a.RecipientsFile, BW: a.BW, CAFile: a.CAFile,
			Organizations: a.Organizations, Email: a.Email, ConfigFile: a.File, Account: a.Name,
		}
	}
	return cfgs, nil
}

// reportUsage writes a usage error. An error of the configuration file is
// one line; the usage text would not help with it (design D9 of
// named-accounts).
func reportUsage(stderr io.Writer, err error) {
	var fileError *config.Error
	if errors.As(err, &fileError) {
		fmt.Fprintf(stderr, "bw-takeout: %v\n", fileError)
		return
	}
	text := backupUsage
	var ue *usageError
	if errors.As(err, &ue) {
		text = ue.text
		if ue.message != nil {
			fmt.Fprintf(stderr, "bw-takeout: %v\n", ue.message)
		}
	} else {
		fmt.Fprintf(stderr, "bw-takeout: %v\n", err)
	}
	fmt.Fprint(stderr, text)
}

// listFlag collects the values of a repeatable flag in their order.
type listFlag []string

func (f *listFlag) String() string { return strings.Join(*f, ",") }

func (f *listFlag) Set(value string) error {
	*f = append(*f, value)
	return nil
}

// stdoutIsTerminal reports whether standard output is a terminal. The
// header of each account goes to standard error as well when it is not
// (design D5 of the change multiple-accounts). Tests replace it.
var stdoutIsTerminal = func() bool { return term.IsTerminal(int(os.Stdout.Fd())) }

// subscribe makes the signals of the process interrupts of the backup and
// returns their channel and the function that ends the subscription.
func subscribe() (<-chan os.Signal, func()) {
	keepRunningOnBrokenPipe()
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, interruptSignals...)
	return signals, func() { signal.Stop(signals) }
}

func runBackup(args []string, stdout, stderr io.Writer) int {
	cfgs, err := backupArgs(args)
	if err != nil {
		reportUsage(stderr, err)
		return exitUsage
	}
	signals, stop := subscribe()
	defer stop()

	call := report.NewCall(stdout, stderr, !stdoutIsTerminal())
	outcomes := run.RunAll(cfgs, run.Deps{
		Stdin:   os.Stdin,
		Stderr:  os.Stderr,
		Signals: signals,
	}, call)
	names := make([]string, len(cfgs))
	for i, cfg := range cfgs {
		names[i] = cfg.Account
	}
	report.Summary(stdout, names, outcomes)
	return report.CallExitStatus(outcomes)
}

func runStandalone(args []string, stdout, stderr io.Writer) int {
	cfg, err := standaloneFlags(args)
	if err != nil {
		reportUsage(stderr, err)
		return exitUsage
	}
	signals, stop := subscribe()
	defer stop()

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
