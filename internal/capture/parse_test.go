package capture_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sercxanto/bw-takeout/internal/capture"
	ct "github.com/sercxanto/bw-takeout/internal/capture/capturetest"
)

func itemIn(t *testing.T, items []any, id string) map[string]any {
	t.Helper()
	for _, raw := range items {
		if m, ok := raw.(map[string]any); ok && m["id"] == id {
			return m
		}
	}
	t.Fatalf("no item %s", id)
	return nil
}

func encryptedItem(t *testing.T, c *capture.Capture, id string) capture.EncryptedItem {
	t.Helper()
	if c.Encrypted == nil {
		t.Fatalf("encrypted export rejected: %v", c.Errors)
	}
	for _, item := range c.Encrypted.Items {
		if item.ID == id {
			return item
		}
	}
	t.Fatalf("encrypted export has no item %s", id)
	return capture.EncryptedItem{}
}

func mustParse(t *testing.T, f *ct.Fixture) *capture.Capture {
	t.Helper()
	c := f.Capture(t)
	if len(c.Errors) != 0 {
		t.Fatalf("capture rejected: %v", c.Errors)
	}
	return c
}

func TestParseIntact(t *testing.T) {
	f := ct.Intact(t)
	c := mustParse(t, f)

	wantEncrypted := []capture.EncryptedItem{
		{ID: ct.ItemPasskeyLogin, Type: capture.TypeLogin, RevisionDate: ct.RevisionDate, Format: capture.FormatLegacy, PasskeyCount: 2},
		{ID: ct.ItemPlainLogin, Type: capture.TypeLogin, RevisionDate: ct.RevisionDate, Format: capture.FormatLegacy, PasskeyCount: 0},
		{ID: ct.ItemNote, Type: 2, RevisionDate: ct.RevisionDate, Format: capture.FormatLegacy, PasskeyCount: 0},
		{ID: ct.ItemArchivedLogin, Type: capture.TypeLogin, RevisionDate: ct.RevisionDate, Format: capture.FormatLegacy, PasskeyCount: 0},
	}
	if !reflect.DeepEqual(c.Encrypted.Items, wantEncrypted) {
		t.Errorf("encrypted items:\n got %+v\nwant %+v", c.Encrypted.Items, wantEncrypted)
	}

	if len(c.Plaintext.Items) != 4 {
		t.Fatalf("plaintext export: %d items, want 4", len(c.Plaintext.Items))
	}
	passkeys := c.Plaintext.Items[0].Passkeys
	if c.Plaintext.Items[0].ID != ct.ItemPasskeyLogin || len(passkeys) != 2 {
		t.Fatalf("first plaintext item %s with %d passkeys", c.Plaintext.Items[0].ID, len(passkeys))
	}
	for i, p := range passkeys {
		if p.KeyType != "public-key" || p.KeyAlgorithm != "ECDSA" || p.KeyCurve != "P-256" ||
			p.KeyValue == "" || p.CredentialID == "" || !p.HasRPID || !p.HasDiscoverable ||
			!p.HasCreationDate || len(p.InvalidFields) != 0 {
			t.Errorf("passkey %d: %+v", i, p)
		}
	}
	if passkeys[0].Counter != "0" || passkeys[1].Counter != "6" {
		t.Errorf("counters %q and %q, want 0 and 6", passkeys[0].Counter, passkeys[1].Counter)
	}
	for _, item := range c.Plaintext.Items {
		if item.RevisionDate != ct.RevisionDate {
			t.Errorf("plaintext item %s: revision date %q", item.ID, item.RevisionDate)
		}
	}
	for _, item := range c.Plaintext.Items[1:] {
		if len(item.Passkeys) != 0 || item.OrganizationID != "" {
			t.Errorf("plaintext item %s: %+v", item.ID, item)
		}
	}

	wantList := []capture.ListedItem{
		{ID: ct.ItemPasskeyLogin, RevisionDate: ct.RevisionDate, AttachmentIDs: []string{ct.AttachmentFirst, ct.AttachmentSecond}},
		{ID: ct.ItemPlainLogin, RevisionDate: ct.RevisionDate},
		{ID: ct.ItemNote, RevisionDate: ct.RevisionDate},
	}
	if !reflect.DeepEqual(c.List.Items, wantList) {
		t.Errorf("listed items:\n got %+v\nwant %+v", c.List.Items, wantList)
	}
	wantArchived := []capture.ListedItem{
		{ID: ct.ItemArchivedLogin, RevisionDate: ct.RevisionDate, AttachmentIDs: []string{ct.AttachmentArchived}},
	}
	if !reflect.DeepEqual(c.ArchivedList.Items, wantArchived) {
		t.Errorf("archived listed items:\n got %+v\nwant %+v", c.ArchivedList.Items, wantArchived)
	}
	if len(c.Downloads) != 3 || c.DuplicateDownloads != nil {
		t.Errorf("downloads %d, duplicates %v", len(c.Downloads), c.DuplicateDownloads)
	}
	for _, dup := range [][]string{c.Plaintext.DuplicateIDs, c.Encrypted.DuplicateIDs, c.List.DuplicateIDs, c.ArchivedList.DuplicateIDs} {
		if dup != nil {
			t.Errorf("duplicates in the intact fixture: %v", dup)
		}
	}
}

// The model keeps no decrypted value beyond what the passkey checks need.
// RevisionDate is item metadata in clear in every document, also in the
// encrypted export.
func TestModelHoldsNoOtherDecryptedField(t *testing.T) {
	allowed := map[string][]string{
		"PlaintextItem": {"ID", "OrganizationID", "RevisionDate", "Passkeys"},
		"Passkey": {"CredentialID", "KeyType", "KeyAlgorithm", "KeyCurve", "KeyValue", "Counter",
			"HasRPID", "HasDiscoverable", "HasCreationDate", "InvalidFields"},
		"ListedItem":    {"ID", "OrganizationID", "RevisionDate", "AttachmentIDs"},
		"EncryptedItem": {"ID", "Type", "OrganizationID", "RevisionDate", "Format", "PasskeyCount"},
		// FileNames is the one decrypted value kept outside the passkey
		// checks, for the manifest only (design D5 of capture-collection).
		"ItemList": {"Items", "DuplicateIDs", "DuplicateAttachments", "FileNames"},
	}
	for name, typ := range map[string]reflect.Type{
		"ItemList":      reflect.TypeOf(capture.ItemList{}),
		"PlaintextItem": reflect.TypeOf(capture.PlaintextItem{}),
		"Passkey":       reflect.TypeOf(capture.Passkey{}),
		"ListedItem":    reflect.TypeOf(capture.ListedItem{}),
		"EncryptedItem": reflect.TypeOf(capture.EncryptedItem{}),
	} {
		var got []string
		for i := 0; i < typ.NumField(); i++ {
			got = append(got, typ.Field(i).Name)
		}
		if !reflect.DeepEqual(got, allowed[name]) {
			t.Errorf("%s fields = %v, want %v", name, got, allowed[name])
		}
	}
}

func TestParseItemFormats(t *testing.T) {
	cases := []struct {
		name   string
		change func(t *testing.T, item map[string]any)
		want   capture.Format
		count  int
	}{
		{
			name:   "legacy login with passkeys",
			change: func(t *testing.T, item map[string]any) {},
			want:   capture.FormatLegacy, count: 2,
		},
		{
			name: "legacy login without fido2Credentials key",
			change: func(t *testing.T, item map[string]any) {
				delete(item["login"].(map[string]any), "fido2Credentials")
			},
			want: capture.FormatLegacy, count: 0,
		},
		{
			name: "legacy login with fido2Credentials null",
			change: func(t *testing.T, item map[string]any) {
				item["login"].(map[string]any)["fido2Credentials"] = nil
			},
			want: capture.FormatLegacy, count: 0,
		},
		{
			name: "legacy login with data null",
			change: func(t *testing.T, item map[string]any) {
				item["data"] = nil
			},
			want: capture.FormatLegacy, count: 2,
		},
		{
			name: "blob item",
			change: func(t *testing.T, item map[string]any) {
				seal(item, ct.BlobData)
			},
			want: capture.FormatBlob,
		},
		{
			name: "blob item with name and type object null",
			change: func(t *testing.T, item map[string]any) {
				seal(item, ct.BlobData)
				item["name"] = nil
				item["login"] = nil
			},
			want: capture.FormatBlob,
		},
		{
			name: "unrecognized sealed data",
			change: func(t *testing.T, item map[string]any) {
				seal(item, ct.UnknownSealedData)
			},
			want: capture.FormatUnknown,
		},
		{
			name: "legacy content plus data without the blob marker",
			change: func(t *testing.T, item map[string]any) {
				item["data"] = ct.UnknownSealedData
			},
			want: capture.FormatUnknown,
		},
		{
			name: "blob marker combined with legacy content",
			change: func(t *testing.T, item map[string]any) {
				item["data"] = ct.BlobData
			},
			want: capture.FormatUnknown,
		},
		{
			name: "blob marker with a name but no type object",
			change: func(t *testing.T, item map[string]any) {
				seal(item, ct.BlobData)
				item["name"] = "2.x|y|z"
			},
			want: capture.FormatUnknown,
		},
		{
			name: "data is not a string",
			change: func(t *testing.T, item map[string]any) {
				seal(item, ct.BlobData)
				item["data"] = map[string]any{"format_version": 1}
			},
			want: capture.FormatUnknown,
		},
		{
			name: "unknown item type",
			change: func(t *testing.T, item map[string]any) {
				item["type"] = 99
			},
			want: capture.FormatUnknown,
		},
		{
			name: "legacy item without name",
			change: func(t *testing.T, item map[string]any) {
				delete(item, "name")
			},
			want: capture.FormatUnknown,
		},
		{
			name: "legacy login without login object",
			change: func(t *testing.T, item map[string]any) {
				delete(item, "login")
			},
			want: capture.FormatUnknown,
		},
		{
			name: "passkey list is not an array",
			change: func(t *testing.T, item map[string]any) {
				item["login"].(map[string]any)["fido2Credentials"] = "2.x|y|z"
			},
			want: capture.FormatUnknown,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := ct.Intact(t)
			tc.change(t, itemIn(t, f.EncryptedItems(), ct.ItemPasskeyLogin))
			got := encryptedItem(t, mustParse(t, f), ct.ItemPasskeyLogin)
			if got.Format != tc.want || got.PasskeyCount != tc.count {
				t.Errorf("format %s with %d passkeys, want %s with %d", got.Format, got.PasskeyCount, tc.want, tc.count)
			}
		})
	}
}

// seal replaces the legacy content of an encrypted item with a data string.
func seal(item map[string]any, data string) {
	for _, key := range []string{"name", "notes", "fields", "login", "passwordHistory"} {
		delete(item, key)
	}
	item["data"] = data
}

func TestParseFixtureVariantFormats(t *testing.T) {
	for name, want := range map[string]capture.Format{
		ct.BlobLoginItem:        capture.FormatBlob,
		ct.UnrecognizedItemForm: capture.FormatUnknown,
	} {
		got := encryptedItem(t, mustParse(t, ct.VariantByName(t, name).Build(t)), ct.ItemPasskeyLogin)
		if got.Format != want {
			t.Errorf("%s: format %s, want %s", name, got.Format, want)
		}
	}
}

func TestParseNonLoginBlobItem(t *testing.T) {
	f := ct.Intact(t)
	note := itemIn(t, f.EncryptedItems(), ct.ItemNote)
	for _, key := range []string{"name", "notes", "fields", "secureNote"} {
		delete(note, key)
	}
	note["data"] = ct.BlobData
	got := encryptedItem(t, mustParse(t, f), ct.ItemNote)
	if got.Format != capture.FormatBlob || got.Type != 2 {
		t.Errorf("note: %+v", got)
	}
}

// The fixture writes the optional keys of one item as null. Setting every
// optional key of every item to null parses the same as leaving it out.
func TestParseOptionalKeysAsNull(t *testing.T) {
	base := mustParse(t, ct.Intact(t))

	f := ct.Intact(t)
	for _, items := range [][]any{f.PlaintextItems(), f.EncryptedItems(), f.ItemList, f.ArchivedItemList} {
		for _, raw := range items {
			item := raw.(map[string]any)
			for _, key := range []string{"organizationId", "folderId", "deletedDate", "archivedDate", "data"} {
				if _, ok := item[key]; !ok {
					item[key] = nil
				}
			}
			if a, ok := item["attachments"].([]any); ok && len(a) == 0 {
				item["attachments"] = nil
			}
		}
	}
	for _, raw := range f.PlaintextItems() {
		for _, p := range passkeyMaps(raw) {
			p["userHandle"] = nil
			p["userName"] = nil
			p["rpName"] = nil
			p["userDisplayName"] = nil
		}
	}
	plainLogin := itemIn(t, f.EncryptedItems(), ct.ItemPlainLogin)["login"].(map[string]any)
	plainLogin["fido2Credentials"] = nil

	got := mustParse(t, f)
	if !reflect.DeepEqual(got.Encrypted, base.Encrypted) || !reflect.DeepEqual(got.List, base.List) ||
		!reflect.DeepEqual(got.ArchivedList, base.ArchivedList) {
		t.Errorf("null keys changed the parsed encrypted export or an item list")
	}
	if len(got.Plaintext.Items) != len(base.Plaintext.Items) {
		t.Fatal("null keys changed the number of plaintext items")
	}
	for i := range got.Plaintext.Items {
		g, b := got.Plaintext.Items[i], base.Plaintext.Items[i]
		if g.ID != b.ID || g.OrganizationID != b.OrganizationID || len(g.Passkeys) != len(b.Passkeys) {
			t.Errorf("item %s differs after null keys", g.ID)
		}
	}
}

func passkeyMaps(raw any) []map[string]any {
	login, ok := raw.(map[string]any)["login"].(map[string]any)
	if !ok {
		return nil
	}
	list, _ := login["fido2Credentials"].([]any)
	out := make([]map[string]any, 0, len(list))
	for _, p := range list {
		out = append(out, p.(map[string]any))
	}
	return out
}

func TestParsePasskeyFields(t *testing.T) {
	f := ct.Intact(t)
	ps := passkeyMaps(itemIn(t, f.PlaintextItems(), ct.ItemPasskeyLogin))
	ps[0]["counter"] = json.Number("6")
	ps[0]["discoverable"] = false
	ps[1]["keyValue"] = 42
	ps[1]["counter"] = []any{}
	ps[1]["discoverable"] = 1
	delete(ps[1], "rpId")
	ps[1]["creationDate"] = ""

	c := mustParse(t, f)
	got := c.Plaintext.Items[0].Passkeys
	if got[0].Counter != "6" || !got[0].HasDiscoverable || len(got[0].InvalidFields) != 0 {
		t.Errorf("first passkey: %+v", got[0])
	}
	want := []string{"counter", "discoverable", "keyValue"}
	if !reflect.DeepEqual(got[1].InvalidFields, want) {
		t.Errorf("invalid fields = %v, want %v", got[1].InvalidFields, want)
	}
	if got[1].KeyValue != "" || got[1].HasRPID || got[1].HasCreationDate || got[1].HasDiscoverable {
		t.Errorf("second passkey: %+v", got[1])
	}
}

func TestRejectWrongDocumentForms(t *testing.T) {
	passwordProtected := []byte(`{"encrypted":true,"passwordProtected":true,"salt":"c2FsdA==","kdfType":0,` +
		`"kdfIterations":600000,"encKeyValidation_DO_NOT_EDIT":"2.a|b|c","data":"2.a|b|c"}`)

	cases := []struct {
		name    string
		change  func(t *testing.T, f *ct.Fixture, in *capture.Input)
		doc     capture.Document
		problem capture.Problem
	}{
		{
			name:   "item list is not valid JSON",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) { in.ItemList = []byte(`[{"id":`) },
			doc:    capture.ItemListDocument, problem: capture.ProblemInvalidJSON,
		},
		{
			name:   "archived item list is not valid JSON",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) { in.ArchivedItemList = []byte(`[{"id":`) },
			doc:    capture.ArchivedItemListDocument, problem: capture.ProblemInvalidJSON,
		},
		{
			name:   "archived item list is absent",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) { in.ArchivedItemList = nil },
			doc:    capture.ArchivedItemListDocument, problem: capture.ProblemInvalidJSON,
		},
		{
			name: "archived item list wrapped in the BW_RESPONSE envelope",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				in.ArchivedItemList = []byte(`{"success":true,"data":{"object":"list","data":[]}}`)
			},
			doc: capture.ArchivedItemListDocument, problem: capture.ProblemResponseEnvelope,
		},
		{
			name: "archived item without ID",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				in.ArchivedItemList = []byte(`[{"name":"x"}]`)
			},
			doc: capture.ArchivedItemListDocument, problem: capture.ProblemMalformedItem,
		},
		{
			name: "plaintext export with trailing data",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				in.PlaintextExport = append(in.PlaintextExport, []byte(` {}`)...)
			},
			doc: capture.PlaintextExportDocument, problem: capture.ProblemInvalidJSON,
		},
		{
			name: "encrypted export is empty",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				in.EncryptedExport = nil
			},
			doc: capture.EncryptedExportDocument, problem: capture.ProblemInvalidJSON,
		},
		{
			name: "plaintext export marked as encrypted",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				in.PlaintextExport = in.EncryptedExport
			},
			doc: capture.PlaintextExportDocument, problem: capture.ProblemMarkedEncrypted,
		},
		{
			name: "plaintext export without encrypted marker",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				delete(f.PlaintextExport, "encrypted")
				in.PlaintextExport = f.PlaintextExportJSON(t)
			},
			doc: capture.PlaintextExportDocument, problem: capture.ProblemWrongForm,
		},
		{
			name: "plaintext export supplied as encrypted export",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				in.EncryptedExport = in.PlaintextExport
			},
			doc: capture.EncryptedExportDocument, problem: capture.ProblemNotMarkedEncrypted,
		},
		{
			name: "encrypted export without key validation",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				delete(f.EncryptedExport, "encKeyValidation_DO_NOT_EDIT")
				in.EncryptedExport = f.EncryptedExportJSON(t)
			},
			doc: capture.EncryptedExportDocument, problem: capture.ProblemNotAccountBound,
		},
		{
			name: "encrypted export with top-level data",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				f.EncryptedExport["data"] = "2.a|b|c"
				in.EncryptedExport = f.EncryptedExportJSON(t)
			},
			doc: capture.EncryptedExportDocument, problem: capture.ProblemNotAccountBound,
		},
		{
			name: "password-protected export supplied as encrypted export",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				in.EncryptedExport = passwordProtected
			},
			doc: capture.EncryptedExportDocument, problem: capture.ProblemPasswordProtected,
		},
		{
			name: "password-protected export supplied as plaintext export",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				in.PlaintextExport = passwordProtected
			},
			doc: capture.PlaintextExportDocument, problem: capture.ProblemPasswordProtected,
		},
		{
			name: "item list wrapped in the BW_RESPONSE envelope",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				in.ItemList = []byte(`{"success":true,"data":{"object":"list","data":` + string(in.ItemList) + `}}`)
			},
			doc: capture.ItemListDocument, problem: capture.ProblemResponseEnvelope,
		},
		{
			name: "item list is an object",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				in.ItemList = []byte(`{"items":[]}`)
			},
			doc: capture.ItemListDocument, problem: capture.ProblemWrongForm,
		},
		{
			name: "plaintext item without ID",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				delete(itemIn(t, f.PlaintextItems(), ct.ItemNote), "id")
				in.PlaintextExport = f.PlaintextExportJSON(t)
			},
			doc: capture.PlaintextExportDocument, problem: capture.ProblemMalformedItem,
		},
		{
			name: "attachment without ID",
			change: func(t *testing.T, f *ct.Fixture, in *capture.Input) {
				a := itemIn(t, f.ItemList, ct.ItemPasskeyLogin)["attachments"].([]any)
				delete(a[0].(map[string]any), "id")
				in.ItemList = f.ItemListJSON(t)
			},
			doc: capture.ItemListDocument, problem: capture.ProblemMalformedItem,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := ct.Intact(t)
			in := f.Input(t)
			tc.change(t, f, &in)
			c := capture.Parse(in)
			if len(c.Errors) != 1 {
				t.Fatalf("errors = %v, want exactly one", c.Errors)
			}
			e := c.Errors[0]
			if e.Document != tc.doc || e.Problem != tc.problem {
				t.Errorf("error = %v, want %s: %s", e, tc.doc, tc.problem)
			}
			switch tc.doc {
			case capture.PlaintextExportDocument:
				if c.Plaintext != nil {
					t.Error("rejected plaintext export is not nil")
				}
			case capture.EncryptedExportDocument:
				if c.Encrypted != nil {
					t.Error("rejected encrypted export is not nil")
				}
			case capture.ItemListDocument:
				if c.List != nil {
					t.Error("rejected item list is not nil")
				}
			case capture.ArchivedItemListDocument:
				if c.ArchivedList != nil {
					t.Error("rejected archived item list is not nil")
				}
			}
		})
	}
}

func TestDocumentErrorCarriesNoContent(t *testing.T) {
	_, err := capture.ParseItemList([]byte(`[{"id":"x","name":"` + ct.Marker + `"`))
	var de *capture.DocumentError
	if !errors.As(err, &de) {
		t.Fatalf("error %v is not a DocumentError", err)
	}
	if got := err.Error(); got != "item_list: invalid_json" {
		t.Errorf("message = %q", got)
	}
}

func TestDuplicateItemIDs(t *testing.T) {
	t.Run("plaintext export", func(t *testing.T) {
		c := mustParse(t, ct.VariantByName(t, ct.DuplicateID).Build(t))
		if !reflect.DeepEqual(c.Plaintext.DuplicateIDs, []string{ct.ItemNote}) {
			t.Errorf("duplicates = %v", c.Plaintext.DuplicateIDs)
		}
		if len(c.Plaintext.Items) != 5 {
			t.Errorf("%d items, want the duplicate kept", len(c.Plaintext.Items))
		}
	})
	t.Run("encrypted export", func(t *testing.T) {
		f := ct.Intact(t)
		f.EncryptedExport["items"] = append(f.EncryptedItems(), itemIn(t, f.EncryptedItems(), ct.ItemPlainLogin))
		c := mustParse(t, f)
		if !reflect.DeepEqual(c.Encrypted.DuplicateIDs, []string{ct.ItemPlainLogin}) {
			t.Errorf("duplicates = %v", c.Encrypted.DuplicateIDs)
		}
	})
	t.Run("item list", func(t *testing.T) {
		f := ct.Intact(t)
		f.ItemList = append(f.ItemList, itemIn(t, f.ItemList, ct.ItemPasskeyLogin))
		c := mustParse(t, f)
		if !reflect.DeepEqual(c.List.DuplicateIDs, []string{ct.ItemPasskeyLogin}) {
			t.Errorf("duplicates = %v", c.List.DuplicateIDs)
		}
		// The repeated item repeats its attachments. That is a duplicate
		// item, not a duplicate attachment.
		if c.List.DuplicateAttachments != nil {
			t.Errorf("duplicate attachments = %v", c.List.DuplicateAttachments)
		}
	})
}

func TestDuplicateAttachmentPairs(t *testing.T) {
	t.Run("item list", func(t *testing.T) {
		f := ct.Intact(t)
		item := itemIn(t, f.ItemList, ct.ItemPasskeyLogin)
		attachments := item["attachments"].([]any)
		item["attachments"] = append(attachments, attachments[1])
		c := mustParse(t, f)
		want := []capture.AttachmentRef{{ItemID: ct.ItemPasskeyLogin, AttachmentID: ct.AttachmentSecond}}
		if !reflect.DeepEqual(c.List.DuplicateAttachments, want) {
			t.Errorf("duplicate attachments = %v", c.List.DuplicateAttachments)
		}
	})
	t.Run("downloads", func(t *testing.T) {
		f := ct.Intact(t)
		in := f.Input(t)
		in.Downloads = append(in.Downloads, in.Downloads[0], in.Downloads[0])
		c := capture.Parse(in)
		want := []capture.AttachmentRef{{ItemID: ct.ItemPasskeyLogin, AttachmentID: ct.AttachmentFirst}}
		if !reflect.DeepEqual(c.DuplicateDownloads, want) {
			t.Errorf("duplicate downloads = %v", c.DuplicateDownloads)
		}
	})
}

// The archived item list is parsed by the same rules as the default list,
// and every rejection names the archived list (design D1 of
// archived-item-list).
func TestParseArchivedItemList(t *testing.T) {
	t.Run("valid archived list", func(t *testing.T) {
		c := mustParse(t, ct.Intact(t))
		if c.ArchivedList == nil || len(c.ArchivedList.Items) != 1 || c.ArchivedList.Items[0].ID != ct.ItemArchivedLogin {
			t.Errorf("archived list = %+v", c.ArchivedList)
		}
		for _, item := range c.List.Items {
			if item.ID == ct.ItemArchivedLogin {
				t.Error("default list holds the archived item")
			}
		}
	})
	t.Run("empty list", func(t *testing.T) {
		list, err := capture.ParseArchivedItemList([]byte(`[]`))
		if err != nil || list == nil || len(list.Items) != 0 {
			t.Errorf("list = %+v, err = %v", list, err)
		}
	})
	for name, raw := range map[string][]byte{
		"invalid JSON":      []byte(`[{"id":`),
		"zero-length input": {},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := capture.ParseArchivedItemList(raw)
			var de *capture.DocumentError
			if !errors.As(err, &de) || de.Document != capture.ArchivedItemListDocument || de.Problem != capture.ProblemInvalidJSON {
				t.Errorf("error = %v, want archived_item_list: invalid_json", err)
			}
			in := ct.Intact(t).Input(t)
			in.ArchivedItemList = raw
			c := capture.Parse(in)
			if len(c.Errors) != 1 || c.Errors[0].Document != capture.ArchivedItemListDocument || c.ArchivedList != nil {
				t.Errorf("errors = %v, archived list = %v", c.Errors, c.ArchivedList)
			}
		})
	}
	t.Run("duplicate ID", func(t *testing.T) {
		c := mustParse(t, ct.VariantByName(t, ct.ArchivedListDuplicateID).Build(t))
		if !reflect.DeepEqual(c.ArchivedList.DuplicateIDs, []string{ct.ItemArchivedLogin}) {
			t.Errorf("archived duplicates = %v", c.ArchivedList.DuplicateIDs)
		}
		if c.List.DuplicateIDs != nil {
			t.Errorf("default list duplicates = %v", c.List.DuplicateIDs)
		}
	})
}

// The decryption error counts reach the capture unchanged (design D9 of
// capture-collection).
func TestParseCopiesDecryptionErrors(t *testing.T) {
	t.Run("counts given", func(t *testing.T) {
		in := ct.Intact(t).Input(t)
		in.DecryptionErrors = capture.DecryptionErrors{PlaintextExport: 3, EncryptedExport: 1, ItemList: 4, ArchivedItemList: 2}
		in.Downloads[0].DecryptionErrors = 5
		c := capture.Parse(in)
		if c.DecryptionErrors != in.DecryptionErrors {
			t.Errorf("counts = %+v, want %+v", c.DecryptionErrors, in.DecryptionErrors)
		}
		if c.Downloads[0].DecryptionErrors != 5 || c.Downloads[1].DecryptionErrors != 0 {
			t.Errorf("download counts = %d and %d, want 5 and 0", c.Downloads[0].DecryptionErrors, c.Downloads[1].DecryptionErrors)
		}
	})
	t.Run("no counts", func(t *testing.T) {
		f := ct.Intact(t)
		withCounts := f.Input(t)
		withCounts.DecryptionErrors = capture.DecryptionErrors{}
		got, want := capture.Parse(withCounts), capture.Parse(f.Input(t))
		if !reflect.DeepEqual(got, want) {
			t.Errorf("capture with zero counts differs:\n got %+v\nwant %+v", got, want)
		}
		if got.DecryptionErrors != (capture.DecryptionErrors{}) || len(got.Errors) != 0 {
			t.Errorf("counts = %+v, errors = %v", got.DecryptionErrors, got.Errors)
		}
	})
}

// The item list keeps the file name of every attachment for the manifest
// (design D5 of capture-collection).
func TestParseAttachmentFileNames(t *testing.T) {
	first := capture.AttachmentRef{ItemID: ct.ItemPasskeyLogin, AttachmentID: ct.AttachmentFirst}
	second := capture.AttachmentRef{ItemID: ct.ItemPasskeyLogin, AttachmentID: ct.AttachmentSecond}
	attachmentsOf := func(t *testing.T, f *ct.Fixture) []any {
		return itemIn(t, f.ItemList, ct.ItemPasskeyLogin)["attachments"].([]any)
	}

	t.Run("two attachments with the same name", func(t *testing.T) {
		c := mustParse(t, ct.Intact(t))
		want := map[capture.AttachmentRef]string{first: ct.AttachmentFileName, second: ct.AttachmentFileName}
		if !reflect.DeepEqual(c.List.FileNames, want) {
			t.Errorf("file names = %v, want %v", c.List.FileNames, want)
		}
		archived := capture.AttachmentRef{ItemID: ct.ItemArchivedLogin, AttachmentID: ct.AttachmentArchived}
		if got, ok := c.ArchivedList.FileNames[archived]; !ok || got != ct.AttachmentFileName {
			t.Errorf("archived file name = %q, %v", got, ok)
		}
	})
	t.Run("missing file name", func(t *testing.T) {
		f := ct.Intact(t)
		delete(attachmentsOf(t, f)[0].(map[string]any), "fileName")
		c := mustParse(t, f)
		if got, ok := c.List.FileNames[first]; !ok || got != "" {
			t.Errorf("file name = %q, %v, want an empty name", got, ok)
		}
	})
	t.Run("numeric file name", func(t *testing.T) {
		f := ct.Intact(t)
		attachmentsOf(t, f)[0].(map[string]any)["fileName"] = 7
		c := mustParse(t, f)
		if got, ok := c.List.FileNames[first]; !ok || got != "" {
			t.Errorf("file name = %q, %v, want an empty name", got, ok)
		}
		if len(c.List.Items) != 3 {
			t.Errorf("listed items = %d, want 3", len(c.List.Items))
		}
	})
	t.Run("duplicate ID pair", func(t *testing.T) {
		f := ct.Intact(t)
		item := itemIn(t, f.ItemList, ct.ItemPasskeyLogin)
		repeated := map[string]any{"id": ct.AttachmentSecond, "fileName": "other-name.txt"}
		item["attachments"] = append(attachmentsOf(t, f), repeated)
		c := mustParse(t, f)
		if got := c.List.FileNames[second]; got != ct.AttachmentFileName {
			t.Errorf("file name = %q, want the first occurrence %q", got, ct.AttachmentFileName)
		}
		if len(c.List.FileNames) != 2 {
			t.Errorf("file names = %v", c.List.FileNames)
		}
	})
}

// One function decides which attachments are expected (design D6 of
// capture-collection and of organization-export).
func TestScopedAttachments(t *testing.T) {
	ref := func(item, attachment string) capture.AttachmentRef {
		return capture.AttachmentRef{ItemID: item, AttachmentID: attachment}
	}
	list := func(items ...capture.ListedItem) *capture.ItemList {
		return &capture.ItemList{Items: items}
	}
	personal := capture.ListedItem{ID: "item-b", AttachmentIDs: []string{"att-2", "att-1"}}
	organization := capture.ListedItem{ID: "item-org", OrganizationID: "org-1", AttachmentIDs: []string{"att-9"}}
	other := capture.ListedItem{ID: "item-other", OrganizationID: "org-2", AttachmentIDs: []string{"att-8"}}
	archived := capture.ListedItem{ID: "item-a", AttachmentIDs: []string{"att-3"}}

	for _, tc := range []struct {
		name   string
		chosen []string
		lists  []*capture.ItemList
		want   []capture.AttachmentRef
	}{
		{
			name:  "pair in both lists",
			lists: []*capture.ItemList{list(personal), list(personal)},
			want:  []capture.AttachmentRef{ref("item-b", "att-2"), ref("item-b", "att-1")},
		},
		{
			name:  "organization item not chosen",
			lists: []*capture.ItemList{list(organization, personal)},
			want:  []capture.AttachmentRef{ref("item-b", "att-2"), ref("item-b", "att-1")},
		},
		{
			name: "duplicate within one list",
			lists: []*capture.ItemList{list(
				capture.ListedItem{ID: "item-b", AttachmentIDs: []string{"att-1", "att-1"}}, personal)},
			want: []capture.AttachmentRef{ref("item-b", "att-1"), ref("item-b", "att-2")},
		},
		{
			name:  "nil list",
			lists: []*capture.ItemList{nil, list(archived), nil},
			want:  []capture.AttachmentRef{ref("item-a", "att-3")},
		},
		{
			name:  "order of the result",
			lists: []*capture.ItemList{list(personal), list(archived)},
			want:  []capture.AttachmentRef{ref("item-b", "att-2"), ref("item-b", "att-1"), ref("item-a", "att-3")},
		},
		{
			name:  "no lists",
			lists: nil,
			want:  nil,
		},
		{
			name:   "chosen organization in both lists",
			chosen: []string{"org-1"},
			lists:  []*capture.ItemList{list(personal, organization, other), list(organization, archived)},
			want: []capture.AttachmentRef{
				ref("item-b", "att-2"), ref("item-b", "att-1"), ref("item-org", "att-9"), ref("item-a", "att-3"),
			},
		},
		{
			name:   "other organization left out",
			chosen: []string{"org-1"},
			lists:  []*capture.ItemList{list(other)},
			want:   nil,
		},
		{
			name:   "two chosen organizations",
			chosen: []string{"org-2", "org-1"},
			lists:  []*capture.ItemList{list(organization, other)},
			want:   []capture.AttachmentRef{ref("item-org", "att-9"), ref("item-other", "att-8")},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := capture.ScopedAttachments(tc.chosen, tc.lists...)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}

	t.Run("intact fixture", func(t *testing.T) {
		c := mustParse(t, ct.Intact(t))
		got := capture.ScopedAttachments(nil, c.List, c.ArchivedList)
		want := []capture.AttachmentRef{
			ref(ct.ItemPasskeyLogin, ct.AttachmentFirst),
			ref(ct.ItemPasskeyLogin, ct.AttachmentSecond),
			ref(ct.ItemArchivedLogin, ct.AttachmentArchived),
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
}

// The parsers keep revisionDate raw and never require it (design D4 of
// organization-export).
func TestRevisionDateIsNotRequired(t *testing.T) {
	for name, value := range map[string]any{"absent": nil, "number": json.Number("5"), "object": map[string]any{}} {
		t.Run(name, func(t *testing.T) {
			f := ct.Intact(t)
			for _, items := range [][]any{f.PlaintextItems(), f.EncryptedItems(), f.ItemList} {
				item := itemIn(t, items, ct.ItemPlainLogin)
				if value == nil {
					delete(item, "revisionDate")
				} else {
					item["revisionDate"] = value
				}
			}
			c := mustParse(t, f)
			for _, got := range []string{
				encryptedItem(t, c, ct.ItemPlainLogin).RevisionDate,
				c.Plaintext.Items[1].RevisionDate,
				c.List.Items[1].RevisionDate,
			} {
				if got != "" {
					t.Errorf("revision date %q, want empty", got)
				}
			}
		})
	}
}

const testOrganization = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"

// organizationDocuments turns the personal exports of the intact fixture
// into the form of an organization export: collections in place of
// folders, and every item of the organization.
func organizationDocuments(t *testing.T) (plain, sealed []byte) {
	t.Helper()
	f := ct.Intact(t)
	for _, doc := range []map[string]any{f.PlaintextExport, f.EncryptedExport} {
		delete(doc, "folders")
		doc["collections"] = []any{map[string]any{"id": "c0000000-0000-4000-8000-000000000001", "organizationId": testOrganization, "name": "2.x|y|z"}}
		for _, raw := range doc["items"].([]any) {
			item := raw.(map[string]any)
			item["organizationId"] = testOrganization
			item["collectionIds"] = []any{"c0000000-0000-4000-8000-000000000001"}
			delete(item, "folderId")
		}
	}
	return f.PlaintextExportJSON(t), f.EncryptedExportJSON(t)
}

func TestParseOrganizationExports(t *testing.T) {
	plain, sealed := organizationDocuments(t)
	c := capture.Parse(capture.Input{
		Organizations: []capture.OrganizationInput{{
			ID: testOrganization, PlaintextExport: plain, EncryptedExport: sealed,
			DecryptionErrors: capture.OrganizationDecryptionErrors{PlaintextExport: 2},
		}},
	})
	for _, e := range c.Errors {
		if e.OrganizationID != "" {
			t.Errorf("organization document rejected: %v", e)
		}
	}
	if len(c.Organizations) != 1 {
		t.Fatalf("%d organizations", len(c.Organizations))
	}
	o := c.Organizations[0]
	if o.ID != testOrganization || o.Plaintext == nil || o.Encrypted == nil || o.DecryptionErrors.PlaintextExport != 2 {
		t.Fatalf("organization %+v", o)
	}
	if len(o.Plaintext.Items) != 4 || len(o.Encrypted.Items) != 4 {
		t.Errorf("%d and %d items", len(o.Plaintext.Items), len(o.Encrypted.Items))
	}
	for _, item := range o.Encrypted.Items {
		if item.OrganizationID != testOrganization || item.RevisionDate != ct.RevisionDate || item.Format != capture.FormatLegacy {
			t.Errorf("encrypted item %+v", item)
		}
	}
	if o.Plaintext.Items[0].OrganizationID != testOrganization || len(o.Plaintext.Items[0].Passkeys) != 2 {
		t.Errorf("plaintext item %+v", o.Plaintext.Items[0])
	}
}

func TestRejectedOrganizationExports(t *testing.T) {
	plain, sealed := organizationDocuments(t)
	protected := []byte(`{"encrypted":true,"passwordProtected":true,"salt":"x","kdfType":0,"kdfIterations":600000,"encKeyValidation_DO_NOT_EDIT":"2.x|y|z","data":"2.x|y|z"}`)
	for _, tc := range []struct {
		name         string
		plain, enc   []byte
		wantDocument capture.Document
		wantProblem  capture.Problem
	}{
		{"password-protected encrypted export", plain, protected, capture.OrganizationEncryptedExportDocument, capture.ProblemPasswordProtected},
		{"absent encrypted export", plain, nil, capture.OrganizationEncryptedExportDocument, capture.ProblemInvalidJSON},
		{"absent plaintext export", nil, sealed, capture.OrganizationPlaintextExportDocument, capture.ProblemInvalidJSON},
		{"encrypted export as plaintext", sealed, sealed, capture.OrganizationPlaintextExportDocument, capture.ProblemMarkedEncrypted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := capture.Parse(capture.Input{Organizations: []capture.OrganizationInput{{ID: testOrganization, PlaintextExport: tc.plain, EncryptedExport: tc.enc}}})
			var found *capture.DocumentError
			for _, e := range c.Errors {
				if e.OrganizationID != "" {
					if found != nil {
						t.Errorf("second organization error %v", e)
					}
					found = e
				}
			}
			if found == nil || found.Document != tc.wantDocument || found.Problem != tc.wantProblem || found.OrganizationID != testOrganization {
				t.Fatalf("got %+v", found)
			}
			if !strings.Contains(found.Error(), testOrganization) {
				t.Errorf("error text %q lacks the organization ID", found.Error())
			}
			o := c.Organizations[0]
			if (tc.wantDocument == capture.OrganizationEncryptedExportDocument) != (o.Encrypted == nil) ||
				(tc.wantDocument == capture.OrganizationPlaintextExportDocument) != (o.Plaintext == nil) {
				t.Errorf("parsed documents %+v", o)
			}
		})
	}
	for _, e := range capture.Parse(capture.Input{}).Errors {
		if e.OrganizationID != "" {
			t.Errorf("personal document error with an organization: %v", e)
		}
	}
}
