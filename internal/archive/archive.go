// Package archive writes and reads the encrypted archive of one backup
// generation: a tar stream encrypted with age that holds the captured
// documents, the attachments by ID, a manifest and recovery instructions.
// See the design of the change archive-generation, decisions D2 to D7 and
// D11.
//
// The package works on an io.Writer and an io.Reader and never touches a
// path. Plaintext exists only in memory and inside the encryption stream.
// Neither the writer nor the reader creates a file.
package archive

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"filippo.io/age"

	"github.com/sercxanto/bw-takeout/internal/manifest"
	"github.com/sercxanto/bw-takeout/internal/vaultid"
)

// Fixed entry names of the layout (design D2).
const (
	RecoveryPath        = "RECOVERY.txt"
	PlaintextExportPath = "documents/export.json"
	EncryptedExportPath = "documents/export.encrypted.json"
	ItemListPath        = "documents/items.json"
	// ArchivedItemListPath holds the output of "bw list items --archived"
	// (design D5 of archived-item-list).
	ArchivedItemListPath = "documents/items.archived.json"
	ManifestPath         = "manifest.json"
	attachmentsDir       = "attachments/"
	organizationsDir     = "documents/organizations/"
	// The file names of the two documents of one organization (design D7
	// of organization-export).
	organizationExportName    = "export.json"
	organizationEncryptedName = "export.encrypted.json"
)

// OrganizationPlaintextExportPath returns the entry name of the plaintext
// export of one organization. It does not validate the ID.
func OrganizationPlaintextExportPath(organizationID string) string {
	return organizationsDir + organizationID + "/" + organizationExportName
}

// OrganizationEncryptedExportPath returns the entry name of the encrypted
// export of one organization. It does not validate the ID.
func OrganizationEncryptedExportPath(organizationID string) string {
	return organizationsDir + organizationID + "/" + organizationEncryptedName
}

// AttachmentPath returns the entry name of one attachment. It does not
// validate the IDs.
func AttachmentPath(itemID, attachmentID string) string {
	return attachmentsDir + itemID + "/" + attachmentID
}

// ValidItemID reports whether id has the UUID form of 8-4-4-4-12
// hexadecimal digits (design D3). The rule lives in package vaultid.
func ValidItemID(id string) bool { return vaultid.ValidItemID(id) }

// ValidAttachmentID reports whether id consists of 1 to 64 ASCII letters
// and digits (design D3). The rule lives in package vaultid.
func ValidAttachmentID(id string) bool { return vaultid.ValidAttachmentID(id) }

// entryName is what an entry name stands for.
type entryName struct {
	kind manifest.Kind
	// itemID and attachmentID are set for an attachment, organizationID for
	// an organization document.
	itemID, attachmentID, organizationID string
}

// kindOf returns what an entry name stands for. ok is false for a name the
// format does not define.
func kindOf(name string) (n entryName, ok bool) {
	switch name {
	case RecoveryPath:
		return entryName{kind: manifest.KindRecovery}, true
	case PlaintextExportPath, EncryptedExportPath, ItemListPath, ArchivedItemListPath:
		return entryName{kind: manifest.KindDocument}, true
	}
	if rest, found := strings.CutPrefix(name, organizationsDir); found {
		org, file, found := strings.Cut(rest, "/")
		if !found || !vaultid.ValidOrganizationID(org) || (file != organizationExportName && file != organizationEncryptedName) {
			return entryName{}, false
		}
		return entryName{kind: manifest.KindDocument, organizationID: org}, true
	}
	rest, found := strings.CutPrefix(name, attachmentsDir)
	if !found {
		return entryName{}, false
	}
	itemID, attachmentID, found := strings.Cut(rest, "/")
	if !found || !ValidItemID(itemID) || !ValidAttachmentID(attachmentID) {
		return entryName{}, false
	}
	return entryName{kind: manifest.KindAttachment, itemID: itemID, attachmentID: attachmentID}, true
}

// ErrNoRecipient is returned when writing is requested without a recipient.
var ErrNoRecipient = errors.New("no recipient given")

// recipientKind is the kind of an age recipient this program accepts.
type recipientKind int

const (
	kindX25519 recipientKind = iota
	kindHybrid
)

// String names the kind in an error.
func (k recipientKind) String() string {
	if k == kindHybrid {
		return "a hybrid post-quantum recipient"
	}
	return "a native age X25519 recipient"
}

// parseRecipient parses a native X25519 recipient or a hybrid post-quantum
// recipient (design D1 of hybrid-age-recipients). The kind comes from the
// string itself. ok is false for any other string; the age errors quote the
// value, so they are not returned.
func parseRecipient(s string) (r age.Recipient, kind recipientKind, ok bool) {
	if x, err := age.ParseX25519Recipient(s); err == nil {
		return x, kindX25519, true
	}
	if h, err := age.ParseHybridRecipient(s); err == nil {
		return h, kindHybrid, true
	}
	return nil, 0, false
}

// kindTracker records the position of the first recipient of each kind and
// reports a mix (design D2 of hybrid-age-recipients). age refuses to encrypt
// to both kinds, because a classic recipient would defeat the post-quantum
// protection.
type kindTracker struct {
	first [2]int // position of the first recipient of each kind, 0 for none
}

// add records a recipient of kind k at position pos.
func (t *kindTracker) add(k recipientKind, pos int) {
	if t.first[k] == 0 {
		t.first[k] = pos
	}
}

// mixed returns a description of the mix, lower position first, with unit
// naming a position ("line" or "recipient"). ok is false when only one kind
// occurred.
func (t *kindTracker) mixed(unit string) (msg string, ok bool) {
	x, h := t.first[kindX25519], t.first[kindHybrid]
	if x == 0 || h == 0 {
		return "", false
	}
	a, ka, b, kb := x, kindX25519, h, kindHybrid
	if h < x {
		a, ka, b, kb = h, kindHybrid, x, kindX25519
	}
	return fmt.Sprintf("%s %d is %s and %s %d is %s", unit, a, ka, unit, b, kb), true
}

// ParseRecipients parses age recipient strings, each a native X25519
// recipient or a hybrid post-quantum recipient, all of one kind. An error
// names the one-based position of a rejected recipient, or of the first
// recipient of each kind, and never a value.
func ParseRecipients(recipients []string) ([]age.Recipient, error) {
	if len(recipients) == 0 {
		return nil, ErrNoRecipient
	}
	out := make([]age.Recipient, 0, len(recipients))
	var kinds kindTracker
	for i, s := range recipients {
		r, kind, ok := parseRecipient(s)
		if !ok {
			return nil, fmt.Errorf("recipient %d is neither a native age X25519 recipient nor a hybrid post-quantum recipient", i+1)
		}
		kinds.add(kind, i+1)
		out = append(out, r)
	}
	if msg, mixed := kinds.mixed("recipient"); mixed {
		return nil, fmt.Errorf("%s; an archive is encrypted to one kind", msg)
	}
	return out, nil
}

// maxKeyFile bounds how much of an identity or recipients file is read.
const maxKeyFile = 1 << 20

// ErrIdentityFile is wrapped by every error about an identity file. The
// errors name line numbers and never content.
var ErrIdentityFile = errors.New("identity file")

// ErrRecipientFile is wrapped by every error about a recipients file. The
// errors name line numbers and never content (design D10 of
// interactive-backup-run).
var ErrRecipientFile = errors.New("recipients file")

// keyLine is one line of a key file that is neither empty nor a comment.
type keyLine struct {
	n    int
	text string
}

// readKeyLines reads a file of one key per line. Empty lines and lines
// starting with # are skipped, and whitespace at both ends of a line is
// trimmed. Errors wrap base and name no content.
func readKeyLines(r io.Reader, base error) ([]keyLine, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxKeyFile+1))
	if err != nil {
		return nil, fmt.Errorf("%w: cannot be read", base)
	}
	if len(data) > maxKeyFile {
		return nil, fmt.Errorf("%w: larger than %d bytes", base, maxKeyFile)
	}
	var lines []keyLine
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	sc.Buffer(make([]byte, 0, 4096), maxKeyFile)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lines = append(lines, keyLine{n, line})
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("%w: cannot be read", base)
	}
	return lines, nil
}

// ParseIdentityFile reads unencrypted age identities, one per line: native
// X25519 identities and hybrid post-quantum identities, in any mix (design
// D3 of hybrid-age-recipients). Empty lines and lines starting with # are
// skipped. Any other line that is not an identity, and a file without any
// identity, are refused.
func ParseIdentityFile(r io.Reader) ([]age.Identity, error) {
	lines, err := readKeyLines(r, ErrIdentityFile)
	if err != nil {
		return nil, err
	}
	var ids []age.Identity
	for _, l := range lines {
		id, ok := parseIdentity(l.text)
		if !ok {
			return nil, fmt.Errorf("%w: line %d is not an unencrypted age identity", ErrIdentityFile, l.n)
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("%w: holds no identity", ErrIdentityFile)
	}
	return ids, nil
}

// parseIdentity parses a native X25519 identity or a hybrid post-quantum
// identity. The age errors may quote the line, so they are not returned.
func parseIdentity(s string) (age.Identity, bool) {
	if x, err := age.ParseX25519Identity(s); err == nil {
		return x, true
	}
	if h, err := age.ParseHybridIdentity(s); err == nil {
		return h, true
	}
	return nil, false
}

// ParseRecipientFile reads age recipients, one per line, in the form of an
// identity file: empty lines and lines starting with # are skipped, and
// whitespace at both ends of a line is trimmed. A recipient is a native
// X25519 recipient or a hybrid post-quantum recipient, and a file holds one
// kind (design D2 of hybrid-age-recipients). Any other line that is not a
// recipient, a file with both kinds and a file without any recipient are
// refused. It returns the recipient strings, which NewWriter parses again.
func ParseRecipientFile(r io.Reader) ([]string, error) {
	lines, err := readKeyLines(r, ErrRecipientFile)
	if err != nil {
		return nil, err
	}
	var out []string
	var kinds kindTracker
	for _, l := range lines {
		_, kind, ok := parseRecipient(l.text)
		if !ok {
			return nil, fmt.Errorf("%w: line %d is neither a native age X25519 recipient nor a hybrid post-quantum recipient", ErrRecipientFile, l.n)
		}
		kinds.add(kind, l.n)
		out = append(out, l.text)
	}
	if msg, mixed := kinds.mixed("line"); mixed {
		return nil, fmt.Errorf("%w: %s; a file holds one kind", ErrRecipientFile, msg)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: holds no recipient", ErrRecipientFile)
	}
	return out, nil
}
