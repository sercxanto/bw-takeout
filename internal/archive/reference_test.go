package archive_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"filippo.io/age"

	"github.com/sercxanto/bw-takeout/internal/archive"
	"github.com/sercxanto/bw-takeout/internal/archive/archivetest"
)

// Tests of the reference generation of format version 1, which the code of
// v0.1.0-rc.1 wrote (change freeze-format-version-1, design D4). See
// testdata/format-v1/README.md. The expected values are literal and come
// from the manifest of the file; they are never derived from the code.

const referencePath = "testdata/format-v1/generation.tar"

// referenceEntry is an entry of the reference with the size and SHA-256
// that its manifest states.
type referenceEntry struct {
	path   string
	size   int64
	sha256 string
}

// referenceEntries are the entries of the reference before the manifest, in
// order.
var referenceEntries = []referenceEntry{
	{"RECOVERY.txt", 4215, "34b0e9b6c98f12524c837a0a16b4b617565f4e33ea17152d3c918864b0ba7cd4"},
	{"documents/export.json", 5549, "d7832d90bae214e2f1e049eed3f59e39beced9f9d6070d26f5e3ee33eec00666"},
	{"documents/export.encrypted.json", 12802, "080ae7afcf02da727e8e4fcc8a932b7439f7aaf14baac399b22795c9b52e73ed"},
	{"documents/items.json", 5601, "88ba7e2eacef24b86dac7296b02a410ab182b116f1aaf225852cca2c96220934"},
	{"documents/items.archived.json", 1082, "f8d04b63a58b63d8fd811b10170823dcc626a2787b01555114d1211dd14ec979"},
	{"documents/organizations/0c000000-0000-4000-8000-000000000001/export.json", 2817, "01b829d43ff598d97e087730ef8e39757a8fb88275e5c62ec6e04323f82a11bf"},
	{"documents/organizations/0c000000-0000-4000-8000-000000000001/export.encrypted.json", 6164, "ae78ebbb0c7e5155118b4ab67a174dbf7ddba6b96be047ca42c537d6606987c4"},
	{"attachments/11111111-1111-4111-8111-111111111111/att00000000000000000000000000001", 31, "489ffd0efaed1eb9c9bf7279a80eeb3e415d3e28622a204df7df0e0e8f6dd0cd"},
	{"attachments/11111111-1111-4111-8111-111111111111/att00000000000000000000000000002", 39, "6f91c7a15659195b15cbc586111d86a3fd2e196e30762be5716222fc2675cd9e"},
	{"attachments/66666666-6666-4666-8666-666666666666/att00000000000000000000000000003", 48, "88fa46eafcde034b2c004808e6c9d3d0c02d83cfd092f6933522117348a517a7"},
	{"attachments/77777777-7777-4777-8777-777777777771/att00000000000000000000000000007", 53, "994d0dc0adafebb9f0b41f279175af8dfbf43b1565ebbc2f01697d9656197a85"},
}

// encryptReference encrypts the plaintext tar stream at path to a new key
// and returns the identity and the archive.
func encryptReference(t *testing.T, path string) (*age.X25519Identity, []byte) {
	t.Helper()
	plain, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	id := archivetest.NewKey(t)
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
	return id, b.Bytes()
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// Scenario "Reference generation read by the library" of
// offline-verification.
func TestReferenceGenerationOfFormatVersion1(t *testing.T) {
	checkReference(t, referencePath)
}

func checkReference(t *testing.T, path string) {
	t.Helper()
	id, data := encryptReference(t, path)
	// The tar attributes of the candidate's entries are those of format
	// version 1 (requirement "The entry attributes of version 1").
	checkEntryAttributes(t, decryptEntries(t, data, id))
	m, got, err := readAll(t, data, id)
	if err != nil {
		t.Fatalf("the reference generation of format version 1 is refused: %v", err)
	}
	if len(got) != len(referenceEntries) || len(m.Entries) != len(referenceEntries) {
		t.Errorf("read %d entries and the manifest lists %d, want %d", len(got), len(m.Entries), len(referenceEntries))
	}
	for i, want := range referenceEntries {
		content, ok := got[want.path]
		if !ok {
			t.Errorf("entry %s was not read", want.path)
			continue
		}
		if int64(len(content)) != want.size || sha256Hex(content) != want.sha256 {
			t.Errorf("entry %s: %d bytes with SHA-256 %s, want %d bytes with %s", want.path, len(content), sha256Hex(content), want.size, want.sha256)
		}
		if i < len(m.Entries) {
			if e := m.Entries[i]; e.Path != want.path || e.Size != want.size || e.SHA256 != want.sha256 {
				t.Errorf("manifest entry %d is %s %d %s, want %s %d %s", i, e.Path, e.Size, e.SHA256, want.path, want.size, want.sha256)
			}
		}
	}
	if m.Created.Format("2006-01-02T15:04:05Z07:00") != "2026-11-14T17:00:00Z" {
		t.Errorf("created %s", m.Created)
	}
	if m.Tool.Name != "bw-takeout" || m.Tool.Version != "v0.1.0-rc.1" {
		t.Errorf("tool %+v", m.Tool)
	}
	if m.Source.ServerURL != "https://vault.example.test" || m.Source.AccountEmail != "backup-user@example.test" || m.Source.AccountID != "a0000000-0000-4000-8000-000000000001" {
		t.Errorf("source %+v", m.Source)
	}
	if m.Counts.Items != 4 || m.Counts.Attachments != 4 {
		t.Errorf("counts %+v, want 4 items and 4 attachments", m.Counts)
	}
	if len(m.Organizations) != 1 || m.Organizations[0].ID != "0c000000-0000-4000-8000-000000000001" ||
		m.Organizations[0].Name != "sentinel-organization-name-0001" || m.Organizations[0].Items != 2 {
		t.Errorf("organizations %+v", m.Organizations)
	}
	var result struct {
		Verdict  string `json:"verdict"`
		Findings []any  `json:"findings"`
		Warnings []any  `json:"warnings"`
	}
	if err := json.Unmarshal(m.Verification, &result); err != nil {
		t.Fatal(err)
	}
	if result.Verdict != "verified" || len(result.Findings) != 0 || len(result.Warnings) != 0 {
		t.Errorf("stored result %+v", result)
	}
}

// Scenario "Reference generation recovered with standard tools" of
// offline-verification. It writes the synthetic plaintext of the reference
// to a test directory, as TestRecoveryWithStandardTools does.
func TestReferenceGenerationRecoveredWithStandardTools(t *testing.T) {
	agePath, err := exec.LookPath("age")
	if err != nil {
		t.Skip("skipped: the age command is not in the search path")
	}
	tarPath, err := exec.LookPath("tar")
	if err != nil {
		t.Skip("skipped: the tar command is not in the search path")
	}
	id, data := encryptReference(t, referencePath)
	dir := t.TempDir()
	identity := filepath.Join(dir, "identity.txt")
	if err := os.WriteFile(identity, []byte(id.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "vault.tar.age"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	run(t, exec.Command(agePath, "-d", "-i", identity, "-o", filepath.Join(dir, "vault.tar"), filepath.Join(dir, "vault.tar.age")))

	// Relative names keep a drive letter out of the arguments, as in
	// recoverWithStandardTools.
	tarCmd := func(args ...string) *exec.Cmd {
		c := exec.Command(tarPath, args...)
		c.Dir = dir
		return c
	}
	names := strings.Fields(run(t, tarCmd("-tf", "vault.tar")))
	var want []string
	for _, e := range referenceEntries {
		want = append(want, e.path)
	}
	want = append(want, archive.ManifestPath)
	if strings.Join(names, "\n") != strings.Join(want, "\n") {
		t.Errorf("tar listing:\n got %v\nwant %v", names, want)
	}
	if err := os.Mkdir(filepath.Join(dir, "out"), 0o700); err != nil {
		t.Fatal(err)
	}
	run(t, tarCmd("-xf", "vault.tar", "-C", "out"))
	for _, e := range referenceEntries {
		got, err := os.ReadFile(filepath.Join(dir, "out", filepath.FromSlash(e.path)))
		if err != nil {
			t.Errorf("%s: %v", e.path, err)
			continue
		}
		if int64(len(got)) != e.size || sha256Hex(got) != e.sha256 {
			t.Errorf("%s differs from the bytes the reference states", e.path)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "out", archive.ManifestPath)); err != nil {
		t.Errorf("manifest not unpacked: %v", err)
	}
}
