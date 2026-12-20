package run

import (
	"context"
	"time"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/collect"
)

// SetSnapshotHook lets the tests of package run_test see the snapshot of a
// run, to check that its documents were wiped. The returned function
// restores the default.
func SetSnapshotHook(f func(*collect.Snapshot)) (restore func()) {
	snapshotTaken = f
	return func() { snapshotTaken = func(*collect.Snapshot) {} }
}

// The causes of a logout that its context ended.
var (
	ErrLogoutLimit     = errLogoutLimit
	ErrSecondInterrupt = errSecondInterrupt
)

// LogOut runs the logout of a run with client under ctx.
func LogOut(ctx context.Context, client *bwcli.Client) Logout { return logOut(ctx, client) }

// LogoutLimitOf returns the logout limit a run uses with d.
func LogoutLimitOf(d Deps) time.Duration { return d.withDefaults().LogoutLimit }

// SetSystem lets the tests run the checks as on another operating system.
// The returned function restores the default.
func SetSystem(goos string) (restore func()) {
	before := system
	system = goos
	return func() { system = before }
}
