package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"filippo.io/age"
)

// The key strings are built from pieces, so that the key-material search of
// this repository does not find this file.
var keyLine = "-----BEGIN " + "PRIVATE KEY-----"

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func gitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	return dir
}

func runTool(dir string, args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, dir, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestFmtCleanTree(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "x.go", "package x\n\nfunc F() {}\n")
	code, out, _ := runTool(dir, "fmt")
	if code != 0 || out != "" {
		t.Errorf("got exit %d with output %q, want 0 and none", code, out)
	}
}

func TestFmtListsUnformattedFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "x.go", "package x;func  F(){}\n")
	code, out, _ := runTool(dir, "fmt")
	if code != 1 || !strings.Contains(out, "x.go") {
		t.Errorf("got exit %d with output %q, want 1 naming x.go", code, out)
	}
}

func TestKeysFindsKeyMaterial(t *testing.T) {
	dir := gitRepo(t)
	writeFile(t, dir, "notes.txt", keyLine+"\n")
	code, out, _ := runTool(dir, "keys")
	if code != 1 || !strings.Contains(out, "notes.txt") || !strings.Contains(out, "Key material found in the repository.") {
		t.Errorf("got exit %d with output %q, want 1 naming notes.txt and the message", code, out)
	}
}

// A P-384 or P-521 key in PKCS#8, base64url-encoded as bw stores a passkey
// key, is found in an untracked file (design D5 of the change
// bw-version-2026-11-2; P-521 from its review of 19 December 2026). The keys
// are generated here, so this file holds no key material.
func TestKeysFindsP384Key(t *testing.T) { wantKeyFound(t, elliptic.P384()) }

func TestKeysFindsP521Key(t *testing.T) { wantKeyFound(t, elliptic.P521()) }

func wantKeyFound(t *testing.T, curve elliptic.Curve) {
	t.Helper()
	k, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	dir := gitRepo(t)
	writeFile(t, dir, "passkey.json", `{"keyValue": "`+base64.RawURLEncoding.EncodeToString(der)+`"}`+"\n")
	code, out, _ := runTool(dir, "keys")
	if code != 1 || !strings.Contains(out, "passkey.json") {
		t.Errorf("%s key: got exit %d with output %q, want 1 naming passkey.json", curve.Params().Name, code, out)
	}
}

// A native and a hybrid age identity, as age-keygen and age-keygen -pq
// write them, are found in an untracked file (design D8 of the change
// hybrid-age-recipients). The identities are generated here.
func TestKeysFindsAgeIdentities(t *testing.T) {
	native, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	hybrid, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatal(err)
	}
	for name, identity := range map[string]string{"native": native.String(), "hybrid": hybrid.String()} {
		t.Run(name, func(t *testing.T) {
			dir := gitRepo(t)
			writeFile(t, dir, "identity.txt", "# created: 2026-12-19\n# public key: ...\n"+identity+"\n")
			code, out, _ := runTool(dir, "keys")
			if code != 1 || !strings.Contains(out, "identity.txt") {
				t.Errorf("got exit %d with output %q, want 1 naming identity.txt", code, out)
			}
		})
	}
}

func TestKeysCleanTree(t *testing.T) {
	dir := gitRepo(t)
	writeFile(t, dir, "notes.txt", "nothing secret here\n")
	code, out, _ := runTool(dir, "keys")
	if code != 0 || out != "" {
		t.Errorf("got exit %d with output %q, want 0 and none", code, out)
	}
}

// The test strategy page names the patterns on purpose. No other file is
// excluded, the workflow files included: checks.yml no longer holds them.
func TestKeysSkipsOnlyTheTestStrategy(t *testing.T) {
	dir := gitRepo(t)
	writeFile(t, dir, "docs/development/testing.md", keyLine+"\n")
	code, out, _ := runTool(dir, "keys")
	if code != 0 || out != "" {
		t.Errorf("testing.md: got exit %d with output %q, want 0 and none", code, out)
	}
	writeFile(t, dir, ".github/workflows/checks.yml", keyLine+"\n")
	code, out, _ = runTool(dir, "keys")
	if code != 1 || !strings.Contains(out, "checks.yml") {
		t.Errorf("checks.yml: got exit %d with output %q, want 1 naming the file", code, out)
	}
}

func TestKeysOutsideGitRepository(t *testing.T) {
	code, _, errOut := runTool(t.TempDir(), "keys")
	if code != 2 || errOut == "" {
		t.Errorf("got exit %d with stderr %q, want 2 and a message", code, errOut)
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"other"}, {"fmt", "extra"}} {
		code, _, errOut := runTool(t.TempDir(), args...)
		if code != 2 || !strings.Contains(errOut, "usage") {
			t.Errorf("args %v: got exit %d with stderr %q, want 2 and usage", args, code, errOut)
		}
	}
}

// gofmt lists a Go file with CRLF line endings. A Windows checkout with
// core.autocrlf=true would make every Go file fail the formatting check, so
// the repository fixes the line endings of Go files.
func TestGitattributesKeepsGoFilesLF(t *testing.T) {
	raw, err := os.ReadFile("../../../.gitattributes")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n*.go text eol=lf\n") &&
		!strings.HasPrefix(string(raw), "*.go text eol=lf\n") {
		t.Errorf(".gitattributes lacks the line %q", "*.go text eol=lf")
	}
}
