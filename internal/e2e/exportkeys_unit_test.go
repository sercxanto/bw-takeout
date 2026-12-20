//go:build vaultwarden && linux

package e2e

import (
	"encoding/json"
	"reflect"
	"testing"
)

func exportDoc(t *testing.T, s string) map[string]any {
	t.Helper()
	var root map[string]any
	if err := json.Unmarshal([]byte(s), &root); err != nil {
		t.Fatal(err)
	}
	return root
}

func wantUnknownExportKeys(t *testing.T, form exportForm, doc string, want ...unknownExportKey) {
	t.Helper()
	got := unknownExportKeys(form, exportDoc(t, doc))
	if len(want) == 0 {
		want = nil
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unknown keys %v, want %v", got, want)
	}
}

func TestExportKeysUnknownAtDocumentLevel(t *testing.T) {
	wantUnknownExportKeys(t, plaintextExportForm,
		`{"encrypted":false,"folders":[],"items":[],"newTopLevel":{"inner":1}}`,
		unknownExportKey{Path: "newTopLevel", Count: 1})
}

func TestExportKeysUnknownOnAnItem(t *testing.T) {
	wantUnknownExportKeys(t, encryptedExportForm,
		`{"encrypted":true,"encKeyValidation_DO_NOT_EDIT":"2.x","items":[
			{"id":"a","type":1,"newField":true,"login":{"username":"u","newLoginField":1}},
			{"id":"b","type":1,"newField":false},
			{"id":"c","type":1}]}`,
		unknownExportKey{Path: "items[].login.newLoginField", Count: 1},
		unknownExportKey{Path: "items[].newField", Count: 2})
}

func TestExportKeysUnknownInAPasskey(t *testing.T) {
	wantUnknownExportKeys(t, plaintextExportForm,
		`{"items":[{"login":{"fido2Credentials":[
			{"credentialId":"x","newPasskeyField":1},
			{"credentialId":"y","newPasskeyField":2}]}}]}`,
		// Two passkeys of one item count as one element of items.
		unknownExportKey{Path: "items[].login.fido2Credentials[].newPasskeyField", Count: 1})
}

func TestExportKeysUnknownInAFolder(t *testing.T) {
	wantUnknownExportKeys(t, plaintextExportForm,
		`{"folders":[{"id":"f","name":"n","color":"red"}],"items":[]}`,
		unknownExportKey{Path: "folders[].color", Count: 1})
}

func TestExportKeysUnknownInACollection(t *testing.T) {
	wantUnknownExportKeys(t, organizationEncryptedExportForm,
		`{"encrypted":true,"collections":[{"id":"c","organizationId":"o","name":"n","externalId":null,"readOnly":true}],"items":[]}`,
		unknownExportKey{Path: "collections[].readOnly", Count: 1})
}

// A folder is not a place of an organization export, and a collection is
// not one of a personal export.
func TestExportKeysPlacesDependOnTheForm(t *testing.T) {
	wantUnknownExportKeys(t, organizationPlaintextExportForm,
		`{"folders":[],"collections":[],"items":[]}`,
		unknownExportKey{Path: "folders", Count: 1})
	wantUnknownExportKeys(t, plaintextExportForm,
		`{"folders":[],"collections":[],"items":[]}`,
		unknownExportKey{Path: "collections", Count: 1})
}

func TestExportKeysEveryKnownKeyPasses(t *testing.T) {
	for form := range documentExportKeys {
		doc := map[string]any{}
		for k, p := range documentExportKeys[form] {
			doc[k] = fullValue(p)
		}
		if got := unknownExportKeys(form, doc); got != nil {
			t.Errorf("%s: unknown keys %v in a document of known keys", form, got)
		}
	}
}

// fullValue builds a value that carries every known key of a place.
func fullValue(p *keyPlace) any {
	if p == nil {
		return "v"
	}
	obj := map[string]any{}
	for k, child := range p.shape {
		obj[k] = fullValue(child)
	}
	if p.array {
		return []any{obj}
	}
	return obj
}

func TestExportKeysBlobAndLegacyItemsPass(t *testing.T) {
	wantUnknownExportKeys(t, encryptedExportForm,
		`{"encrypted":true,"encKeyValidation_DO_NOT_EDIT":"2.x","items":[
			{"id":"blob","type":1,"data":"2.blob","key":"2.k"},
			{"id":"legacy","type":1,"key":"2.k","login":{"username":"2.u"}}]}`)
}

func TestExportKeysValueOfANewKeyIsNotWalked(t *testing.T) {
	wantUnknownExportKeys(t, plaintextExportForm,
		`{"items":[{"newObject":{"deeper":{"deepest":1}},"newArray":[{"x":1}]}]}`,
		unknownExportKey{Path: "items[].newArray", Count: 1},
		unknownExportKey{Path: "items[].newObject", Count: 1})
}

func TestExportKeysKnownKeyWithAnUnexpectedTypeIsNotWalked(t *testing.T) {
	wantUnknownExportKeys(t, plaintextExportForm,
		`{"folders":"not an array","items":[{"login":"not an object","fields":{"name":"not an array"}}, "not an object"]}`)
}

func TestExportKeysAbsentKnownKeyIsNoFailure(t *testing.T) {
	wantUnknownExportKeys(t, encryptedExportForm, `{}`)
	wantUnknownExportKeys(t, plaintextExportForm, `{"items":[{}]}`)
}
