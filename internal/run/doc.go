// Package run makes one interactive backup of one account: it checks the
// inputs, opens the kept profile of the server, logs in at the terminal, collects and verifies
// a capture, publishes a generation by its verdict and tears down on every
// path. It returns an Outcome, from which package report renders the final
// report and the exit status. See the design of the change
// interactive-backup-run, decisions D3 to D7
// (openspec/changes/archive/2026-11-18-interactive-backup-run/design.md),
// and the specification backup-run.
//
// RunAll backs up several accounts in one call, one after the other: it
// checks every account first with Check, skips one that fails, and then
// runs the others with Run. It reads the signals of the whole call and
// forwards them to the active run; an interrupt starts no later run (design
// D3 and D4 of the change multiple-accounts).
//
// # Order
//
//  1. The checks before the first bw process (D3): crash dumps are limited
//     (design D2 of the change memory-hardening), the target is an existing
//     directory, the recipients file yields at least one recipient, all
//     of one kind (change hybrid-age-recipients), bw resolves to a
//     regular file, a given CA file is a regular file, and
//     the partial generations of the target are listed.
//  2. The lock and the profile of the server, the leftovers, and the
//     version (D4, and D4 and D5 of the change reuse-cli-profile). A lock
//     held by another run ends the run before any bw process. A kept
//     profile is used only when the version query succeeds with it and
//     its status reports unauthenticated for the server of the run; any
//     other kept profile is replaced once by a new one, without a logout.
//     An interrupt ends the run instead of a replacement.
//  3. Server and login. After a login that bw refused with an exit code,
//     the user is asked whether to try again, up to three attempts in all,
//     with a logout before each further one (design D1 to D4 of the change
//     login-retry).
//  4. The snapshot, while the target is still untouched.
//  5. Inside the publishing step: the archive writer, the attachments, the
//     capture, the wipe of the four documents, the verification and the
//     manifest.
//  6. Teardown (D5): a logout after every login attempt, bounded by
//     Deps.LogoutLimit. bw is logged out when the logout succeeded, or when
//     a status query without the session key afterwards reports
//     unauthenticated. The profile is then kept for the next run, and
//     removed otherwise (D7 of the change reuse-cli-profile, D1 of the
//     change simple-logout-and-retry). Then the lock is released.
//
// # Interrupts
//
// The signals on Deps.Signals are read by one goroutine (D6). Under
// RunAll, Deps.Signals of a run is a channel of its own, to which RunAll
// forwards the signals of the call while the run is active. The first
// one sets the interrupted flag and cancels the run context, which teardown
// does not use. The second cancels the logout, as its limit does; a second
// signal before the logout starts lets the logout end without starting bw.
// Later signals change nothing. Publishing takes no context, so a commit
// that has begun finishes.
//
// # Output
//
// The one thing the package writes itself is the question after a refused
// login, on Deps.Stderr, where the login process of bw prompts. The lines
// that appear while the run goes on go to Deps.Progress.
//
// # Evidence level
//
// The tests run the real bwcli.Client against the fake bw of package
// bwclitest. Their evidence level is mock.
package run
