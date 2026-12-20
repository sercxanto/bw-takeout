package archive_test

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"filippo.io/age"

	"github.com/sercxanto/bw-takeout/internal/archive"
	"github.com/sercxanto/bw-takeout/internal/archive/archivetest"
	"github.com/sercxanto/bw-takeout/internal/capture/capturetest"
)

// Tests of the freeze of format version 1 (change freeze-format-version-1,
// design D3). The expectations are literal on purpose: a change of the
// layout must show in the diff of this file, and there is no flag that
// rewrites them.

// frozen ends every failure message of a fixed part.
const frozen = "a change of this part needs a new format version (ADR 0005)"

// reporter receives the differences of the fixed parts. A *testing.T is
// one; TestFormatVersion1LayoutNamesTheDifference collects them instead.
type reporter interface {
	Helper()
	Errorf(format string, args ...any)
}

// layoutError reports a difference of one fixed part.
func layoutError(r reporter, part, format string, args ...any) {
	r.Helper()
	r.Errorf("%s: %s; %s", part, fmt.Sprintf(format, args...), frozen)
}

// formatV1ManifestKeys are the top-level keys of the manifest of format
// version 1, in order.
var formatV1ManifestKeys = []string{
	"format", "format_version", "created", "source", "tool", "bw",
	"counts", "organizations", "verification", "entries",
}

// formatV1Created is the creation time every entry carries in the archives
// of archivetest.
var formatV1Created = time.Date(2026, 11, 14, 17, 0, 0, 0, time.UTC)

// twoAttachments returns the attachments of the organization fixture
// reduced to two: the first one of the personal passkey login and the one
// of the organization login.
func twoAttachments(f *capturetest.Fixture) []archive.Attachment {
	var out []archive.Attachment
	for _, a := range archivetest.Attachments(f) {
		if a.AttachmentID == capturetest.AttachmentFirst || a.AttachmentID == capturetest.AttachmentOrgLogin {
			out = append(out, a)
		}
	}
	return out
}

// writeFormatArchive writes an archive of the fixture with the given
// attachments and returns its identity and bytes.
func writeFormatArchive(t *testing.T, f *capturetest.Fixture, attachments []archive.Attachment) (*age.X25519Identity, []byte) {
	t.Helper()
	id := archivetest.NewKey(t)
	v, _ := archivetest.Verification(t, f, true)
	var b bytes.Buffer
	aw, err := archive.NewWriter(&b, []string{id.Recipient().String()}, archivetest.Created, archivetest.Documents(t, f))
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range attachments {
		if err := aw.AddAttachment(a); err != nil {
			t.Fatal(err)
		}
	}
	meta := archivetest.Meta(v)
	meta.OrganizationNames = archivetest.OrganizationNames(f)
	if _, err := aw.Finish(meta); err != nil {
		t.Fatal(err)
	}
	return id, b.Bytes()
}

// objectKeys returns the keys of a JSON object in the order they occur.
func objectKeys(t *testing.T, data []byte) []string {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		t.Fatalf("not a JSON object: %v", err)
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, tok.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			t.Fatal(err)
		}
	}
	return keys
}

// checkEntryAttributes compares the tar attributes of every entry with
// those of format version 1.
func checkEntryAttributes(r reporter, entries []rawEntry) {
	r.Helper()
	for _, e := range entries {
		h := e.hdr
		if h.Typeflag != tar.TypeReg {
			layoutError(r, "entry type", "%s has tar type %q, want a regular file", h.Name, h.Typeflag)
		}
		if h.Mode != 0o600 {
			layoutError(r, "entry mode", "%s has mode %o, want 600", h.Name, h.Mode)
		}
		if h.Uid != 0 || h.Gid != 0 {
			layoutError(r, "entry owner", "%s has owner %d and group %d, want 0 and 0", h.Name, h.Uid, h.Gid)
		}
		if h.Uname != "" || h.Gname != "" {
			layoutError(r, "entry owner name", "%s has owner name %q and group name %q, want both empty", h.Name, h.Uname, h.Gname)
		}
		if !h.ModTime.Equal(formatV1Created) {
			layoutError(r, "entry time", "%s has modification time %s, want the creation time %s", h.Name, h.ModTime.UTC(), formatV1Created)
		}
	}
}

// checkManifestKeys compares the top-level keys of the manifest, the
// format name and version, and the keys of the embedded verification result
// with those of format version 1.
func checkManifestKeys(t *testing.T, r reporter, data []byte) map[string]json.RawMessage {
	t.Helper()
	keys := objectKeys(t, data)
	if strings.Join(keys, ",") != strings.Join(formatV1ManifestKeys, ",") {
		layoutError(r, "manifest keys", "got %v, want %v", keys, formatV1ManifestKeys)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if string(doc["format"]) != `"bw-takeout-generation"` {
		layoutError(r, "format name", "format is %s, want \"bw-takeout-generation\"", doc["format"])
	}
	if string(doc["format_version"]) != "1" {
		layoutError(r, "format version", "format_version is %s, want 1", doc["format_version"])
	}
	// The embedded result keeps the keys that readers use (requirement "The
	// embedded verification result keeps the keys readers use").
	var result map[string]any
	if err := json.Unmarshal(doc["verification"], &result); err != nil {
		layoutError(r, "verification result", "is not a JSON object: %v", err)
		return doc
	}
	if _, ok := result["verdict"].(string); !ok {
		layoutError(r, "verification result", "verdict is %T, want a string", result["verdict"])
	}
	for _, key := range []string{"findings", "warnings"} {
		if _, ok := result[key].([]any); !ok {
			layoutError(r, "verification result", "%s is %T, want an array", key, result[key])
		}
	}
	return doc
}

// Scenarios "Generation written by the current version", "Entry names and
// order", "Entry attributes", "Keys of the manifest" and "Keys of the
// embedded result" of backup-archive.
func TestFormatVersion1Layout(t *testing.T) {
	f := capturetest.IntactOrganization(t)
	attachments := twoAttachments(f)
	if len(attachments) != 2 {
		t.Fatalf("precondition: %d attachments, want 2", len(attachments))
	}
	id, data := writeFormatArchive(t, f, attachments)
	entries := decryptEntries(t, data, id)

	want := []string{
		"RECOVERY.txt",
		"documents/export.json",
		"documents/export.encrypted.json",
		"documents/items.json",
		"documents/items.archived.json",
		"documents/organizations/0c000000-0000-4000-8000-000000000001/export.json",
		"documents/organizations/0c000000-0000-4000-8000-000000000001/export.encrypted.json",
		"attachments/11111111-1111-4111-8111-111111111111/att00000000000000000000000000001",
		"attachments/77777777-7777-4777-8777-777777777771/att00000000000000000000000000007",
		"manifest.json",
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.hdr.Name)
	}
	if strings.Join(names, "\n") != strings.Join(want, "\n") {
		layoutError(t, "entry names and order", "\n got %v\nwant %v\n", names, want)
	}

	// No entry name holds vault content.
	content := append(f.Sensitive(), capturetest.AttachmentFileName, archivetest.OrganizationName(capturetest.ChosenOrganization))
	for _, name := range names {
		for _, s := range content {
			if strings.Contains(name, s) {
				layoutError(t, "entry names", "%s contains vault content %q", name, s)
			}
		}
	}

	checkEntryAttributes(t, entries)

	if i := indexOf(entries, "manifest.json"); i >= 0 {
		checkManifestKeys(t, t, entries[i].content)
	}
}

// Scenario "Archive without an organization" of backup-archive.
func TestFormatVersion1LayoutWithoutAnOrganization(t *testing.T) {
	f := capturetest.Intact(t)
	if len(f.Organizations) != 0 {
		t.Fatalf("precondition: %d organizations", len(f.Organizations))
	}
	id, data := writeFormatArchive(t, f, archivetest.Attachments(f))
	entries := decryptEntries(t, data, id)
	for _, e := range entries {
		if strings.HasPrefix(e.hdr.Name, "documents/organizations/") {
			layoutError(t, "entry names", "%s lies under documents/organizations/ without a chosen organization", e.hdr.Name)
		}
	}
	checkEntryAttributes(t, entries)
	i := indexOf(entries, "manifest.json")
	if i != len(entries)-1 {
		layoutError(t, "entry names and order", "manifest.json is entry %d of %d, want the last", i+1, len(entries))
		return
	}
	doc := checkManifestKeys(t, t, entries[i].content)
	if string(doc["organizations"]) != "[]" {
		layoutError(t, "manifest key organizations", "is %s, want present and empty", doc["organizations"])
	}
}

// Scenario "Additional manifest key" of backup-archive: a later version may
// add an optional key, and this reader ignores it.
func TestAdditionalManifestKeyIsIgnored(t *testing.T) {
	f := capturetest.IntactOrganization(t)
	id, data := organizationArchive(t, f)
	data = rewriteManifest(t, id, data, func(doc map[string]any) {
		doc["later_optional_key"] = map[string]any{"added": "by a later version"}
	})
	m, _, err := readAll(t, data, id)
	if err != nil {
		t.Fatalf("an archive with an additional manifest key is refused: %v", err)
	}
	if m.Counts.Items != 4 || len(m.Organizations) != 1 || m.Organizations[0].Items != 2 {
		t.Errorf("manifest %+v %+v", m.Counts, m.Organizations)
	}
}

// Scenario "Reworded recovery instructions" of backup-archive: only the
// manifest hash of RECOVERY.txt is checked, not its text.
func TestRewordedRecoveryInstructions(t *testing.T) {
	f := capturetest.IntactOrganization(t)
	id, data := organizationArchive(t, f)
	entries := decryptEntries(t, data, id)
	reworded := []byte("Recovery instructions in the words of a later version.\n")
	entries[indexOf(entries, archive.RecoveryPath)].content = reworded

	// Rebuild the manifest entry of RECOVERY.txt for the new text.
	i := indexOf(entries, archive.ManifestPath)
	var doc map[string]any
	if err := json.Unmarshal(entries[i].content, &doc); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(reworded)
	rebuilt := false
	for _, e := range doc["entries"].([]any) {
		entry := e.(map[string]any)
		if entry["path"] == archive.RecoveryPath {
			entry["size"] = len(reworded)
			entry["sha256"] = hex.EncodeToString(sum[:])
			rebuilt = true
		}
	}
	if !rebuilt {
		t.Fatal("precondition: the manifest does not list RECOVERY.txt")
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	entries[i].content = out
	data = encryptEntries(t, entries, id.Recipient())

	_, got, err := readAll(t, data, id)
	if err != nil {
		t.Fatalf("an archive with reworded recovery instructions is refused: %v", err)
	}
	if !bytes.Equal(got[archive.RecoveryPath], reworded) {
		t.Error("the reworded text was not read")
	}
}

// collected records the differences that the checks report.
type collected struct{ messages []string }

func (c *collected) Helper() {}

func (c *collected) Errorf(format string, args ...any) {
	c.messages = append(c.messages, fmt.Sprintf(format, args...))
}

// Scenario "Layout that differs from version 1" of backup-archive: an
// archive of format version 1 with another attribute or manifest key fails
// the comparison, which names the part and points to a new format version.
// The entry order is compared in TestFormatVersion1Layout by one literal
// list.
func TestFormatVersion1LayoutNamesTheDifference(t *testing.T) {
	f := capturetest.IntactOrganization(t)
	id, data := writeFormatArchive(t, f, twoAttachments(f))
	original := decryptEntries(t, data, id)
	m := indexOf(original, "manifest.json")

	editEntries := func(change func([]rawEntry)) []rawEntry {
		out := append([]rawEntry(nil), original...)
		change(out)
		return out
	}
	editManifest := func(old, new string) []byte {
		if !bytes.Contains(original[m].content, []byte(old)) {
			t.Fatalf("precondition: the manifest does not hold %s", old)
		}
		return bytes.Replace(original[m].content, []byte(old), []byte(new), 1)
	}
	for _, c := range []struct {
		name, part string
		entries    []rawEntry
		manifest   []byte
	}{
		{"mode 0644", "entry mode", editEntries(func(e []rawEntry) { e[1].hdr.Mode = 0o644 }), nil},
		{"owner name", "entry owner name", editEntries(func(e []rawEntry) { e[0].hdr.Uname = "someone" }), nil},
		{"owner number", "entry owner", editEntries(func(e []rawEntry) { e[2].hdr.Uid = 1000 }), nil},
		{"modification time", "entry time", editEntries(func(e []rawEntry) { e[3].hdr.ModTime = formatV1Created.Add(time.Second) }), nil},
		{"renamed manifest key", "manifest keys", nil, editManifest(`"counts":`, `"count":`)},
		{"format version 2", "format version", nil, editManifest(`"format_version": 1`, `"format_version": 2`)},
		{"another format name", "format name", nil, editManifest(`"bw-takeout-generation"`, `"another-format"`)},
		{"verdict not a string", "verification result", nil, editManifest(`"verdict": "verified"`, `"verdict": 1`)},
	} {
		t.Run(c.name, func(t *testing.T) {
			var r collected
			if c.entries != nil {
				checkEntryAttributes(&r, c.entries)
			} else {
				checkManifestKeys(t, &r, c.manifest)
			}
			if len(r.messages) != 1 {
				t.Fatalf("got %d differences, want 1: %q", len(r.messages), r.messages)
			}
			msg := r.messages[0]
			if !strings.HasPrefix(msg, c.part+": ") || !strings.HasSuffix(msg, frozen) {
				t.Errorf("message %q does not name the part %q or does not end with %q", msg, c.part, frozen)
			}
		})
	}
	var r collected
	checkEntryAttributes(&r, original)
	checkManifestKeys(t, &r, original[m].content)
	if len(r.messages) != 0 {
		t.Errorf("the unchanged archive differs: %q", r.messages)
	}
}
