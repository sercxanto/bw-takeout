// Command cloudcheck runs the manual exercise of the design
// docs/superpowers/specs/2026-12-14-cloudcheck-design.md against a server
// such as Bitwarden Cloud, on Windows or Linux. It is a development tool
// and not part of the product. No other package imports it.
//
// Usage:
//
//	cloudcheck -takeout <bw-takeout> [-bw <bw>] [-email <address>] [-server <url>]
//	           [-work <dir>] [-expect-items N] [-expect-attachments N] [-interrupt] [-keep]
//
// It runs `bw-takeout backup-standalone` twice against the server with a
// throwaway age key, then `bw-takeout verify` on both generations. The
// maintainer types the master password and the two-step code at the prompts
// of bw in the console that started the program. The program stores and types
// no credential. It prints a Markdown record of the checks on standard
// output, and the reports of the runs on standard error. The record holds
// no account address, no account ID, no path and no item ID.
//
// Exit status: 0 when every check passed, 1 when a check failed, 2 for a
// usage or environment error.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"filippo.io/age"
)

const defaultServer = "https://vault.bitwarden.com"

// startFunc starts a program and waits for it. The output of the program
// goes to stdout. With interactive, the program gets the standard input and
// the standard error of this process, so that its prompts reach the
// maintainer. A program that ends with a status gives that status and no
// error; an error means that it could not be started.
type startFunc func(exe string, args []string, stdout io.Writer, interactive bool) (exit int, err error)

type deps struct {
	start startFunc
	now   func() time.Time
}

func main() {
	// Ctrl-C reaches every process of the console, also this one. The program
	// stays alive to record how the run ended.
	signal.Notify(make(chan os.Signal, 1), os.Interrupt)
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, deps{start: realStart, now: time.Now}))
}

func run(args []string, stdout, stderr io.Writer, d deps) int {
	fs := flag.NewFlagSet("cloudcheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	takeout := fs.String("takeout", "", "the bw-takeout executable (required)")
	bw := fs.String("bw", "", "the bw executable, passed as --bw")
	email := fs.String("email", "", "the email address of the account, passed as --email")
	server := fs.String("server", defaultServer, "the server to back up from")
	work := fs.String("work", "", "a directory that does not exist yet, for the key and the generations")
	expectItems := fs.Int("expect-items", -1, "the number of items the vault should hold")
	expectAttachments := fs.Int("expect-attachments", -1, "the number of attachments the vault should hold")
	interrupt := fs.Bool("interrupt", false, "add a third round in which you press Ctrl-C")
	keep := fs.Bool("keep", false, "keep the work directory, which holds the generations and the key")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *takeout == "" || fs.NArg() != 0 {
		fmt.Fprintln(stderr, "cloudcheck: -takeout is required and no argument is accepted")
		return 2
	}

	var versionOut bytes.Buffer
	if exit, err := d.start(*takeout, []string{"--version"}, &versionOut, false); err != nil || exit != 0 {
		fmt.Fprintf(stderr, "cloudcheck: %s --version failed (exit %d, error %v)\n", *takeout, exit, err)
		return 2
	}
	program, _, _ := strings.Cut(strings.TrimSpace(versionOut.String()), "\n")

	dir, err := makeWorkDir(*work)
	if err != nil {
		fmt.Fprintf(stderr, "cloudcheck: work directory: %v\n", err)
		return 2
	}
	if *keep {
		defer fmt.Fprintf(stderr, "The work directory %s holds the generations and the key. Delete it when you are done.\n", dir)
	} else {
		defer os.RemoveAll(dir)
	}
	identityFile, recipientsFile, target, err := prepare(dir)
	if err != nil {
		fmt.Fprintf(stderr, "cloudcheck: %v\n", err)
		return 2
	}

	rounds := 2
	if *interrupt {
		rounds = 3
	}
	var all []Round
	for n := 1; n <= rounds; n++ {
		if n < 3 {
			fmt.Fprintf(stderr, "\n=== Round %d: type the master password and the two-step code at the prompts of bw. ===\n", n)
		} else {
			fmt.Fprintf(stderr, "\n=== Round 3: type the password and the code, then press Ctrl-C right after the code while the run works. ===\n")
		}
		backupArgs := []string{"backup-standalone", "--server", *server, "--target", target, "--recipients-file", recipientsFile}
		if *email != "" {
			backupArgs = append(backupArgs, "--email", *email)
		}
		if *bw != "" {
			backupArgs = append(backupArgs, "--bw", *bw)
		}
		var out bytes.Buffer
		exit, err := d.start(*takeout, backupArgs, io.MultiWriter(&out, stderr), true)
		if err != nil {
			fmt.Fprintf(stderr, "cloudcheck: round %d could not start: %v\n", n, err)
			return 2
		}
		round := Round{Run: parseRun(out.String()), RunExit: exit}
		if n < 3 && published(round.Run) {
			var vout bytes.Buffer
			vexit, err := d.start(*takeout, []string{"verify", "--identity", identityFile, round.Run.Generation}, io.MultiWriter(&vout, stderr), false)
			if err != nil {
				fmt.Fprintf(stderr, "cloudcheck: verify of round %d could not start: %v\n", n, err)
				return 2
			}
			round.Verify, round.VerifyExit = parseVerify(vout.String()), vexit
		}
		all = append(all, round)
		if n == 1 && !published(round.Run) {
			// Nothing was backed up, so a second login would only cost a
			// password, a code and perhaps a device entry.
			fmt.Fprintln(stderr, "\nRound 1 published no generation, so the exercise ends here.")
			all = append(all, Round{NotRun: true})
			*interrupt = false
			break
		}
	}

	pair := [2]Round{all[0], all[1]}
	checks := evaluate(pair, Expect{Items: *expectItems, Attachments: *expectAttachments})
	var third *Round
	if *interrupt {
		third = &all[2]
		checks = append(checks, evaluateInterrupt(*third)...)
	}
	meta := Meta{Date: d.now().UTC(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Program: program, Server: *server}
	fmt.Fprint(stdout, renderRecord(meta, pair, third, checks))
	for _, c := range checks {
		if !c.Pass {
			return 1
		}
	}
	return 0
}

// makeWorkDir creates the work directory with access for the user only. A
// given directory must not exist, so that nothing of another run is mixed in
// and nothing that was not created here is removed.
func makeWorkDir(path string) (string, error) {
	if path == "" {
		return os.MkdirTemp("", "cloudcheck-")
	}
	if _, err := os.Lstat(path); err == nil {
		return "", fmt.Errorf("%s exists already", path)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		return "", err
	}
	return path, nil
}

// prepare writes a throwaway age identity and its recipients file into dir
// and creates the target directory for the generations.
func prepare(dir string) (identityFile, recipientsFile, target string, err error) {
	id, err := age.GenerateX25519Identity()
	if err != nil {
		return "", "", "", err
	}
	identityFile = filepath.Join(dir, "identity.txt")
	recipientsFile = filepath.Join(dir, "recipients.txt")
	target = filepath.Join(dir, "target")
	if err := os.WriteFile(identityFile, []byte(id.String()+"\n"), 0o600); err != nil {
		return "", "", "", err
	}
	if err := os.WriteFile(recipientsFile, []byte(id.Recipient().String()+"\n"), 0o600); err != nil {
		return "", "", "", err
	}
	if err := os.Mkdir(target, 0o700); err != nil {
		return "", "", "", err
	}
	return identityFile, recipientsFile, target, nil
}

// published tells whether the run published a generation.
func published(r RunReport) bool {
	return r.Generation != "" && !strings.HasPrefix(r.Generation, "none")
}
