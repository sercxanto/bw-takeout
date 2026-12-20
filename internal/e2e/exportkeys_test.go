//go:build vaultwarden && linux

package e2e

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"filippo.io/age"

	"github.com/sercxanto/bw-takeout/internal/archive"
	"github.com/sercxanto/bw-takeout/internal/publish"
)

// The key check of the suite. The product does not compare export keys. The suite reads the exports of its own backup and
// fails on a key path that the sets below do not hold, so that a new field
// of bw shows up when the pin of bw moves.

// exportForm names one of the four export documents.
type exportForm string

const (
	plaintextExportForm             exportForm = "plaintext_export"
	encryptedExportForm             exportForm = "encrypted_export"
	organizationPlaintextExportForm exportForm = "organization_plaintext_export"
	organizationEncryptedExportForm exportForm = "organization_encrypted_export"
)

// keyShape lists the keys known at one place of an export. Each known key
// maps to the place of its value: nil for a value that is not walked, or a
// nested place for an object or an array of objects.
type keyShape map[string]*keyPlace

type keyPlace struct {
	shape keyShape
	// array marks a value that is an array of objects of the shape.
	array bool
}

func knownKeys(keys ...string) keyShape {
	s := keyShape{}
	for _, k := range keys {
		s[k] = nil
	}
	return s
}

func (s keyShape) object(key string, of keyShape) keyShape {
	s[key] = &keyPlace{shape: of}
	return s
}

func (s keyShape) arrayOf(key string, of keyShape) keyShape {
	s[key] = &keyPlace{shape: of, array: true}
	return s
}

// The known keys of each place. Each set is the union of the keys that the
// export model classes and the document types write in bw 2026.10.1,
// 2026.11.1 and 2026.11.2 (docs/research/bw-cli-code-notes-2026-11-24.md
// and docs/research/bw-cli-code-notes-2026-12-19.md, "Export keys"). The
// item set is one set for both forms, so that a legacy item with key and a
// blob item with data pass alike. A maintainer who moves the pin of bw
// reads the code notes of the new version and extends these sets in the
// same change.
var (
	passkeyExportKeys = knownKeys("credentialId", "keyType", "keyAlgorithm", "keyCurve", "keyValue",
		"rpId", "userHandle", "userName", "counter", "rpName", "userDisplayName",
		"discoverable", "creationDate")
	uriExportKeys   = knownKeys("uri", "uriChecksum", "match")
	loginExportKeys = knownKeys("username", "password", "totp", "httpAuthenticationEnabled").
			arrayOf("uris", uriExportKeys).
			arrayOf("fido2Credentials", passkeyExportKeys)
	fieldExportKeys   = knownKeys("name", "value", "type", "linkedId")
	historyExportKeys = knownKeys("password", "lastUsedDate")

	secureNoteExportKeys = knownKeys("type")
	cardExportKeys       = knownKeys("cardholderName", "brand", "number", "expMonth", "expYear", "code")
	identityExportKeys   = knownKeys("title", "firstName", "middleName", "lastName", "address1",
		"address2", "address3", "city", "state", "postalCode", "country", "company",
		"email", "phone", "ssn", "username", "passportNumber", "licenseNumber")
	sshKeyExportKeys      = knownKeys("privateKey", "publicKey", "keyFingerprint")
	bankAccountExportKeys = knownKeys("bankName", "nameOnAccount", "accountType", "accountNumber",
		"routingNumber", "branchNumber", "pin", "swiftCode", "iban", "bankContactPhone")
	driversLicenseExportKeys = knownKeys("firstName", "middleName", "lastName", "dateOfBirth",
		"licenseNumber", "issuingCountry", "issuingState", "issueDate", "expirationDate",
		"issuingAuthority", "licenseClass")
	passportExportKeys = knownKeys("surname", "givenName", "dateOfBirth", "sex", "birthPlace",
		"nationality", "issuingCountry", "passportNumber", "passportType",
		"nationalIdentificationNumber", "issuingAuthority", "issueDate", "expirationDate")

	itemExportKeys = knownKeys("id", "collectionIds", "type", "folderId", "organizationId", "name",
		"notes", "favorite", "reprompt", "revisionDate", "creationDate", "deletedDate",
		"archivedDate", "key", "data").
		arrayOf("fields", fieldExportKeys).
		arrayOf("passwordHistory", historyExportKeys).
		object("login", loginExportKeys).
		object("secureNote", secureNoteExportKeys).
		object("card", cardExportKeys).
		object("identity", identityExportKeys).
		object("sshKey", sshKeyExportKeys).
		object("bankAccount", bankAccountExportKeys).
		object("driversLicense", driversLicenseExportKeys).
		object("passport", passportExportKeys)

	folderExportKeys     = knownKeys("id", "name")
	collectionExportKeys = knownKeys("id", "organizationId", "name", "externalId")

	documentExportKeys = map[exportForm]keyShape{
		plaintextExportForm: knownKeys("encrypted").
			arrayOf("folders", folderExportKeys).arrayOf("items", itemExportKeys),
		encryptedExportForm: knownKeys("encrypted", "encKeyValidation_DO_NOT_EDIT").
			arrayOf("folders", folderExportKeys).arrayOf("items", itemExportKeys),
		organizationPlaintextExportForm: knownKeys("encrypted").
			arrayOf("collections", collectionExportKeys).arrayOf("items", itemExportKeys),
		organizationEncryptedExportForm: knownKeys("encrypted", "encKeyValidation_DO_NOT_EDIT").
			arrayOf("collections", collectionExportKeys).arrayOf("items", itemExportKeys),
	}
)

// unknownExportKey is a key path that the known sets do not hold, with the
// number of top-level elements that carry it (1 for a path outside an
// array).
type unknownExportKey struct {
	Path  string
	Count int
}

// unknownExportKeys returns the unknown key paths of a document, sorted by
// path. The value of an unknown key is not walked, and neither is a known
// key whose value has an unexpected type. A known key that is absent is no
// failure.
func unknownExportKeys(form exportForm, root map[string]any) []unknownExportKey {
	s := documentExportKeys[form]
	counts := map[string]int{}
	top := map[string]bool{}
	for k, value := range root {
		p, ok := s[k]
		switch {
		case !ok:
			top[k] = true
		case p == nil:
		case p.array:
			elements, _ := value.([]any)
			for _, e := range elements {
				obj, ok := e.(map[string]any)
				if !ok {
					continue
				}
				seen := map[string]bool{}
				walkExportKeys(k+"[].", obj, p.shape, seen)
				for path := range seen {
					counts[path]++
				}
			}
		default:
			if obj, ok := value.(map[string]any); ok {
				walkExportKeys(k+".", obj, p.shape, top)
			}
		}
	}
	for path := range top {
		counts[path] = 1
	}
	if len(counts) == 0 {
		return nil
	}
	out := make([]unknownExportKey, 0, len(counts))
	for path, n := range counts {
		out = append(out, unknownExportKey{Path: path, Count: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// walkExportKeys adds to seen the path of every unknown key of obj and of
// the known places below it.
func walkExportKeys(prefix string, obj map[string]any, s keyShape, seen map[string]bool) {
	for k, value := range obj {
		p, ok := s[k]
		if !ok {
			seen[prefix+k] = true
			continue
		}
		if p == nil {
			continue
		}
		if !p.array {
			if child, ok := value.(map[string]any); ok {
				walkExportKeys(prefix+k+".", child, p.shape, seen)
			}
			continue
		}
		elements, _ := value.([]any)
		for _, e := range elements {
			if child, ok := e.(map[string]any); ok {
				walkExportKeys(prefix+k+"[].", child, p.shape, seen)
			}
		}
	}
}

// wantKnownExportKeys opens the generation as readGeneration does and fails
// for every unknown key path in the plaintext and the encrypted export and,
// for each organization ID, in the two exports of that organization.
func wantKnownExportKeys(t *testing.T, gen, identityFile string, orgIDs ...string) {
	t.Helper()
	forms := map[string]exportForm{
		archive.PlaintextExportPath: plaintextExportForm,
		archive.EncryptedExportPath: encryptedExportForm,
	}
	for _, id := range orgIDs {
		forms[archive.OrganizationPlaintextExportPath(id)] = organizationPlaintextExportForm
		forms[archive.OrganizationEncryptedExportPath(id)] = organizationEncryptedExportForm
	}
	idf, err := os.Open(identityFile)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := age.ParseIdentities(idf)
	idf.Close()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(gen, publish.ArchiveName))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	walked := map[string]bool{}
	_, err = archive.Read(f, ids, func(path string, content io.Reader) error {
		form, ok := forms[path]
		if !ok {
			return nil
		}
		walked[path] = true
		data, err := io.ReadAll(content)
		if err != nil {
			return err
		}
		var root map[string]any
		if err := json.Unmarshal(data, &root); err != nil {
			t.Errorf("%s: not a JSON object", path)
			return nil
		}
		for _, u := range unknownExportKeys(form, root) {
			t.Errorf("%s: unknown export key %s in %d elements; extend the known sets after reading the code notes of this bw version", path, u.Path, u.Count)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read the generation: %v", err)
	}
	for path := range forms {
		if !walked[path] {
			t.Errorf("the generation holds no entry %s", path)
		}
	}
}
