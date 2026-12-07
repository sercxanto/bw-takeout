package run

import (
	"context"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// question is written out here, so that the tests see a change of the text
// the user reads and the Vaultwarden suite waits for.
const question = "Login failed. Try again? [Y/n] "

// output collects what the question writes. asked is closed at the first
// question.
type output struct {
	mu    sync.Mutex
	text  strings.Builder
	asked chan struct{}
}

func newOutput() *output { return &output{asked: make(chan struct{})} }

func (o *output) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	before := strings.Count(o.text.String(), question)
	o.text.Write(p)
	if before == 0 && strings.Contains(o.text.String(), question) {
		close(o.asked)
	}
	return len(p), nil
}

func (o *output) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.text.String()
}

// pipeWith returns the read end of a pipe that holds input, and its write
// end, still open.
func pipeWith(t *testing.T, input string) (*os.File, *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close(); w.Close() })
	if _, err := w.WriteString(input); err != nil {
		t.Fatal(err)
	}
	return r, w
}

func TestRetryAnswers(t *testing.T) {
	// The longest line that is still read as an answer: 64 bytes.
	longest := "y" + strings.Repeat(" ", 63)
	for _, c := range []struct {
		name  string
		input string
		want  bool
		asked int
	}{
		{"empty", "\n", true, 1},
		{"y", "y\n", true, 1},
		{"yes", "yes\n", true, 1},
		{"upper case", "Y\n", true, 1},
		{"white space and Windows line ending", " \tYeS \r\n", true, 1},
		{"n", "n\n", false, 1},
		{"no", "no\n", false, 1},
		{"upper case no", " NO \n", false, 1},
		{"end of input", "", false, 1},
		{"end of input within a line", "y", false, 1},
		{"unknown, then empty", "x\n\n", true, 2},
		{"unknown, then no", "yess\nn\n", false, 2},
		{"unknown, then end of input", "x\n", false, 2},
		{"64 bytes", longest + "\n", true, 1},
		{"65 bytes", longest + " \nn\n", false, 2},
		{"rest of a long line is dropped", strings.Repeat("a", 65) + "y\nn\n", false, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, w := pipeWith(t, c.input)
			w.Close()
			out := newOutput()
			if got := askRetry(context.Background(), r, out); got != c.want {
				t.Errorf("answer %v, want %v", got, c.want)
			}
			text := out.String()
			if n := strings.Count(text, question); n != c.asked {
				t.Errorf("asked %d times, want %d: %q", n, c.asked, text)
			}
			// The question starts on a line of its own.
			if !strings.HasPrefix(text, "\n"+question) {
				t.Errorf("output %q", text)
			}
		})
	}
}

// The report on standard output must not continue the line of the question.
func TestRetryQuestionEndsItsLineAtTheEndOfInput(t *testing.T) {
	r, w := pipeWith(t, "")
	w.Close()
	out := newOutput()
	askRetry(context.Background(), r, out)
	if got := out.String(); got != "\n"+question+"\n" {
		t.Errorf("output %q", got)
	}
}

// What is typed after the line belongs to the next bw login.
func TestRetryReadsOnlyItsLine(t *testing.T) {
	r, w := pipeWith(t, "x\ny\nsynthetic-next-input\n")
	if !askRetry(context.Background(), r, newOutput()) {
		t.Fatal("answer no")
	}
	w.Close()
	rest, err := io.ReadAll(r)
	if err != nil || string(rest) != "synthetic-next-input\n" {
		t.Errorf("left in the pipe: %q (%v)", rest, err)
	}
}

func TestRetryEndsWithTheContext(t *testing.T) {
	r, _ := pipeWith(t, "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := newOutput()
	got := make(chan bool, 1)
	go func() { got <- askRetry(ctx, r, out) }()
	<-out.asked
	cancel()
	select {
	case yes := <-got:
		if yes {
			t.Error("answer yes")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the question did not end with its context")
	}
}

func TestRetryIsNotAskedAfterTheContextEnded(t *testing.T) {
	r, _ := pipeWith(t, "y\n")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	out := newOutput()
	if askRetry(ctx, r, out) || out.String() != "" {
		t.Errorf("asked: %q", out.String())
	}
}
