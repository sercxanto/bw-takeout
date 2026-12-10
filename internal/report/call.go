package report

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/sercxanto/bw-takeout/internal/publish"
	"github.com/sercxanto/bw-takeout/internal/run"
	"github.com/sercxanto/bw-takeout/internal/verify"
)

// Call writes the report of a call over several accounts (design D5 and D6
// of the change multiple-accounts): the skipped accounts, then for each run
// a header and the report of one Writer, each block separated by an empty
// line. It implements run.Calls and is safe for concurrent use.
type Call struct {
	mu             sync.Mutex
	stdout, stderr io.Writer
	// headerOnStderr writes each header to standard error as well, for a
	// standard output that is not a terminal.
	headerOnStderr bool
	// blocks counts the blocks written to standard output.
	blocks int
	// run is the Writer of the current run.
	run *Writer
}

var _ run.Calls = (*Call)(nil)

// NewCall returns a Call for the two output streams. headerOnStderr is set
// when standard output is not a terminal, so that the person who types the
// password sees which account bw asks for.
func NewCall(stdout, stderr io.Writer, headerOnStderr bool) *Call {
	return &Call{stdout: stdout, stderr: stderr, headerOnStderr: headerOnStderr}
}

// separate starts a block of standard output.
func (c *Call) separate() {
	if c.blocks > 0 {
		fmt.Fprintln(c.stdout)
	}
	c.blocks++
}

// SkippedHeading leads the accounts that failed their checks.
const SkippedHeading = "Skipped, the checks failed:"

// Skipped writes the lines of an account that failed its checks, as a run
// that fails them writes them, under one heading for all of them.
func (c *Call) Skipped(position, total int, o *run.Outcome) {
	c.mu.Lock()
	defer c.mu.Unlock()
	first := c.blocks == 0
	c.separate()
	if first {
		fmt.Fprintln(c.stdout, SkippedHeading)
	}
	New(c.stdout, c.stderr).Final(o)
}

// Header is the line that names an account before its login (design D5).
func Header(position, total int, cfg run.Config) string {
	return fmt.Sprintf("Account %d of %d: %s, %s on %s", position, total, clean(cfg.Account), clean(cfg.Email), clean(cfg.Server))
}

// Start writes the header of the account and returns the Writer of its
// run.
func (c *Call) Start(position, total int, cfg run.Config) run.Progress {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.separate()
	header := Header(position, total, cfg)
	fmt.Fprintln(c.stdout, header)
	if c.headerOnStderr {
		fmt.Fprintln(c.stderr, header)
	}
	c.run = New(c.stdout, c.stderr)
	return c.run
}

// Finish writes the final report of the run.
func (c *Call) Finish(position, total int, o *run.Outcome) {
	c.mu.Lock()
	w := c.run
	c.run = nil
	c.mu.Unlock()
	if w != nil {
		w.Final(o)
	}
}

// BetweenRunsMessage is written for an interrupt between two runs. No
// logout is pending then (design D4).
const BetweenRunsMessage = "Interrupted."

// Interrupted writes the message of an interrupt between two runs to
// standard error.
func (c *Call) Interrupted() {
	c.mu.Lock()
	defer c.mu.Unlock()
	fmt.Fprintln(c.stderr, BetweenRunsMessage)
}

// The result words of the summary (design D6).
const (
	ResultVerified   = "verified"
	ResultUnverified = "unverified"
	ResultFailed     = "failed"
	ResultSkipped    = "skipped"
	ResultNotStarted = "not started"
)

// Summary writes the summary of a call over more than one account (design
// D6): one line per account in the order of the call, with its result and
// its generation or the reason it has none, and the exit status of the
// call. names are the account names, outcomes the result of run.RunAll. A
// call over one account has no summary.
func Summary(w io.Writer, names []string, outcomes []*run.Outcome) {
	if len(outcomes) <= 1 {
		return
	}
	type row struct{ name, word, detail string }
	rows := make([]row, len(outcomes))
	nameWidth, wordWidth := 0, 0
	for i, o := range outcomes {
		word, detail := result(o)
		var name string
		if i < len(names) {
			name = clean(names[i])
		}
		rows[i] = row{name, word, detail}
		nameWidth, wordWidth = max(nameWidth, len(name)), max(wordWidth, len(word))
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Summary:")
	for _, r := range rows {
		line := fmt.Sprintf("  %-*s  %-*s  %s", nameWidth, r.name, wordWidth, r.word, r.detail)
		fmt.Fprintln(w, strings.TrimRight(line, " "))
	}
	fmt.Fprintf(w, "Exit status: %d\n", CallExitStatus(outcomes))
}

// result is the result word of one account and its generation or the
// reason it has none. It holds only what the report of the account holds.
func result(o *run.Outcome) (word, detail string) {
	switch {
	case o == nil:
		return ResultNotStarted, ""
	case o.Skipped:
		return ResultSkipped, failedText(o)
	case o.Published != nil:
		word = ResultUnverified
		if o.Published.Verdict == publish.VerdictVerified {
			word = ResultVerified
		}
		switch {
		case o.RemoveErr != nil:
			word += ", profile not removed"
		case !o.TeardownComplete():
			word += ", logout failed"
		}
		return word, clean(o.Published.Path)
	}
	return ResultFailed, failedText(o)
}

// failedText names what ended a run without a generation, with the text
// of its Failed: line or its interrupt line. A failed check names the path
// of its input as well.
func failedText(o *run.Outcome) string {
	f := o.Failure
	if o.Interrupted && (f == nil || f.AfterInterrupt) {
		return "interrupted during " + clean(string(o.InterruptedIn))
	}
	if f == nil {
		if o.Verification != nil && o.Verification.Verdict == verify.Failed {
			return "the verdict is failed"
		}
		return "no generation"
	}
	text := clean(string(f.Phase)) + ": " + failureText(f.Err)
	var ce *run.CheckError
	if f.Phase == run.PhaseChecks && errors.As(f.Err, &ce) && ce.Path != "" {
		text += " (" + clean(ce.Path) + ")"
	}
	return text
}

// rank orders the exit statuses of the runs of a call: 1 before 4 before 3
// before 0 (design D7).
var rank = map[int]int{ExitVerified: 0, ExitUnverified: 1, ExitIncompleteTeardown: 2, ExitFailed: 3}

// CallExitStatus is the exit status of a call over one or more accounts:
// the highest ranked status of its runs (design D7). A skipped account and
// an account not started count as 1. A call over one account has the
// status of that account.
func CallExitStatus(outcomes []*run.Outcome) int {
	if len(outcomes) == 0 {
		return ExitFailed
	}
	status := ExitVerified
	for _, o := range outcomes {
		s := ExitFailed
		if o != nil {
			s = ExitStatus(o)
		}
		if rank[s] > rank[status] {
			status = s
		}
	}
	return status
}
