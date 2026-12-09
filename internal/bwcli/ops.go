package bwcli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/sercxanto/bw-takeout/internal/profile"
	"github.com/sercxanto/bw-takeout/internal/vaultid"
)

// maxVersionLength bounds the version line (design D5).
const maxVersionLength = 64

// Identity is what the client reports about bw (design D5, D16). Neither
// value is judged: any version runs, and no message is produced for it.
type Identity struct {
	// Version is the line bw --version printed, without the line ending.
	Version string
	// SHA256 is the hexadecimal SHA-256 of the file the executable path
	// resolves to after following symbolic links. In the npm layout this
	// is bw.js and does not cover the SDK module file beside it.
	SHA256 string
}

// Version queries the version of bw and hashes the executable. It then
// checks that bw uses the data directory: data.json must exist there after
// the query (design D5). Only the existence is checked; the file is never
// read. The login refuses to start until this check has passed, and for a
// kept data directory also ConfirmKeptProfile.
func (c *Client) Version(ctx context.Context) (Identity, error) {
	sum, err := hashExecutable(c.cfg.Executable)
	if err != nil {
		return Identity{}, failure(OpVersion, ClassStart, NoExitCode)
	}
	out, err := c.run(ctx, c.cmdVersion())
	if err != nil {
		return Identity{}, err
	}
	version, ok := versionLine(out.stdout)
	if !ok {
		return Identity{}, failure(OpVersion, ClassOutput, 0)
	}
	fi, err := os.Lstat(filepath.Join(c.cfg.DataDir, dataFile))
	if err != nil || !fi.Mode().IsRegular() {
		return Identity{}, failure(OpVersion, ClassProfileNotUsed, 0)
	}
	c.dataFound = true
	c.profileUsed = c.cfg.KeptServer == ""
	return Identity{Version: version, SHA256: sum}, nil
}

// ConfirmKeptProfile queries the status of a kept data directory and
// confirms that bw uses it: the status must report the server of
// Config.KeptServer, compared in normalized form (design D6 of the change
// reuse-cli-profile). It runs after Version. A status that reports another
// server is a failure of the class profile not used. A status that reports
// no server is a failure of the class output, because a profile in which
// the server was never set reports none; the caller replaces such a
// profile. On success the login may start, and the status is returned for
// its state.
func (c *Client) ConfirmKeptProfile(ctx context.Context) (Status, error) {
	if c.cfg.KeptServer == "" || !c.dataFound {
		return Status{}, failure(OpStatus, ClassProfileNotUsed, NoExitCode)
	}
	st, err := c.queryStatus(ctx)
	if err != nil {
		return Status{}, err
	}
	switch {
	case st.ServerURL == "":
		return Status{}, failure(OpStatus, ClassOutput, 0)
	case !profile.SameServer(st.ServerURL, c.cfg.KeptServer):
		return Status{}, failure(OpStatus, ClassProfileNotUsed, 0)
	}
	c.profileUsed = true
	return st, nil
}

// dataFile is the file bw creates in a data directory it uses (notes 12).
const dataFile = "data.json"

func hashExecutable(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	f, err := os.Open(resolved)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// versionLine accepts one line of 1 to 64 printable ASCII characters,
// optionally followed by one line ending.
func versionLine(b []byte) (string, bool) {
	s := string(b)
	if t, ok := strings.CutSuffix(s, "\r\n"); ok {
		s = t
	} else if t, ok := strings.CutSuffix(s, "\n"); ok {
		s = t
	}
	if len(s) == 0 || len(s) > maxVersionLength {
		return "", false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7e {
			return "", false
		}
	}
	return s, true
}

// Status queries bw status and parses the document strictly (design D5).
// The state is read from the document and never from the exit code. A
// document that does not parse, an unknown state and a lastSync that is not
// a time are failures of the class output.
func (c *Client) Status(ctx context.Context) (Status, error) {
	return c.queryStatus(ctx)
}

// SetServer gives bw the server address. The address must be an HTTPS URL
// with a host, without user information and without a line break; any
// other address is refused before a process is started. bw refuses the
// command while an account is logged in (notes 11).
func (c *Client) SetServer(ctx context.Context, address string) error {
	if !ValidServerAddress(address) {
		return failure(OpServer, ClassInvalidArgument, NoExitCode)
	}
	return c.runDiscard(ctx, c.cmdServer(address))
}

// cloudWithoutHost is the normalized address that bw config server stores
// as no address, so that bw falls back to the US Cloud and bw status
// reports no server (bw 2026.11.1, bundle line 40485).
const cloudWithoutHost = "https://bitwarden.com"

// ValidServerAddress reports whether bw may be given the address: an HTTPS
// URL with a host, without user information and without a line break, and
// not https://bitwarden.com in any written form, which bw stores as no
// address. A kept profile could then not be confirmed, so the US Cloud is
// given as https://vault.bitwarden.com (review of 6 December 2026, finding
// C1 of the change reuse-cli-profile).
// SetServer refuses any other address before a process is started. The
// backup command checks the flag with it before the first process (design
// D2 of the change interactive-backup-run).
func ValidServerAddress(address string) bool {
	if strings.ContainsAny(address, "\r\n") {
		return false
	}
	u, err := url.Parse(address)
	if err != nil {
		return false
	}
	if u.Scheme != "https" || u.Opaque != "" || u.User != nil || u.Hostname() == "" {
		return false
	}
	norm, err := profile.NormalizeServer(address)
	return err == nil && norm != cloudWithoutHost
}

// maxEmailLength is the longest login address in bytes.
const maxEmailLength = 256

// ValidEmailAddress reports whether address may be passed to bw login as
// an argument (design D6 of the change named-accounts): it holds an @ that
// is neither its first nor its last character, which bw requires, does not
// start with a dash, which bw would read as an option, holds no white space
// and no control character, and has at most 256 bytes. The backup command
// checks the flag and the configuration file with it before the first
// process, and New refuses any other address.
func ValidEmailAddress(address string) bool {
	if len(address) < 3 || len(address) > maxEmailLength || address[0] == '-' {
		return false
	}
	if strings.IndexFunc(address, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 {
		return false
	}
	return strings.Contains(address[1:len(address)-1], "@")
}

// Sync runs a forced sync. bw sync --force propagates a failure of the
// sync, unlike the sync inside the login (notes 7).
func (c *Client) Sync(ctx context.Context) error {
	return c.runDiscard(ctx, c.cmdSync())
}

// ExportJSON returns the plaintext JSON export as bw wrote it.
func (c *Client) ExportJSON(ctx context.Context) (Output, error) {
	return c.runDocument(ctx, c.cmdExportJSON())
}

// ExportEncryptedJSON returns the account-encrypted JSON export as bw wrote
// it.
func (c *Client) ExportEncryptedJSON(ctx context.Context) (Output, error) {
	return c.runDocument(ctx, c.cmdExportEncrypted())
}

// ListItems returns the item list without archived items as bw wrote it.
func (c *Client) ListItems(ctx context.Context) (Output, error) {
	return c.runDocument(ctx, c.cmdListItems())
}

// ListArchivedItems returns the list of archived items as bw wrote it.
func (c *Client) ListArchivedItems(ctx context.Context) (Output, error) {
	return c.runDocument(ctx, c.cmdListArchived())
}

// ExportOrganizationJSON returns the plaintext JSON export of one
// organization as bw wrote it. bw fetches it from the server on every call
// (design D9 of the change organization-export). The ID must have the UUID
// form; another form is refused before a process is started.
func (c *Client) ExportOrganizationJSON(ctx context.Context, organizationID string) (Output, error) {
	if !vaultid.ValidOrganizationID(organizationID) {
		return Output{}, failure(OpExportOrganizationJSON, ClassInvalidArgument, NoExitCode)
	}
	return c.runDocument(ctx, c.cmdExportOrganizationJSON(organizationID))
}

// ExportOrganizationEncryptedJSON returns the encrypted JSON export of one
// organization, sealed with the organization key, as bw wrote it. The ID
// rule is that of ExportOrganizationJSON.
func (c *Client) ExportOrganizationEncryptedJSON(ctx context.Context, organizationID string) (Output, error) {
	if !vaultid.ValidOrganizationID(organizationID) {
		return Output{}, failure(OpExportOrganizationEncrypted, ClassInvalidArgument, NoExitCode)
	}
	return c.runDocument(ctx, c.cmdExportOrganizationEncrypted(organizationID))
}

// Attachment returns the content of one attachment, requested by item ID
// and attachment ID. Both IDs must have the form the archive accepts;
// another form is refused before a process is started. The content can be
// empty.
func (c *Client) Attachment(ctx context.Context, itemID, attachmentID string) (Output, error) {
	if !vaultid.ValidItemID(itemID) || !vaultid.ValidAttachmentID(attachmentID) {
		return Output{}, failure(OpAttachment, ClassInvalidArgument, NoExitCode)
	}
	out, err := c.run(ctx, c.cmdAttachment(itemID, attachmentID))
	if err != nil {
		return Output{}, err
	}
	return Output{Data: out.stdout, DecryptionErrors: out.decryptionErrors}, nil
}

// Logout runs bw logout and overwrites the session key whatever the
// outcome. It runs also without a session key, because a login whose key
// was refused can still have logged bw in.
//
// bw refuses the logout with exit code 1 when no account holds an access
// token. A logout that ended with a non-zero exit code is therefore
// classified by a status query, as a failed vault command is, but after
// the session key was overwritten: without a key bw reports unauthenticated
// when no login is left and locked when one is. Unauthenticated gives
// ClassNotLoggedIn and locked gives ClassLocked. Any other state, a failed
// query and a logout that failed in another way keep their class and start
// no query, except that a context that ended during the query gives
// ClassCancelled. The query runs under ctx, so the caller's limit covers
// the logout and the query together (design D1, D2 and D6 of the change
// logout-when-logged-out).
func (c *Client) Logout(ctx context.Context) error {
	err := c.runDiscard(ctx, c.cmdLogout())
	c.forgetSession()
	var e *Error
	if errors.As(err, &e) && e.Class == ClassExit {
		e.Class = c.statusClass(ctx)
		if ctx.Err() != nil {
			e.Class = ClassCancelled
		}
	}
	return err
}

func (c *Client) forgetSession() {
	clear(c.session)
	c.session = nil
}

// runDocument runs a command that returns a document. Output that is empty
// or only white space is not a document and fails with the class output.
// The document is otherwise returned unparsed (design D5).
func (c *Client) runDocument(ctx context.Context, cmd command) (Output, error) {
	out, err := c.run(ctx, cmd)
	if err != nil {
		return Output{}, err
	}
	if len(bytes.TrimSpace(out.stdout)) == 0 {
		return Output{}, cmd.failure(ClassOutput, 0)
	}
	return Output{Data: out.stdout, DecryptionErrors: out.decryptionErrors}, nil
}

// runDiscard runs a command whose result is nothing. Its standard output,
// a confirmation sentence of bw or nothing, is not read and is wiped.
func (c *Client) runDiscard(ctx context.Context, cmd command) error {
	out, err := c.run(ctx, cmd)
	clear(out.stdout)
	return err
}
