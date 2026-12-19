// Command repocheck runs the checks that cover the whole repository and the
// steps of a release, so that they run the same way on every system without
// a shell. It is a development tool and not part of the product. No other
// package imports it.
//
// Usage, in the repository root:
//
//	go run ./internal/tools/repocheck fmt
//	go run ./internal/tools/repocheck keys
//	go run ./internal/tools/repocheck changelog
//	go run ./internal/tools/repocheck release-tag <tag>
//	go run ./internal/tools/repocheck release-notes <version>
//	go run ./internal/tools/repocheck notices [-check]
//
// fmt lists the Go files that gofmt would change. keys searches the working
// tree, untracked files included, for key material. changelog checks the
// form of CHANGELOG.md. release-tag checks a tag of a release and prints its
// version without the v and whether it is a pre-release, as lines for
// GITHUB_OUTPUT. release-notes prints the section of CHANGELOG.md for a
// version, the text of its release (design D4 and D6 of the change
// first-release-candidate). notices writes THIRD_PARTY_NOTICES.md from the
// modules the command links, and with -check fails when the file does not
// match them (design D7). All exit with 0 when nothing was found, with 1
// when they found something and listed it, and with 2 on a usage or
// execution error.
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
// file. They are the patterns that checks.yml used before it called this tool,
// and the fixed first bytes of a P-384 and a P-521 key in PKCS#8, which the
// fixtures generate since the change bw-version-2026-11-2.
var keyPatterns = "BEGIN [A-Z ]*PRIVATE" + " KEY" +
	"|MIGHAgEAMBMGByqGSM" + "49" +
	"|MIG2AgEAMBAGByqGSM" + "49AgEGBSuBBAAiBIGe" +
	"|MIHuAgEAMBAGByqGSM" + "49AgEGBSuBBAAjBIHW" +
	"|MC4CAQAwBQYDK2" + "Vw" +
	"|AGE-SECRET-" + "KEY-1" +
	"|AGE-SECRET-" + "KEY-PQ-1"

// The test strategy page names the patterns on purpose.
var excluded = []string{":!docs/development/testing.md"}

func main() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(run(os.Args[1:], dir, os.Stdout, os.Stderr))
}

const usage = "usage: repocheck fmt|keys|changelog|release-tag <tag>|release-notes <version>|notices [-check]"

func run(args []string, dir string, stdout, stderr io.Writer) int {
	switch {
	case len(args) == 1 && args[0] == "fmt":
		return checkFmt(dir, stdout, stderr)
	case len(args) == 1 && args[0] == "keys":
		return checkKeys(dir, stdout, stderr)
	case len(args) == 1 && args[0] == "changelog":
		return checkChangelog(dir, stdout, stderr)
	case len(args) == 2 && args[0] == "release-tag":
		return releaseTag(args[1], stdout, stderr)
	case len(args) == 2 && args[0] == "release-notes":
		return releaseNotes(dir, args[1], stdout, stderr)
	case len(args) == 1 && args[0] == "notices":
		return notices(dir, false, goSource(dir), stdout, stderr)
	case len(args) == 2 && args[0] == "notices" && args[1] == "-check":
		return notices(dir, true, goSource(dir), stdout, stderr)
	}
	fmt.Fprintln(stderr, usage)
	return 2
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
