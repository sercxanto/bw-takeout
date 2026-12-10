package run

import (
	"errors"
	"os"
	"sync"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
)

// Check runs the checks of a run before its first bw process (design D3 of
// the change interactive-backup-run, and step 1 of design D3 of the change
// multiple-accounts): it limits crash dumps and checks the target, the
// recipients file, bw, the CA file and the characters the Windows shell
// would read, and lists the partial generations of the target. It starts
// no process and touches no profile. The outcome holds a failure in the
// checks phase when a check failed, and no failure otherwise.
func Check(cfg Config, d Deps) *Outcome {
	r := &runner{cfg: cfg, d: d.withDefaults(), o: &Outcome{}}
	if err := r.check(); err != nil {
		r.o.Failure = &Failure{Phase: PhaseChecks, Err: err}
	}
	return r.o
}

// Calls receives the output of a call over several accounts (design D3 to
// D6 of the change multiple-accounts). Interrupted is called from the
// goroutine that reads the signals, so an implementation must be safe for
// concurrent use. The other methods are called by RunAll, in order.
type Calls interface {
	// Skipped is called before the first run, once for each account that
	// failed its checks, in the order of the call. position counts from 1.
	Skipped(position, total int, o *Outcome)
	// Start is called before the run of each account that passed its
	// checks. It returns the Progress of that run.
	Start(position, total int, cfg Config) Progress
	// Finish is called with the outcome of each run once it has torn down.
	Finish(position, total int, o *Outcome)
	// Interrupted is called for the first interrupt of the call that
	// arrives while no run is active. No logout is pending then.
	Interrupted()
}

// RunAll backs up the accounts of one call one after the other (design D3
// of the change multiple-accounts). It first checks every account; one that
// fails is skipped and reported through out before the first run. Then it
// runs each other account with Run, which checks again before its first bw
// process. An interrupt ends the run of the current account as in Run and
// starts no later one; so does an interrupt between two runs and a login
// that bw ended by a signal (design D4).
//
// The signals of d.Signals are read by RunAll for the whole call. Each run
// gets a channel of its own, to which they are forwarded while it is
// active. d.Progress is not used: out gives the Progress of each run.
//
// The result holds one outcome per account, in the order of cfgs: that of
// its run, that of its failed checks with Skipped set, or nil for an
// account that was not started.
func RunAll(cfgs []Config, d Deps, out Calls) []*Outcome {
	total := len(cfgs)
	outcomes := make([]*Outcome, total)
	b := newSwitchboard(d.Signals, out)
	defer b.stop()

	passed := make([]bool, total)
	for i, cfg := range cfgs {
		o := Check(cfg, d)
		if o.Failure == nil {
			passed[i] = true
			continue
		}
		o.Skipped = true
		outcomes[i] = o
	}
	for i, o := range outcomes {
		if o != nil {
			out.Skipped(i+1, total, o)
		}
	}
	for i, cfg := range cfgs {
		if !passed[i] {
			continue
		}
		signals := b.begin()
		if signals == nil {
			break
		}
		rd := d
		rd.Signals = signals
		rd.Progress = out.Start(i+1, total, cfg)
		o := Run(cfg, rd)
		outcomes[i] = o
		out.Finish(i+1, total, o)
		// After the report of the run, so that a message of the call
		// follows it. A signal during Finish waits in the channel of the
		// run, and end counts it as one between two runs.
		b.end(signals, o.Interrupted, endedAtAPrompt(o))
	}
	return outcomes
}

// endedAtAPrompt reports whether bw ended the login of the run by a
// signal, without an exit code, or with exit code 0 and no session key.
// Ctrl-C at a prompt of bw gives the first end with bw 2026.11.1 and the
// second with bw 2026.10.1 (review of 10 December 2026, S1, maintainer
// decision of the same day):
// bw reads the terminal in raw mode, so the terminal sends no interrupt
// signal; bw reads the key and ends itself by the signal. The login stays
// in the process group of bw-takeout, which holds the interrupt signals
// while it runs (bwcli.Client.Login). The call then ends as
// after an interrupt, so that the next account does not prompt where the
// user wanted to stop (review of 9 December 2026, C1 and S1, maintainer
// decision of 10 December 2026).
func endedAtAPrompt(o *Outcome) bool {
	f := o.Failure
	if o.Interrupted || f == nil || f.Phase != PhaseLogin {
		return false
	}
	var e *bwcli.Error
	if !errors.As(f.Err, &e) {
		return false
	}
	return e.Class == bwcli.ClassExit && e.ExitCode == bwcli.NoExitCode ||
		e.Class == bwcli.ClassOutput && e.ExitCode == 0
}

// switchboard is the goroutine that reads the signals of a call (design D4
// of the change multiple-accounts). It alone holds the state of the call:
// the channel of the active run, if any, and whether the call was
// interrupted. Starting and ending a run are requests to it, so that a
// signal it has already read is handled before the answer, and a signal
// that waits in the channel when a run would start is taken first.
type switchboard struct {
	signals  <-chan os.Signal
	out      Calls
	requests chan switchRequest
	done     chan struct{}
	wg       sync.WaitGroup

	// Owned by the goroutine.
	active      chan os.Signal
	interrupted bool
}

type switchRequest struct {
	// begin asks for the channel of a new run; otherwise the run of ended
	// has ended. interrupted reports that the run handled an interrupt
	// itself, and stop that it ended in a way that ends the call as an
	// interrupt between two runs does.
	begin             bool
	ended             chan os.Signal
	interrupted, stop bool
	reply             chan chan os.Signal
}

// runSignals is the buffer of the channel of a run. A run handles two
// signals; any further one changes nothing.
const runSignals = 4

func newSwitchboard(signals <-chan os.Signal, out Calls) *switchboard {
	b := &switchboard{signals: signals, out: out, requests: make(chan switchRequest), done: make(chan struct{})}
	b.wg.Add(1)
	go b.loop()
	return b
}

func (b *switchboard) loop() {
	defer b.wg.Done()
	signals := b.signals
	for {
		select {
		case <-b.done:
			return
		case s, ok := <-signals:
			if !ok {
				signals = nil
				continue
			}
			b.deliver(s)
		case req := <-b.requests:
			req.reply <- b.handle(req, &signals)
		}
	}
}

// handle answers a request: the channel of the new run, or nil when the
// call was interrupted or the request ended a run.
func (b *switchboard) handle(req switchRequest, signals *<-chan os.Signal) chan os.Signal {
	if !req.begin {
		b.active = nil
		if req.interrupted {
			// The run reported the interrupt itself.
			b.interrupted = true
		}
		// A signal forwarded while the run stopped reading arrived after
		// its end.
		for len(req.ended) > 0 {
			<-req.ended
			b.between()
		}
		if req.stop {
			b.between()
		}
		return nil
	}
	// A signal that waits now arrived before the run starts.
	for waiting := true; waiting; {
		select {
		case s, ok := <-*signals:
			if !ok {
				*signals = nil
				waiting = false
				continue
			}
			b.deliver(s)
		default:
			waiting = false
		}
	}
	if b.interrupted {
		return nil
	}
	b.active = make(chan os.Signal, runSignals)
	return b.active
}

// deliver forwards a signal to the active run, or records an interrupt
// between two runs.
func (b *switchboard) deliver(s os.Signal) {
	if b.active == nil {
		b.between()
		return
	}
	select {
	case b.active <- s:
	default:
	}
}

func (b *switchboard) between() {
	if !b.interrupted {
		b.interrupted = true
		b.out.Interrupted()
	}
}

// begin returns the signal channel of the next run, or nil when the call
// was interrupted and starts no further run.
func (b *switchboard) begin() chan os.Signal {
	reply := make(chan chan os.Signal)
	b.requests <- switchRequest{begin: true, reply: reply}
	return <-reply
}

// end reports that the run of the channel has torn down, whether it was
// interrupted, and whether it ended in a way that ends the call.
func (b *switchboard) end(ended chan os.Signal, interrupted, stop bool) {
	reply := make(chan chan os.Signal)
	b.requests <- switchRequest{ended: ended, interrupted: interrupted, stop: stop, reply: reply}
	<-reply
}

func (b *switchboard) stop() {
	close(b.done)
	b.wg.Wait()
}
