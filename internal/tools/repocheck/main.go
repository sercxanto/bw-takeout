// Command repocheck runs two checks that cover the whole repository, so that
// they run the same way on every system without a shell. It is a development
// tool and not part of the product. No other package imports it.
//
// Usage, in the repository root:
//
//	go run ./internal/tools/repocheck fmt
//	go run ./internal/tools/repocheck keys
//
// fmt lists the Go files that gofmt would change. keys searches the working
// tree, untracked files included, for key material. Both exit with 0 when
// nothing was found, with 1 when they found something and listed it on
// standard output, and with 2 on a usage or execution error.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// The patterns are built from pieces, so that the search does not find this
// file. They are the patterns that checks.yml used before.
var keyPatterns = "BEGIN [A-Z ]*PRIVATE" + " KEY" +
	"|MIGHAgEAMBMGByqGSM" + "49" +
	"|MC4CAQAwBQYDK2" + "Vw" +
	"|AGE-SECRET-" + "KEY-1"

// Files that name the patterns on purpose.
var excluded = []string{":!docs/development/testing.md", ":!.github/workflows/checks.yml"}

func main() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(run(os.Args[1:], dir, os.Stdout, os.Stderr))
}

func run(args []string, dir string, stdout, stderr io.Writer) int {
	if len(args) != 1 || (args[0] != "fmt" && args[0] != "keys") {
		fmt.Fprintln(stderr, "usage: repocheck fmt|keys")
		return 2
	}
	if args[0] == "fmt" {
		return checkFmt(dir, stdout, stderr)
	}
	return checkKeys(dir, stdout, stderr)
}

func checkFmt(dir string, stdout, stderr io.Writer) int {
	out, err := command(dir, "gofmt", "-l", ".")
	if err != nil {
		fmt.Fprintln(stderr, "gofmt:", err)
		return 2
	}
	if len(out) > 0 {
		fmt.Fprintln(stdout, "These files are not formatted:")
		stdout.Write(out)
		return 1
	}
	return 0
}

func checkKeys(dir string, stdout, stderr io.Writer) int {
	args := append([]string{"grep", "--untracked", "-I", "-E", keyPatterns, "--", "."}, excluded...)
	out, err := command(dir, "git", args...)
	var exit *exec.ExitError
	switch {
	case err == nil:
		stdout.Write(out)
		fmt.Fprintln(stdout, "Key material found in the repository.")
		return 1
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		// git grep found nothing.
		return 0
	default:
		fmt.Fprintln(stderr, "git grep:", err)
		return 2
	}
}

// command runs a program in dir without a shell and returns its standard
// output. A failure carries the standard error text.
func command(dir, name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		if errOut.Len() > 0 {
			return out.Bytes(), fmt.Errorf("%w: %s", err, bytes.TrimSpace(errOut.Bytes()))
		}
		return out.Bytes(), err
	}
	return out.Bytes(), nil
}
