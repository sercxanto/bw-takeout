package offline

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"filippo.io/age"

	"github.com/sercxanto/bw-takeout/internal/archive"
	"github.com/sercxanto/bw-takeout/internal/archive/archivetest"
	"github.com/sercxanto/bw-takeout/internal/capture/capturetest"
	"github.com/sercxanto/bw-takeout/internal/publish"
	"github.com/sercxanto/bw-takeout/internal/verify"
)

// The tests of the command line run the built binary in cmd/bw-takeout.
// The tests here call the moved functions directly.

func writeIdentity(t *testing.T, id *age.X25519Identity) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "identity.txt")
	if err := os.WriteFile(path, []byte("# synthetic test identity\n"+id.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func fixtureFor(t *testing.T, verdict verify.Verdict) (*capturetest.Fixture, []byte) {
	t.Helper()
	var f *capturetest.Fixture
	switch verdict {
	case verify.Verified:
		f = capturetest.Intact(t)
	case verify.Unverified:
		f = capturetest.VariantByName(t, capturetest.BlobLoginItem).Build(t)
	}
	v, got := archivetest.Verification(t, f)
	if got != verdict {
		t.Fatalf("precondition: verdict %s, want %s", got, verdict)
	}
	return f, v
}

func TestPartialGenerationByAnotherPath(t *testing.T) {
	target := t.TempDir()
	id := archivetest.NewKey(t)
	g, err := (&publish.Publisher{}).Begin(target)
	if err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove a directory that holds an open file.
	t.Cleanup(func() {
		if err := g.Abort(); err != nil {
			t.Error(err)
		}
	})
	f, v := fixtureFor(t, verify.Verified)
	archivetest.WriteTo(t, g.Writer(), f, v, id.Recipient().String())
	partial := filepath.Join(target, g.PartialName())
	link := filepath.Join(t.TempDir(), "latest")
	if err := os.Symlink(partial, link); err != nil {
		t.Skipf("symbolic links are not available: %v", err)
	}
	identity := writeIdentity(t, id)
	for _, c := range []struct{ name, cwd, dir string }{
		{"current directory", partial, "."},
		{"symbolic link", "", link},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.cwd != "" {
				t.Chdir(c.cwd)
			}
			var stdout, stderr bytes.Buffer
			code := verifyGeneration(identity, c.dir, &stdout, &stderr)
			if code != ExitFailed || !strings.Contains(stderr.String(), "incomplete") {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestStoredResultMatchesPackageVerify(t *testing.T) {
	_, v := fixtureFor(t, verify.Unverified)
	var full verify.Result
	var part storedResult
	if err := json.Unmarshal(v, &full); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(v, &part); err != nil {
		t.Fatal(err)
	}
	if part.Verdict != string(full.Verdict) || len(part.Findings) != len(full.Findings) || len(part.Warnings) != len(full.Warnings) {
		t.Fatalf("stored result %+v, full %+v", part, full)
	}
	if publish.VerdictVerified != string(verify.Verified) || publish.VerdictUnverified != string(verify.Unverified) {
		t.Fatal("verdict constants differ")
	}
}

// writeWithTool publishes a generation of the intact fixture whose
// manifest names the given tool version, and returns its directory and the
// identity file.
func writeWithTool(t *testing.T, toolVersion string) (string, string) {
	t.Helper()
	f, v := fixtureFor(t, verify.Verified)
	id := archivetest.NewKey(t)
	pub, err := (&publish.Publisher{}).Publish(t.TempDir(), func(w io.Writer, _ time.Time) ([]byte, error) {
		aw, err := archive.NewWriter(w, []string{id.Recipient().String()}, archivetest.Created, archivetest.Documents(t, f))
		if err != nil {
			return nil, err
		}
		for _, a := range archivetest.Attachments(f) {
			if err := aw.AddAttachment(a); err != nil {
				return nil, err
			}
		}
		meta := archivetest.Meta(v)
		meta.Tool.Version = toolVersion
		meta.OrganizationNames = archivetest.OrganizationNames(f)
		return aw.Finish(meta)
	})
	if err != nil {
		t.Fatal(err)
	}
	return pub.Path, writeIdentity(t, id)
}

const noteLine = "Note:        " + PreReleaseNote + "\n"

// Scenarios of "The offline check names the version that wrote a
// generation" of the spec tool-version. The exit status is the one of the
// stored verdict whatever the version.
func TestVerifyNamesTheTool(t *testing.T) {
	for _, c := range []struct {
		name, version, want string
	}{
		{"pre-release", "v0.1.0-rc.1", "Tool:        bw-takeout v0.1.0-rc.1\n" + noteLine + "Server:"},
		{"release", "v0.1.0", "Tool:        bw-takeout v0.1.0\nServer:"},
		{"development", "(devel)", "Tool:        bw-takeout (devel)\n" + noteLine + "Server:"},
		{"control characters", "v0.1.0\n\x1b[2J", "Tool:        bw-takeout v0.1.0??[2J\n" + noteLine + "Server:"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, identity := writeWithTool(t, c.version)
			var stdout, stderr bytes.Buffer
			code := verifyGeneration(identity, dir, &stdout, &stderr)
			if code != ExitVerified || stderr.Len() != 0 {
				t.Fatalf("exit %d, stderr %q", code, stderr.String())
			}
			out := stdout.String()
			if !strings.Contains(out, "\nCreated:     2026-11-14T17:00:00Z\n"+c.want) {
				t.Errorf("output lacks %q\n%s", c.want, out)
			}
			if strings.ContainsRune(out, '\x1b') {
				t.Errorf("output holds an escape character\n%q", out)
			}
		})
	}
}

// Scenarios "Archive written to a hybrid recipient" and "Line that is no
// identity" of offline-verification (change hybrid-age-recipients).
func TestHybridIdentityFile(t *testing.T) {
	f, v := fixtureFor(t, verify.Verified)
	id := archivetest.NewHybridKey(t)
	pub, err := (&publish.Publisher{}).Publish(t.TempDir(), func(w io.Writer, _ time.Time) ([]byte, error) {
		return archivetest.WriteTo(t, w, f, v, id.Recipient().String()), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	write := func(content string) string {
		path := filepath.Join(t.TempDir(), "identity.txt")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	t.Run("hybrid identity", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if code := verifyGeneration(write(id.String()+"\n"), pub.Path, &stdout, &stderr); code != ExitVerified {
			t.Fatalf("exit %d\n%s%s", code, stdout.String(), stderr.String())
		}
	})
	t.Run("second line is no identity", func(t *testing.T) {
		line2 := capturetest.Marker + "-" + id.String()[20:60]
		var stdout, stderr bytes.Buffer
		code := verifyGeneration(write(id.String()+"\n"+line2+"\n"), pub.Path, &stdout, &stderr)
		if code != ExitFailed || stdout.Len() != 0 || !strings.Contains(stderr.String(), "line 2") {
			t.Fatalf("exit %d\n%s%s", code, stdout.String(), stderr.String())
		}
		if strings.Contains(stderr.String(), capturetest.Marker) || strings.Contains(stderr.String(), id.String()[20:36]) {
			t.Errorf("content in error: %s", stderr.String())
		}
	})
}

// Scenario "Additional key in the embedded result" of backup-archive
// (change freeze-format-version-1): a later version may add a key to the
// verification result, and the offline check still reports the stored
// verdict.
func TestAdditionalKeyInTheEmbeddedResult(t *testing.T) {
	f, v := fixtureFor(t, verify.Unverified)
	if v[0] != '{' {
		t.Fatal("precondition: the result is not a JSON object")
	}
	extended := append([]byte(`{"later_result_key": {"added": "by a later version"}, `), v[1:]...)
	if !json.Valid(extended) {
		t.Fatalf("precondition: the extended result is not JSON: %s", extended)
	}
	id := archivetest.NewKey(t)
	pub, err := (&publish.Publisher{}).Publish(t.TempDir(), func(w io.Writer, _ time.Time) ([]byte, error) {
		return archivetest.WriteTo(t, w, f, extended, id.Recipient().String()), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := verifyGeneration(writeIdentity(t, id), pub.Path, &stdout, &stderr)
	if code != ExitUnverified || stderr.Len() != 0 {
		t.Fatalf("exit %d\n%s%s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "\nVerdict:     unverified\n") {
		t.Errorf("output does not report the stored verdict\n%s", stdout.String())
	}
}

// A generation of v0.1.0-rc.1 may hold a warning that later versions no
// longer write. The offline check counts the
// stored warnings without reading their codes, so such a generation
// verifies with its stored verdict and the count of its warning.
func TestStoredWarningThatIsNoLongerWritten(t *testing.T) {
	f, v := fixtureFor(t, verify.Verified)
	var stored map[string]any
	if err := json.Unmarshal(v, &stored); err != nil {
		t.Fatal(err)
	}
	if w, _ := stored["warnings"].([]any); len(w) != 0 {
		t.Fatalf("precondition: the intact fixture has warnings %v", w)
	}
	stored["warnings"] = []any{map[string]any{
		"severity": "warning", "reason": "export_item_type_unknown",
		"document": "plaintext_export", "item_type": 9, "count": 2,
	}}
	old, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	id := archivetest.NewKey(t)
	pub, err := (&publish.Publisher{}).Publish(t.TempDir(), func(w io.Writer, _ time.Time) ([]byte, error) {
		return archivetest.WriteTo(t, w, f, old, id.Recipient().String()), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := verifyGeneration(writeIdentity(t, id), pub.Path, &stdout, &stderr)
	if code != ExitVerified || stderr.Len() != 0 {
		t.Fatalf("exit %d, want %d\n%s%s", code, ExitVerified, stdout.String(), stderr.String())
	}
	for _, want := range []string{"\nVerdict:     verified\n", "\nWarnings:    1\n"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("output lacks %q\n%s", want, stdout.String())
		}
	}
}

// Scenarios "Reference generation of format version 1" and "Generation of
// a release candidate" of offline-verification (change
// freeze-format-version-1): the reference generation that v0.1.0-rc.1 wrote,
// encrypted at test time to a new key, verifies with the output and exit
// status of its stored verdict and the note about a pre-release.
func TestReferenceGenerationVerifies(t *testing.T) {
	plain, err := os.ReadFile(filepath.Join("..", "archive", "testdata", "format-v1", "generation.tar"))
	if err != nil {
		t.Fatal(err)
	}
	id := archivetest.NewKey(t)
	dir := filepath.Join(t.TempDir(), "bw-takeout-20261114T170000Z-1a2b3c4d")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	enc, err := age.Encrypt(&b, id.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := enc.Write(plain); err != nil {
		t.Fatal(err)
	}
	if err := enc.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, publish.ArchiveName), b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := verifyGeneration(writeIdentity(t, id), dir, &stdout, &stderr)
	if code != ExitVerified || stderr.Len() != 0 {
		t.Fatalf("exit %d, want %d\n%s%s", code, ExitVerified, stdout.String(), stderr.String())
	}
	want := "Generation:  bw-takeout-20261114T170000Z-1a2b3c4d\n" +
		"Created:     2026-11-14T17:00:00Z\n" +
		"Tool:        bw-takeout v0.1.0-rc.1\n" +
		noteLine +
		"Server:      https://vault.example.test\n" +
		"Account:     backup-user@example.test (a0000000-0000-4000-8000-000000000001)\n" +
		"Items:       4\n" +
		"Attachments: 4\n" +
		"Organization: 0c000000-0000-4000-8000-000000000001, 2 items\n" +
		"Archive:     intact, 11 entries match the manifest\n" +
		"Verdict:     verified\n" +
		"Findings:    0\n" +
		"Warnings:    0\n"
	if stdout.String() != want {
		t.Errorf("output:\n%s\nwant:\n%s", stdout.String(), want)
	}
}
