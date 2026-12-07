package run

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"
)

// The question after a refused login (design D3 of the change login-retry).
const (
	retryQuestion = "Login failed. Try again? [Y/n] "
	// answerLimit is the longest line read as an answer.
	answerLimit = 64
	// endOfInputGrace is how long the question waits for an interrupt
	// after its input ended.
	endOfInputGrace = 200 * time.Millisecond
)

type answer int

const (
	answerNo answer = iota
	answerYes
	answerUnknown
)

// askRetry asks on stderr whether to try the login again, until the line
// read from stdin says yes or no, and reports a yes. The end of input means
// no. The end of ctx ends the wait at once and also counts as no. The
// answer is neither printed nor kept.
//
// The read runs in its own goroutine, because a read of the terminal does
// not end with a context. After an interrupt the goroutine may stay blocked
// until the process ends. Nothing reads standard input after that: every
// command of teardown has an empty one.
func askRetry(ctx context.Context, stdin io.Reader, stderr io.Writer) bool {
	if ctx.Err() != nil {
		return false
	}
	// The prompts and errors of bw may have left the cursor in a line.
	fmt.Fprintln(stderr)
	type read struct {
		answer answer
		atEnd  bool
	}
	for ctx.Err() == nil {
		fmt.Fprint(stderr, retryQuestion)
		got := make(chan read, 1)
		go func() {
			a, atEnd := readAnswer(stdin)
			got <- read{a, atEnd}
		}()
		select {
		case <-ctx.Done():
			return false
		case r := <-got:
			if r.atEnd {
				// The input can end before the signal that goes with it
				// is recorded: a closed terminal gives both, and the
				// console of Windows ends the read at Ctrl-C. Taken as a
				// plain no, that signal would arrive in teardown and skip
				// the logout (review of 7 December 2026).
				select {
				case <-ctx.Done():
					return false
				case <-time.After(endOfInputGrace):
				}
				// No line ending was typed, so the question ends its
				// line itself.
				fmt.Fprintln(stderr)
			}
			if r.answer != answerUnknown {
				// An interrupt counts before a line that arrived with it.
				return r.answer == answerYes && ctx.Err() == nil
			}
		}
	}
	return false
}

// readAnswer reads one line, byte by byte, so that nothing typed after it
// is taken from the next bw login. A line longer than answerLimit is an
// unknown answer, and its rest is dropped. atEnd reports that the input
// ended, or could not be read, before a line ending.
func readAnswer(stdin io.Reader) (a answer, atEnd bool) {
	var line []byte
	long := false
	next := make([]byte, 1)
	for {
		n, err := stdin.Read(next)
		if n == 1 {
			switch {
			case next[0] == '\n':
				if long {
					return answerUnknown, false
				}
				return parseAnswer(string(line)), false
			case len(line) < answerLimit:
				line = append(line, next[0])
			default:
				long = true
			}
		}
		if err != nil {
			return answerNo, true
		}
	}
}

func parseAnswer(line string) answer {
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "", "y", "yes":
		return answerYes
	case "n", "no":
		return answerNo
	}
	return answerUnknown
}
