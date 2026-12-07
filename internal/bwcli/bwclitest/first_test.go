package bwclitest_test

import (
	"context"
	"os"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/bwcli"
	"github.com/sercxanto/bw-takeout/internal/bwcli/bwclitest"
)

// syntheticKey has the form of a session key: 88 base64 characters that
// decode to 64 bytes.
const syntheticKey = "c3ludGhldGljLXNlc3Npb24ta2V5LXN5bnRoZXRpYy1zZXNzaW9uLWtleS1zeW50aGV0aWMtc2Vzc2lvbi0wMQ=="

type terminal struct{}

func (terminal) IsTerminal() bool    { return true }
func (terminal) SaveState() error    { return nil }
func (terminal) RestoreState() error { return nil }

// fakeClient is the real client of the fake with a fake terminal, ready for
// the login.
func fakeClient(t *testing.T, s bwclitest.Scenario) *bwcli.Client {
	t.Helper()
	data, work := t.TempDir(), t.TempDir()
	s.Commands["--version"] = bwclitest.Behavior{Stdout: "2026.10.1\n"}
	if err := bwclitest.WriteScenario(data, s); err != nil {
		t.Fatal(err)
	}
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { null.Close() })
	c, err := bwcli.New(bwcli.Config{Executable: fakePath, DataDir: data, WorkDir: work,
		Terminal: terminal{}, Stdin: null})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Version(context.Background()); err != nil {
		t.Fatal(err)
	}
	return c
}

// First answers the first starts of a command, one entry per start, and the
// behavior itself answers every later one (design D7 of login-retry).
func TestFakeAnswersTheLoginPerCall(t *testing.T) {
	c := fakeClient(t, one("login", bwclitest.Behavior{Stdout: syntheticKey,
		First: []bwclitest.Behavior{{Exit: 1}}}))
	ctx := context.Background()
	if err := c.Login(ctx); bwcli.ClassOf(err) != bwcli.ClassExit {
		t.Fatalf("first login: %v", err)
	}
	for _, attempt := range []string{"second", "third"} {
		if err := c.Login(ctx); err != nil || !c.LoggedIn() {
			t.Fatalf("%s login: %v", attempt, err)
		}
	}
}

// A behavior without First answers every start alike.
func TestFakeAnswersEveryLoginAlikeWithoutFirst(t *testing.T) {
	c := fakeClient(t, one("login", bwclitest.Behavior{Exit: 1}))
	for i := 1; i <= 2; i++ {
		if err := c.Login(context.Background()); bwcli.ClassOf(err) != bwcli.ClassExit {
			t.Fatalf("login %d: %v", i, err)
		}
	}
}
