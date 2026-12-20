# Test Strategy

For the first change, define a known synthetic reference inventory outside the CLI's view. Verify two passkeys with different keys and counters, then simulate a missing credential, a missing key, and an equal count with swapped content. Download two attachments with the same name but different IDs and bytes. Make one individual download fail and check that no silent success results.

Further cases: stale local state, a restricted organization role, interrupted encryption, and two concurrent runs with the same target. Existing archives must stay byte-identical. For offline recovery, decrypt without network access and compare the contents with the reference inventory. Report mock, SDK test and authenticated end-to-end test separately. Concurrent runs, interrupted writing and offline decryption are tested with synthetic data, see [archive and publishing tests](#archive-and-publishing-tests). Stale local state is tested against the fake `bw`. Organization roles are tested against the fake `bw` for owner, admin, user and the other roles, and for admin and user against Vaultwarden 1.37.4 in the [organization scenario](#vaultwarden-tests), which is also the live vault test; an owner run against Vaultwarden is not part of it, and Bitwarden Cloud is not tested.

## Synthetic Capture Fixtures

The package `internal/capture/capturetest` builds one capture of a personal vault in memory: the plaintext export, the account-bound encrypted export, the default item list, the archived item list and the content of each attachment. The tests read no file and start no process.

**Evidence level: mock.** The document shapes were derived from the source of `bitwarden/clients` at commit `91214c3b978edb5496a32a946451960fe7d44531` (CLI 2026.10.1) and compared with the installed 2026.10.1 bundle. The [code notes of 24 November 2026](../research/bw-cli-code-notes-2026-11-24.md) found the same shapes and keys in the source and the bundle of 2026.11.1, and the [code notes of 19 December 2026](../research/bw-cli-code-notes-2026-12-19.md#export-keys) found one more key of a login, `httpAuthenticationEnabled`, and passkeys on P-384 in 2026.11.2. The fixtures are not taken from a live capture, and no test runs against one. The package documentation of `internal/capture` lists every recognized field with a link to its source, and it names what the code does not settle, for example whether an empty key is left out or written as null. The legacy shapes of the account-bound encrypted export, the plaintext export and the item list match the [Vaultwarden live probe of 14 November 2026](../research/vaultwarden-live-probe-2026-11-14.md), by comparison of the report with the parser; blob items, Bitwarden Cloud and partial items remain unconfirmed.

The intact fixture holds four personal items:

- a login with two passkeys (counters 0 and 6) and two attachments that share one file name and differ in ID and content,
- a login without passkeys, in a folder, with its empty optional keys written as null,
- a secure note,
- an archived login with one attachment. Both exports hold it with an archive date, and only the archived item list shows it. Its attachment is in the reference inventory.

The first three items are in the default item list. Every test therefore runs with two non-empty lists.

Rules the fixtures follow:

- Passkey keys are generated with the Go standard library on every test run. The repository contains no key material. Search for it with `git grep --untracked -I -E 'BEGIN [A-Z ]*PRIVATE KEY|MIGHAgEAMBMGByqGSM49|MIG2AgEAMBAGByqGSM49AgEGBSuBBAAiBIGe|MIHuAgEAMBAGByqGSM49AgEGBSuBBAAjBIHW|MC4CAQAwBQYDK2Vw|AGE-SECRET-KEY-1|AGE-SECRET-KEY-PQ-1' -- . ':!docs/development/testing.md' ':!.github/workflows/checks.yml'`. The four base64 patterns are the fixed first bytes of a P-256, a P-384, a P-521 and an Ed25519 key in PKCS#8; the P-384 and P-521 patterns were added on 19 December 2026, when the fixtures began to generate such keys, and checked against `x509.MarshalPKCS8PrivateKey` of fresh keys. The last two patterns are the start of a native age identity and of a hybrid post-quantum age identity as `age-keygen -pq` writes it; the hybrid one was added on 19 December 2026 with the change hybrid-age-recipients, because the native pattern does not match it. This page and the workflow `checks.yml` are excluded because they name the patterns; that workflow runs the same search on every change. The search printed nothing on 13 November 2026.
- Every sensitive field of the decrypted documents carries a value that contains the word `sentinel`. Key value, credential ID and user handle have a fixed format and are tracked by value instead. `Fixture.Sensitive` returns all of them, the encrypted placeholder strings and the attachment contents, so that a test can search a result for leaks.
- Encrypted fields are opaque placeholders in the CLI's encrypted-string notation. They are not ciphertext.
- The fixture records a reference inventory outside the documents: credential ID, key fingerprint and counter per passkey, and a content hash per attachment. A variant that changes a document leaves the reference untouched.

Twenty-three variants each break the intact fixture in one place: missing item, duplicate ID, one passkey missing, all passkeys dropped, blob login item, unrecognized item form, empty key, unparsable key, non-numeric counter, unknown key algorithm, swapped credential with equal count, organization items, listed item not exported, exported item not listed (removed from both lists), and the eight variants of the change archived-item-list: archive filter ignored with the archived item in neither list, archive filter ignored in a vault without archived items, an item in both lists with different attachment IDs, an item in both lists with a different organization, a duplicate ID within the archived list, an archived list that is not valid JSON, an absent archived list, and a missing download for the attachment of the archived item. The change capture-collection adds a twenty-third variant with three decryption error lines on the plaintext export and three on the download of the first attachment; it changes only the counts, not the documents. The variants of an invalid and an absent archived list replace the rendered archived list with a byte override. Every variant declares the places it changes, and a test compares that list with the actual difference to the intact fixture. The plaintext export and the item lists render the same decrypted view, so a variant that changes decrypted content changes both.

The change organization-export adds the intact organization fixture: the intact fixture plus one chosen organization with a login (one passkey, one attachment) and a secure note. Both items are in the plaintext and the encrypted organization export, with collections in place of folders and the same revision date, and in the default item list. Their attachment and passkey are in the reference inventory, and every sensitive field of the organization exports carries a sentinel. Fourteen variants each break it in one place: an item missing from the plaintext organization export, an item of another organization in the export, an organization item listed as personal, a revision that differs between the two exports, a revision that differs between the list and the export, a listed organization item that is not exported, an exported organization item that is not listed, a blob login item in the encrypted organization export, an empty passkey key in the plaintext organization export, a password-protected organization export, an absent organization document, two decryption error lines on the plaintext organization export, a missing download of the organization attachment, and items of two organizations that are not chosen. The organization exports are server reads, not renderings of the snapshot, so a variant that changes an organization export leaves the item list as it is.

## Verification Tests

`internal/capture` tests the parsers: format recognition, rejected document forms, duplicate detection, and the archived item list as a document of its own. `internal/verify` tests the verdict rules. Each test of a spec scenario carries the scenario's name, for example `TestOneDownloadFails`. The cross-cutting tests run every fixture variant and every additional failure case, with and without the reference inventory, and check that the serialized result contains no sensitive value, that every finding carries a severity, a known reason code and the IDs it refers to, and that two runs produce byte-identical output.

### Spec Scenario Coverage

Every scenario of the capture-verification spec has one test of the same name in `internal/verify`. The mapping was checked on 14 November 2026, again after the review decisions of the same day, and is complete. The rows of the three requirements of the change archived-item-list were added and checked with `go test -list` on 16 November 2026. The change organization-export removed the rows of "Organization items stay visible", added those of "Organization items outside the scope", "Item lists are checked as documents in every scope" and the five organization requirements, and the organization scenarios of the modified requirements (21 November 2026). Beyond the scenarios, `TestOrganizationVariants` runs every organization variant with its verdict and reasons, and the tests in `internal/verify/organization_test.go` cover a duplicate ID in an organization export, an export item without an organization, revision dates at millisecond precision, a missing revision date on an organization item and on a listed one, a personal item without one, the reference comparison of organization items, a rejected organization document next to a personal deviation, and the order of findings by organization. `TestArchiveFilterWarningLeavesTheVerdict` checks in addition that the filter warning leaves a failed, an unverified and a verified verdict unchanged. Parser cases are tested in addition in `internal/capture/parse_test.go`. The change bw-version-2026-11 added the rows of its three requirements (24 November 2026). Each of their tests also checks that the verdict and the findings equal those of the same capture without the unknown keys. The parser side, with every place of the known key sets, the identifier rule and the item type counts, is tested in `internal/capture/keys_test.go`, and the fixture run "unknown export keys and item types" brings the three warnings into the cross-cutting tests, with a key that is not an identifier and contains the sentinel marker. The change bw-version-2026-11-2 added the four P-384 and curve scenarios of "Passkey structure validation" (19 December 2026). Beyond them, `TestP384PasskeyWithReference` checks that the reference fingerprint matches a P-384 passkey and finds another P-384 key in its place, and `TestP384PasskeyInOrganizationExport` that a P-384 passkey in an organization export is verified, with and without the reference; neither requirement changed, so neither test names a scenario.

| Requirement | Scenario | Test |
|---|---|---|
| Three-state verdict | Intact capture | `TestIntactCapture` |
| | Failure outranks unverifiable items | `TestFailureOutranksUnverifiableItems` |
| Scope statement and standing limits | Verified result without reference inventory | `TestVerifiedResultWithoutReferenceInventory` |
| | Scope with a chosen organization | `TestScopeWithAChosenOrganization` |
| | No organization chosen | `TestNoOrganizationChosen` |
| Document form validation | Password-protected export supplied as inventory | `TestPasswordProtectedExportSuppliedAsInventory` |
| | Unparsable document | `TestUnparsableDocument` |
| Item identity comparison | Item missing from plaintext export | `TestItemMissingFromPlaintextExport` |
| | Duplicate item ID | `TestDuplicateItemID` |
| Passkey count comparison | Legacy login without passkey list | `TestLegacyLoginWithoutPasskeyList` |
| | One passkey missing | `TestOnePasskeyMissing` |
| | All passkeys dropped | `TestAllPasskeysDropped` |
| Unverifiable item formats | Blob-format login item | `TestBlobFormatLoginItem` |
| | Unrecognized format | `TestUnrecognizedFormat` |
| | Legacy content with unmarked sealed data | `TestLegacyContentWithUnmarkedSealedData` |
| Passkey structure validation | Two valid passkeys with different keys and counters | `TestTwoValidPasskeysWithDifferentKeysAndCounters` |
| | Empty key | `TestEmptyKey` |
| | Key does not parse | `TestKeyDoesNotParse` |
| | Unknown key form | `TestUnknownKeyForm` |
| | Valid P-384 passkey | `TestValidP384Passkey` |
| | P-384 key does not parse | `TestP384KeyDoesNotParse` |
| | Key on another curve than declared | `TestKeyOnAnotherCurveThanDeclared`, both directions as subtests |
| | Unknown curve | `TestUnknownCurve` |
| Reference inventory comparison | Swapped credential without reference | `TestSwappedCredentialWithoutReference` |
| | Swapped credential with reference | `TestSwappedCredentialWithReference` |
| | Attachment content differs from reference | `TestAttachmentContentDiffersFromReference` |
| | Counter grew since the reference | `TestCounterGrewSinceTheReference` |
| | Counter lower than the reference | `TestCounterLowerThanTheReference` |
| | Organization item missing from the capture | `TestOrganizationItemMissingFromTheCapture` |
| Attachment accounting by ID | Two attachments with the same name | `TestTwoAttachmentsWithTheSameName` |
| | One download fails | `TestOneDownloadFails` |
| | Result missing | `TestResultMissing` |
| | Empty attachment | `TestEmptyAttachment` |
| | Result missing for a chosen organization | `TestResultMissingForAChosenOrganization` |
| Attachment inventory coverage | Listed item not exported | `TestListedItemNotExported` |
| | Exported item not listed | `TestExportedItemNotListed` |
| Organization items outside the scope | Items of organizations that are not chosen | `TestItemsOfOrganizationsThatAreNotChosen`, with a chosen organization in `TestOrganizationNotChosenWithAChosenOne` |
| | Exported item listed as organization item | `TestExportedItemListedAsOrganizationItem` |
| | Download result for an attachment outside the scope | `TestDownloadResultForAnAttachmentOutsideTheScope`, without a chosen organization in `TestDownloadResultForAnOrganizationAttachment` |
| Item lists are checked as documents in every scope | Unchosen organization item in both lists | `TestUnchosenOrganizationItemInBothLists` |
| | Unchosen organization item that differs between the lists | `TestUnchosenOrganizationItemThatDiffersBetweenTheLists`, a duplicate ID in `TestUnchosenOrganizationItemTwiceInOneList` |
| Organization exports are validated as documents | Password-protected organization export | `TestPasswordProtectedOrganizationExport` |
| | Organization export absent | `TestOrganizationExportAbsent` |
| Organization exports are compared like the personal exports | Item missing from the plaintext organization export | `TestItemMissingFromThePlaintextOrganizationExport` |
| | Blob-format item in an organization export | `TestBlobFormatItemInAnOrganizationExport` |
| | Passkey with an empty key in an organization export | `TestPasskeyWithAnEmptyKeyInAnOrganizationExport` |
| | Intact organization | `TestIntactOrganization` |
| Organization items belong to their organization | Item of another organization in the export | `TestItemOfAnotherOrganizationInTheExport` |
| | Exported item listed as personal item | `TestExportedItemListedAsPersonalItem` |
| Organization exports agree on revisions | Item changed between the two exports | `TestItemChangedBetweenTheTwoExports` |
| | Same revisions | `TestSameRevisions` |
| Items of chosen organizations are matched with the item lists | Listed organization item not exported | `TestListedOrganizationItemNotExported` |
| | Exported organization item not listed | `TestExportedOrganizationItemNotListed` |
| | Item changed after the snapshot | `TestItemChangedAfterTheSnapshot` |
| Attributable findings | Finding for a missing passkey | `TestFindingForAMissingPasskey` |
| | Finding about an organization export | `TestFindingAboutAnOrganizationExport` |
| No secrets in results | Failing capture with sensitive content | `TestFailingCaptureWithSensitiveContent` |
| Default and archived item lists form one listing | Archived item with an attachment | `TestArchivedItemWithAnAttachment` |
| | Archived item in neither list | `TestArchivedItemInNeitherList` |
| | Download missing for an archived item | `TestDownloadMissingForAnArchivedItem` |
| | Duplicate ID within the archived item list | `TestDuplicateIDWithinTheArchivedItemList` |
| | Archived item list cannot be parsed | `TestArchivedItemListCannotBeParsed` (invalid and absent) |
| | Organization item in both lists | `TestOrganizationItemInBothLists` |
| Item shown by both lists must agree | Same item with the same attachments | `TestSameItemWithTheSameAttachments`, order in `TestSameAttachmentsInADifferentOrder` |
| | Same item with different attachments | `TestSameItemWithDifferentAttachments` |
| | Same item with a different organization | `TestSameItemWithADifferentOrganization` |
| Archive filter that did not apply is reported | Archived list repeats the default list | `TestArchivedListRepeatsTheDefaultList` |
| | Disjoint lists | `TestDisjointLists` |
| | Both lists empty | `TestBothListsEmpty` |
| Decryption error lines are reported | Decryption errors on the plaintext export | `TestDecryptionErrorsOnThePlaintextExport`, each document in `TestDecryptionErrorsOnEachDocument` |
| | Decryption errors on an organization export | `TestDecryptionErrorsOnAnOrganizationExport` |
| | Decryption errors together with a proven deviation | `TestDecryptionErrorsTogetherWithAProvenDeviation` |
| | Decryption errors on an attachment download | `TestDecryptionErrorsOnAnAttachmentDownload` |
| | No decryption errors | `TestNoDecryptionErrors`, counts of zero or less in `TestDecryptionErrorsNegativeOrOnAFailedDownload` |
| Export keys unknown to this project are reported | Unknown key on an item | `TestUnknownKeyOnAnItem` |
| | Same unknown key on several items | `TestSameUnknownKeyOnSeveralItems` |
| | Unknown key inside a passkey of an organization export | `TestUnknownKeyInsideAPasskeyOfAnOrganizationExport` |
| | Unknown key at document level | `TestUnknownKeyAtDocumentLevel` |
| | Keys within an unknown value | `TestKeysWithinAnUnknownValue` |
| | Known keys only | `TestKnownKeysOnly` |
| | Known key absent | `TestKnownKeyAbsent` |
| Item types unknown to this project are reported | New item type | `TestNewItemType` |
| | New item type in an organization export | `TestNewItemTypeInAnOrganizationExport` |
| | Known item types | `TestKnownItemTypes` |
| Reported key paths hold no content | Unknown key that is not an identifier | `TestUnknownKeyThatIsNotAnIdentifier` |
| | Many distinct unknown keys | `TestManyDistinctUnknownKeys`, the cap per document in `TestUnknownKeyCapPerDocument` |

## Test Run of 14 November 2026

In the dev container on Linux/arm64 with Go 1.27.3, `gofmt -l .` printed nothing, `go vet ./...` passed and `go test ./...` passed in all three packages. The key-material search above printed nothing on the same day. Evidence level: mock.

Not run: macOS, Windows, Linux/amd64, any live capture, any authenticated CLI process, and the real `bw` binary. The tests start no process and use no network.

## Archive and Publishing Tests

The change archive-generation adds tests in four packages. All of them use the synthetic fixtures above and age key pairs generated at test time. No key is committed.

- `internal/manifest`: serialization, the byte-identical embedded verification result, format version and entry validation.
- `internal/archive`: the encrypted tar stream. Malformed archives are built for the purpose by re-encrypting changed tar entries. Truncation and altered bytes are tested at several positions of an archive whose payload spans several age chunks. `TestRecoveryWithStandardTools` decrypts with the `age` command and unpacks with the `tar` command from the search path. It is skipped with a message where either is missing, and it is the only test that writes synthetic plaintext to a test directory on purpose. `TestRecoveryWithStandardToolsHybrid` does the same for an archive written to a hybrid post-quantum recipient and needs the age command 1.3.0 or later (change hybrid-age-recipients).
- `internal/publish`: the target directory. A fault-injecting file system fails each step of design D8 in turn, and every pre-existing file in the target is hashed before and after. Eight publishers run concurrently with the same clock value and the same first random value. `TestProcessKilledWhileWriting` starts the test binary as a helper process, lets it write more than one age chunk into a new generation and kills it. `TestKillHelper` is that helper and reports a skip when run on its own.
- `cmd/bw-takeout`: the command is built once and run as a separate process against generations made from the fixtures, including runs with an empty search path. `TestEndToEnd` runs the whole chain from fixture capture to the verify command.

`TestLeaveGenerationForOfflineExercise` in `cmd/bw-takeout` writes one synthetic generation for the manual offline exercise on a second system. It runs only when both environment variables are set, otherwise it reports a skip:

```sh
age-keygen -o identity.txt
BW_TAKEOUT_EXERCISE_TARGET=/path/to/target \
BW_TAKEOUT_EXERCISE_RECIPIENT="$(age-keygen -y identity.txt)" \
go test -count=1 -run TestLeaveGenerationForOfflineExercise -v ./cmd/bw-takeout/
```

Copy the generation and the identity to the second system separately and follow [recovery](../user/recovery.md) there.

### Spec Scenario Coverage of archive-generation

Every scenario of the three specs of the change archive-generation has at least one test. The mapping was checked on 14 November 2026 and is complete. The change archived-item-list added the rows for `documents/items.archived.json` and checked them with `go test -list` on 16 November 2026.

| Spec | Scenario | Test |
|---|---|---|
| backup-archive | Content of a generation | `publish.TestNoNamesFromTheVault`, `publish.TestVerdictDecidesPublication` |
| | Recovery with the age and tar commands | `archive.TestRecoveryWithStandardTools` |
| | Two recipients | `archive.TestTwoRecipients` |
| | Two hybrid recipients | `archive.TestTwoHybridRecipientsOpenEach` (change hybrid-age-recipients) |
| | Both kinds | `archive.TestBothKindsRefusedAtWriting` (change hybrid-age-recipients) |
| | No recipient | `archive.TestRecipients`, `main.TestEndToEnd/no_recipient` |
| | Unsupported recipient | `archive.TestRecipients`, `archive.TestUnsupportedRecipientNamesPosition` (damaged `age1pq1` strings, change hybrid-age-recipients) |
| | Plaintext export round trip | `archive.TestRoundTripIntactFixture` |
| | Both item lists round trip | `archive.TestBothItemListsRoundTrip` |
| | Empty archived item list | `archive.TestEmptyArchivedItemList` |
| | Archived item list absent | `archive.TestArchivedItemListAbsent` (also each of the other three documents) |
| | Organization documents round trip | `archive.TestOrganizationDocumentsRoundTrip`, order in `archive.TestOrganizationDocumentOrder`, with `age` and `tar` in `archive.TestRecoveryWithStandardTools` |
| | Organization document absent | `archive.TestOrganizationDocumentAbsent` (both documents) |
| | Two attachments with the same file name | `archive.TestTwoAttachmentsWithTheSameFileName` |
| | ID with a path separator | `archive.TestIDValidation`, `main.TestEndToEnd/attachment_ID_with_a_path_separator` |
| | Attachment ID that is not a UUID | `archive.TestRoundTripIntactFixture`, `archive.TestIDValidation` |
| | Organization ID that is not a UUID | `archive.TestOrganizationIDThatIsNotAUUID`, a duplicate in `archive.TestDuplicateOrganizationID` |
| | Manifest covers every entry | `archive.TestRoundTripIntactFixture`, `archive.TestReaderScenarios` |
| | Verification result embedded unchanged | `manifest.TestRoundTripKeepsVerificationBytes`, `archive.TestRoundTripIntactFixture` |
| | Chosen organization in the manifest | `archive.TestChosenOrganizationInTheManifest`, without a name in `archive.TestOrganizationWithoutAName`, serialization in `manifest.TestRoundTripWithAndWithoutOrganizations` |
| | No organization chosen | `archive.TestNoOrganizationChosen`, `manifest.TestRoundTripWithAndWithoutOrganizations` |
| | Instructions present and free of vault data | `archive.TestRecoveryInstructions` |
| | Temporary location stays empty | `archive.TestTemporaryLocationStaysEmpty`, `publish.TestNoNamesFromTheVault` |
| generation-publishing | Two generations in the same second | `publish.TestTwoGenerationsInTheSameSecond` |
| | Name collision | `publish.TestNameCollision` |
| | Successful run next to older generations | `publish.TestSuccessfulRunNextToOlderGenerations` |
| | Failing run next to older generations | `publish.TestFailingRunNextToOlderGenerations` |
| | Concurrent runs with identical time and random source | `publish.TestConcurrentRunsWithIdenticalTimeAndRandomSource` |
| | Write error in the middle | `publish.TestWriteErrorInTheMiddle` |
| | Unfinished archive | `publish.TestUnfinishedArchiveIsNotPublished` |
| | Process killed while writing | `publish.TestProcessKilledWhileWriting` |
| | Verified capture | `publish.TestVerdictDecidesPublication/verified` |
| | Unverified capture | `publish.TestVerdictDecidesPublication/unverified` |
| | Failed capture | `publish.TestVerdictDecidesPublication/failed`, `main.TestEndToEnd/failed_capture` |
| | Leftover from an aborted run | `publish.TestLeftoverFromAnAbortedRun` |
| | Missing target | `publish.TestMissingTarget` |
| | Permissions on Linux | `publish.TestPermissionsOnLinux` |
| offline-verification | System without bw | `main.TestSystemWithoutBW`, `offline.TestNoNetworkOrProcessPackage` |
| | Intact generation | `main.TestVerifiedCapture`, `main.TestEndToEnd` |
| | Entry differs from the manifest | `archive.TestReaderScenarios/entry_differs_from_the_manifest`, `archive.TestReaderScenariosForTheArchivedItemList`, `main.TestFailedVerification/damaged_entry` |
| | Entry not listed | `archive.TestReaderScenarios/entry_not_listed`, `archive.TestReaderScenariosForTheArchivedItemList` |
| | Listed entry missing | `archive.TestReaderScenarios/listed_entry_missing`, `archive.TestReaderScenariosForTheArchivedItemList` |
| | Item count differs from the export | `archive.TestReaderScenarios/item_count_differs_from_the_export` |
| | Truncated archive file | `archive.TestTruncatedArchive`, `main.TestFailedVerification/truncated_archive` |
| | Altered byte | `archive.TestAlteredByte`, `main.TestFailedVerification/altered_byte` |
| | Identity of another key pair | `archive.TestIdentityOfAnotherKeyPair`, `main.TestFailedVerification/identity_of_another_key_pair`, for hybrid identities `archive.TestHybridIdentityOfAnotherKeyPair` and `TestBackupToHybridRecipients/hybrid_identity_of_another_key` in `internal/run` (review fix 7.4 of the change hybrid-age-recipients) |
| | Partial generation | `main.TestPartialGeneration`, `main.TestDirectoryWithoutArchive` |
| | Partial generation reached through another path | `offline.TestPartialGenerationByAnotherPath` |
| | Symbolic link entry | `archive.TestReaderScenarios/symbolic_link_entry` |
| | Recovery instructions not first | `archive.TestReaderScenarios/recovery_instructions_not_first` |
| | Newer format version | `archive.TestReaderScenarios/newer_format_version`, `main.TestFailedVerification/newer_format_version` |
| | Archive without the archived item list | `archive.TestArchiveWithoutTheArchivedItemList` |
| | Intact generation with an organization | `main.TestIntactGenerationWithAnOrganization`, `archive.TestReaderScenariosForOrganizations/intact_generation_with_an_organization` |
| | Organization document missing | `main.TestOrganizationDocumentMissing`, `archive.TestReaderScenariosForOrganizations/organization_document_missing` |
| | Document of an organization that is not listed | `main.TestDocumentOfAnOrganizationThatIsNotListed`, `archive.TestReaderScenariosForOrganizations/document_of_an_organization_that_is_not_listed` |
| | Organization item count differs | `main.TestOrganizationItemCountDiffers`, `archive.TestReaderScenariosForOrganizations/organization_item_count_differs` |
| | Generation without an organization | `main.TestGenerationWithoutAnOrganization` |
| | Manifest without an organization list | `main.TestManifestWithoutAnOrganizationList`, `manifest.TestManifestWithoutOrganizationsIsRefused`, the earlier layout in `archive.TestArchiveOfTheEarlierLayout` |
| | Verified capture | `main.TestVerifiedCapture` |
| | Unverified capture | `main.TestUnverifiedCapture` |
| | Failed verification | `main.TestFailedVerification` |
| | Generation with an organization | `main.TestGenerationWithAnOrganization` |
| | Generation with sentinel values | `main.TestGenerationWithSentinelValues` |
| | Archive written to a hybrid recipient | `offline.TestHybridIdentityFile/hybrid_identity`, `TestBackupToHybridRecipients/first_hybrid_identity` in `internal/run`, the parser in `archive.TestParseIdentityFileHybrid/one_hybrid_identity` |
| | Mixed identity file | `TestBackupToHybridRecipients/mixed_identity_file` in `internal/run`, `archive.TestParseIdentityFileHybrid/native_on_line_1,_hybrid_on_line_2` |
| | Line that is no identity | `main.TestIdentityFileWithALineThatIsNoIdentity`, `offline.TestHybridIdentityFile/second_line_is_no_identity`, `archive.TestParseIdentityFileHybrid` |

The change organization-export added the rows of the organization documents, the organization IDs, the manifest section and the offline checks (21 November 2026). The tests in `cmd/bw-takeout/organization_test.go` run the built command against generations of the intact organization fixture, with a synthetic organization name that carries the sentinel and appears in no output. `TestLeaveGenerationForOfflineExercise` now leaves a generation with one chosen organization; the steps of [recovery](../user/recovery.md) were run as written against such a generation on 21 November 2026 in the dev container.

The change interactive-backup-run replaced the check of the whole binary for "System without bw" with `offline.TestNoNetworkOrProcessPackage`, which checks the dependencies of the package that holds the `verify` command, because the binary now also holds the backup command (design D9 of that change).

The change hybrid-age-recipients added the rows "Two hybrid recipients", "Both kinds", the three offline-verification rows from "Archive written to a hybrid recipient" on, and in the [coverage of backup-run](#spec-scenario-coverage-of-backup-run) the rows "Hybrid recipients" and "Both kinds in one file"; see the [test run of that change](#test-run-of-19-december-2026-hybrid-age-recipients). `TestBackupToHybridRecipients` in `internal/run` runs a backup against the fake `bw` and checks the generation with `offline.Run`, the function behind `bw-takeout verify`.

## Test Run of 14 November 2026, archive-generation

In the dev container on Debian 12, Linux 6.8 aarch64, with Go 1.27.3, age 1.2.1, GNU tar 1.34 and OpenSpec 2.0.0: `gofmt -l .` printed nothing, and `go vet ./...`, `go test ./...` and `go test -race ./...` passed in all packages. The concurrency test passed 100 runs in a row with the race detector. `GOOS=darwin` and `GOOS=windows` builds and `go vet` passed for `./...`. The key-material search above printed nothing. The recovery commands of the [recovery page](../user/recovery.md) were run as written against a generation left by the opt-in test. Evidence level: mock.

The module cache of this container belonged to root, so the session used a `GOPATH` under the ignored `.local/` ([integrations](integrations.md)). After the image was rebuilt on 14 November 2026, `/go/pkg/mod` belongs to `vscode`, and `go mod download` and `go test ./...` passed with the default `GOPATH=/go`.

Not run: macOS, Windows, Linux/amd64, FAT or exFAT media, network shares, the manual offline exercise on a second system, attachments larger than a few hundred kilobytes, any live capture and the real `bw` binary.

## Test Run of 19 December 2026, hybrid-age-recipients

In the dev container on Debian 12.15, Linux 7.0 x86_64, with Go 1.27.3, age and age-keygen 1.3.2 from `mise.toml` (library `filippo.io/age` v1.3.2), GNU tar 1.34 and `bw-takeout (devel)` built from the working tree on top of `3f27694`:

- `gofmt -l .` printed nothing; `go vet ./...`, `go test -race ./...`, `mise run lint`, `mise run notices-check` and `mise run check` passed. `THIRD_PARTY_NOTICES.md`, `go.mod` and `go.sum` did not change: `filippo.io/hpke`, which the hybrid recipients use, was already listed. The skip report showed only the expected skips; none of the new tests skipped.
- `go test -v -run TestRecovery ./internal/archive` passed `TestRecoveryWithStandardTools` and `TestRecoveryWithStandardToolsHybrid`, both run with the age command 1.3.2, not skipped.
- `go run ./internal/tools/repocheck keys` printed nothing. `TestKeysFindsAgeIdentities` finds a generated hybrid identity; the earlier patterns did not match one, checked by hand with a fresh identity.
- The commands of the [usage page](../user/usage.md#recipients-file), `age-keygen -pq -o identity.txt` and `age-keygen -y identity.txt`, ran as written; the recipient had 1,959 characters, the identity file 2,084 bytes. A recipients file with that recipient passed the checks of `bw-takeout backup-standalone`, by hand and in `main.TestUsagePageHybridKeyCommands` with the fake `bw`. The age command opened a message encrypted to the hybrid recipient with an identity file that held a native identity before the hybrid one. An age header with one hybrid recipient was 1,662 bytes for a 3-byte message, against 203 bytes with one native recipient.
- `openspec validate hybrid-age-recipients --strict` passed.
- After the fixes of the first review round (tasks 7.1 to 7.4 of the change), `main.TestPagesAboutHybridRecipients` failed before the changes of the pages and passed after them; the checks above passed again. After the fixes of the second round (tasks 7.5 and 7.6) and the acceptance of ADR 0003 (task 6.3), the extended `main.TestPagesAboutHybridRecipients` failed before the page edits and passed after them, and `mise run lint`, `mise run check` and `openspec validate hybrid-age-recipients --strict` passed.

The Vaultwarden suite did not run: the change touches code only in `internal/archive` and `internal/tools/repocheck`, and tests in `internal/run`, `internal/offline` and `cmd/bw-takeout`, none of which changes how `bw` is driven (task 6.2 of the change). No backup of a real vault was encrypted to a hybrid recipient. Not run here: macOS, Windows and age versions other than 1.3.2; CI runs the recovery tests on all three systems. Evidence level: mock, and the real age command for recovery.

## Format Version 1 Tests

The change freeze-format-version-1 fixes format version 1 from `v0.1.0` on ([ADR 0005](../decisions/0005-archive-format.md)) and adds the tests that hold it. No code outside tests changed.

- `TestFormatVersion1Layout` in `internal/archive` writes the archive of the intact organization fixture with two attachments and compares, with literal expectations in the test code, the entry names and their order, the tar type, mode, owner and group numbers and names and the modification time of every entry, the ten top-level manifest keys in order with `format` and `format_version`, and the keys `verdict`, `findings` and `warnings` of the embedded result. `TestFormatVersion1LayoutWithoutAnOrganization` does the same without an organization. Every failure message names the part and ends with "a change of this part needs a new format version (ADR 0005)". There is no golden file and no update flag.
- **The reference generation.** `internal/archive/testdata/format-v1/generation.tar` is the plaintext tar stream of a generation that the code of `v0.1.0-rc.1` wrote once, on 20 December 2026, from the intact organization fixture with its four attachments and the tool version `v0.1.0-rc.1`. It holds synthetic data only and no key: before the candidate's writer stored the documents, each plaintext passkey key value was replaced by `sentinel-passkey-key-value-<n>` (maintainer decision of 20 December 2026). The tests encrypt it to a key made at test time. `TestReferenceGenerationOfFormatVersion1` checks the tar attributes of its entries, reads it with `archive.Read` and compares every entry, the counts, the organization and the verdict with literal values, `TestReferenceGenerationRecoveredWithStandardTools` decrypts it with the age command and unpacks it with the tar command (skipped with the usual text where one is missing), and `offline.TestReferenceGenerationVerifies` verifies it and expects the whole output of the stored verdict, with the note about a pre-release, and exit status 0. The file is never regenerated, see its [README](../../internal/archive/testdata/format-v1/README.md): a failing test means the code broke format version 1.
- The key search above uses `git grep -I`, which skips binary files such as the reference. The reference was searched with `grep -a` for every pattern of the search instead; it found nothing.
- `TestNamesOfFormatVersion1` and `TestParseNameRefusesOtherForms` in `internal/publish` hold the directory names, the two markers and the file name `vault.tar.age`.

### Spec Scenario Coverage of freeze-format-version-1

| Spec | Scenario | Test |
|---|---|---|
| backup-archive | Generation written by the current version | `archive.TestFormatVersion1Layout` |
| | Layout that differs from version 1 | `archive.TestFormatVersion1LayoutNamesTheDifference`, which feeds changed attributes and manifest keys to the checks of `TestFormatVersion1Layout`; that test also failed with the named part in five temporary edits of the code (see the record below) |
| | Entry names and order | `archive.TestFormatVersion1Layout`; earlier `TestEntryOrderAndAttributes` and `TestOrganizationDocumentOrder` |
| | Archive without an organization | `archive.TestFormatVersion1LayoutWithoutAnOrganization`; the manifest list in `TestNoOrganizationChosen` |
| | Entry attributes | `archive.TestFormatVersion1Layout`, `TestEntryOrderAndAttributes`; the entries of the reference in `TestReferenceGenerationOfFormatVersion1` |
| | Keys of the manifest | `archive.TestFormatVersion1Layout` |
| | Format name | `manifest.TestParseRefusesAnotherFormatName`; earlier `TestParseRejectsInvalidManifests/wrong_format`, which did not check the message |
| | Additional manifest key | `archive.TestAdditionalManifestKeyIsIgnored`, `manifest.TestParseIgnoresUnknownKeys` |
| | Reworded recovery instructions | `archive.TestRewordedRecoveryInstructions` with the archive reader; through `verify`, `offline.TestReferenceGenerationVerifies`, because the reference holds the recovery text of the candidate, which differs from the current one |
| | Keys of the embedded result | `archive.TestFormatVersion1Layout`, `offline.TestStoredResultMatchesPackageVerify` |
| | Additional key in the embedded result | `offline.TestAdditionalKeyInTheEmbeddedResult` |
| generation-publishing | Name of a verified generation | `publish.TestNamesOfFormatVersion1/verified` |
| | Name of an unverified generation | `publish.TestNamesOfFormatVersion1/unverified` |
| | Name while writing | `publish.TestNamesOfFormatVersion1/partial`; the refused forms in `TestParseNameRefusesOtherForms` and `TestParseName` |
| offline-verification | Reference generation of format version 1 | `offline.TestReferenceGenerationVerifies` |
| | Reference generation read by the library | `archive.TestReferenceGenerationOfFormatVersion1` |
| | Reference generation recovered with standard tools | `archive.TestReferenceGenerationRecoveredWithStandardTools` |
| | Generation of a release candidate | `offline.TestReferenceGenerationVerifies`, `offline.TestVerifyNamesTheTool/pre-release` |

### Test Run of 20 December 2026, freeze-format-version-1

In the dev container on Linux x86_64 with Go 1.27.3, age 1.3.2 and GNU tar, on top of commit `b53eef6`, with the changes of this change uncommitted:

- **The layout since the candidate (task 1.1).** `git diff --stat v0.1.0-rc.1 HEAD -- internal/manifest internal/archive/writer.go internal/archive/reader.go internal/publish` printed nothing. `writer.go`, `reader.go`, `manifest.go` and `publish.go` agree with the paragraphs "Layout inside the archive", "Manifest last" and "Generation directory" of ADR 0005; the ADR says "8 hex digits" where the code and the spec require lowercase ones, which is no disagreement.
- **Scenarios without a test (task 1.2).** Before the change, no test covered "Generation written by the current version", "Layout that differs from version 1", "Keys of the manifest", "Reworded recovery instructions", "Additional key in the embedded result" and the three scenarios of the reference generation. Partly covered were "Entry names and order" (without organization and attachments together), "Archive without an organization" (the manifest only), "Format name" (no check of the message), "Additional manifest key" (`manifest.Parse` only, not `archive.Read`), "Keys of the embedded result" (the result of package `verify`, not of a written archive) and the three names of generation-publishing (`TestParseName` parses names but does not publish them with the time and random part of the scenarios). "Entry attributes" and "Generation of a release candidate" were covered. Each gap got the test in the table above.
- **The layout test fails on a change (task 2.1).** Each of five edits, made in turn and reverted with `git checkout`, failed `TestFormatVersion1Layout` with the part named and the sentence about a new format version: `export.json` and `export.encrypted.json` swapped in the order of `writer.go`, mode 0644 in the tar header, the owner name `someone` on `RECOVERY.txt`, the manifest key `counts` renamed to `count`, and `FormatVersion` 2. A reader that refuses unknown keys of the stored result (`DisallowUnknownFields` in `internal/offline`) failed `TestAdditionalKeyInTheEmbeddedResult`, and a reader that compares `RECOVERY.txt` with the current text failed `TestRewordedRecoveryInstructions`. Loosening `namePattern` to `[0-9a-fA-F]` failed `TestParseName` and `TestParseNameRefusesOtherForms`.
- **The reference generation (task 3.1).** `git worktree add --detach "$d/rc1" v0.1.0-rc.1` in a directory from `mktemp -d`, commit `2c72b48`; a throwaway `internal/archive/dump_test.go` there built the archive of `capturetest.IntactOrganization` as `archivetest.WriteTo` does, with the tool version `v0.1.0-rc.1`, decrypted it with a key made in the test and wrote the tar stream; `BWT_REFERENCE_OUT=.../internal/archive/testdata/format-v1/generation.tar go test -count=1 -v ./internal/archive -run TestDumpReference` passed with the verdict `verified`; `git worktree remove --force "$d/rc1"`. The first file held the three generated P-256 passkey keys in PKCS#8 in the plaintext documents, which `repocheck keys` did not report because `git grep -I` skips binary files. By the maintainer's decision of 20 December 2026 it was deleted and written again in the same way, with each plaintext passkey key value replaced by `sentinel-passkey-key-value-<n>` before the candidate's writer stored the documents; the verification result is the one of the unchanged fixture. `tar -tvf` lists twelve entries, `RECOVERY.txt` first and `manifest.json` last, each `-rw------- 0/0` with the time 2026-11-14 17:00; `git worktree list` shows only the main checkout; SHA-256 of the file `13bbd01772c3add43975a282e90b1bac1761fed6f642584f5917b56a668bc430`, 54,272 bytes. `grep -a -c -E` with every pattern of the key search and `strings ... | grep -c -i -E "age1|AGE-SECRET-KEY"` printed 0. A copy with one byte of the first attachment changed failed the reference check with that entry named.

- **Checks (task 6.1).** `gofmt -l .` printed nothing; `go vet ./...`, `go test -race ./...` and `mise run lint` exited with 0.
- **The format tests (task 6.2).** `go test -count=1 -v -run 'Layout|ReferenceGeneration|ParseName|Generation' ./internal/archive ./internal/offline ./internal/publish ./internal/manifest` passed every test it ran, none skipped; `TestReferenceGenerationRecoveredWithStandardTools` ran with age 1.3.2 and GNU tar 1.34. The pattern matches no test of `internal/manifest`; `TestParseRefusesAnotherFormatName` ran in `go test -race ./...`.
- **No Vaultwarden run (task 6.4).** The Vaultwarden suite did not run: no code outside tests changed, and the layout is the one the earlier runs already exercised. `git diff --stat main -- ':!*_test.go' ':!docs' ':!openspec' ':!CHANGELOG.md' ':!internal/archive/testdata'`, with the new files added with `git add -N`, listed only `README.md` and no Go file.
- `openspec validate freeze-format-version-1 --strict` passed.
- **ADR 0005 (task 6.3).** After the two review rounds the maintainer confirmed on 20 December 2026 that ADR 0005 is accepted; `grep -rn "ADR 0005" docs README.md | grep -i proposed` lists two lines, `releases.md:40` and `architecture.md:103`, which name ADR 0005 as accepted on 20 December 2026 and hold the word for the history of 19 December and for other ADRs on the same line; no line calls ADR 0005 proposed now. The maintainer also decided that the wording of the `Note:` line for pre-releases, which still says that the format may change also for a backup of `v0.1.0-rc.1`, and the matching sentence of ADR 0012 are changed in a later change before `v0.1.0`.
- **Review fixes (tasks 7.1 to 7.6).** `TestFormatVersion1LayoutNamesTheDifference` passed, and its subtest `owner_name` failed with the owner name comparison removed in a temporary edit; `TestReferenceGenerationOfFormatVersion1`, now with the tar attributes of the reference, failed with "entry mode" on a temporary copy whose `RECOVERY.txt` header had mode 0644. `gofmt -l .`, `go vet ./...`, `go test -race ./...`, `mise run lint` and `openspec validate freeze-format-version-1 --strict` passed again.

Not run here: macOS and Windows, where CI runs the archive and offline tests. Evidence level: mock, the code of `v0.1.0-rc.1` for the reference generation, and the real age and tar commands for its recovery.

## bw Process and Profile Tests

The change bw-process-adapter adds tests in two packages. Neither needs a network, an account or a `bw` installation in its default run.

- `internal/bwcli`: the client runs against a fake `bw`, the `main` package `internal/bwcli/fakebw`. `TestMain` builds it once per package run into a temporary directory, so it works on Linux, macOS and Windows without a shell or Node. The fake reads a scenario file from the data directory it receives in `BITWARDENCLI_APPDATA_DIR` and appends one record per start: arguments, the full environment, the working directory and whether standard input was empty. Tests check the allowlist, the session key rule and the arguments from these records. Each behavior of the fake names its evidence in the package comment: the [code notes](../research/bw-cli-code-notes-2026-11-15.md), the [live probe](../research/vaultwarden-live-probe-2026-11-14.md) or an unauthenticated run. The login tests use a fake terminal, because `go test` has none.
- `internal/profile`: temporary directories as profile location, an injected clock, random source and removal function, and a logout function supplied by the test. Every pre-existing file in the location is hashed before and after the listing of leftovers.

The fake can drift from the real `bw`. The tests `TestRealBW…` in `internal/bwcli` compare the cases that need no login with the real program. They run only when `BW_TAKEOUT_REAL_BW` holds the absolute path of a `bw` executable, and report a skip otherwise. Run them by hand in the dev container:

```sh
BW_TAKEOUT_REAL_BW="$(command -v bw)" go test -count=1 -run TestRealBW -v ./internal/bwcli/
```

They are not offline. Each test creates a fresh profile, and the first start of a fresh profile sends one anonymous configuration request to `https://api.bitwarden.com` (finding 12 of the code notes). `bw` has no switch to turn this off. CI does not run them, because CI has no `bw`. Cases with a login run in the [Vaultwarden tests](#vaultwarden-tests): the interactive login through the built `bw-takeout backup`, with the address and the password typed at a pseudo-terminal. The login failure cases against a server, a wrong password and a wrong two-step code, are automated in the Vaultwarden tests; the interrupt cases are not.

| Test | Real behavior checked | Fake behavior it corresponds to |
|---|---|---|
| `TestRealBWVersionAndHash` | version line, SHA-256 of the resolved file, `data.json` created in the given directory | version line and `data.json` |
| `TestRealBWStatusWithoutLogin` | status `unauthenticated` without `lastSync` | status `unauthenticated` without `lastSync` |
| `TestRealBWNotLoggedIn` | class `not_logged_in` for sync, item list and plaintext export | failure followed by an unauthenticated status |
| `TestRealBWCleanExitInCallingEnvironment` | `BW_CLEANEXIT=true` in the calling environment does not reach `bw`, the sync still fails | exit code 0 when `BW_CLEANEXIT` is present |
| `TestRealBWLoginWithoutTerminal` | the real terminal check refuses the login with `/dev/null` on standard input | login refused by the fake terminal |

### Run of 15 November 2026 with the real bw

Dev container, Debian 12, Linux aarch64, Go 1.27.3, `bw` 2026.10.1 in the npm layout, SHA-256 of `bw.js` `8a443d1190643330826e8cc0b27381fba5af5a06c6c3d7c7254033913a51ee9b`. All five tests passed, in 19.6 s together. Each sent one configuration request to Bitwarden Cloud. Not run: the official single-file `bw` for macOS or Windows, and any case with a login.

### Manual Login Exercise

The login cannot run in `go test`, because it needs a terminal and a person who types. The development tool `internal/tools/loginprobe` runs it by hand against a Vaultwarden instance with a synthetic account. It creates a profile, queries the version, sets the server, logs in, reads the status, syncs, reads the status again, logs out and tears down. It prints each step with ok or the failure class, the form of the session key, the status values, whether `lastSync` is later than the start, and the number of `user_` entries left in the data file after the logout. It never prints the session key or any text of `bw`. The logout runs after every login attempt, also a failed one, because `bw` can be logged in although the client refused its session key. The tool did this only after a successful login until the review of 15 November 2026, so the runs of that day read the data file after successful logins only.

The procedure follows the [live probe](../research/vaultwarden-live-probe-2026-11-14.md). Vaultwarden runs inside the dev container on loopback, and the port is forwarded to the host. All files go to the ignored `.local/` directory. Run every command from the repository root.

**1. Fetch Vaultwarden 1.37.4.** The image index is pinned by digest. The manifest for the architecture of the container is taken from the index, and every blob is checked against its digest before it is used. Only the server binary `vaultwarden` and the directory `web-vault/` are unpacked, not the Alpine system around them. Docker is not needed.

```sh
VW="$PWD/.local/vaultwarden"
mkdir -p "$VW/blobs" "$VW/root" "$VW/data"
REPO=vaultwarden/server
INDEX=sha256:19ea2b669945d842dadc3d500f2d6a795866a003330f59a47b9634658bae98bb
ARCH=$(go env GOARCH)
TOKEN=$(curl -fsS "https://auth.docker.io/token?service=registry.docker.io&scope=repository:$REPO:pull" | jq -r .token)
fetch() {
  curl -fsSL -H "Authorization: Bearer $TOKEN" -H "Accept: $3" \
    -o "$VW/blobs/${2#sha256:}" "https://registry-1.docker.io/v2/$REPO/$1/$2" &&
  echo "${2#sha256:}  $VW/blobs/${2#sha256:}" | sha256sum -c --quiet
}
fetch manifests "$INDEX" application/vnd.oci.image.index.v1+json
MANIFEST=$(jq -r --arg a "$ARCH" '.manifests[] | select(.platform.os == "linux" and .platform.architecture == $a) | .digest' "$VW/blobs/${INDEX#sha256:}")
fetch manifests "$MANIFEST" application/vnd.oci.image.manifest.v1+json
for d in $(jq -r '.config.digest, .layers[].digest' "$VW/blobs/${MANIFEST#sha256:}"); do fetch blobs "$d" '*/*'; done
for d in $(jq -r '.layers[].digest' "$VW/blobs/${MANIFEST#sha256:}"); do
  tar -tzf "$VW/blobs/${d#sha256:}" | grep -E '^(vaultwarden$|web-vault/)' >"$VW/members" || continue
  tar -xzf "$VW/blobs/${d#sha256:}" -C "$VW/root" --no-recursion -T "$VW/members"
done
"$VW/root/vaultwarden" --version
sha256sum "$VW/root/vaultwarden"
cat "$VW/root/web-vault/vw-version.json"
```

On Linux arm64 the manifest is `sha256:c82bc74bb0a88821fd3fbce48e7867e8aca4e492e512970a309d02a629ab91d4`, the binary prints `Vaultwarden 1.37.4` and has the SHA-256 of the live probe, `ae658947f85964e934d7673d9cab4c0edbce8e6167422d6ff3b10008e125421d`, and the web vault file names version 2026.7.0. A different value stops the exercise. The line `Web-Vault Version file missing` after the version is expected, because the binary looks for the web vault in its default place.

**2. Create a certificate for `localhost`,** valid for seven days. `bw` refuses servers without HTTPS and trusts this certificate through `NODE_EXTRA_CA_CERTS`, which the tool sets from `-ca`.

```sh
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 7 \
  -subj /CN=localhost -addext subjectAltName=DNS:localhost,IP:127.0.0.1 \
  -keyout "$VW/key.pem" -out "$VW/cert.pem"
chmod 600 "$VW/key.pem"
```

**3. Start the server** in its own terminal of the dev container. Sign-ups are open, SMTP is not configured and icon downloads are off. Stop it later with Ctrl-C.

```sh
VW="$PWD/.local/vaultwarden"
DATA_FOLDER="$VW/data" WEB_VAULT_FOLDER="$VW/root/web-vault" \
ROCKET_ADDRESS=127.0.0.1 ROCKET_PORT=8087 \
ROCKET_TLS="{certs=\"$VW/cert.pem\",key=\"$VW/key.pem\"}" \
DOMAIN=https://localhost:8087 SIGNUPS_ALLOWED=true DISABLE_ICON_DOWNLOAD=true \
"$VW/root/vaultwarden"
```

Check it from another terminal with `curl -fsS --cacert "$VW/cert.pem" https://localhost:8087/alive`, which prints a time.

**4. Forward the port.** VS Code forwards port 8087 to the host when the server starts listening. Otherwise add it in the Ports view. The local address must be `localhost:8087`, because the certificate and `DOMAIN` name it. The instance is then reachable from the host only.

**5. Register the account.** The maintainer opens `https://localhost:8087` in a browser on the host, accepts the self-signed certificate, registers a synthetic account with an address under `example.invalid` and a password used nowhere else, and enables two-step login with an authenticator app. Nothing else goes into the vault. The password and the TOTP seed never go into the repository, a file or the chat.

**6. Build the tool** for the dev container and for macOS:

```sh
go build -o .local/bin/loginprobe ./internal/tools/loginprobe
GOOS=darwin GOARCH=arm64 go build -o .local/bin/loginprobe-darwin-arm64 ./internal/tools/loginprobe
```

**7. Run the five cases in a terminal of the dev container** (Linux arm64, `bw` in the npm layout). The terminal must be a real one, not the output panel of a task. Use a second terminal, because the server runs in the first. Define the call once from the repository root, then run the cases one after the other:

```sh
VW="$PWD/.local/vaultwarden"
probe() { .local/bin/loginprobe -bw "$(command -v bw)" -server https://localhost:8087 -ca "$VW/cert.pem"; }
echoed() { stty -a | tr ' ;' '\n\n' | grep -x -- '-\{0,1\}echo'; }
```

| Case | Command | What the person does |
|---|---|---|
| 1. Successful login with TOTP | `probe; echo "exit $?"; echoed` | Enter address, password and code |
| 2. Wrong password | `probe; echo "exit $?"; echoed` | Enter address and a wrong password |
| 3. Interrupt at the password prompt | `probe; echo "exit $?"; echoed` | Enter the address, then press Ctrl-C at the password prompt |
| 4. Standard input from `/dev/null` | `probe </dev/null; echo "exit $?"; echoed` | Nothing. No prompt may appear |
| 5. Standard output of the tool to a file | `probe >"$VW/probe-out.txt"; echo "exit $?"; echoed; cat "$VW/probe-out.txt"; grep -cE '[A-Za-z0-9+/]{80,}' "$VW/probe-out.txt"` | As in case 1. The prompts still appear, because they go to standard error |

`echoed` prints `echo` when the terminal echoes typed characters and `-echo` when it does not. In case 5 the `grep` counts lines that could hold a session key and must print 0.

**8. Run the two terminal-dependent cases on macOS** with the official single-file `bw`, which is not the npm package under Node, and with the tool built for darwin/arm64. Saving and restoring the terminal state uses other system calls there. In a folder outside the project, in Terminal on the Mac:

```sh
curl -fLO https://github.com/bitwarden/clients/releases/download/cli-v2026.11.2/bw-bit-macos-arm64-2026.11.2.zip
shasum -a 256 bw-bit-macos-arm64-2026.11.2.zip
unzip bw-bit-macos-arm64-2026.11.2.zip
./bw --version
```

The hash must be `845b659c61251c2b6ac88c2f9ddfe72f7d17f28a27cd4c424f0893a6aea9cbc9`, the digest that GitHub lists for this asset of the release `cli-v2026.11.2` (read on 19 December 2026). The pin of 2026.11.1 used `bw-bit-macos-arm64-2026.11.1.zip` with the digest `0447a5c94b5893deb3fbe4f4ac02e8d811e2f9815c27d567d08b4fc70486cff1`. Since 2026.11.0 the single-file zips carry `bw-bit-` (with the Bitwarden-licensed additions) or `bw-oss-` in their name; the exercise uses the `bw-bit-` build, which matches the earlier `bw-macos-arm64` zip. The run of 15 November 2026 used `bw-macos-arm64-2026.10.1.zip` with the digest `4e595f9da80ef8b30abca808d0c78a1560d9589466d1bccd2b3e70f321fb12bf`. Copy `.local/bin/loginprobe-darwin-arm64` and `.local/vaultwarden/cert.pem` from the dev container into the same folder. Then check the forwarded port with `curl -fsS --cacert cert.pem https://localhost:8087/alive` and define the call:

```sh
probe() { ./loginprobe-darwin-arm64 -bw "$PWD/bw" -server https://localhost:8087 -ca "$PWD/cert.pem"; }
echoed() { stty -a | tr ' ;' '\n\n' | grep -x -- '-\{0,1\}echo'; }
```

Run case 1 and case 3 of the table above. The other three cases do not depend on the platform and are not repeated (maintainer decision of 15 November 2026). Do not run the macOS cases when the login fails in the dev container.

**What to record.** For each run: the system, the case, every line the tool printed, the exit status, the output of `echoed`, which prompts appeared, and anything unexpected on the terminal. Once per system: the output of `bw --version`, the SHA-256 of the resolved `bw` file (`sha256sum "$(readlink -f "$(command -v bw)")"` in the dev container, `shasum -a 256 bw` on macOS), `go version`, the operating system version (`uname -a`, `sw_vers` on macOS), and whether the probe left its profile behind (`ls -d "${TMPDIR:-/tmp}"/bw-takeout-loginprobe-*` should find nothing; until the change reuse-cli-profile the probe used the profile location under the cache directory). Once for the server: the Vaultwarden version, the web vault version and, if the web vault shows them, the number of device entries of the account after all runs. Never record the session key, the password, the code, the TOTP seed or text that `bw` wrote to the terminal beyond the prompt names.

**9. Clean up.** Stop the server with Ctrl-C, remove `.local/vaultwarden` and `.local/bin/loginprobe*` in the dev container, remove the folder on the Mac, and delete the entry of the synthetic account from the authenticator app.

### Login Exercise of 15 November 2026

The maintainer ran the five cases in the dev container (Linux arm64, npm `bw` 2026.10.1) and on macOS 26.7.3 arm64 (official single-file `bw` 2026.10.1) the successful login, the interrupt at the password prompt and, in addition, a wrong password, against Vaultwarden 1.37.4 in the dev container. Every case gave the expected failure or success, and the terminal echoed afterwards in every run. An interrupt at the password prompt failed the login with the class `output`, because `bw` ended with exit code 0 and no session key and no signal reached the Go parent. Versions, results, what the logout left in the profile and what was not tested are in the [report](../research/login-exercise-2026-11-15.md). Evidence level: manual end-to-end run with a synthetic account, Vaultwarden only.

### Spec Scenario Coverage of bw-process-adapter

Every scenario of the two specs of the change bw-process-adapter has one test of the same name. The mapping was checked on 15 November 2026 and is complete: 42 scenarios of bw-invocation in `internal/bwcli` and 12 of bw-profile in `internal/profile`. The tests of `internal/bwcli` run against the fake `bw`, those of `internal/profile` against temporary directories. `TestInterruptAtThePasswordPrompt` is built on Unix only, because it sends an interrupt signal to the fake. `TestPermissionsOnLinuxAndMacOS` is skipped on Windows. The scenarios "Login with a terminal" and "Interrupt at the password prompt" were also run by hand with the real `bw`, see the login exercise above.

| Spec | Requirement | Scenario | Test |
|---|---|---|---|
| bw-invocation | Child environment from an allowlist | Exit code override in the calling environment | `bwcli.TestExitCodeOverrideInTheCallingEnvironment` |
|  |  | Runtime options in the calling environment | `bwcli.TestRuntimeOptionsInTheCallingEnvironment` |
|  |  | Certificate authority file configured | `bwcli.TestCertificateAuthorityFileConfigured` |
|  |  | Certificate authority file only in the calling environment | `bwcli.TestCertificateAuthorityFileOnlyInTheCallingEnvironment` |
|  | Every process uses the run's data directory | Version query | `bwcli.TestVersionQuery` |
|  |  | bw uses another data directory | `bwcli.TestBwUsesAnotherDataDirectory` |
|  |  | Kept profile reports another server | `bwcli.TestKeptProfileReportsAnotherServer` |
|  |  | Kept profile reports no server | `bwcli.TestKeptProfileReportsNoServer`, the replacement in the run `run.TestKeptProfileWithoutServerIsReplaced` |
|  |  | Kept profile reports the server in another form | `bwcli.TestKeptProfileReportsTheServerInAnotherForm` |
|  | No interaction outside the login | Locked vault | `bwcli.TestLockedVault` |
|  |  | Command does not end | `bwcli.TestCommandDoesNotEnd` |
|  |  | Run is cancelled | `bwcli.TestRunIsCancelled` |
|  | Session key stays in the child environment | Command after login | `bwcli.TestCommandAfterLogin` |
|  |  | Command before login | `bwcli.TestCommandBeforeLogin` |
|  |  | Command after logout | `bwcli.TestCommandAfterLogout` |
|  |  | Failure with a session key in use | `bwcli.TestFailureWithASessionKeyInUse` |
|  | Interactive login needs a terminal | Login without a terminal | `bwcli.TestLoginWithoutATerminal` |
|  |  | Login with a terminal | `bwcli.TestLoginWithATerminal` |
|  | Session key form decides the login result | Exit code 0 with empty output | `bwcli.TestExitCode0WithEmptyOutput` |
|  |  | Valid session key | `bwcli.TestValidSessionKey` |
|  |  | Session key followed by a line ending | `bwcli.TestSessionKeyFollowedByALineEnding` |
|  |  | Other text next to the key | `bwcli.TestOtherTextNextToTheKey` |
|  |  | Non-zero exit code with a key | `bwcli.TestNonZeroExitCodeWithAKey` |
|  | Interrupted login leaves a usable terminal | Interrupt at the password prompt | `bwcli.TestInterruptAtThePasswordPrompt` |
|  | Output stays in memory | Export | `bwcli.TestExport` |
|  |  | bw writes a file | `bwcli.TestBwWritesAFile` |
|  |  | Output exceeds the limit | `bwcli.TestOutputExceedsTheLimit` |
|  | Results are read from the output | Status of a profile without login | `bwcli.TestStatusOfAProfileWithoutLogin` |
|  |  | Status without a sync time | `bwcli.TestStatusWithoutASyncTime` |
|  |  | Status document does not parse | `bwcli.TestStatusDocumentDoesNotParse` |
|  |  | Unknown status value | `bwcli.TestUnknownStatusValue` |
|  | Failures carry a class and no CLI text | Failed download with a name in the error text | `bwcli.TestFailedDownloadWithANameInTheErrorText` |
|  |  | Not logged in | `bwcli.TestNotLoggedIn` |
|  |  | Not-logged-in text with an unlocked vault | `bwcli.TestNotLoggedInTextWithAnUnlockedVault` |
|  |  | Status query after a failure fails | `bwcli.TestStatusQueryAfterAFailureFails` |
|  |  | Premium required | `bwcli.TestPremiumRequired` |
|  |  | Unrecognized error text | `bwcli.TestUnrecognizedErrorText` |
|  | Decryption error lines are counted | Export with decryption errors | `bwcli.TestExportWithDecryptionErrors` |
|  |  | Export without error lines | `bwcli.TestExportWithoutErrorLines` |
|  | Identity of bw is reported and never judged | Version unknown to this project | `bwcli.TestVersionUnknownToThisProject` |
|  |  | Version output is empty | `bwcli.TestVersionOutputIsEmpty` |
|  | Attachments are requested by ID | Download by ID pair | `bwcli.TestDownloadByIDPair` |
|  |  | ID that starts with a dash | `bwcli.TestIDThatStartsWithADash` |
|  | Server address is checked before use | Address without HTTPS | `bwcli.TestAddressWithoutHTTPS` |
|  |  | HTTPS address | `bwcli.TestHTTPSAddress` |
|  |  | Address that bw stores as no address | `bwcli.TestAddressThatBwStoresAsNoAddress`, `bwcli.TestValidServerAddressExported` (change reuse-cli-profile) |
|  | Organization exports are requested by ID | Export by organization ID | `bwcli.TestExportByOrganizationID` |
|  |  | Organization ID that starts with a dash | `bwcli.TestOrganizationIDThatStartsWithADash` |
|  |  | Failed organization export with a name in the error text | `bwcli.TestFailedOrganizationExportWithANameInTheErrorText` |
|  | Organization list is read from its output | Two memberships | `bwcli.TestTwoMemberships` |
|  |  | Entry without a role | `bwcli.TestEntryWithoutARole` |
|  |  | No membership | `bwcli.TestNoMembership` |
|  | A failed logout is classified by the status | Logout without a login | `bwcli.TestLogoutWithoutLogin`, the class table `bwcli.TestFailedLogoutIsClassifiedByTheStatus` |
|  |  | Logout of an account that stays logged in | `bwcli.TestLogoutOfAnAccountThatStaysLoggedIn` |
|  |  | Status query after a failed logout fails | `bwcli.TestStatusQueryAfterAFailedLogoutFails` |
|  |  | Logout cancelled | `bwcli.TestLogoutCancelled` |
|  |  | Successful logout | `bwcli.TestSuccessfulLogoutStartsNoStatusQuery` |
| bw-profile | One kept profile per server | First run against a server | `profile.TestFirstRunAgainstAServer` |
|  |  | Second run against the same server | `profile.TestSecondRunAgainstTheSameServer` |
|  |  | Two servers | `profile.TestTwoServersHaveTwoProfiles`, the name table `profile.TestTwoServers` |
|  |  | Same server written differently | `profile.TestSameServerWrittenDifferently` |
|  | Profiles live in a state directory of the user | Default location on Linux | `profile.TestDefaultLocationOnLinux` |
|  |  | State directory given on Linux | `profile.TestStateDirectoryGivenOnLinux` |
|  | One run per profile at a time | Second run against the same server | `profile.TestSecondLockInTheSameProcess`, `profile.TestSecondLockInAChildProcess`, `profile.TestLockHeldByAChildProcess` |
|  |  | Lock after a killed run | `profile.TestLockHeldByAChildProcess` |
|  |  | Runs against different servers | `profile.TestLocksOfTwoServers` |
|  | A kept profile that cannot be used is replaced | File left in the working directory | `profile.TestFileLeftInTheWorkingDirectory` |
|  |  | Version query fails with the kept profile | `run.TestVersionQueryFailsWithTheKeptProfile` |
|  |  | The new profile fails as well | `run.TestTheNewProfileFailsAsWell` |
|  |  | Removal fails | `profile.TestReplacementRemovalFails`, `profile.TestOpenWithAProfileThatCannotBeRemoved` |
|  | Profile is readable by the owner only | Permissions on Linux and macOS | `profile.TestPermissionsOnLinuxAndMacOS` |
|  |  | Reused profile with a wider mode | `profile.TestReusedProfileIsReadableByTheOwnerOnly` |
|  |  | Reused profile with a file of a second hard link | `profile.TestReusedProfileWithAForeignEntry` |
|  | Separate data and working directories | New profile | `profile.TestNewProfile` |
|  | Teardown keeps a logged-out profile | Teardown after a successful run | `profile.TestTeardownAfterASuccessfulRun`, with the status of the fake `run.TestTwoRunsReuseTheProfile` |
|  |  | Logout fails | `profile.TestTeardownLogoutFails` |
|  |  | Removal fails | `profile.TestTeardownRemovalFails` |
|  |  | Teardown without login | `profile.TestTeardownWithoutLogin` |
|  | Leftover profiles are reported and never removed | Leftover from a killed run | `profile.TestLeftoverFromAKilledRun` |
|  |  | Leftover from an earlier version | `profile.TestLeftoverFromAnEarlierVersion` |
|  |  | Own profile | `profile.TestOwnProfileIsNoLeftover` |
|  |  | Kept profiles | `profile.TestKeptProfilesAreNoLeftovers` |
|  |  | Unrelated entries in the profile location | `profile.TestUnrelatedEntriesInTheProfileLocation` |

The change reuse-cli-profile replaced the rows of "Fresh profile for every run" and "Teardown removes the profile" by those of the kept profile (6 December 2026). The default locations of macOS and Windows have their own tests, `profile.TestDefaultLocationOnMacOS` and `profile.TestDefaultLocationOnWindows`, built on their platform only; `profile.TestRelativeStateDirectoryIsIgnoredOnLinux` checks that a relative `XDG_STATE_HOME` is ignored. The lock tests start the test binary again as a helper process that holds or tries the lock; the helper is selected in `TestMain` and reports no skip. `profile.TestTeardownWithAStrayFile` checks that a file in the working directory makes teardown remove the profile also after a clean logout, and `profile.TestIncompleteProfileIsReplaced` that a kept profile without its data directory is replaced. The run tests of the two replacement scenarios are in `internal/run`, because the version query needs the fake `bw`.

The change reuse-cli-profile added the three rows of a kept profile to "Every process uses the run's data directory" (6 December 2026). Beside them, `bwcli.TestKeptProfileNeedsTheStatus` checks that the version query alone does not confirm a kept data directory, `bwcli.TestKeptProfileWithoutDataFile` that a kept directory without `data.json` fails as a new one does, and `bwcli.TestNewProfileIsConfirmedByTheVersionQuery` that a new profile is confirmed as before and starts no status query. `bwclitest.TestFakeKeepsTheLoginStateAcrossRuns` and `bwclitest.TestFakeLoginStateAfterARefusedLogin` check the login state the fake keeps in its data directory across runs.

The change logout-when-logged-out added the five rows of the requirement "A failed logout is classified by the status" (6 December 2026). Beside them, `bwcli.TestOtherLogoutFailuresStartNoStatusQuery` checks that a stray file and a timeout of the logout start no status query, `bwcli.TestFailedLogoutIsClassifiedByTheStatus` that the query receives no session key and the logout does, and `bwclitest.TestFakeRefusesTheLogoutAfterALoginThatLogsOut` that the fake answers a logout after a login behavior with `LogOut` as `bw` does without a login. `bwcli.TestNoStatusQueryForOtherCommands` no longer lists the logout.

The change organization-export added the six rows of the two organization requirements. Beside them, `bwcli.TestOrganizationListEntryWithAnIDThatIsNotAUUID` and `bwcli.TestOrganizationListForms` check that any other list form is the class `output`, `bwcli.TestOrganizationListOutputIsWiped` that the raw list is wiped after decoding, `bwcli.TestEmptyOrganizationExportNamesTheOrganization` and `bwcli.TestOrganizationFailureText` that a failure names the organization ID, and `bwcli.TestNotLoggedIn` covers the three new commands. `bwcli.TestOrganizationExportThatLogsOut` uses the logout hook of the fake (`Behavior.LogOut`, checked by `bwclitest.TestFakeLogsOutAfterAnAnswer`): after an organization export that fails through the hook, the client reports `not_logged_in` with the organization ID, and a following vault command fails as not logged in. This models the 401 logout of the [organization spike](../research/organization-export-spike-2026-11-21.md).

### Test Run of 15 November 2026, bw-process-adapter

In the dev container on Debian 12, Linux 6.8 aarch64, with Go 1.27.3 and OpenSpec 2.0.0: `gofmt -l .` printed nothing, `go vet ./...` passed, `go test -count=1 -json ./... | go run ./internal/tools/skipreport` passed in all packages with only expected skips, and `go test -race ./...` passed. The skips were `TestLeaveGenerationForOfflineExercise`, `TestKillHelper` and the five `TestRealBW…` tests, each with its reason. `GOOS=darwin` and `GOOS=windows` builds and `go vet` passed for `./...`. Evidence level: mock, against the fake `bw`.

Not run in the dev container: the tests on macOS, Windows and Linux amd64, which ran in CI afterwards, see [CI run of bw-process-adapter](#ci-run-of-15-november-2026-bw-process-adapter); the `TestRealBW…` tests in this run, which ran separately on the same day (see above); any automated test with a login; Bitwarden Cloud.

### Test Run of 16 November 2026, archived-item-list

In the dev container on Debian 12, Linux 6.8 aarch64, with Go 1.27.3 and OpenSpec 2.0.0: `gofmt -l .` printed nothing, `go vet ./...` passed, `go test -count=1 -json ./... | go run ./internal/tools/skipreport` passed in all packages with only expected skips, and `go test -race ./...` passed. The skips were `TestLeaveGenerationForOfflineExercise`, `TestKillHelper` and the five `TestRealBW…` tests, each with its reason. `TestRecoveryWithStandardTools` ran with the `age` and `tar` commands and unpacked the four documents byte for byte. `GOOS=darwin` and `GOOS=windows` `go vet ./...` passed. The key-material search printed nothing. Evidence level: mock.

Not run in the dev container: the tests on macOS, Windows and Linux amd64, which ran in CI afterwards, see [CI run of archived-item-list](#ci-run-of-16-november-2026-archived-item-list); any test with a real capture, an account that may not archive, the trash, or an archived item with an attachment.

## Collection Tests

The change capture-collection adds `internal/collect`. It has two layers (design D11 of that change):

- **Unit tests** run the collection against an in-memory vault. It answers each call from a queue per method, records the calls, and reports a call without a queued answer as a test failure. The clock is fixed with a sub-millisecond part, and the wait before a retry records its duration and returns at once. They cover every scenario of the spec, every row of the classification table of design D7, the millisecond precision of the freshness check, a failure of each of the four document commands, and the clearing of documents and attachment content.
- **Integration tests** named `TestIntegration…` start the real `bwcli.Client` against the fake `bw` of `internal/bwcli/bwclitest`, with the documents and attachments of the intact `capturetest` fixture as answers. `TestMain` builds the fake once per package run. They log in through a fake terminal, run the snapshot, `archive.NewWriter`, the attachments, `verify` and `publish.Publish` to a published generation, and open it again with `archive` and the test identity.

A retry of a download with a later success is covered at unit level only. When these tests were written, the fake gave the same command one fixed answer; since the change login-retry it can answer a command differently per start (`Behavior.First`), which the collection tests do not use.

Evidence level: mock. That `list`, `export` and `get` start no sync of their own comes from the [code notes of 17 November 2026](../research/bw-cli-code-notes-2026-11-17.md), not from a run.

### Spec Scenario Coverage of capture-collection

Every scenario of the capture-collection spec has at least one test in `internal/collect`. The mapping was checked with `go test -list` on 18 November 2026. The change organization-export replaced the rows of "Attachments of personal items are downloaded once" with those of "Attachments in scope are downloaded once" and added the three organization requirements (21 November 2026). Their tests in `internal/collect/organization_test.go` run against the fake `bw`, with the intact organization fixture as answers and its list of organizations, except the plan of an item in both lists and the wipe after a failed organization export, which use the in-memory vault. `TestSessionLostOnAnOrganizationExport` uses the logout hook of the fake. `TestWipeClearsTheOrganizationDocuments` checks that `Snapshot.Wipe` clears the organization documents, also through the slices of `Documents` and `Input`.

| Requirement | Scenario | Test |
|---|---|---|
| Collection starts with a forced sync | Sync fails | `TestSyncFails`, `TestIntegrationFailingSync` |
| Snapshot must be fresh | Fresh snapshot | `TestFreshSnapshot`, precision in `TestFreshnessAtMillisecondPrecision` |
| | Stale snapshot | `TestStaleSnapshot`, `TestIntegrationStaleLastSync` |
| | No last sync time | `TestNoLastSyncTime` |
| | Vault not unlocked | `TestVaultNotUnlocked` |
| Source comes from the status | Source of a capture | `TestSourceOfACapture`, `TestIntegrationIntactRun` |
| Four documents are collected | All documents collected | `TestAllDocumentsCollected`, `TestIntegrationIntactRun` |
| | Export fails | `TestExportFails`, each command in `TestEachDocumentCommandFails` |
| Chosen organizations are checked before the documents | Admin of the chosen organization | `TestAdminOfTheChosenOrganization`, owner in `TestOwnerOfTheChosenOrganization`, order in `TestOrganizationListAfterTheFreshnessCheck` |
| | Member without the role | `TestMemberWithoutTheRole` |
| | Chosen organization not in the list | `TestChosenOrganizationNotInTheList` |
| | Membership not confirmed | `TestMembershipNotConfirmed` |
| | Custom role | `TestCustomRole` |
| | No organization chosen | `TestNoOrganizationChosen` |
| | Organization list fails | `TestOrganizationListFails` |
| Organization source comes from the organization list | Source with two organizations | `TestSourceWithTwoOrganizations`, without a name in `TestOrganizationWithoutAName` |
| Two documents per chosen organization are collected | Two organizations | `TestTwoOrganizations` |
| | Organization export fails | `TestOrganizationExportFails`, wipe in `TestOrganizationExportFailureWipesEarlierDocuments` |
| | Session lost on an organization export | `TestSessionLostOnAnOrganizationExport` |
| Attachments in scope are downloaded once | Attachment shown by both lists | `TestAttachmentShownByBothLists`, for an organization item in `TestOrganizationAttachmentShownByBothLists` |
| | Attachment of a chosen organization | `TestAttachmentOfAChosenOrganization` |
| | Attachment of an organization that is not chosen | `TestAttachmentOfAnOrganizationThatIsNotChosen`, without a chosen organization in `TestOrganizationAttachment` |
| | Unparsable item list | `TestUnparsableItemList` |
| Attachments are handed on one at a time | Two attachments | `TestTwoAttachments` |
| | Receiver fails | `TestReceiverFails`, fixed text in `TestReceiverFailureTextIsNotRepeated` |
| Download results record hash and size | Successful download | `TestSuccessfulDownload` |
| | Error text with a sentinel | `TestErrorTextWithASentinel`, `TestIntegrationSentinelInErrorText` |
| Transient download failures are retried | Second attempt succeeds | `TestSecondAttemptSucceeds` (unit level only) |
| | Every attempt fails | `TestEveryAttemptFails` |
| | Output limit exceeded | `TestOutputLimitExceeded`, row `output` in `TestDownloadClassification` |
| Premium failure is a failed download | Premium required | `TestPremiumRequired`, `TestIntegrationPremiumRequired` |
| Run-level failures end the collection | Session lost during the downloads | `TestSessionLostDuringTheDownloads` |
| | Cancelled run | `TestCancelledRun`, during a wait in `TestCancellationDuringAWait` |
| Decryption error counts are passed on | Plaintext export with decryption errors | `TestPlaintextExportWithDecryptionErrors`, `TestIntegrationDecryptionErrorsOnThePlaintextExport` |
| | Organization export with decryption errors | `TestOrganizationExportWithDecryptionErrors` |
| | Download with decryption errors | `TestDownloadWithDecryptionErrors`, `TestIntegrationDecryptionErrorsOnADownload` |

### Test Run of 18 November 2026, capture-collection

In the dev container on Debian 12, Linux 6.8 aarch64, with Go 1.27.3, age 1.2.1, GNU tar 1.34 and OpenSpec 2.0.0: `gofmt -l .` printed nothing, `go vet ./...` passed, `go test -count=1 -json ./... | go run ./internal/tools/skipreport` passed in all packages with only expected skips, and `go test -race ./...` passed. The skips were `TestLeaveGenerationForOfflineExercise`, `TestKillHelper` and the five `TestRealBW…` tests, each with its reason. `GOOS=darwin` and `GOOS=windows` `go vet ./...` passed. The key-material search printed nothing. Evidence level: mock.

After the review fixes of the same day (tasks 8.1 to 8.5 of the change: the output buffer of `bwcli`, no retry for output beyond the limit, `ErrReceive`, and the per-item views in `verify`), the same checks were run again with the same result and the same seven skips.

Not run in the dev container: the tests on macOS, Windows and Linux amd64; any collection against the real `bw` or a live vault; a premium failure, a stale `lastSync` or decryption error lines from a real server; an archived item with an attachment; an attachment larger than a few kilobytes.

## Backup Run Tests

The change interactive-backup-run adds `internal/run`, `internal/report`, `internal/offline`, `internal/printable` and the `backup` subcommand of `cmd/bw-takeout` (design D11 of that change).

- **Run tests** in `internal/run` start `run.Run` with the real `bwcli.Client` against the fake `bw` of `internal/bwcli/bwclitest`, which `TestMain` builds once per package run. The tests are in the external package `run_test`, so that they can wire the run through `report` as the command does. `export_test.go` exposes two internals: a hook that sees the snapshot, to check that its four documents are wiped, and the logout limit a run uses.
  - A `profile.Store` on a temporary location opens the profile. Its `Created` hook writes the scenario into each new or replaced data directory, and a reused one gets the scenario of its run. Its `RemoveAll` hook moves the record file of the fake out of a profile before the removal, so that the records of all runs survive. The tests check whether the profile directory is kept or removed (change reuse-cli-profile; until then the data directory was moved out of each fresh profile).
  - The terminal is a fake `bwcli.Terminal`, the login reads from the null device, and its standard error is a file. A test of the question after a refused login gives a pipe with the answers as standard input instead, and counts the questions in that file (change login-retry).
  - Signals are a channel that the test writes to. A test sends a signal once the record file shows that the command it wants to interrupt started, or from a hook in the progress recorder or in a publisher that wraps `publish.Publisher`. The hooks place a signal after a failed version query, after the downloads, between the write function and the commit, and between `Publish` and teardown.
  - The clock is fixed, waits between download attempts return at once, and the logout limit is injected: 200 ms in the test of a hanging logout, with a separate test that the default is 10 s.
  - Documents and attachments come from `capturetest`. Every fake command except the login writes a sentinel to standard error.
  - The target is hashed before and after where it must stay untouched. `TMPDIR`, `TMP` and `TEMP` point at an empty directory that must stay empty.
  - A profile directory that cannot be removed is made with a missing write permission on Unix and a file held open inside it on Windows.
- **Report tests** in `internal/report` render synthetic outcomes: a golden test of the example of design D8, the ending lines of each kind of run, and a table test of `ExitStatus` over every row of design D7.
- **Command tests** in `cmd/bw-takeout` run the built binary with a search path that holds no `bw`, user cache directories that must stay empty and a user configuration directory of their own (change named-accounts). They cover the usage errors of `backup` and `backup-standalone`, the checks before the first process, the header and the summary of a call, the signals the command subscribes to, and a comparison of the flags in the usage texts with the [usage page](../user/usage.md) (change multiple-accounts).

The interrupt tests passed `go test -race -count=20 -run 'Interrupt|Terminate|BWEnds' ./internal/run/` in the dev container on 18 November 2026.

The fake ends a command only when it is stopped or when its answer is written, so a `bw` that ends on its own while the run handles an interrupt is placed by a hook, not by timing. The interrupt path of the real `bw` on Windows, where the console sends the interrupt to `bw` as well, is untested.

Evidence level: mock.

### Spec Scenario Coverage of backup-run

Every scenario of the backup-run delta has at least one test. Names without a package are in `internal/run`. The mapping was checked with `go test -list` on 18 November 2026.

| Requirement | Scenario | Test |
|---|---|---|
| Backup inputs are flags | Server flag missing | `main.TestServerFlagMissing` |
| | Server address not HTTPS | `main.TestServerAddressNotHTTPS`, `bwcli.TestValidServerAddressExported` |
| | Address of the Cloud without a host | `main.TestServerAddressOfTheCloudWithoutHost` (change reuse-cli-profile) |
| Organizations are chosen by flag | Two organizations | `main.TestTwoOrganizations`, `TestChosenOrganizations` |
| | Organization ID not a UUID | `main.TestOrganizationIDNotAUUID` |
| | Same organization twice | `main.TestSameOrganizationTwice` |
| | No organization flag | `main.TestNoOrganizationFlag`, `TestNoOrganizationFlag` |
| Recipients come from a file | Two recipients with a comment | `archive.TestTwoRecipientsWithAComment` |
| | Hybrid recipients | `archive.TestParseRecipientFileHybrid/two_hybrid_recipients_with_comments`, `TestBackupToHybridRecipients`, `main.TestHybridRecipientsFileAccepted`, `main.TestUsagePageHybridKeyCommands` (change hybrid-age-recipients) |
| | Invalid line | `archive.TestInvalidLine`, for a damaged hybrid line `archive.TestParseRecipientFileHybrid/damaged_hybrid_line` |
| | Both kinds in one file | `TestBothKindsInOneFile`, `main.TestBothKindsInTheRecipientsFile`, the parser in `archive.TestParseRecipientFileHybrid` (change hybrid-age-recipients) |
| Inputs are checked before the first bw process | Target missing | `TestTargetMissing`, `main.TestBackupTargetMissingWithoutBW`, with a kept profile in `TestFailedCheckLeavesTheKeptProfile` |
| | bw not found | `TestBWNotFound`, `main.TestBackupBWNotFound`, with a kept profile in `TestFailedCheckLeavesTheKeptProfile` |
| A run against a server in use ends before bw | Two runs against one server | `TestTwoRunsAgainstOneServer`, the lock itself in `profile.TestLockHeldByAChildProcess` |
| A profile left logged in is logged out before the login | Profile left locked by a killed run | `TestProfileLeftLockedByAKilledRun`, the third run of `TestTwoRunsReuseTheProfile` |
| | Logout before the login fails | `TestLogoutBeforeTheLoginFails`, at the logout limit in `TestLogoutBeforeTheLoginHangs` |
| | Profile logged out | `TestProfileLoggedOut` |
| The target is untouched until the snapshot is complete | Stale snapshot | `TestStaleSnapshot` |
| | Chosen organization without the role | `TestChosenOrganizationWithoutTheRole` |
| | Organization export fails | `TestOrganizationExportFails` |
| Logout after every login attempt | Login refused | `TestLoginRefused` |
| | Login refused by the server | `TestLoginRefusedByTheServer` |
| | bw logged itself out during the run | `TestOrganizationExportLogsOut`, with a published generation in `TestPublishedGenerationLogoutReportsNoLogin` |
| | Logout refused while bw stays logged in | `TestPublishedGenerationLogoutRefusedWhileLoggedIn` |
| | Failure before the login | `TestFailureBeforeTheLogin` |
| | Login refused twice | `TestLoginRefusedTwice` (change login-retry) |
| A refused login can be tried again | Login at the second attempt | `TestLoginAtTheSecondAttempt` |
| | Three refused logins | `TestThreeRefusedLogins` |
| | Interrupt at a prompt of bw | `TestBWEndedByASignalIsNotRetried` (Linux and macOS), against the real `bw` in the Vaultwarden suite `TestCtrlCAtAPromptEndsTheRun` |
| | No session key | `TestOtherLoginFailuresAreNotRetried` |
| | Logout before the next attempt fails | `TestLogoutBeforeTheNextAttemptFails`, at the logout limit in `TestLogoutBeforeTheNextAttemptHangs` |
| Answers that end the login | Answer no | `TestAnswersThatEndTheLogin`, `TestLoginRefusedByTheServer` |
| | End of input at the question | `TestAnswersThatEndTheLogin`, `TestRetryAnswers` |
| | Unknown answer | `TestUnknownAnswer`, `TestRetryAnswers` |
| | Interrupt at the question | `TestInterruptAtTheQuestion`, `TestRetryEndsWithTheContext` |
| Report names the login attempts | Two attempts | `TestLoginAtTheSecondAttempt`, `report.TestLoginAttemptsLine` |
| | Three failed attempts | `TestThreeRefusedLogins`, `report.TestLoginAttemptsLine` |
| | One attempt | `TestOneLoginAttemptIsNotReported`, `report.TestLoginAttemptsLine` |
| Logout is bounded | Logout hangs | `TestLogoutHangs`, `TestDefaultLogoutLimit`, with a status query that does not end in `TestStatusQueryAfterTheLogoutHangs` |
| Interrupts end the run and keep teardown | Interrupt during the attachments | `TestInterruptDuringTheAttachments`, `TestInterruptMessagesOnStandardError` |
| | Interrupt before the target is touched | `TestInterruptBeforeTheTargetIsTouched` |
| An interrupt during teardown ends the logout | Second interrupt during the logout | `TestSecondInterruptDuringTheLogout`, during the status query after it in `TestSecondInterruptDuringTheStatusQuery`, before the logout in `TestSecondInterruptBeforeTheLogout` |
| The run decides on interrupts itself | bw ends on its own after the interrupt | `TestBWEndsOnItsOwnAfterTheInterrupt`, `report.TestEndingLines` |
| | Terminate signal | `TestTerminateSignal`, `main.TestInterruptSignalsOnUnix` |
| Plaintext stays in memory | No temporary files | `TestNoTemporaryFiles`, `TestDocumentsWipedAfterPublishedRun`, `TestDocumentsWipedAfterWriterFailure` |
| | No temporary files with an organization | `TestNoTemporaryFilesWithAnOrganization` |
| Report shows the setup and the leftovers | Leftovers present | `TestLeftoversPresent` |
| | Chosen organizations | `TestChosenOrganizations`, `report.TestReportWithOneOrganization` |
| Report shows progress per attachment | One download fails | `TestOneDownloadFails` |
| Report shows the verdict in full | Failed verdict | `TestFailedVerdict`, `report.TestEndingLines` |
| Report names the state of the profile | Reused profile | `TestTwoRunsReuseTheProfile`, `report.TestProfileLines` |
| | New profile | `TestTwoRunsReuseTheProfile`, `TestSentinelsInTheVaultAndInBWOutput`, `report.TestProfileLines` |
| | Replaced profile | `report.TestProfileLines`, the other reasons in the run in `TestVersionQueryFailsWithTheKeptProfile`, `TestKeptProfileWithoutServerIsReplaced` and `TestLogoutBeforeTheLoginFails` |
| | Profile kept | `TestVerifiedBackup`, `report.TestProfileLines` |
| | Profile removed | `TestPublishedGenerationLogoutFailed`, `TestInterruptDuringTheLogoutBeforeTheLogin`, `report.TestProfileLines` |
| Report shows how the run ended | Profile not removed | `TestProfileNotRemoved` |
| | Status without server address | `TestStatusWithoutServerAddress`, `report.TestStatusWithoutServerAddressUsesTheFlag` |
| | Organization check failed | `TestOrganizationCheckFailed`, each reason in `report.TestOrganizationFailureLines` |
| | Organization export failed | `TestOrganizationExportFailed`, after the logout of bw in `TestOrganizationExportLogsOut` |
| | Logout without a login | `TestLoginRefusedByTheServer`, `report.TestLogoutLines` |
| Report holds no vault content and no bw text | Sentinels in the vault and in bw output | `TestSentinelsInTheVaultAndInBWOutput` |
| | Sentinel in an organization name | `TestSentinelInAnOrganizationName` |
| | Control characters in the account address | `TestControlCharactersInTheAccountAddress`, `report.TestValuesAreCleaned` |
| | Key path of an unknown export key | `TestKeyPathOfAnUnknownExportKey` (change bw-version-2026-11) |
| Exit status of a backup | Verified backup | `TestVerifiedBackup`, `report.TestExitStatusTable` |
| | Verified backup, bw reported no login at the logout | `TestPublishedGenerationLogoutReportsNoLogin`, `report.TestExitStatusTable` |
| | Unverified backup | `TestUnverifiedBackup` |
| | Published generation, logout failed | `TestPublishedGenerationLogoutFailed` |
| | Failed verdict | `TestFailedVerdict` |
| | No generation and profile not removed | `TestNoGenerationAndProfileNotRemoved` |

Further tests cover the cases of the tasks beyond the scenarios: a target that is a file, an empty or missing recipients file, a CA path that is a directory, a relative `--bw` path, the full intact run with the archive opened again, the first interrupt during the logout, an interrupt during the commit and one just before it, a failed logout, the removal error in the outcome, and the golden report. The review fixes of 18 November 2026 added `TestPublishedGenerationWithFlushError`, `TestFailedVerdictWithFailedAbort`, `TestWriteFailureWithFailedAbort`, `TestPanicKeepsTeardown`, `TestLogoutResultByCause` and `main.TestBrokenPipeOnStandardOutput`, the second round `TestFailureBeforeAnInterruptDuringTheLogout` and `TestSignalAfterTheLogoutReturned` and further cases of `report.TestEndingLines`. Each failed with its fix reverted.

The change logout-when-logged-out added the rows for the logout reported as not needed, and the unit tests `TestLogoutResultOfNotLoggedIn` (the order of cause and class in `logoutResult`) and `report.TestLogoutLines` (the exact `Logout:` line of every result). `TestLogoutFails`, `TestPublishedGenerationLogoutFailed` and `TestSignalAfterTheLogoutReturned` pass unchanged: their fake answers the status as unlocked after the failed logout, so the class stays `exit`. The fake answers a status without a session key differently from the one with a key through `Behavior.NoSession` (`bwclitest.TestFakeBehaviorWithoutASessionKey`), which the tests of the class `locked` and of the hanging query use (6 December 2026).

The change reuse-cli-profile added the rows of its three new requirements and of the kept profile in "Inputs are checked before the first bw process" (6 December 2026). The tests of the changed scenarios of "Logout after every login attempt", "Logout is bounded", "Interrupts end the run and keep teardown" and "Exit status of a backup" keep their names and now check that the profile is kept after a logout that left `bw` logged out (`TestLoginRefused`, `TestLoginRefusedByTheServer`, `TestPublishedGenerationLogoutReportsNoLogin`, `TestInterruptDuringTheAttachments`, `TestVerifiedBackup`) and removed otherwise (`TestPublishedGenerationLogoutRefusedWhileLoggedIn`, `TestLogoutHangs`, `TestPublishedGenerationLogoutFailed`). `TestProfileNotRemoved`, `TestNoGenerationAndProfileNotRemoved` and `TestRemovalFailureInOutcome` now let the logout fail, because only then is the profile removed. `TestSecondInterruptDuringTheLogout` and `TestBWLeavesACoreFile` pass unchanged and still find the profile removed. `TestFailureBeforeTheLogin` checks that the new profile is kept unlocked, and `TestProfileKeptAfterFailedVerdict` replaced `TestProfileRemovedAfterFailedVerdict`. Beyond the scenarios, `TestInterruptDuringTheLogoutBeforeTheLogin` checks that a profile that may still hold a login of an earlier run is removed when an interrupt ends the logout before the login, `TestKeptProfileReportsAnotherServerInTheRun` that a kept profile of another server ends the run before the login and stays, and `TestReplacementRemovalFailsInTheRun` that a replacement whose removal fails ends the run before any `bw` process with the path. The review fixes of 6 December 2026 added `TestBWThatCannotStartKeepsTheProfile`, `TestFailedReplacementIsNotKept`, `profile.TestTeardownAfterAFailedReplacement`, `profile.TestReusedProfileIsReadableByTheOwnerOnly`, `profile.TestReusedProfileWithAForeignEntry`, `profile.TestNameOfAHostWithAReservedWindowsName` and `main.TestServerAddressOfTheCloudWithoutHost`, and the cases of `https://bitwarden.com` in `bwcli.TestValidServerAddressExported`; each failed without its fix. The run tests share one profile location between the runs of a test; the test environment moves the record file of the fake out of a profile before its removal, so that the commands of all runs stay visible. A run killed after its login is modelled by the login state of the fake (`bwclitest.LoginFile`), because an in-process run cannot be killed.

The change login-retry added the rows of its three new requirements and of "Login refused twice" (7 December 2026). The fake now answers a login per call: `Behavior.First` answers the first starts of a command one by one (`bwclitest.TestFakeAnswersTheLoginPerCall`), so a retry with a later success is covered by run tests and not only at unit level. `TestLoginRefusedByTheServer` now answers the question with no. The question itself has unit tests in `internal/run/question_test.go` over a pipe: every answer, a line over 64 bytes, the end of input, a context that ends while the read waits, and that bytes after the line ending stay in the pipe. Beyond the scenarios, `TestSecondAttemptFailsInAnotherWay` checks that the run names the failure of the last attempt, `TestInterruptDuringTheLogoutBeforeTheNextAttempt` that an interrupt ends the logout after a yes and starts no further login, and a case of `TestSentinelsInTheVaultAndInBWOutput` that an answer is not printed. The review fix of 7 December 2026 added `TestInterruptThatFollowsTheEndOfInput`, which fails without its fix: an interrupt that follows the end of input still counts as one at the question, and the logout is not skipped. Its other fix added `TestBWEndedByASignalIsNotRetried`, in a file that is not built on Windows, because a process there has no end by a signal. The behavior of the question on Windows with a real console is untested, and so is Ctrl-C at a prompt of `bw` there.

The change organization-export added the rows of "Organizations are chosen by flag" and the organization scenarios of the modified requirements (21 November 2026). The usage errors of the flag run the built command with the fake `bw` given as `--bw` and check that no profile was created, so no `bw` process can have started. `report.TestReportWithOneOrganization` is the golden report of a run with one organization; the golden report of a run without one, `report.TestReportOfTheDesignExample`, is unchanged. The finding line with the organization is in `report.TestFindingLineNamesEverySetField` and `report.TestFindingLineOfAChangedOrganization`.

### Spec Scenario Coverage of named-accounts

Every scenario of the four deltas of the change named-accounts has at least one test. Names without a package are in `internal/run`. The mapping was checked with `go test -list` on 8 December 2026.

| Requirement | Scenario | Test |
|---|---|---|
| backup-config: The configuration file has a default location | Default location on Linux | `config.TestDefaultPathOnLinux` |
|  | File given by flag | `main.TestAccountFromTheFile` |
|  | No file at the default location | `main.TestNoFileAtTheDefaultLocation`, `config.TestMissingOrUnreadableFile` |
| backup-config: The file is TOML and read strictly | Unknown key | `config.TestFileIsReadStrictly`, `main.TestErrorsOfTheFile` |
|  | Duplicate section | `config.TestFileIsReadStrictly`, `main.TestErrorsOfTheFile` |
|  | Wrong type | `config.TestFileIsReadStrictly` |
|  | Error in an account that is not chosen | `config.TestFileIsReadStrictly`, `main.TestErrorsOfTheFile` |
| backup-config: No key gets a second value | Key twice in two spellings | `config.TestAKeyIsNeverGivenTwice` |
|  | Section written as a list | `config.TestASectionIsNeverBuiltFromAnArray` |
| backup-config: Accounts are sections with restricted names | Chosen account | `config.TestAccountsAreSections` |
|  | Unknown account | `config.TestAccountsAreSections`, `main.TestErrorsOfTheFile` |
|  | Name with a dot | `config.TestAccountsAreSections` |
| backup-config: An account names its address, server, target and recipients | Complete account | `config.TestAccountValues` |
|  | Missing email | `config.TestAccountValues` |
|  | Server not HTTPS | `config.TestAccountValues`, `main.TestErrorsOfTheFile` |
|  | Organization ID given twice | `config.TestAccountValues`, `main.TestErrorsOfTheFile` |
|  | Organizations in the order of the list | `config.TestAccountValues`, `main.TestAccountFlagAlone` |
| backup-config: Defaults complete an account | Recipients from the defaults | `config.TestDefaultsCompleteAnAccount` |
|  | Account value replaces the default | `config.TestDefaultsCompleteAnAccount` |
|  | Target in the defaults | `config.TestDefaultsCompleteAnAccount`, `main.TestErrorsOfTheFile` |
| backup-config: Paths in the file are portable | Home directory | `config.TestPathsInTheFile` |
|  | Relative path | `config.TestPathsInTheFile` |
|  | Documents directory | `config.TestPathsInTheFile` |
|  | Environment variable not expanded | `config.TestPathsInTheFile` |
|  | Unsupported prefixes | `config.TestUnsupportedPrefixes` |
| backup-config: Flags keep their meaning without a file | File present, flags given | `main.TestFlagsDoNotReadTheFile` |
| backup-run: The account flag replaces the input flags | Account flag alone | `main.TestAccountFlagAlone` |
|  | Account flag with a target flag | `main.TestAccountFlagWithAnInputFlag` |
|  | Account flag twice | `main.TestRepeatedAccountFlag` |
|  | Configuration flag without an account | `main.TestConfigFlagWithoutAccount` |
| backup-run: The email flag names the login address | Address without an at sign | `main.TestInvalidEmailFlag`, `bwcli.TestValidEmailAddress` |
|  | Address that reads as an option | `main.TestInvalidEmailFlag`, `bwcli.TestValidEmailAddress` |
|  | Valid address | `main.TestEmailFlag`, `TestEveryAttemptPassesTheAddress` |
|  | Flags without an email address | `main.TestEmailFlag`, `bwcli.TestLoginArguments`, `collect.TestAccountAccepted` |
| backup-run: An address that the Windows shell would read ends the run | Batch file and an address with an ampersand | `TestAddressThatTheWindowsShellWouldRead` |
|  | Batch file and a server address with an ampersand | `TestServerAddressThatTheWindowsShellWouldRead` |
|  | Executable file | `TestAddressThatBWReceives`, `TestServerAddressThatBWReceives` |
| backup-run: Report names a failed check of a run with a configuration file | Missing target named by the file | `TestFailedCheckNamesThePath`, `report.TestFailedCheckLines` |
|  | Missing target given by flag | `report.TestFailedCheckLines`, `main.TestBackupTargetMissingWithoutBW` |
| backup-run: Report names the certificate authority file of the configuration file | Certificate authority file from the configuration file | `TestSetupNamesTheCertificateAuthority`, `report.TestCertificateAuthorityLine` |
| backup-run: Report names a failed account check | Another account logged in | `report.TestAccountFailureLines`, `TestAnotherAccountEndsTheRun` |
|  | Status without an address | `report.TestAccountFailureLines` |
| backup-run: Backup inputs are flags | Server flag missing | `main.TestServerFlagMissing` |
|  | Server address not HTTPS | `main.TestServerAddressNotHTTPS` |
|  | Address of the Cloud without a host | `main.TestServerAddressOfTheCloudWithoutHost` |
| backup-run: Report shows the setup and the leftovers | Leftovers present | `TestLeftoversPresent` |
|  | Chosen organizations | `TestChosenOrganizations`, `report.TestReportWithOneOrganization` |
|  | Run with a configuration file | `report.TestReportOfARunWithAConfigurationFile`, `TestSetupNamesTheConfigurationFile`, `main.TestAccountFromTheFile` |
|  | Run with flags only | `report.TestReportOfARunFromFlags` |
| backup-run: Report shows how the run ended | Profile not removed | `TestProfileNotRemoved` |
|  | Status without server address | `TestStatusWithoutServerAddress`, `report.TestStatusWithoutServerAddressUsesTheFlag` |
|  | Organization check failed | `TestOrganizationCheckFailed`, each reason in `report.TestOrganizationFailureLines` |
|  | Organization export failed | `TestOrganizationExportFailed`, after the logout of bw in `TestOrganizationExportLogsOut` |
|  | Logout without a login | `TestLoginRefusedByTheServer`, `report.TestLogoutLines` |
| backup-run: Organizations are chosen by flag | Two organizations | `main.TestTwoOrganizations`, `TestChosenOrganizations` |
|  | Organization ID not a UUID | `main.TestOrganizationIDNotAUUID` |
|  | Same organization twice | `main.TestSameOrganizationTwice` |
|  | No organization flag | `main.TestNoOrganizationFlag`, `TestNoOrganizationFlag` |
| bw-invocation: The login receives a given email address | Login with an address | `bwcli.TestLoginArguments`, `e2e.TestIntactVaultThroughTheConfigurationFile` |
|  | Login without an address | `bwcli.TestLoginArguments` |
|  | Second attempt with an address | `TestEveryAttemptPassesTheAddress` |
| capture-collection: The account is confirmed after the status | Same address in another case | `collect.TestAccountAccepted`, `TestAccountInAnotherCase` |
|  | Another account | `collect.TestAccountRefused`, `TestAnotherAccountEndsTheRun` |
|  | Status without an address | `collect.TestAccountRefused` |
|  | No expected address | `collect.TestAccountAccepted` |

The change multiple-accounts renamed four command tests of this table: `main.TestAccountFlagAlone` is now `main.TestAccountNamedAsArgument`, `main.TestAccountFlagWithAnInputFlag` is `main.TestInputFlagGivenToBackup`, `main.TestRepeatedAccountFlag` is `main.TestFormerAccountFlag` with `main.TestNameGivenTwice`, and `main.TestConfigFlagWithoutAccount` is `main.TestConfigFlagGivenToStandalone`, see the [coverage of multiple-accounts](#spec-scenario-coverage-of-multiple-accounts).

Beyond the scenarios, `config.TestMessagesRepeatNoValue` checks that no message about the file repeats a value, also not through a message of the TOML library, `config.TestMessagesArePrintable` that a key cannot steer the terminal, and `config.TestFileIsReadStrictly` that a key in another case and an array of tables are refused, which the library alone accepts. `config.TestExampleOfTheConfigurationPage` reads the example of the [configuration page](../user/configuration.md). `config.TestUnknownUserDirectory` covers a user directory that the platform does not report. `bwcli.TestNewRefusesAnInvalidAddress` checks that no caller can pass an unchecked address to `bw`, `collect.TestAccountCheckAfterTheFreshness` the order of the two checks, and a case of `TestSentinelsInTheVaultAndInBWOutput` the output of a refused account. The user directories that `adrg/xdg` reports on each platform are not tested. The refusal of a server or email address on Windows is tested with the operating system of the checks replaced, so it runs on every platform; the behavior of `cmd.exe` that it guards against was not observed.

### Spec Scenario Coverage of multiple-accounts

Every scenario of the two deltas of the change multiple-accounts has at least one test. Names without a package are in `internal/run`. The mapping was checked with `go test -list` on 9 December 2026.

| Requirement | Scenario | Test |
|---|---|---|
| backup-config: Without names every account is backed up in the order of the file | Two accounts, no name | `config.TestLoadAllOrder`, `main.TestOrderOfTheAccounts`, `main.TestHeaderOfEachAccount` |
|  | Order of the file, not of the alphabet | `config.TestLoadAllOrder`, `main.TestOrderOfTheAccounts` |
|  | File without accounts | `config.TestLoadAllErrors`, `main.TestErrorsOfTheFile` |
| backup-config: The configuration file has a default location | Default location on Linux | `config.TestDefaultPathOnLinux`, `main.TestAccountFromTheFile` |
|  | File given by flag | `main.TestAccountFromTheFile` |
|  | No file at the default location | `main.TestNoFileAtTheDefaultLocation`, `config.TestMissingOrUnreadableFile` |
| backup-config: Accounts are sections with restricted names | Chosen account | `config.TestLoadAllOrder`, `main.TestAccountNamedAsArgument` |
|  | Unknown account | `config.TestLoadAllErrors`, `main.TestErrorsOfTheFile` |
|  | Name with a dot | `config.TestLoadAllErrors`, `config.TestAccountsAreSections` |
| backup-config: Flags keep their meaning without a file | File present, flags given | `main.TestFlagsDoNotReadTheFile` |
| backup-run: Two backup commands | Input flag given to the backup command | `main.TestInputFlagGivenToBackup` |
|  | Former account flag | `main.TestFormerAccountFlag` |
|  | Account name given to the standalone command | `main.TestAccountNameGivenToStandalone` |
|  | Configuration flag given to the standalone command | `main.TestConfigFlagGivenToStandalone` |
| backup-run: Accounts of a call are named as arguments | Two names | `main.TestOrderOfTheAccounts`, `config.TestLoadAllOrder` |
|  | Name given twice | `main.TestNameGivenTwice` |
|  | Flag after a name | `main.TestFlagAfterAName` |
| backup-run: Every account is checked before the first bw process | Target of one account missing | `TestTargetOfOneAccountMissing`, `main.TestSkippedAccountOfTheCall` |
|  | Every account fails its checks | `TestEveryAccountFailsItsChecks` |
|  | Target removed after the first checks | `TestTargetRemovedAfterTheFirstChecks` |
| backup-run: Accounts are backed up one after the other | Login of the first account declined | `TestLoginOfTheFirstAccountDeclined` |
|  | Failed verdict of the first account | `TestFailedVerdictOfTheFirstAccount` |
|  | Two accounts on one server | `TestTwoAccountsOnOneServer` |
| backup-run: An interrupt ends the remaining accounts | Interrupt during the first of two accounts | `TestInterruptDuringTheFirstOfTwoAccounts` |
|  | Interrupt at the question after a refused login | `TestInterruptAtTheQuestionOfTheFirstAccount` |
|  | Ctrl-C at a prompt of bw | `TestCtrlCAtAPromptOfBWEndsTheCall` (Linux and macOS), against the real `bw` in the Vaultwarden suite `e2e.TestCtrlCAtAPromptEndsTheCall` |
|  | Login without a session key | `TestLoginWithoutASessionKeyEndsTheCall` |
| backup-run: A header names each account before its login | Second of three accounts | `report.TestHeader`, `report.TestReportOfACall` |
|  | Report redirected to a file | `main.TestHeaderOfEachAccount`, `report.TestHeaderOnStandardError`, with a standard output that reports a terminal in `main.TestHeaderOnATerminal` |
|  | Standalone command | `main.TestStandaloneWritesNoHeader` |
| backup-run: A summary closes a call over several accounts | Mixed results | `report.TestSummary`, `TestTargetOfOneAccountMissing` |
|  | Account not started after an interrupt | `report.TestSummary`, `TestInterruptDuringTheFirstOfTwoAccounts` |
|  | One account | `report.TestNoSummaryForOneAccount`, `main.TestAccountFromTheFile` |
| backup-run: Exit status of a call over several accounts | Verified and unverified | `report.TestCallExitStatus` |
|  | Verified and failed | `report.TestCallExitStatus`, `TestLoginOfTheFirstAccountDeclined` |
|  | Unverified and a failed logout | `report.TestCallExitStatus` |
|  | Every account verified | `report.TestCallExitStatus`, `TestTwoAccountsOnOneServer` |
| backup-run: Backup inputs are flags | Server flag missing | `main.TestServerFlagMissing` |
|  | Server address not HTTPS | `main.TestServerAddressNotHTTPS` |
|  | Address of the Cloud without a host | `main.TestServerAddressOfTheCloudWithoutHost` |
| backup-run: Organizations are chosen by flag | Two organizations | `main.TestTwoOrganizations`, `TestChosenOrganizations` |
|  | Organization ID not a UUID | `main.TestOrganizationIDNotAUUID` |
|  | Same organization twice | `main.TestSameOrganizationTwice` |
|  | No organization flag | `main.TestNoOrganizationFlag`, `TestNoOrganizationFlag` |
|  | Account without organizations | `config.TestAccountValues`, `TestNoOrganizationFlag` |
| backup-run: The email flag names the login address | Address without an at sign | `main.TestInvalidEmailFlag`, `bwcli.TestValidEmailAddress` |
|  | Address that reads as an option | `main.TestInvalidEmailFlag`, `bwcli.TestValidEmailAddress` |
|  | Valid address | `main.TestEmailFlag`, `TestEveryAttemptPassesTheAddress` |
|  | Flags without an email address | `main.TestEmailFlag`, `bwcli.TestLoginArguments` |

The tests of the call over several accounts run `run.RunAll` against the fake `bw`, wired through `report.Call` as the command wires it. The accounts of a call share the server of the fake, so they share one kept profile, and the test double of `run.Calls` writes the scenario of each account into it before its run. The scenarios answer the status of a kept profile as unauthenticated, so the second account reuses the profile.

Beyond the scenarios, `TestCheckTouchesNoProfile` checks that `run.Check` opens no profile and gives the outcome a run gives when its checks fail, and `TestCrashDumpLimitThatCannotBeSetSkipsEveryAccount` that a crash dump limit that cannot be set skips every account and starts no `bw` process. Three tests place a signal outside a run: `TestSignalBetweenTwoAccounts` between the teardown of the first account and the next run, where no `bw` process starts for the second account and standard error holds `Interrupted.` and nothing about a logout; `TestSecondInterruptDuringTheLogoutOfTheFirstAccount`, where the logout is skipped as in a run of one account and no second account starts; and `TestInterruptDuringTheChecksOfAllAccounts`, where no run starts. The five interrupt tests of the call passed `go test -race -count=20` in the dev container on 9 December 2026. `TestSentinelsInTheVaultsOfTwoAccounts` runs a call over two accounts with sentinels in both vaults and finds none in standard output or standard error, and `report.TestSummaryValuesAreCleaned` checks the summary for control characters. `report.TestReportOfACall` is the golden report of a call with a skipped account, and `report.TestInterruptBetweenRuns` the message between two runs. `config.TestLoadAllOrder` checks that a section written partly with dotted keys keeps the position of its first key, that accounts written with dotted keys only keep their order, and that `[account.b]` before `[account.a]` keeps that order. `config.TestLoadAllErrors` checks that an error in an account that is not named still fails the call, and `config.TestLoadAllDoesNotRepeatAnInvalidName` that an invalid name given as an argument is not repeated. The review fixes of 9 December 2026 added `main.TestNameAfterTheTerminator`, an account name that starts with `-` after `--`, and `main.TestRepeatedInvalidNameIsNotRepeated`, and those of 10 December 2026 `TestCtrlCAtAPromptOfBWEndsTheCall`, in a file that is not built on Windows, and cases of `main.TestFormerAccountFlag` for the hint of the former `--account`; each failed without its fix.

The command tests of the flag way now call `backup-standalone` with the assertions they had. The tests of `--account` became tests of names as arguments: `main.TestAccountFlagAlone` is `main.TestAccountNamedAsArgument`, `main.TestAccountFlagWithAnInputFlag` is `main.TestInputFlagGivenToBackup`, `main.TestRepeatedAccountFlag` is `main.TestFormerAccountFlag` together with `main.TestNameGivenTwice`, `main.TestConfigFlagWithoutAccount` is `main.TestConfigFlagGivenToStandalone`, and `main.TestUsageNamesBothSubcommands` is `main.TestUsageNamesEveryCommand`.

### Test Run of 18 November 2026, interactive-backup-run

In the dev container on Debian 12, Linux 6.8 aarch64, with Go 1.27.3: `gofmt -l .` printed nothing, `go vet ./...` passed for Linux, `GOOS=darwin` and `GOOS=windows`, `go test -count=1 -json ./... | go run ./internal/tools/skipreport` passed in all packages with only expected skips, and `go test -race ./...` passed. The skips were `TestLeaveGenerationForOfflineExercise`, `TestKillHelper` and the five `TestRealBW…` tests, each with its reason. The change added no skip. It moved the Windows skip of `TestPartialGenerationByAnotherPath` in `.github/expected-skips.txt` from `cmd/bw-takeout` to `internal/offline` together with the test. `cmd/bw-takeout` was built for `darwin/arm64` and `windows/amd64`. The key-material search printed nothing. Evidence level: mock.

Not run in the dev container: the tests on macOS, Windows and Linux amd64, any backup against the real `bw` or a live server, the [manual backup exercise](#manual-backup-exercise), an interrupt of the real `bw` on any platform, and attachments larger than a few kilobytes. The manual exercise ran later the same day, see [its record](#backup-exercise-of-18-november-2026).

### Manual Backup Exercise

The backup needs a terminal and a person who types, so it cannot run in `go test`. This exercise runs `bw-takeout backup` by hand against the Vaultwarden instance of the [login exercise](#manual-login-exercise), with a synthetic account. It is the first full run against a real server. It measures how long the logout takes and checks whether an archived item with an attachment reaches the generation, which was not observed yet. All files go to the ignored `.local/` directory. Run every command from the repository root in a real terminal of the dev container.

**1. Start the server.** Follow steps 1 to 4 of the login exercise: fetch Vaultwarden 1.37.4, create the certificate, start the server and forward port 8087.

**2. Prepare the account** in the web vault at `https://localhost:8087` on the host. Use a synthetic account with an address under `example.invalid`, a password used nowhere else, and two-step login with an authenticator app. The account of the login exercise can be reused. The vault holds exactly:

- a login item with a passkey,
- a login item with one attachment,
- an archived login item with one attachment.

The web vault cannot create a passkey by hand, so the first item is imported. The following commands write an import file in the Bitwarden JSON format with one login item and one passkey. The key is generated on the spot and exists only in `.local/` and in the synthetic vault:

```sh
EX="$PWD/.local/backup-exercise"
mkdir -p "$EX"
KEY=$(openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 | openssl pkcs8 -topk8 -nocrypt -outform DER | basenc --base64url -w0 | tr -d =)
CRED=$(cat /proc/sys/kernel/random/uuid)
HANDLE=$(head -c 16 /dev/urandom | basenc --base64url -w0 | tr -d =)
jq -n --arg key "$KEY" --arg cred "$CRED" --arg handle "$HANDLE" '{encrypted: false, folders: [], items: [{
  type: 1, name: "exercise passkey", favorite: false, reprompt: 0,
  login: {username: "exercise", password: null, totp: null, uris: [{uri: "https://passkey.example.invalid", match: null}],
    fido2Credentials: [{credentialId: $cred, keyType: "public-key", keyAlgorithm: "ECDSA", keyCurve: "P-256",
      keyValue: $key, rpId: "passkey.example.invalid", userHandle: $handle, userName: "exercise", counter: "0",
      rpName: "Exercise", userDisplayName: "Exercise", discoverable: "true", creationDate: "2026-11-18T00:00:00.000Z"}]}}]}' \
  >"$EX/import.json"
head -c 20000000 /dev/urandom >"$EX/attachment-personal.bin"
head -c 20000000 /dev/urandom >"$EX/attachment-archived.bin"
```

In the web vault, import `import.json` with the format "Bitwarden (json)" and check that the item shows a passkey. Create the second and the third login item by hand and add `attachment-personal.bin` to the second and `attachment-archived.bin` to the third. Then archive the third item. The attachments are random bytes of 20 MB each, so that a download takes long enough to be interrupted. Record whether the import kept the passkey and whether the web vault offered the archive action. Then delete `import.json`.

**3. Create the key pair and build the command:**

```sh
EX="$PWD/.local/backup-exercise"
mkdir -p "$EX/target" "$EX/target-redirected" "$EX/target-interrupted"
age-keygen -o "$EX/identity.txt"
age-keygen -y "$EX/identity.txt" >"$EX/recipients.txt"
go build -o .local/bin/bw-takeout ./cmd/bw-takeout
GOOS=darwin GOARCH=arm64 go build -o .local/bin/bw-takeout-darwin-arm64 ./cmd/bw-takeout
backup() { .local/bin/bw-takeout backup-standalone --server https://localhost:8087 --ca "$PWD/.local/vaultwarden/cert.pem" --recipients-file "$EX/recipients.txt" --target "$1"; }
```

**4. Run the three backups** of design D11 of the change interactive-backup-run, one after the other. Each run asks for the address, the master password and the code at the terminal.

| Run | Command | What the person does |
|---|---|---|
| 1. Output on the terminal | `backup "$EX/target"; echo "exit $?"` | Enter address, password and code |
| 2. Output redirected | `backup "$EX/target-redirected" >"$EX/report.txt"; echo "exit $?"; cat "$EX/report.txt"` | As in run 1. The prompts still appear, because they go to standard error |
| 3. Interrupt during the attachments | `backup "$EX/target-interrupted"; echo "exit $?"; ls -A "$EX/target-interrupted"` | As in run 1, then press Ctrl-C once after the line `Attachments: 2 planned` and before the report ends |

Run 3 must end with exit status 1, print the interrupt message on standard error and leave `target-interrupted` empty. If the downloads finish before Ctrl-C, record that and repeat the run with larger attachments.

**5. Check the generations offline:**

```sh
for g in "$EX"/target/bw-takeout-* "$EX"/target-redirected/bw-takeout-*; do
  .local/bin/bw-takeout verify --identity "$EX/identity.txt" "$g"; echo "exit $?"
  age -d -i "$EX/identity.txt" "$g/vault.tar.age" | tar -t | grep '^attachments/'
done
ls -A ~/.local/state/bw-takeout/profiles
```

The `tar -t` line lists entry names only, which hold IDs, and writes nothing to disk. It shows whether the attachment of the archived item is in the generation. Since the change reuse-cli-profile the profile location holds the kept profile of the server and its lock file and nothing else; on macOS it is `~/Library/Application Support/bw-takeout/profiles`. Until then the location was `~/.cache/bw-takeout/profiles` and had to be empty.

**6. On macOS, if possible,** repeat runs 1 and 3 with the official single-file `bw` of the pin, 2026.11.2, and `bw-takeout-darwin-arm64`, as in step 8 of the login exercise, with `--bw "$PWD/bw"`, and the generation of run 1 checked with `verify`.

**What to record.** For each run: the system, the run, the full report (it holds no vault content), the exit status, the messages on standard error other than the prompts of `bw`, and anything unexpected on the terminal. Once per system: the `bw` line and the `bw version` line of the report, `go version` and the operating system version. From the report of each run: the logout line with its duration. From step 5: the output of `verify`, the attachment entries, and whether the attachment of the archived item is among them. From the web vault after all runs: the number of device entries of the account. Never record the password, the code, the TOTP seed, the identity, the session key, the archive or text that `bw` wrote beyond the prompt names.

**7. Clean up.** Stop the server, remove `.local/backup-exercise` and `.local/bin/bw-takeout*`, remove the folder on the Mac, and delete the entry of the synthetic account from the authenticator app.

### Backup Exercise of 18 November 2026

The maintainer ran the [manual backup exercise](#manual-backup-exercise) against Vaultwarden 1.37.4 with web vault 2026.7.0, fetched and checked as in step 1 of the login exercise, in the dev container on Debian 12, Linux 6.8 aarch64. The command was built from the working tree of the change with Go 1.27.3, for Linux arm64 and for darwin/arm64. The account was a new synthetic account under `example.invalid` with two-step login by an authenticator app. It held the three items of step 2. The web vault imported the passkey item with its passkey shown, and offered the archive action for the third item.

| System | `bw` | Run | Exit | Report |
|---|---|---|---:|---|
| Linux arm64, dev container | npm 2026.10.1, sha256 of `bw.js` `8a443d1190643330826e8cc0b27381fba5af5a06c6c3d7c7254033913a51ee9b` | 1. output on the terminal | 0 | `verified`, 2 of 2 attachments ok, generation published, logout ok (2.6 s), profile removed |
| | | 2. output redirected | 0 | as run 1, logout ok (2.6 s). The prompts of `bw` appeared on the terminal, and the file held the report only |
| | | 3. interrupt during the attachments | 1 | interrupt message on standard error, `Generation:  none published`, `Interrupted during attachments.`, logout ok (2.6 s), profile removed, target empty |
| macOS 26.7.3 (25G342) arm64 | official single-file 2026.10.1, sha256 `447a511044b8add85059c6f3f43b61e0e3dcfa2e0208e5baf68317552c156369`, from the release asset with the digest of the login exercise | 1. output on the terminal | 0 | as run 1 on Linux, logout ok (2.6 s) |
| | | 3. interrupt during the attachments | 1 | as run 3 on Linux, logout ok (2.7 s) |

Results:

- `bw-takeout verify` passed with exit status 0 on the generations of runs 1 and 2 on Linux and of run 1 on macOS, which was copied into the dev container, because the identity stayed there. Each held 3 items, 2 attachments and 7 entries, and the verdict `verified`.
- The attachment of the archived item was in every generation, under `attachments/<item ID>/<attachment ID>`. This is the first observation of an archived item with an attachment in a real capture. The attachment IDs of Vaultwarden have 20 hexadecimal characters.
- The login worked with standard output redirected to a file, as the code of `bwcli` predicts.
- The logout took 2.6 to 2.7 seconds on both systems, below the limit of 10 seconds.
- The profile location was empty after the last run on both systems, and no run left a partial generation.
- After all five runs the web vault listed six devices for the account: one web browser and five CLI entries, one per run with a successful login, including the interrupted runs. The logout did not remove any entry, as finding 10 of the code notes expects.
- `bw` showed the address and the two-step code as typed on the terminal after each prompt. That is output of `bw`, not of the report. The codes are not recorded here.
- No result contradicts a code note, so no research note was added.

Not run: Windows, Linux amd64, Bitwarden Cloud, a second interrupt during the logout, an interrupt at a prompt of `bw` during the backup, an account with organization items (since covered by the [organization scenario](#vaultwarden-tests) of the Vaultwarden suite), an account with lapsed premium, attachments larger than 20 MB, and run 2 on macOS. Evidence level: manual end-to-end run with a synthetic account, Vaultwarden only.

## Crash Dump Tests

The change memory-hardening adds `internal/crashdump` and calls it first in the checks of `internal/run` (design D6 of that change).

- **Seams of `crashdump`.** Unexported variables hold the system calls: setting and reading the core file size limit on Unix, and setting and reading the dumpable mark on Linux. The unit tests replace them and cover a failed set, a failed read, a soft or a hard limit that reads back as 1, a failed dumpable set and a dumpable read-back of 1, each mapped to its error, and check that no error text holds a number or a path. No unit test calls the real functions in the test process.
- **Re-executed children.** The real `crashdump.Limit` runs only in a child of the test binary, as in `internal/publish/kill_test.go`, so that the test process keeps its own limits. `TestRealLimit` starts `TestRealLimitHelper`, which calls `Limit` and prints the core limits and, on Linux, the dumpable value it reads afterwards. The parent checks `core 0 0` and `dumpable 0` and that its own limits did not change. In `internal/run`, `TestBWInheritsTheLimit`, `TestRunProcessNotDumpable` and `TestLimitSetBeforeTheFirstBWProcess` start `TestCrashDumpHelper`, which runs one backup with a nil `LimitCrashDumps`, so with the real function, against the fake `bw` of the parent. The helper prints the core limit of each record of the fake and its own limits after the run, and returns so that its temporary directories are removed. The parent gives it a temporary directory of its own and checks that it is empty afterwards.
- **In-process run tests.** `newEnv` injects a recording `LimitCrashDumps`, which returns the protection of the platform or an injected error, so that no in-process test lowers the limits of the test binary. `cmd/bw-takeout` runs the built binary in its own process.
- **Record of the fake.** `bwclitest.Record.CoreLimit` holds the soft and the hard core limit the fake saw at its start. It is nil on Windows.
- **Windows.** `crashdump.TestLimitOnWindows` and `run.TestRunOnWindows` check the stub in the Windows CI job. The real-path tests skip there with a reason, and `.github/expected-skips.txt` lists them.

Evidence level: mock, with the real system calls on Linux in the dev container. macOS and Windows run in CI only.

### Spec Scenario Coverage of memory-hardening

Every scenario of the backup-run delta of memory-hardening has at least one test. Names without a package are in `internal/run`. The mapping was checked with `go test -list . ./internal/crashdump/ ./internal/run/ ./internal/report/` on 19 November 2026.

| Requirement | Scenario | Test |
|---|---|---|
| Core dumps are limited before the first bw process | bw inherits the limit | `TestBWInheritsTheLimit`, `bwclitest.TestFakeRecordsEachStart` |
| | Limit set before the first bw process | `TestLimitSetBeforeTheFirstBWProcess`, `TestCrashDumpsLimitedBeforeTargetCheck`, `crashdump.TestRealLimit` |
| The run process is not dumpable on Linux | Run process not dumpable | `TestRunProcessNotDumpable`, `crashdump.TestRealLimit` |
| A run that cannot limit crash dumps does not start bw | Core limit cannot be set | `TestCoreLimitCannotBeSet`, `crashdump.TestCoreLimitErrors`, with a kept profile in `TestFailedCheckLeavesTheKeptProfile` (change reuse-cli-profile) |
| | Core limit does not read back as zero | `TestCoreLimitDoesNotReadBackAsZero`, `crashdump.TestCoreLimitErrors` |
| | Not-dumpable mark cannot be set on Linux | `TestNotDumpableMarkCannotBeSetOnLinux`, `crashdump.TestDumpableErrors` |
| Windows runs state that crash dumps are not limited | Run on Windows | `TestRunOnWindows`, `crashdump.TestLimitOnWindows`, `report.TestCrashDumpLine/Run_on_Windows` |
| Report names the crash dump protection | Run on Linux | `report.TestCrashDumpLine/Run_on_Linux`, `report.TestReportOfTheDesignExample` |
| | Run on macOS | `report.TestCrashDumpLine/Run_on_macOS` |
| A core file left by bw ends the run | bw leaves a core file | `TestBWLeavesACoreFile` |

`crashdump.TestLimitOnWindows` and `TestRunOnWindows` are built or run on Windows only, so `go test -list` in the dev container does not show them. `crashdump.TestLimitSucceeds` covers the protection a successful `Limit` reports.

### Manual Check of a Pipe Handler

Design D9 of memory-hardening asks for a check on a Linux host whose `core_pattern` pipes to systemd-coredump: a helper lowers the limits like the run, aborts with SIGABRT, and `coredumpctl list` shows whether a core was stored, once with only the core limit and once with the dumpable mark as well.

Not run, 19 November 2026. No such host was available during apply. The dev container (Debian 12, Linux 6.8 aarch64) has `core_pattern = core` and no systemd-coredump, and cannot change the setting. The [security page](../user/security.md#swap-hibernation-and-core-dumps) therefore says only that such a handler decides on its own, and that the common handlers were not checked.

### Test Run of 19 November 2026, memory-hardening

In the dev container on Debian 12, Linux 6.8 aarch64, with Go 1.27.3: `gofmt -l .` printed nothing, `go vet ./...` passed for Linux, `GOOS=darwin` and `GOOS=windows`, `go test -count=1 -json ./... | go run ./internal/tools/skipreport` passed in all packages with only expected skips, and `go test -race ./...` passed. `openspec validate memory-hardening --strict` passed. The change added the expected skips `TestRealLimitHelper`, `TestCrashDumpHelper` and, on Linux and macOS, `TestRunOnWindows`, and for Windows `TestBWInheritsTheLimit` and `TestLimitSetBeforeTheFirstBWProcess`, each with its reason in `.github/expected-skips.txt`. The review fixes of the same day added `TestRunProcessNotDumpable`, skipped on macOS and Windows. After the review fixes R1 to R3, all of these checks ran again with the same result. `cmd/bw-takeout` was built for `darwin/arm64` and `windows/amd64`. `ulimit -c` of the shell was `unlimited` before and after the tests. Evidence level: mock, with the real system calls on Linux.

Not run in the dev container: the tests on macOS, Windows and Linux amd64, the [manual check of a pipe handler](#manual-check-of-a-pipe-handler), and any backup against the real `bw`.

## Vaultwarden Tests

The change vaultwarden-test-setup adds the package `internal/e2e`, an end-to-end suite that runs the built `bw-takeout` against a live Vaultwarden server with a synthetic account. No person is needed. Every file is a test file behind the build tag `vaultwarden` and builds on Linux only, so `go test ./...`, `go vet ./...` and the skip report do not see the package. `checks.yml` runs `go vet -tags vaultwarden ./...` on every change, so that the tagged code still compiles.

Run it in the dev container from the repository root:

```sh
go test -count=1 -tags vaultwarden -v ./internal/e2e/
```

The suite needs the tools of `mise.toml` and the npm `bw` of `mise run setup`, as installed in the dev container, and network access, and nothing else. A run contacts Docker Hub to fetch the pinned Vaultwarden image, and `https://api.bitwarden.com` once for each new `bw` profile (finding 12 of the [code notes](../research/bw-cli-code-notes-2026-11-15.md)). The workflow `vaultwarden.yml` runs the same task, `mise run vaultwarden`, with the tools of `mise.toml` on a Linux amd64 runner, started by hand ([integration notes](integrations.md#continuous-integration)).

**What the suite does.** It fetches the image index by its pinned digest from the Docker Hub registry with an anonymous token, checks the SHA-256 of every blob it downloads, selects the manifest of the running architecture and compares it and the server binary with the table in `fetch_test.go` ([pins](integrations.md#vaultwarden-test-server)). Only the file `vaultwarden` is unpacked. Downloads are cached by digest under `.local/vaultwarden-cache/sha256/` and checked again on every use, so a damaged file is fetched anew. Remove the directory to force a new download. Each scenario then starts its own server on loopback with TLS, a certificate created in Go and the web vault off, registers an account over the HTTP API with keys the test derives itself, seeds the vault through the official `bw` in a separate seed profile (since the change bw-version-2026-11-2 four items: a login with a P-256 passkey, a login "e2e passkey P-384" with a P-384 passkey and `"httpAuthenticationEnabled": true`, both from one import file, a login with an attachment and an archived login with an attachment; the seed logs, by key names and counts only, how many logins of each export carry `httpAuthenticationEnabled` and how many passkeys of the plaintext export declare P-384), enables two-step login through the API where the scenario needs it (after seeding, with the secret recorded for the log check), and runs `bw-takeout backup` under a pseudo-terminal whose reader answers the prompts `Email address`, `Master password` and, for an account with two-step login, `Two-step login code`. It also knows the question of `bw-takeout` after a failed login, `Login failed. Try again?`, which it answers each time it appears; the prompts of `bw` that follow the question are then answered again (change login-retry). The answer `ctrlC` presses the interrupt key: it is typed alone, without a carriage return. An answer is a function that the reader calls once, when the prompt first appears, so a code is computed at that moment and never stored. The code follows the replay rule of the server: it is the code of the step `max(current step, last used step + 1)`, because the server accepts a code only for a step later than the last used one, the code of the activation included, and allows one step of drift. When the prompt appears in the step of the activation, the code of the next step is typed. The test never waits for a step boundary. An error of an answer function fails the run and names only the prompt.

| Test | What it asserts |
|---|---|
| `TestFetch…` | On a test registry: the binary of each architecture is unpacked; a blob with a wrong digest fails and is not cached; a manifest or a binary that differs from the table fails with a message naming the architecture; an unknown architecture fails without a request; a damaged cache is fetched anew; a valid cache needs no request |
| `TestVaultwardenFromDockerHub` | The binary from Docker Hub, or the cache, has the SHA-256 of the table for the running architecture |
| `TestServerStartsAndStops` | `/alive` answers over TLS with the test certificate; after the stop the process is gone and the port is free |
| `TestEncStringForm`, `TestAccountKeysDecryptWithDerivedKeys` | The EncString has the form `2.<iv>\|<ct>\|<mac>` with a 16-byte IV, a wrong MAC key fails, and the wrapped user key and private key decrypt with the derived keys |
| `TestKnownAnswer…` | PBKDF2, HKDF and the master password hash give the values of the unit tests of the Bitwarden SDK (`bitwarden/sdk-internal`, commit `c5c08aeb`) |
| `TestRegistrationRequestBody`, `TestRegistrationOnServer` | The fields of both registration calls, no field holds the password, and both calls succeed on the server |
| `TestCipherPutReplacesKeyValue` | Vaultwarden accepts a `PUT` of a cipher with a replaced `keyValue`, and a second `GET` returns the new value |
| `TestTOTPKnownAnswers`, `TestTOTPKeyDecoding` | The test's TOTP function gives the SHA-1 vectors of RFC 6238, Appendix B, reduced to their last 6 digits; a key of 32 base32 characters without padding decodes to 20 bytes, and a key of another length is refused |
| `TestTwoStepEnrollment` | On a started server, `get-authenticator` and `authenticator` enable two-step login with a code for the current step, and a password grant without a code fails with "Two factor required." and lists exactly provider `0`, the authenticator |
| `TestSeedVault` | The seed `bw` shows 3 items in `list items`, 1 in `list items --archived` (the fourth seeded item), 4 items with 2 passkeys in the plaintext export, and the seed profile and the import file are gone afterwards (change bw-version-2026-11-2; before, 2, 1, and 3 items with 1 passkey) |
| `TestPrompts…` (with `TestPromptsAnsweredAgainAfterAHeader` of the change multiple-accounts: the header of the next account is recorded and the prompts of its login are answered again), `TestCodeAnswerComputedWhenPromptAppears`, `TestFailedAnswerNamesOnlyThePrompt`, `TestUnknownPromptFails`, `TestPromptTimeLimitFails` | With a child program built in the test: both prompts are answered; the answer function of a third prompt `Two-step login code` runs once, only after the first two prompts were answered, and its text arrives in the child; an answer function that returns an error fails the run and the message names the prompt but not the error or any answer; an unknown prompt (`Security question`) and the time limit fail; the message names the prompts but no answer; the question after a failed login is answered by its name, and the prompts that follow it are answered again |
| `TestNextCodeFollowsReplayRule` | With a fixed clock: in the step of the activation the code of the next step is typed, in a later step the current one, and two calls in the same step give two different, increasing steps |
| `TestRedactAddressInVerifyOutput`, `TestProfileLocationHoldsTheKeptProfile`, `TestPackageFilesAreTaggedTests` | Review fixes of 21 November 2026: the address in the output of `verify` is replaced before it is logged; the profile location under the temporary `XDG_STATE_HOME` must exist after a run and hold exactly the kept profile of the server and its lock file, and nothing may be created under the temporary `XDG_CACHE_HOME` (adapted by the change reuse-cli-profile; it required an empty location before); every Go file of the package outside `testdata` is a test file with the build constraint. The pseudo-terminal tests build the prompt child from `testdata/promptchild` |
| `TestWrongPasswordFailsLogin` | An account with two-step login, no seeded vault, a wrong master password of the same form as the right one: `bw` showed exactly `Email address` and `Master password`, then the question appeared once and was answered with `n` (change login-retry), no `Login:` line, exit status 1, `Generation:  none published`, a `Failed:` line that starts with `login:`, a `Logout:` line that starts with `not needed, bw reported no login` (change logout-when-logged-out; the line was only required to differ from `not needed, no login was started` before), the last line `Profile:     kept` (change reuse-cli-profile; `removed` before), an empty target and the kept profile in the profile location, within `loginFailureLimit` of 90 seconds |
| `TestWrongTwoStepCodeFailsLogin`, `TestWrongCodeIsWrongByConstruction` | The same assertions with the right password and a wrong code, with `bw` showing the three prompts in order before the question. The wrong code is the code of a step 100 steps before the current one, moved back while it equals the code of one of the three steps the server accepts or of the last used step. The unit test checks this for 2000 clock positions |
| `TestCtrlCAtAPromptEndsTheRun` | Change login-retry, review fix: an account with two-step login, no seeded vault, Ctrl-C at `Email address`, at `Master password` and at `Two-step login code`, one run each. No question follows, `Failed:      login: bw login failed: exit` without an exit code, no `Login:` line, and otherwise the assertions of `TestWrongPasswordFailsLogin` |
| `TestSecondLoginAttemptSucceeds` | Change login-retry: a seeded account with two-step login, a wrong master password, an empty line at the question, then the right password and code. The prompts are `Email address`, `Master password`, the question, `Email address`, `Master password`, `Two-step login code`, in this order. Exit status 0, the verdict `verified`, `Login:       2 attempts`, exactly one generation in the target, the last line `Profile:     kept`, the kept profile in the profile location, and one device more on the server than before the run |
| `TestIntactVaultThroughTheConfigurationFile` | Change named-accounts: the intact scenario through the configuration file, since the change multiple-accounts as `backup --config <file> home` (before as `backup --account home --config <file>`). The file holds `server`, `ca`, `bw` and a relative `recipients-file` in `[defaults]`, and the address of the test account and the target in the account section. `bw` showed only `Master password` and `Two-step login code`, no prompt for the address. The report names the file in `Config:`, the account name in `Account:` and the resolved recipients file, then the address after the sync. Otherwise the assertions of `TestIntactVaultIsVerified`, and `bw-takeout verify` names the address of the file |
| `TestLogCheckFindsRecordedValues` | The log check finds a recorded value and text of the session key form and names only their kind |
| `TestIntactVaultIsVerified` | Two-step login is enabled through the API after seeding, `bw` showed exactly the prompts `Email address`, `Master password` and `Two-step login code`, in this order. Exit status 0, the verdict `verified`, exactly one generation in the target and no partial one, `bw-takeout verify` exits with 0, the generation holds both seeded attachments with their SHA-256, the archived item's attachment among them, and exactly the two passkeys with the seeded credential IDs, P-256 and P-384 (change bw-version-2026-11-2; one passkey before), no warning `export_key_unknown`, `export_key_unknown_omitted` or `export_item_type_unknown`, and the profile location holds the kept profile |
| `TestTamperedPasskeyFails` | The account has no two-step login, and `bw` showed only `Email address` and `Master password`. After the encrypted `keyValue` of the P-256 passkey is replaced through the API with a well-formed ciphertext under a foreign key, while the P-384 login stays intact: exit status 1, `Generation:  none published, the verdict is failed`, the finding `failed passkey_count_mismatch` for the passkey item with `expected=1 found=0` as the only failed finding, the finding `unverified document_decryption_errors` for the plaintext export with a count of at least 1 (design D3 of the change bw-version-2026-11), an empty target and the kept profile in the profile location |
| `TestOrganizationSetup` | The organization setup below: as the admin, assigned to C1 only, `bw list items` shows the items of C1 and C2 and not the item in the trash, and `bw list organizations` shows the organization with type 1 (admin) and status 2 (confirmed) |
| `TestOrganizationBackupIsVerified` | The admin backs up with `--organization`: exit status 0, the verdict `verified`, the setup line `Organizations:` with the ID, `verify` exits with 0 and prints the organization with 2 items, both organization documents in the generation, each holding exactly the two seeded items and not the item in the trash, an empty personal export, both attachments with their SHA-256, no warning about an unknown export key or item type, and the kept profile in the profile location |
| `TestOrganizationRoleIsRefused` | The user backs up with `--organization`: exit status 1, the line `Failed:      snapshot: organization <id>: the account is neither owner nor admin`, an empty target and the kept profile in the profile location. A shim around `bw` records every argument list: `list organizations --raw` was started and no `export --organizationid` |
| `TestTwoBackupsKeepOneDevice` | Change reuse-cli-profile: two backups of one seeded account without two-step login, the second in the state directory of the first. Both exit with status 0 and the verdict `verified`; the first report names the profile as `new`, the second as `reused`, and the last line of the second is `Profile:     kept`. The device list of the account, read over the API with `GET /api/devices`, holds after each run exactly one device more than before the first run, the same one, and not that of the seed profile or of the API login, which were listed before. The profile location holds the kept profile and its lock file |
| `TestTwoAccountsInOneCall` | Change multiple-accounts: two seeded accounts of one server, both with two-step login, in one call of `backup --config <file>` without names, from a file with `[account.home]` before `[account.club]`. The terminal shows `Account 1 of 2`, `Master password`, `Two-step login code`, `Account 2 of 2`, `Master password`, `Two-step login code`, in this order, and no prompt for an address. Each header precedes the setup lines of its account in the report, the second account names the profile as `reused`, the summary names both as `verified` with a generation in their own target, and the call exits with status 0. Each target holds one verified generation with every seeded attachment and both seeded passkeys, and `verify` names the address of its account. The device list of each account, read over an API session taken before two-step login was enabled, holds one device more after the call than before it. This server allows a burst of 100 logins (`LOGIN_RATELIMIT_MAX_BURST`), because the preparation of two accounts and the call exceed the default of 10 per minute; the other scenarios keep the default |
| `TestCtrlCAtAPromptEndsTheCall` | Change multiple-accounts, review fix: two registered accounts of one server without a vault, in one call of `backup --config <file>`, and Ctrl-C at the `Master password` prompt of the first. The terminal shows `Account 1 of 2` and `Master password` only, the call exits with status 1, the report names `Failed:      login: bw login failed: exit`, holds no header of the second account and names it `not started` in the summary, both targets stay empty and the profile is kept |

**Organization scenario.** Three tests rebuild the setup of the [organization spike](../research/organization-export-spike-2026-11-21.md) (design D12 of the change organization-export). Each registers an owner, an admin and a user. As the owner, the test creates an organization over the API with a new 64-byte organization key, wrapped for the owner's public key as an EncString of type 4 (RSA-OAEP with SHA-1), a new RSA key pair of the organization and the default collection C1, then creates C2, invites the admin (type 1) and the user (type 2) with `accessAll: false` and C1 as their only collection, and confirms both with the organization key wrapped for each. Without SMTP the invited accounts are accepted at once. Through the owner's `bw` it then creates one login in C1 and one in C2, each with an attachment of 64 KiB of random bytes, and a third login in C1 that it deletes to the trash. The organization key and the organization's private key are recorded for the log check, like every password and session key. All calls worked as recorded in the design; no field name had to change.

**Failure scenarios.** The two login failure scenarios register an account, enable two-step login and run the backup without seeding, because the run ends before the first document. They answer the question after the failed login with `n` (change login-retry). They assert what the `backup-run` spec promises after a refused login. The class after `login:` is logged, not asserted. The `Logout:` line must start with `not needed, bw reported no login`: `bw` holds no access token after a refused login, so it refuses the logout and reports unauthenticated, as the change logout-when-logged-out expects from the code (see the [code notes of 6 December 2026](../research/bw-cli-code-notes-2026-12-06.md)). Until that change the line was logged only, because the spec did not fix it. A limit of 90 seconds (`loginFailureLimit`) ends a run in which `bw` would ask again after a wrong answer. If that happens, the test is not changed to answer twice, because a product that waits for a person who is not there is a question for the product.

**Output hygiene.** The password, the wrong password, the TOTP secret, the addresses and the seed session key live in memory and in temporary files with mode 0600. `TestMain` copies the test log on its way to standard output and searches it after the run for every recorded password, address, TOTP secret and session key and for any text of the session key form, which also covers the session key of the product that the test never sees. A hit fails the run and names only the kind of value. No output of `bw` is printed. The report is logged with the address replaced by `<address>`, because the report names the account.

**Evidence level:** automated end-to-end, Vaultwarden only. It is the first test of the verdict rules against a live capture whose inventory is known from outside the CLI.

**Not covered:** macOS and Windows (Vaultwarden publishes Linux images only), Bitwarden Cloud, a second two-step login inside one run, the remember token, recovery codes, blob-format items (`bw` 2026.10.1 wrote legacy items against Vaultwarden), a lapsed premium and the archive filter (Vaultwarden 1.37.4 reports premium for every user), a deleted or corrupted attachment file on the server, an interrupt during a live backup, including one at the question after a failed login, and of organizations: custom roles, organization items in blob format or with passkeys, decryption error lines on an organization export, an organization that changes during a run, and the managed-collections export. The [manual login exercise](#manual-login-exercise) and the [manual backup exercise](#manual-backup-exercise) stay for macOS and the interrupt cases.

### Vaultwarden Test Run of 21 November 2026

In the dev container on Debian 12.15, Linux 6.8 aarch64, with Go 1.27.3, `bw` 2026.10.1 in the npm layout (SHA-256 of `bw.js` `8a443d1190643330826e8cc0b27381fba5af5a06c6c3d7c7254033913a51ee9b`) and Vaultwarden 1.37.4 for linux/arm64 (binary SHA-256 `ae658947f85964e934d7673d9cab4c0edbce8e6167422d6ff3b10008e125421d`), `go test -count=1 -tags vaultwarden -v ./internal/e2e/` passed all 23 tests in 3 minutes 36 seconds, with the image already in the cache. The first fetch, before that run, downloaded the index, the arm64 manifest and the top layer only and took under 3 seconds.

- Seeding through `bw` took about 45 seconds per server, most of it the start of Node for each of the 13 commands. Each backup took 36 to 37 seconds, and the logout 2.6 seconds.
- `bw` showed the prompts `Email address` and `Master password`, in that order, as design D6 expected.
- Intact vault: exit status 0, `verified`, 0 findings, 2 of 2 attachments ok, both with the seeded SHA-256, the archived item's attachment among them, the passkey with the seeded credential ID in the plaintext export, `verify` passed, the profile location was empty.
- Tampered passkey: exit status 1, verdict `failed`, and four findings: `failed passkey_count_mismatch` for the passkey item with `expected=1 found=0`, and `unverified document_decryption_errors` with `count=3` for the plaintext export, the item list and the archived item list. The count of 3 lines matches the three error lines per command of the [live probe](../research/vaultwarden-live-probe-2026-11-14.md). `bw` kept the item and dropped its passkey, as the live probe predicted. The target and the profile location were empty.
- The log check found none of the 16 recorded values and no text of the session key form in the log, and a search of the saved log for `@example.invalid` found nothing. With the password logged on purpose in one test, the log check failed the run and named the kind `password`. With the expected SHA-256 of one attachment changed on purpose, `TestIntactVaultIsVerified` failed and named the entry. Both changes were reverted.
- The CI step of design D10 was reproduced in the dev container: with `HOME`, `GOCACHE` and `GOMODCACHE` set to empty directories under `/tmp` and an empty `.local/vaultwarden-cache/`, the suite passed in 225 seconds, including the download of the image from Docker Hub. The run in Docker on the runner is the workflow follow-up.
- The [limitations](../user/limitations.md) said that no live capture backed the verdict rules and that `bw` was tested without a login only. Both runs contradict that, so the two sentences were updated. No other statement there was contradicted.

Not run in the dev container: Linux amd64, which the [CI run of the same day](#ci-run-of-21-november-2026-vaultwarden-test-setup) covered, Bitwarden Cloud and the cases listed above. Evidence level: automated end-to-end, Vaultwarden only.

### Test Run of 21 November 2026, vaultwarden-test-setup

In the dev container on Debian 12.15, Linux 6.8 aarch64, with Go 1.27.3: `gofmt -l .` printed nothing, `go vet ./...` passed for Linux, `GOOS=darwin` and `GOOS=windows`, `go vet -tags vaultwarden ./...` passed, `go mod tidy -diff` showed no change, `go test -count=1 -json ./... | go run ./internal/tools/skipreport` passed in all packages with only expected skips, `go test -race ./...` passed, `go test -count=1 -tags vaultwarden ./internal/e2e/` passed in 215 seconds, the key-material search of `checks.yml` found nothing, and `openspec validate vaultwarden-test-setup --strict` passed. The change added no skip, and `.github/expected-skips.txt` was not changed. `TestWorkflowStructure` failed with a `pull_request` trigger added to `vaultwarden.yml` on purpose, and passed again after the revert. Evidence level: mock for the regular suite, automated end-to-end against Vaultwarden for `internal/e2e`.

After the review fixes R1 to R4 of the same day, which added three tests, all of these checks ran again with the same result, and `go test -count=1 -tags vaultwarden -v ./internal/e2e/` passed all 26 tests in 213 seconds with the log check clean. The counts of 23 tests above are from the runs before the review fixes.

Not run in the dev container: the workflow `vaultwarden.yml` on the runner, and the tests on macOS, Windows and Linux amd64.

### Test Run of 21 November 2026, vaultwarden-totp-login

In the dev container on Debian 12.15, Linux 6.8 aarch64, with Go 1.27.3, `bw` 2026.10.1 (npm layout) and Vaultwarden 1.37.4 for linux/arm64: `gofmt -l .` printed nothing, `go vet ./...` passed for Linux, `GOOS=darwin` and `GOOS=windows`, `go vet -tags vaultwarden ./...` passed, `go mod tidy -diff` showed no change, `go test -race ./...` passed, `go test -count=1 -tags vaultwarden -v ./internal/e2e/` passed all 35 tests in 226 seconds (3 minutes 46 seconds with the build), the log check of `TestMain` found none of the 32 recorded values, among them the TOTP secret and both passwords, the key-material search of `checks.yml` found nothing on the working tree, and `openspec validate vaultwarden-totp-login --strict` passed. The change added no skip. Evidence level: automated end-to-end against Vaultwarden.

- **Enrollment.** The field of the `get-authenticator` body is `masterPasswordHash`, as design D2 expected. After the activation, a password grant without a code failed with "Two factor required." and listed exactly provider `0`.
- **Prompts.** `bw` showed `Email address`, `Master password` and `Two-step login code`, in this order, and no method chooser. The text of the code prompt is the expected one, so no answer key was changed. The code typed was the code of the step after the activation (`+1`), while the clock was still in the step of the activation (`+0`), the case that design D3 describes. The intact vault was verified with this login in 37 seconds.
- **Tampered scenario.** The account without two-step login showed only `Email address` and `Master password`, and the scenario passed as before.
- **Wrong master password.** `bw` showed `Email address` and `Master password` and did not ask again. Exit status 1, class `exit` (`bw login failed: exit, exit code 1`), `Logout:` `failed (exit)` after 0.4 to 0.6 seconds, profile removed, target empty. The run took about 5 seconds.
- **Wrong two-step code.** `bw` showed the three prompts and did not ask again. Exit status 1, the same class `exit`, `Logout:` `failed (exit)` after 0.3 to 0.6 seconds, profile removed, target empty, about 5 seconds. With the wrong code replaced on purpose by the valid code of design D3, the scenario failed with exit status 0, a published generation and no failed line. The change was reverted.
- **Follow-up, done.** Both `Logout:` lines read `failed`, so the report told the user about a second error after a login that the server refused. The change `logout-when-logged-out` fixed it (item 5 of the [roadmap](architecture.md#roadmap)): both scenarios now require `not needed, bw reported no login`, see the record of that change below.
- **User documentation.** [Limitations](../user/limitations.md) and [usage](../user/usage.md) were compared with these runs, and no statement was contradicted, so no change was needed. The statements on the device entry after a failed login and on Ctrl-C at a prompt are not touched by this change.

Not run in the dev container: Linux amd64 and the workflow `vaultwarden.yml` on the runner, macOS, Windows and Bitwarden Cloud.

### Test Run of 21 November 2026, organization-export

In the dev container on Debian 12.15, Linux 6.8 aarch64, with Go 1.27.3, OpenSpec 2.0.0, `bw` 2026.10.1 (npm layout, SHA-256 of `bw.js` `8a443d1190643330826e8cc0b27381fba5af5a06c6c3d7c7254033913a51ee9b`) and Vaultwarden 1.37.4 for linux/arm64 (binary SHA-256 `ae658947f85964e934d7673d9cab4c0edbce8e6167422d6ff3b10008e125421d`): `gofmt -l .` printed nothing, `go mod tidy -diff` showed no change, `go vet ./...`, `go vet -tags vaultwarden ./...`, `GOOS=darwin go vet ./...` and `GOOS=windows go vet ./...` passed, `go test -race ./...` passed, `go test -count=1 -json ./... | go run ./internal/tools/skipreport` passed in all packages with only expected skips, `go test -count=1 -tags vaultwarden -v ./internal/e2e/` passed all 38 tests in 429 seconds, the key-material search of `checks.yml` found nothing on the working tree, and `openspec validate organization-export --strict` passed. The change added no skip, and `.github/expected-skips.txt` was not changed. Evidence level: mock for the regular suite, automated end-to-end against Vaultwarden for `internal/e2e`.

- **Organization scenario.** The setup of design D12 worked as recorded, with no field name changed. `TestOrganizationSetup` passed in 55 seconds: the admin, assigned to C1 only, saw the items of C1 and C2, as in the spike. `TestOrganizationBackupIsVerified` passed in 87 seconds, of which the backup took 49 seconds: verified, both organization documents with exactly the two seeded items and without the item in the trash, both attachments with their SHA-256. `TestOrganizationRoleIsRefused` passed in 59 seconds, the backup ending after 23 seconds in the snapshot phase with the reason `role`. With the role check disabled on purpose, it failed: the run then reported `snapshot: bw export_organization_json failed: not_logged_in, exit code 1, organization=<id>`, the 401 logout of the spike, now through the product. The change was reverted.
- **Log check.** The log check of `TestMain` found none of the 60 recorded values, among them the organization key, the organization's private key, the passwords of owner, admin and user and the session keys, and no text of the session key form.
- **Rules disabled on purpose.** Each new rule of `verify`, `collect`, `archive` and `report` was disabled one at a time, and at least one test failed for each. Two rules had no failing test at first: a rejected organization document must not end the personal checks, and findings sort by organization ID first. `verify.TestRejectedOrganizationDocumentKeepsThePersonalChecks` and `verify.TestFindingsSortByOrganizationBeforeDocument` were added for them.
- **Recovery.** The steps of [recovery](../user/recovery.md) ran as written against a generation with one organization left by `TestLeaveGenerationForOfflineExercise`: `verify` exited with 0 and printed the organization with 2 items, `tar -tvf` listed both organization documents, and the SHA-256 of `documents/export.json` and of the plaintext organization export matched the manifest.
- **ADR 0006.** The three new commands were checked against [ADR 0006](../decisions/0006-secret-boundary.md). They run with the session key in the environment only, an empty standard input, the long time limit and the empty working directory. The organization ID is validated before it becomes an argument, the raw organization list is wiped after decoding, and no text of `bw` reaches a failure. One clause no longer matched: the ADR listed what a failure carries, and a failed organization export now also carries the organization ID. That clause was updated; nothing else in the ADR changed.

Not run in the dev container: Linux amd64 and the workflow `vaultwarden.yml` on the runner, which the [CI run of the same day](#ci-run-of-21-november-2026-organization-export) covered, macOS, Windows, and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### Vaultwarden Test Run of 24 November 2026, bw-version-2026-11

In the dev container on Debian 12.15, Linux 6.8 aarch64, with Go 1.27.3 and Vaultwarden 1.37.4 for linux/arm64 (binary SHA-256 `ae658947f85964e934d7673d9cab4c0edbce8e6167422d6ff3b10008e125421d`), `go test -count=1 -tags vaultwarden -v ./internal/e2e/` ran three times with the stricter assertions of design D3 and the new check for unknown export keys. All three runs used the Node 24.22.3 of the image (`PATH` starting with `/usr/local/bin`), not the Node 26 that the shell of the dev container finds first.

1. **`bw` 2026.10.1**, the `bw` of the image (npm layout, SHA-256 of `bw.js` `8a443d1190643330826e8cc0b27381fba5af5a06c6c3d7c7254033913a51ee9b`): all 38 tests passed in 438 seconds.
2. **`bw` 2026.11.1** from `.local/bw-2026.11.1/`, with `PATH` starting at its `node_modules/.bin` (npm layout, SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`): all 38 tests passed in 107 seconds.
3. **`bw` 2026.11.1 of the rebuilt image**, after the maintainer had rebuilt the dev container from the new pin: `bw --version` printed `2026.11.1`, `/usr/local/bin/bw` resolved to `/opt/bootstrap/node_modules/@bitwarden/cli/build/bw.js` with the same SHA-256 as in run 2, and all 38 tests passed in 66 seconds.

Findings of each scenario, the same in all three runs:

- Intact vault, with two-step login: exit status 0, `verified`, 0 findings, 0 warnings, 2 of 2 attachments ok, and no warning about an unknown export key or item type. The seed through `bw` worked unchanged, also with 2026.11.1, whose `create item` and `create attachment` now always take the SDK path (see the [code notes of 24 November 2026](../research/bw-cli-code-notes-2026-11-24.md#attachment-download)).
- Tampered passkey: exit status 1, `failed`, four findings: `failed passkey_count_mismatch` for the passkey item with `expected=1 found=0`, and `unverified document_decryption_errors` with `count=3` for the plaintext export, the item list and the archived item list. The decryption error counts of 2026.11.1 equal those of 2026.10.1 in this run and in the [run of 21 November 2026](#vaultwarden-test-run-of-21-november-2026), so the per-item decryption of 2026.11.1 writes the same lines with the marker. Run 3 showed the same counts. 0 warnings.
- Organization backup as admin: exit status 0, `verified`, 0 findings, 0 warnings, both organization documents with the two seeded items, both attachments ok.
- Organization backup as user: exit status 1, `Failed:      snapshot: organization <id>: the account is neither owner nor admin`, no organization export started.
- Wrong master password and wrong two-step code: exit status 1, `Failed:      login: bw login failed: exit, exit code 1`, `Logout:      failed (exit)`, `Profile:     removed`.

The log check found none of the 60 recorded values in any run.

Durations with 2026.10.1 and 2026.11.1: seeding 45.8 and 9.4 seconds, the intact backup 37.7 and 9.4 seconds, the tampered backup 36.6 and 9.0 seconds, the organization backup 50.4 and 11.4 seconds, a logout 2.6 and 0.6 seconds. The difference matches the new exit after a command (PM-45308): 2026.10.1 waited for timers left behind, about two seconds per `bw` process, and 2026.11.1 exits as soon as its output is flushed.

The regular checks of the same day, with Go 1.27.3 and OpenSpec 2.0.0: `gofmt -l .` printed nothing, `go mod tidy -diff` showed no change, `go vet ./...`, `GOOS=darwin go vet ./...`, `GOOS=windows go vet ./...` and `go vet -tags vaultwarden ./internal/e2e/` passed, `go test -race ./...` passed, `go test -count=1 -json ./... | go run ./internal/tools/skipreport` passed with only expected skips, the key-material search of `checks.yml` found nothing, and `openspec validate bw-version-2026-11 --strict` passed. The change added no skip. With the identifier rule of design D5 disabled on purpose, `TestKeysThatAreNotIdentifiers`, `TestIdentifierRule`, `TestUnknownKeyThatIsNotAnIdentifier` and `TestFailingCaptureWithSensitiveContent` failed; the change was reverted.

Not run here: Linux amd64, which the [CI run of the same day](#ci-run-of-24-november-2026-bw-version-2026-11) covered, macOS, Windows and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### Vaultwarden Test Run of 6 December 2026, logout-when-logged-out

In the dev container on Linux aarch64 with Go 1.27.3, `bw` 2026.11.1 (npm layout, SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`) and Vaultwarden 1.37.4 for linux/arm64, `go test -count=1 -tags vaultwarden -v ./internal/e2e/` ran once on the working tree of this change, on top of the commit `cb2fc6d`, with both login failure scenarios requiring the new `Logout:` line. All 38 tests passed in 100 seconds, and the log check found none of the 60 recorded values.

- Wrong master password: exit status 1, `Failed:      login: bw login failed: exit, exit code 1`, `Logout:      not needed, bw reported no login (1.1 s)`, `Profile:     removed`, target empty.
- Wrong two-step code: the same lines, `Logout:      not needed, bw reported no login (1.1 s)`.
- The other scenarios are unchanged: the intact, tampered and organization backups ended with `Logout:      ok` after 0.6 to 1.3 seconds.

This is the observation that the [code notes of 6 December 2026](../research/bw-cli-code-notes-2026-12-06.md) left open: after a login that the server refused, `bw logout` exits with code 1, and `bw status` without a session key reports unauthenticated, so the client classifies the logout as not logged in. The class `exit` of the earlier runs ("Logout: failed (exit)", runs of 21 and 24 November 2026) is gone because of the status query, not because of a change in `bw`.

Not run here: Linux amd64, which the [run of the workflow `vaultwarden.yml`](#vaultwarden-ci-run-of-6-december-2026-logout-when-logged-out) on the commit of this change covers, macOS, Windows and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### Vaultwarden CI Run of 6 December 2026, logout-when-logged-out

The maintainer let the workflow `vaultwarden.yml` run by hand on the branch `logout-when-logged-out`, on the commit `08f6b06` (run 47661385212, ubuntu-24.04, Linux amd64, Go 1.27.3, `bw` 2026.11.1 with the SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`). The run succeeded in 2 minutes 25 seconds, and all 38 tests of `internal/e2e` passed. The commit holds the code of the change and its review fixes.

- Wrong master password: `Logout:      not needed, bw reported no login (1 s)`.
- Wrong two-step code: `Logout:      not needed, bw reported no login (1 s)`.
- The intact, tampered and organization backups ended with `Logout:      ok` after 0.6 to 1.3 seconds.

This confirms on Linux amd64 the observation of the [local run](#vaultwarden-test-run-of-6-december-2026-logout-when-logged-out): after a login that the server refused, `bw` refuses the logout and reports unauthenticated. Not run: macOS, Windows and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### Vaultwarden Test Run of 6 December 2026, reuse-cli-profile

In the dev container on Linux amd64 with Go 1.27.3, `bw` 2026.11.1 (npm layout, SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`) and Vaultwarden 1.37.4 for linux/amd64, `go test -count=1 -tags vaultwarden -v ./internal/e2e/` ran once on the working tree of this change, on top of the commit `029ea26`, before the reviews of the change. All 39 tests passed in 93 seconds, and the log check found none of the 63 recorded values.

- Two backups of one account (`TestTwoBackupsKeepOneDevice`): both exited with status 0 and the verdict `verified`, in 5.5 and 5.7 seconds. The first report named the profile as new, the second as reused, and both ended with `Profile:     kept`. Before the first run the account listed 2 devices, the seed profile and the API login; after the first run one more, and after the second run still the same one.
- Wrong master password and wrong two-step code: `Logout:      not needed, bw reported no login (0.7 s)` and now `Profile:     kept`, as the spec requires after a logout that counts as not needed.
- The intact, tampered and organization backups ended with `Logout:      ok (0.4 s)` and `Profile:     kept`, and each profile location held exactly the kept profile of its server and its lock file.

After each of the two rounds of review fixes of 6 December 2026 the suite ran once more on the working tree: both times all 39 tests passed in 95 seconds, and the log check found none of the 63 recorded values. The second of these runs includes the check of R9 that every entry of a reused profile is the user's own, which the data directory of the real `bw` passed in `TestTwoBackupsKeepOneDevice`.

This confirms on Vaultwarden what the [addendum of the Cloud spike](../research/bitwarden-cloud-spike-2026-12-06.md#addendum-of-the-same-day-reusing-one-profile) observed by hand: a second login from a kept, logged-out profile adds no device. Not run here: Linux amd64 in CI, which the [run of the workflow `vaultwarden.yml`](#vaultwarden-ci-run-of-6-december-2026-reuse-cli-profile) on the commit of this change covers, macOS, Windows and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### Vaultwarden CI Run of 6 December 2026, reuse-cli-profile

The workflow `vaultwarden.yml` ran on the branch `reuse-cli-profile`, on the commit `3e6a645`, which holds the code of the change and the fixes of both review rounds (run 47688395656, ubuntu-24.04, Linux amd64, Go 1.27.3, `bw` 2026.11.1 with the SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`). It was started with `gh workflow run` on the maintainer's request and succeeded in 2 minutes 47 seconds. All 39 tests of `internal/e2e` passed in 133 seconds, and the log check found none of the 63 recorded values.

- Two backups of one account (`TestTwoBackupsKeepOneDevice`): both exited with status 0, in 7.9 and 8.8 seconds. Before the first run the account listed 2 devices, the seed profile and the API login; the two runs added one device together.
- Wrong master password and wrong two-step code: exit status 1, `Logout:      not needed, bw reported no login`, `Profile:     kept`.
- The intact, tampered and organization backups ended with `Logout:      ok (0.6 s)` and `Profile:     kept`.

This confirms on Linux amd64 the [local run](#vaultwarden-test-run-of-6-december-2026-reuse-cli-profile). Not run: macOS, Windows and Bitwarden Cloud. Two runs against the Cloud with a count of devices and emails were planned and dropped by the maintainer to keep manual tests to a minimum (CONTRIBUTING.md); the reports of the first regular Cloud runs show whether the profile is `new` and then `reused`. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### Vaultwarden Test Run of 7 December 2026, login-retry

In the dev container on Linux amd64 with `bw` 2026.11.1 (npm layout, SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`) and Vaultwarden 1.37.4, `go test -count=1 -tags vaultwarden -v ./internal/e2e/` ran on the working tree of this change, on top of the commit `bc49db0`, after the review fixes of the first round. All 42 tests passed in 118 seconds, and the log check found none of the 74 recorded values. Later changes of the second review round touched documentation and a test comment only.

- Wrong master password and wrong two-step code: the question appeared once and was answered with `n`; `Failed:      login: bw login failed: exit, exit code 1`, `Logout:      not needed, bw reported no login (0.7 s)`.
- Ctrl-C at the email, password and two-step prompts: no question, `Failed:      login: bw login failed: exit` without an exit code, `Logout:      not needed, bw reported no login` (0.7 to 0.8 s). Without the fix for finding C1 of the first review, the question appeared in all three.
- A wrong password, then the right one: `Login:       2 attempts`, the verdict `verified`, `Logout:      ok (0.4 s)`, one device more than before the run.

Not run here: the CI runner, which the [run of the workflow `vaultwarden.yml`](#vaultwarden-ci-run-of-7-december-2026-login-retry) on the commit of this change covers, macOS, Windows and Bitwarden Cloud, and an interrupt at the question against the real `bw`. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### Vaultwarden CI Run of 7 December 2026, login-retry

The workflow `vaultwarden.yml` ran on the branch `login-retry`, on the commit `5977d1a`, which holds the code of the change and the fixes of both review rounds (run 47931096970, ubuntu-24.04, Linux amd64, Go 1.27.3, `bw` 2026.11.1 with the SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`). It was started with `gh workflow run` on the maintainer's request and its job succeeded in 2 minutes 59 seconds. All 42 tests of `internal/e2e` passed in 151 seconds, and the log check found none of the 74 recorded values.

- Wrong master password and wrong two-step code: the question appeared once; `Failed:      login: bw login failed: exit, exit code 1`, `Logout:      not needed, bw reported no login (0.9 s)`, no `Login:` line.
- Ctrl-C at the email, password and two-step prompts: no question; `Failed:      login: bw login failed: exit`, `Logout:      not needed, bw reported no login (0.9 s)`, no `Login:` line.
- A wrong password, then the right one: `Login:       2 attempts`, `Logout:      ok (0.6 s)`, exit status 0.

This confirms on the CI runner the [local run](#vaultwarden-test-run-of-7-december-2026-login-retry). Not run: macOS, Windows and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### Vaultwarden Test Run of 8 December 2026, named-accounts

In the dev container on Debian 12.15, Linux x86_64, with Go 1.27.3, `bw` 2026.11.1 (npm layout, SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`) and Vaultwarden 1.37.4 for linux/amd64, `go test -count=1 -tags vaultwarden -v ./internal/e2e/` ran on the working tree of this change with all review fixes, on top of the commit `8606a2b`. All 46 tests passed in 132 seconds, none skipped, and the log check found none of the 79 recorded values.

In the scenario with the configuration file, `bw` showed the prompts `Master password` and `Two-step login code` and none for the email address. The report named `Config:`, `Account:     home`, `CA:` and the recipients file with their resolved paths, the verdict was `verified` with 0 findings, and the run ended with `Logout:      ok (0.4 s)`.

Not run: the refusal of addresses on Windows with a real `cmd.exe`, macOS, Windows and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### Vaultwarden CI Run of 8 December 2026, named-accounts

With the permission of the maintainer, the workflow `vaultwarden.yml` was started by hand on the branch `named-accounts`, on the commit `3b65b33` (run 48162352383, ubuntu-24.04, Linux amd64, Go 1.27.3, `bw` 2026.11.1 with the SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`). The run succeeded in 2 minutes 58 seconds, all 46 tests of `internal/e2e` passed, and the log check found none of the 79 recorded values. The commit holds the code of the change and its review fixes.

The scenario with the configuration file showed the prompts `Master password` and `Two-step login code` and reported:

```text
Config:      /tmp/TestIntactVaultThroughTheConfigurationFile3234159800/003/config/config.toml
Account:     home
Logout:      ok (0.4 s)
```

Not run: macOS, Windows and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### CI Run of 8 December 2026, named-accounts

The workflow `ci.yml` was started by hand on the same commit `3b65b33` ([run](https://github.com/sercxanto/bw-takeout/actions/runs/48163026030)) and passed on `ubuntu-24.04`, `macos-26` and `windows-2025`. The first attempt of the macOS job never got a runner and was cancelled by GitHub; only that job was started again. In the dev container, `gofmt -l .`, `go vet` for Linux, `GOOS=darwin`, `GOOS=windows` and with the tag `vaultwarden`, `go mod tidy -diff`, `go test -race ./...` and `mise run check` passed. Evidence level: mock. Not covered: a real `bw` on macOS or Windows, and the behavior of `cmd.exe` with a real `bw.cmd`.

### Vaultwarden Test Run of 9 December 2026, multiple-accounts

In the dev container on Debian 12.15, Linux x86_64, with Go 1.27.3, `bw` 2026.11.1 (npm layout, SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`) and Vaultwarden 1.37.4 for linux/amd64, `go test -count=1 -tags vaultwarden -v ./internal/e2e/` ran on the working tree of this change, on top of the commit `fb47272`. All 45 tests passed in 148 seconds, none skipped, and the log check found none of the 89 recorded values. The flag scenarios ran `backup-standalone`, the scenario with the configuration file `backup --config <file> home`.

In the scenario with two accounts, the terminal showed `Account 1 of 2`, `Master password`, `Two-step login code`, `Account 2 of 2`, `Master password` and `Two-step login code`, in this order. Both accounts were verified, the second reported its profile as `(reused)`, each ended with `Logout:      ok (0.4 s)` and `Profile:     kept`, and the call exited with status 0 in 11.1 seconds. The summary read, with the temporary paths shortened:

```text
Summary:
  home  verified  …/target-home/bw-takeout-20261209T213040Z-936ffbc3
  club  verified  …/target-club/bw-takeout-20261209T213045Z-639a1ab3
Exit status: 0
```

The device list of each account gained one entry, and `bw` asked neither account for a new device code: on Vaultwarden 1.37.4 a kept profile that one account logged out of logs in a second account of the same server as one new device of that account. The first attempt of the scenario hit the login rate limit of Vaultwarden at the login of the second account; its server now allows a larger burst, see the scenario table.

Not run: macOS, Windows and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### Vaultwarden Test Run of 10 December 2026, multiple-accounts review fixes

In the same dev container with the same versions, the suite ran again on the working tree with the review fixes of 9 and 10 December 2026. All 46 tests passed in 173 seconds, none skipped, and the log check found none of the 93 recorded values. In `TestCtrlCAtAPromptEndsTheCall`, Ctrl-C at the `Master password` prompt of the first account ended the call after 2.1 seconds with exit status 1; the summary read `home  failed       login: bw login failed: exit` and `club  not started`.

Not run: macOS, Windows and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### Vaultwarden CI Run of 10 December 2026, multiple-accounts

With the permission of the maintainer, the workflow `vaultwarden.yml` was started by hand on the branch `multiple-accounts`, on the commit `3ea9bb8` ([run 48489134158](https://github.com/sercxanto/bw-takeout/actions/runs/48489134158), ubuntu-24.04, Linux amd64, Go 1.27.3, `bw` 2026.11.1 with the SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`). The run succeeded in 4 minutes 51 seconds, all 46 tests of `internal/e2e` passed, none skipped, and the log check found none of the 93 recorded values. The commit holds the code of the change and the fixes of its three review rounds.

The scenario with two accounts exited with status 0 after 18.8 seconds, with the prompts `Master password`, `Two-step login code`, `Master password` and `Two-step login code`. Its header and summary lines read, with the addresses replaced and the temporary paths shortened:

```text
Account 1 of 2: home, <address> on https://localhost:46503
Account 2 of 2: club, <address> on https://localhost:46503
Summary:
  home  verified  …/target-home/bw-takeout-20261210T064047Z-7bd32657
  club  verified  …/target-club/bw-takeout-20261210T064057Z-57a952a0
Exit status: 0
```

In `TestCtrlCAtAPromptEndsTheCall` the call ended 3.0 seconds after Ctrl-C at the first `Master password` prompt with exit status 1, the summary naming `home` as `failed` with `login: bw login failed: exit` and `club` as `not started`.

Not run: macOS, Windows and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### Vaultwarden Test Run of 19 December 2026, bw-version-2026-11-2

In the dev container on Debian 12.15, Linux 7.0 x86_64, with Go 1.27.3, the Node 26.14.0 that the shell finds first, and Vaultwarden 1.37.4 for linux/amd64 (binary SHA-256 `392bc9afa7de1821e372a6d93369c87c1070644c68e26057017a2bf1b9cac3be`), `go test -count=1 -tags vaultwarden -v ./internal/e2e/` ran with the seed of design D6 of the change: a second imported login "e2e passkey P-384" with one P-384 passkey and `"httpAuthenticationEnabled": true`, so four items and two passkeys.

1. **`bw` 2026.11.1**, the `bw` of the container before the pin moved (npm layout, SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`): all 46 tests passed in 155 seconds.
2. **`bw` 2026.11.2** from `.local/bw-2026.11.2/`, with `PATH` starting at its `node_modules/.bin` (npm layout, SHA-256 of `bw.js` `26d951e4a6d121269c433cb3ee0d13f4437738e3fba013d76725dcb3cb58ebf1`): all 46 tests passed in 163 seconds.
3. **`bw` 2026.11.2 of the rebuilt image**, after the maintainer had rebuilt the dev container from the new pin: `bw --version` printed `2026.11.2`, `bw` resolved to `.devcontainer/node_modules/@bitwarden/cli/build/bw.js` with the same SHA-256 as in run 2, and all 46 tests passed in 160 seconds.

What Vaultwarden returned of the seed, by key names and counts only (the seed logs it on every seeding): both exports held 4 items and 2 passkeys in every run. The plaintext export declared `P-384` on 1 passkey; the encrypted export holds the curve encrypted. With 2026.11.1 no login of either export carried `httpAuthenticationEnabled`, because its import and its export model do not know the key. With 2026.11.2, in runs 2 and 3, one login of the plaintext and one of the encrypted export carried it, so Vaultwarden 1.37.4 stores and returns the key and the P-384 passkey.

Findings of each scenario, the same in all three runs:

- Seed: 3 items in `list items`, 1 in `list items --archived`, 4 items with 2 passkeys in the plaintext export.
- Intact vault, with two-step login: exit status 0, `verified`, 0 findings, 0 warnings, 2 of 2 attachments ok, both credential IDs in the plaintext export, and no warning about an unknown export key or item type. With 2026.11.2 this is the first export that holds `httpAuthenticationEnabled` and passes the known set.
- Tampered passkey: exit status 1, `failed`, four findings: `failed passkey_count_mismatch` for the P-256 passkey item with `expected=1 found=0`, and `unverified document_decryption_errors` with `count=3` for the plaintext export, the item list and the archived item list. The counts of 2026.11.2 equal those of 2026.11.1 in this run and in the [run of 24 November 2026](#vaultwarden-test-run-of-24-november-2026-bw-version-2026-11), so the cached views of `list items` and SDK 0.2.0-main.1277 write the same lines with the marker, and the second decryption that row 18 of the [code notes of 19 December 2026](../research/bw-cli-code-notes-2026-12-19.md#decryption-error-lines) allows did not happen here. The intact P-384 login added no finding. 0 warnings.
- Organization backup as admin: exit status 0, `verified`, 0 findings, 0 warnings.
- Organization backup as user: exit status 1, `Failed:      snapshot: organization <id>: the account is neither owner nor admin`.
- Wrong master password and wrong two-step code: exit status 1, `Failed:      login: bw login failed: exit, exit code 1`, `Logout:      not needed, bw reported no login`, `Profile:     kept`. Ctrl-C at a prompt: `Failed:      login: bw login failed: exit`. So the logout of 2026.11.2 through its new `LogoutService` still refuses without a login, as the change logout-when-logged-out expects.

The log check found none of the 93 recorded values in any run.

Durations with 2026.11.1 and 2026.11.2: seeding 6.3 and 6.7 seconds, the intact test 12.5 and 13.3 seconds, the tampered test 12.2 and 13.9 seconds, the organization backup test 12.4 and 13.6 seconds, a logout 0.4 seconds in both.

The regular checks of the same day, with Go 1.27.3: `mise run check` passed (lint with `gofmt`, `go vet` for Linux, macOS and Windows, the key-material search with the P-384 pattern, the changelog and notices checks; `go test -count=1 -json ./... | go run ./internal/tools/skipreport` with only expected skips; `go test -race ./...`), `go vet -tags vaultwarden ./internal/e2e/` passed, and `openspec validate bw-version-2026-11-2 --strict` passed. The change added no skip. With the curve comparison of the passkey key check removed on purpose, `TestKeyOnAnotherCurveThanDeclared` failed; the change was reverted. After the review fixes of the same day, which added the P-521 pattern to the key-material search with `TestKeysFindsP521Key` (it failed before the pattern was added), `mise run check`, `go vet -tags vaultwarden ./internal/e2e/` and `openspec validate bw-version-2026-11-2 --strict` passed again, with the same expected skips.


Not run here: Linux amd64 through `vaultwarden.yml`, which the [CI run of the same day](#vaultwarden-ci-run-of-19-december-2026-bw-version-2026-11-2) covered, Linux arm64, macOS, Windows and Bitwarden Cloud. Evidence level: automated end-to-end against Vaultwarden 1.37.4 only.

### Vaultwarden CI Run of 19 December 2026, bw-version-2026-11-2

With the permission of the maintainer, the workflow `vaultwarden.yml` was started by hand on the branch `bw-version-2026-11-2`, on the commit `1af9880` ([run 50513717876](https://github.com/sercxanto/bw-takeout/actions/runs/50513717876), ubuntu-24.04, Linux amd64, Go 1.27.3, Node 24.23.0 of `mise.toml`, `bw` 2026.11.2 from the lockfile of the pin with the SHA-256 of `bw.js` `26d951e4a6d121269c433cb3ee0d13f4437738e3fba013d76725dcb3cb58ebf1`). The run succeeded in 5 minutes 2 seconds, all 46 tests of `internal/e2e` passed in 265 seconds, none skipped, and the log check found none of the 93 recorded values. The commit holds the code of the change and the fixes of its two review rounds.

The findings equal those of the [runs in the dev container](#vaultwarden-test-run-of-19-december-2026-bw-version-2026-11-2): six verified backups without warnings, among them the intact vault with both seeded passkeys, and the tampered passkey with `failed passkey_count_mismatch item=<passkey item> expected=1 found=0` and `unverified document_decryption_errors` with `count=3` for the plaintext export, the item list and the archived item list. Every seeding logged 4 items and 2 passkeys in both exports, 1 login with `httpAuthenticationEnabled` in each, and 1 passkey that declares P-384 in the plaintext export.

### Vaultwarden CI Run of 19 December 2026 on main, bw-version-2026-11-2

After the merge of the change ([PR #25](https://github.com/sercxanto/bw-takeout/pull/25)), the workflow `vaultwarden.yml` was started by hand on `main`, on the merge commit `1d16899` ([run 50515559898](https://github.com/sercxanto/bw-takeout/actions/runs/50515559898), ubuntu-24.04, Linux amd64, Go 1.27.3, Node 24.23.0, `bw` 2026.11.2 with the SHA-256 of `bw.js` `26d951e4a6d121269c433cb3ee0d13f4437738e3fba013d76725dcb3cb58ebf1`). The run succeeded in 4 minutes 11 seconds, all 46 tests of `internal/e2e` passed in 221 seconds, none skipped, and the log check found none of the 93 recorded values. The findings and the seed counts equal those of the [run on the branch](#vaultwarden-ci-run-of-19-december-2026-bw-version-2026-11-2), with `count=3` for each document of the tampered scenario. The report of `TestOrganizationRoleIsRefused` names another SHA-256, that of the recording shim the test puts in front of `bw`.

## Version and Release Tests

The change first-release-candidate added the package `internal/version`, which reads the version from the build information of the binary. Its function `version.Replace` swaps that information in tests of other packages, so that a run, the report and `--version` can be tested with a tagged version, a pre-release, a development build and a build without a commit. No test runs in parallel, which this swap needs.

### Spec Scenario Coverage of tool-version

Every scenario of the delta `tool-version` of the change first-release-candidate has at least one test. Names with `run.`, `report.`, `offline.` and `version.` are in the packages of those names, and `main.` in `cmd/bw-takeout`. The mapping was checked with `go test -run <name> -v` on 10 December 2026.

| Requirement | Scenario | Test |
|---|---|---|
| The version command | Build from a tagged commit | `main.TestVersionOfTaggedBuild`, `version.TestLine` |
|  | Build without a commit | `main.TestVersionOfBuildWithoutCommit`, `version.TestLine` |
|  | Development build | `main.TestVersionOfDevelopmentBuild`, `version.TestNoBuildInformation` |
|  | Nothing else runs | `main.TestVersionNeedsNothing` |
|  | Further arguments | `main.TestVersionWithFurtherArgument` |
| One version string everywhere | Manifest agrees with the command | `run.TestManifestNamesTheVersion` |
| Only a plain version is a release version | Plain version | `version.TestIsRelease` |
|  | Pre-release | `version.TestIsRelease` |
|  | Untagged commit | `version.TestIsRelease` |
|  | Modified tree and development build | `version.TestIsRelease` |
| The report names the version and warns about a pre-release | Run by a pre-release | `run.TestReportOfARunByAPreRelease`, `report.TestReportOfTheDesignExample` |
|  | Run by a release | `run.TestReportOfARunByARelease`, `report.TestReportOfACall` |
|  | Each account of a call | `run.TestEachAccountOfACallNamesTheVersion` |
| The offline check names the version that wrote a generation | Generation written by a pre-release | `offline.TestVerifyNamesTheTool` (pre-release, development), `main.TestVerifiedCapture` |
|  | Generation written by a release | `offline.TestVerifyNamesTheTool` (release) |
|  | Version text with control characters | `offline.TestVerifyNamesTheTool` (control characters) |

Beyond the scenarios, `run.TestExitStatusDoesNotDependOnTheVersion` runs the same intact scenario as `v0.1.0` and as `v0.1.0-rc.1` and gets the same exit status. `main.TestAccountFromTheFile` runs the binary built from the working tree and expects the note exactly when the version it reports is not a release version, so that it also passes in a clean checkout of a release tag, where the release workflow runs the tests. `offline.TestNoNetworkOrProcessPackage` still passes with the new import of `internal/version` in `internal/offline`.

### Spec Scenario Coverage of release-distribution

Every scenario of the delta `release-distribution` of the change first-release-candidate has a test or a manual task. Names with `repocheck.` are in `internal/tools/repocheck` and `skipreport.` in `internal/tools/skipreport`. A scenario that needs the runner or a published release names the task of the change that checks it; the record of that task follows below once it ran.

| Requirement | Scenario | Test or task |
|---|---|---|
| Only a valid version tag starts a release | Release candidate tag | `repocheck.TestReleaseTag`; the release of `v0.1.0-rc.1` (task 8.1) |
|  | Final version tag | `repocheck.TestReleaseTag` |
|  | Not a semantic version | `repocheck.TestReleaseTag`; `skipreport.TestReleaseWorkflow` (the job `check` runs `release-tag` first) |
|  | Commit outside main | `skipreport.TestReleaseWorkflow` (the job `check` runs `git merge-base --is-ancestor`); not run on the runner |
| A release is made once and never replaced | Release exists | `skipreport.TestReleaseWorkflow` (the release query of the job `check`, `gh release create` in `publish`); not run on the runner |
| A pre-release tag makes a pre-release | Pre-release | `repocheck.TestReleaseTag` (`prerelease=true`); the release of `v0.1.0-rc.1` (task 8.1) |
|  | Final release | `repocheck.TestReleaseTag` (`prerelease=false`); first exercised by `v0.1.0` |
| One archive per supported platform | Files of a release | `skipreport.TestReleaseWorkflow`, the check of the job `publish`; the [local build run](#local-build-run-of-10-december-2026); the dry run (task 4.3) and the release (task 8.1) |
|  | Content of an archive | the list check of the job `build`; the [local build run](#local-build-run-of-10-december-2026); the dry run (task 4.3) |
| Every binary carries the tag as its version | Version of the binaries | the version check of the job `build`; the [local build run](#local-build-run-of-10-december-2026), with a commit after the tag and an untracked file refused; the release (task 8.1) |
| Checksums and build provenance | Checksums match | the release (task 8.1) |
|  | Provenance | the release (task 8.1) |
| The release text is the changelog section | Text of the release | `repocheck.TestReleaseNotes`; the release (task 8.1) |
|  | Section missing | `repocheck.TestReleaseNotesSectionMissing`, `repocheck.TestReleaseNotesSectionEmpty`, `repocheck.TestChangelogSectionWithOnlyHeadings` (review fix R4: a section of headings alone is empty) |
| The changelog keeps one form | Well-formed file | `repocheck.TestChangelogWellFormed` |
|  | Versions out of order | `repocheck.TestChangelogOutOfOrderNamesBothVersions`; `mise run lint` failed on a test edit of `CHANGELOG.md` on 10 December 2026 |
|  | Unknown heading | `repocheck.TestChangelogForms` (unknown heading) |
|  | Version twice | `repocheck.TestChangelogForms` (version twice) |
| Notices of third-party code ship with every binary | Up to date | `repocheck.TestNoticesUpToDate`; `mise run lint` |
|  | Dependency raised | `repocheck.TestNoticesDependencyRaised`; on a scratch copy with `golang.org/x/term` v0.47.0 the check named the module on 10 December 2026 |
|  | New dependency | `repocheck.TestNoticesNewDependency` |
|  | Standard library | `repocheck.TestNoticesNameTheStandardLibrary` |
| The workflow holds no more rights than it needs | Permissions | `skipreport.TestReleaseWorkflow`, `skipreport.TestReleaseWorkflowMutations` |
| Installable with mise | Install on Linux | the install from the release (task 8.2) |

Beyond the scenarios, `repocheck.TestNoticesModuleWithoutLicense` shows that a module without a license file fails the run and writes nothing, `repocheck.TestNoticesModuleRemoved` and `repocheck.TestNoticesEditedByHand` that a module no longer linked and a changed license text fail the check, `repocheck.TestCompareVersions` the order of semantic versioning 2.0.0, and `repocheck.TestReleaseNotesRefusesTheTag` that the release text is looked up by the version without `v`.

### Local Build Run of 10 December 2026

The script of the step "Build the archives" of `release.yml`, taken from the file with the `yaml` package of the dev container, ran in a scratch clone of the branch with an annotated tag `v0.1.0-rc.1` on its commit, with `GITHUB_EVENT_NAME=push` and `VERSION=0.1.0-rc.1`, in the dev container on Linux amd64 with Go 1.27.3. It built `bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz`, `bw-takeout_0.1.0-rc.1_linux_arm64.tar.gz` and `bw-takeout_0.1.0-rc.1_darwin_arm64.tar.gz`. Each held `LICENSE` and `THIRD_PARTY_NOTICES.md` with mode 0644 and `bw-takeout` with mode 0755, owner 0, and nothing else, and `go version -m` of each binary named `mod github.com/sercxanto/bw-takeout v0.1.0-rc.1` and `vcs.modified=false` with its `GOOS` and `GOARCH`. The Linux amd64 binary printed `bw-takeout v0.1.0-rc.1 (commit dbb7bebccd0f, go1.27.3, linux/amd64)`. A second run gave the same SHA-256 for all three archives. After an empty commit on top of the tag the step failed for the pseudo-version `v0.1.0-rc.1.0.20261210215811-91328b2490a8`, and with an untracked file in the clone for `v0.1.0-rc.1+dirty` and `vcs.modified=true`. Evidence level: local run of the workflow script; the runner, the pinned actions and the publishing job are not covered.

### Dry Run of 11 December 2026, release.yml

GitHub starts a workflow by hand only when its file is on the default branch, so `gh workflow run release.yml --ref first-release-candidate` was refused with HTTP 404 while `release.yml` existed only on the branch. With the maintainer's approval, a temporary copy `release-dry-run.yml`, equal to `release.yml` below its trigger and triggered by a push to the branch, ran once in commit `821d6178cf2f` and was removed in the next commit. A push to a branch is not a release run, so the copy ran as a dry run without a version input.

Run [48863310173](https://github.com/sercxanto/bw-takeout/actions/runs/48863310173) on `ubuntu-24.04`, 1 minute 33 seconds from creation to end: the job `check` passed in 46 seconds, with the warning that `CHANGELOG.md` has no section for `0.0.0-dry-run`, the job `build` in 40 seconds, and the job `publish` was skipped. The steps "Tagged commit is on main", "No release exists yet" and "Keep the release notes" were skipped, as for every dry run. `gh run download 48863310173` gave the artifact `archives` with `bw-takeout_0.0.0-dry-run_darwin_arm64.tar.gz`, `bw-takeout_0.0.0-dry-run_linux_amd64.tar.gz` and `bw-takeout_0.0.0-dry-run_linux_arm64.tar.gz`; `tar -tzvf` listed for each exactly `LICENSE` and `THIRD_PARTY_NOTICES.md` with mode 0644 and `bw-takeout` with mode 0755, owner 0. The Linux amd64 binary printed `bw-takeout v0.0.0-20261211195514-821d6178cf2f (commit 821d6178cf2f, go1.27.3, linux/amd64)`, and `go version -m` named `vcs.modified=false`: the checkout and the setup with mise leave the tree clean on the runner, which the version check of a tag run needs. There was no `SHA256SUMS`, which only the job `publish` writes. Not covered: the checks of a tag, the attestation and the release, which run first for `v0.1.0-rc.1`. Evidence level: runner, dry run.

### Release of v0.1.0-rc.1, 11 December 2026

The maintainer merged the pull request of first-release-candidate as commit `2c72b48b09f9` and pushed the annotated tag `v0.1.0-rc.1` on it. The push started run [48877835002](https://github.com/sercxanto/bw-takeout/actions/runs/48877835002) on `ubuntu-24.04`, 2 minutes 3 seconds from creation to end: the job `check` passed in 56 seconds with every step run, also "Tagged commit is on main" and "No release exists yet", the job `build` in 45 seconds and the job `publish` in 12 seconds. `gh run watch 48877835002 --exit-status` ended with status 0.

`gh release view v0.1.0-rc.1 --json isPrerelease,assets` showed a pre-release with `bw-takeout_0.1.0-rc.1_darwin_arm64.tar.gz`, `bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz`, `bw-takeout_0.1.0-rc.1_linux_arm64.tar.gz` and `SHA256SUMS`, and no archive for Windows. `gh api repos/sercxanto/bw-takeout/releases/latest` answered HTTP 404: the repository has no latest release, because the only release is a pre-release. The text of the release and the output of `go run ./internal/tools/repocheck release-notes 0.1.0-rc.1` gave no difference under `diff`.

In an empty directory, `gh release download v0.1.0-rc.1 --repo sercxanto/bw-takeout` fetched the four files, and `sha256sum --check SHA256SUMS` printed:

```text
bw-takeout_0.1.0-rc.1_darwin_arm64.tar.gz: OK
bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz: OK
bw-takeout_0.1.0-rc.1_linux_arm64.tar.gz: OK
```

`gh attestation verify bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz --repo sercxanto/bw-takeout --signer-workflow sercxanto/bw-takeout/.github/workflows/release.yml --source-ref refs/tags/v0.1.0-rc.1 --deny-self-hosted-runners` with GitHub CLI 2.106.1 ended with status 0. Without a terminal it prints nothing; in a terminal it printed:

```text
Loaded digest sha256:8554989c568a1b2c0cd7874822c0ab713d905cf08d62d7600f6273ee87107c64 for file://bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz
Loaded 1 attestation from GitHub API

The following policy criteria will be enforced:
- Predicate type must match:..................... https://slsa.dev/provenance/v1
- Source Repository Owner URI must match:........ https://github.com/sercxanto
- Source Repository URI must match:.............. https://github.com/sercxanto/bw-takeout
- Source repo ref must match:.................... refs/tags/v0.1.0-rc.1
- Subject Alternative Name must match regex:..... ^https://github\.com/sercxanto/bw-takeout/\.github/workflows/release\.yml(@(refs/.*|[0-9a-fA-F]+))?$
- OIDC Issuer must match:........................ https://token.actions.githubusercontent.com
- Action workflow Runner Environment must match : github-hosted

✓ Verification succeeded!

The following 1 attestation matched the policy criteria

- Attestation #1
  - Build repo:..... sercxanto/bw-takeout
  - Build workflow:. .github/workflows/release.yml@refs/tags/v0.1.0-rc.1
  - Signer repo:.... sercxanto/bw-takeout
  - Signer workflow: .github/workflows/release.yml@refs/tags/v0.1.0-rc.1
```

With `--format json` the certificate named the source commit `2c72b48b09f93413983e77d6820a02685cea4435`, the trigger `push`, a GitHub-hosted runner and run 48877835002; the one attestation covers all three archives. The same command with `--source-ref refs/tags/v0.1.0-rc.2` failed with status 1 and `expected SourceRepositoryRef to be refs/tags/v0.1.0-rc.2, got refs/tags/v0.1.0-rc.1`. Each archive held exactly `LICENSE` and `THIRD_PARTY_NOTICES.md` with mode 0644 and `bw-takeout` with mode 0755, owner 0, and `go version -m` of each binary named `mod github.com/sercxanto/bw-takeout v0.1.0-rc.1`, `vcs.revision=2c72b48b09f93413983e77d6820a02685cea4435`, `vcs.modified=false` and its platform. Evidence level: the published release.

### Install from the Release, 11 December 2026

On Linux amd64 in the dev container, with mise 2026.12.3, `MISE_DATA_DIR`, `MISE_CONFIG_DIR`, `MISE_CACHE_DIR` and `MISE_STATE_DIR` set to empty directories in the scratchpad and `MISE_GLOBAL_CONFIG_FILE` to a file `config.toml`, not yet present, in the empty `MISE_CONFIG_DIR`, so that the tools of the dev container stayed untouched. `mise use -g -v github:sercxanto/bw-takeout@0.1.0-rc.1` found the release by its exact version, downloaded `bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz` without further options and logged:

```text
DEBUG using GitHub API digest for checksum verification
INFO  github:sercxanto/bw-takeout@0.1.0-rc.1 [2/3] checksum bw-takeout_0.1.0-rc.1_linux_amd64.tar.gz
INFO  github:sercxanto/bw-takeout@0.1.0-rc.1 [2/3] verify GitHub artifact attestations
DEBUG GET https://mise-versions.jdx.dev/api/github/repos/sercxanto/bw-takeout/attestations/sha256:8554989c568a1b2c0cd7874822c0ab713d905cf08d62d7600f6273ee87107c64 200 OK
INFO  github:sercxanto/bw-takeout@0.1.0-rc.1 [2/3] ✓ GitHub artifact attestations verified
INFO  github:sercxanto/bw-takeout@0.1.0-rc.1 ✓ installed
```

mise thus fetched the release data, with the digest GitHub lists for each asset, from `mise-versions.jdx.dev`, a service of the mise project; no request of the log went to `api.github.com`. It compared the archive with that digest and checked a GitHub artifact attestation that it fetched from the same service. `mise settings ls -a` showed the defaults `use_versions_host = true` and `github.github_attestations = true`. The log names neither the repository nor the workflow nor the ref that mise requires of the attestation, so the check of `gh attestation verify` with `--signer-workflow` and `--source-ref` stays the stricter one. With the same directories, `eval "$(mise env -s bash)"` put the global tools on the program search path, as an activated shell does, and `bw-takeout --version` then printed `bw-takeout v0.1.0-rc.1 (commit 2c72b48b09f9, go1.27.3, linux/amd64)` (run on 13 December 2026 after review finding C3; the first check of 11 December 2026 used `mise exec github:sercxanto/bw-takeout@0.1.0-rc.1 -- bw-takeout --version`, with the same line).

`GOBIN=<scratchpad directory> go install github.com/sercxanto/bw-takeout/cmd/bw-takeout@v0.1.0-rc.1` with Go 1.27.3 and the default `GOPROXY` fetched the module from the proxy, and the binary printed `bw-takeout v0.1.0-rc.1 (commit unknown, go1.27.3, linux/amd64)`. `go version -m` named the module sum `h1:qEKZmF3y62wK6s7/fCh8zjMkTCKtw2+z0P1LTC0CB30=` and no `vcs.*` entries. Evidence level: the published release, Linux amd64 only; for macOS see the [next section](#macos-check-of-v010-rc1-13-december-2026).

### macOS Check of v0.1.0-rc.1, 13 December 2026

Run by the maintainer on macOS 27.2.1 arm64 with mise 2026.12.6; the outputs were reported, not copied.

- **mise.** A first `mise use -g github:sercxanto/bw-takeout«0.1.0-rc.1` failed for two reasons that are not defects of the release: a `«` in place of the `@`, typed on a German keyboard, made mise look for a repository `bw-takeout«0.1.0-rc.1` (`HTTP 400 Invalid GitHub release list path` from `mise-versions.jdx.dev`), and the call ran inside a checkout of this repository, whose `mise.toml` sets `locked = true`, so mise refused every tool that `mise.lock` does not pin (`is not in the lockfile`). Run again with `@` in a directory outside the checkout, `mise use -g -v github:sercxanto/bw-takeout@0.1.0-rc.1` installed the release, and `bw-takeout --version` ran without a Gatekeeper stop.
- **Archive downloaded with a browser.** `bw-takeout_0.1.0-rc.1_darwin_arm64.tar.gz`, downloaded with a web browser and unpacked with `tar` in a terminal: `./bw-takeout` did not run, and macOS offered only to move it to the trash. `xattr -d com.apple.quarantine bw-takeout` succeeded, which it does only when the mark is set, and afterwards `./bw-takeout --version` ran. The executable unpacked from a marked archive therefore carries the mark, and Gatekeeper stops the ad hoc signed, not notarized binary also when it is started from a terminal. The [installation page](../user/installation.md#macos) says so.

Not reported: the version lines of both checks, the verbose output of `mise use -v`, so whether mise checked the checksum and the attestation on macOS is not recorded, and the output of `xattr -l bw-takeout`; that the mark was set follows from `xattr -d`, which fails with `No such xattr` when it is not. Evidence level: the published release on the maintainer's Mac, results reported by the maintainer.

## Cloud and Windows Exercise

The exercise answers two criteria for `v0.1.0` in [releases](releases.md#criteria-for-v010): a backup run against Bitwarden Cloud with a release candidate, and a test with the real `bw` on Windows. It is manual because the account is the maintainer's private one and stays out of CI, and because the master password and the two-step code are typed at the prompts of `bw`. The development tool `internal/tools/cloudcheck` does everything else ([design](../superpowers/specs/2026-12-14-cloudcheck-design.md)).

It runs `bw-takeout backup-standalone` twice against the server with a throwaway age key, then `bw-takeout verify` on both generations, and prints a record with a table of checks on standard output. The reports of the runs appear on standard error. The record holds no account address, account ID, path or item ID, and `cloudcheck` stores and types no credential. The generations, which hold the whole vault, are removed at the end unless `-keep` is given.

```sh
cloudcheck -takeout <bw-takeout> -bw <bw> -email <address> [-expect-items 4 -expect-attachments 2] [-interrupt]
```

- `-expect-items` and `-expect-attachments` name the counts of the vault. The vault of the [Cloud spike](../research/bitwarden-cloud-spike-2026-12-06.md) held four items and two attachments. Without them the run still checks that both rounds agree.
- `-interrupt` adds a third round: type the password and the code, then press Ctrl-C right after the code, while the run works. The check expects exit status 1, the interrupt message, a logout line and no published generation.
- `-server` names another server, for example `https://vault.bitwarden.eu`. The default is `https://vault.bitwarden.com`.

**What is checked.** For each round: exit status 0, verdict verified with no finding, all attachment downloads ok, logout ok, and `verify` intact with the same version and counts. Warnings are listed in the record and do not fail a check, because they never change the verdict ([ADR 0007](../decisions/0007-bw-versions.md)). Across the rounds: round 2 reports the profile as `reused`, both rounds agree on the counts, the version is a release candidate, and the expected counts hold.

**What stays manual.** Typing the password and the code in each round. Counting the device entries of the account in the web vault under Settings, Security, Devices before and after: one new entry is expected for the whole exercise, none for round 2. Pressing Ctrl-C in the optional round.

**Preparation.** Build `bw-takeout` from the tag of the candidate with `CGO_ENABLED=0` for the system under test, because no Windows archive exists yet, and `cloudcheck` from the same branch. Use the official single-file `bw` of the version in [integrations](integrations.md#tested-bw-versions); it is the case that [limitations](../user/limitations.md#using-bw) call untested on Windows. The system needs no Go and no `age`.

A result goes into a subsection of this section with the record that `cloudcheck` printed, the version of `bw`, the system, and the device counts that the maintainer read.

### Cloud and Windows Exercise of 19 December 2026

The maintainer ran `cloudcheck -takeout .\bw-takeout.exe -email <address> -expect-items 4 -expect-attachments 2 -interrupt` in a Windows VM on amd64, against Bitwarden Cloud (US, `https://vault.bitwarden.com`). The Windows version of the VM was not recorded. `bw-takeout.exe` was cross-built with Go 1.27.3 from the tag `v0.1.0-rc.1` (commit `2c72b48b09f9`), not taken from an archive, because there is no Windows archive. `bw` was version **2026.11.2**, installed with Chocolatey, a version that [ADR 0007](../decisions/0007-bw-versions.md) has not checked against its source. The report named `C:\ProgramData\chocolatey\bin\bw.exe`, which is most likely a Chocolatey shim that starts the real `bw.exe` from the package directory. If so, the SHA-256 in the report (`18fd72ba59db834559b91cdbbd5885e7e9de39529338b2e11cefee34cd3cfd89`) is the one of the shim and not of `bw`, and the real program was started through a second process. This was not checked. The account is the maintainer's private account, with two-step login by an authenticator app. It held the four items and two attachments of the [spike](../research/bitwarden-cloud-spike-2026-12-06.md). The throwaway key and the generations lived in a temporary directory that the program removes at the end.

| Round | Profile at the start | Counts in `verify` | Logout | Profile at the end |
|---|---|---|---|---|
| 1 | new, the server will list a new device | 4 items, 2 attachments | ok (1.3 s) | kept |
| 2 | reused | 4 items, 2 attachments | ok (1.3 s) | kept |
| 3, Ctrl-C after the code | reused | no generation | stopped at the limit (10.3 s) | removed |

- **Both backups** ended with exit status 0, `Verdict: verified`, two of two attachments downloaded and an intact archive of 7 entries in `verify`. The crash dump line read `not limited on this platform`, as [usage](../user/usage.md#what-the-report-shows) says for Windows. The profile was created under `AppData\Local\bw-takeout\profiles`. Round 2 reported the profile as `reused`, so the kept profile works with the real `bw.exe` on Windows and on the Cloud. The prompts of `bw` (master password, choice of the two-step method, code) reached the maintainer in the console.
- **One warning in each round:** `export_key_unknown`, document `encrypted_export`, field `items[].login.httpAuthenticationEnabled`, on all four items. The verdict stayed verified, as [ADR 0007](../decisions/0007-bw-versions.md) decides. The [spike](../research/bitwarden-cloud-spike-2026-12-06.md) with `bw` 2026.11.1 against the same four items gave no warning, so the key came with `bw` 2026.11.2 or with the server; the exercise cannot tell which. The [code notes of 24 November 2026](../research/bw-cli-code-notes-2026-11-24.md) had found that the model of 2026.11.1 holds the key and its login export does not write it.
- **Ctrl-C right after the code** ended the run as `Interrupted during login`, exit status 1, no generation. The logout hit the limit of 10 seconds and the run removed the profile, as the [limitations](../user/limitations.md#interrupting-a-backup) describe, so the next run creates a new profile and the server lists a new device. Whether the login had reached the server before the interrupt, and so whether a session stayed there, was not observed.
- **The printed record** showed four `fail` rows: the checks of the first version counted the warning as a failure. The checks were corrected afterwards (warnings are listed, findings fail), and a replay of the same values through them passes all 20 checks. That replay is not a new run.
- **Device entries:** 20 before the exercise and 21 after it, read in the web vault by the maintainer: one new entry for the three logins, the one of the new profile in round 1. Round 2 added none, so the kept profile avoids the entry and the email on the Cloud with `bw-takeout` itself, not only with `bw` by hand as in the addendum of the spike. Round 3 reused the profile too, and the interrupt did not add an entry. `(Get-Command bw).Source` named `C:\ProgramData\chocolatey\bin\bw.exe` again, which does not settle whether that file is a shim.
- **Not recorded:** the Windows version and whether `bw.exe` was started directly or through the shim. The shim may be why the logout after the interrupt took the whole limit of 10 seconds; that is a guess. **Not run:** the `bw.cmd` of an npm installation on Windows, an account without two-step login, the EU region, and an organization.

Evidence level: manual end-to-end run against Bitwarden Cloud, one account, one afternoon.

## Skip Report

A skipped test is not a passed test. The program `internal/tools/skipreport` reads the output of `go test -json`, echoes it, and lists every skipped test with its reason. It exits with status 1 when a test failed or when a test was skipped that the list of expected skips does not allow for the platform. Run it the same way locally and in CI:

```sh
go test -count=1 -json ./... | go run ./internal/tools/skipreport
```

Use `bash` with `-o pipefail`, so that a failing `go test` fails the pipe. The table goes to the job summary when `GITHUB_STEP_SUMMARY` is set and to standard output otherwise. Only the standard library is used, and no other package imports the program.

`.github/expected-skips.txt` lists the allowed skips, one per line: platform (`linux`, `darwin`, `windows` or `*`), package, test name, then `#` and the reason. An entry allows a skip and does not require it; entries that did not skip are shown as information. An entry also covers the subtests of its test. A malformed line or a line without reason stops the program with status 2.

Rule for a new entry: it needs a reason that holds in review, for example a platform limit named in a spec or a non-goal. A test that should run, such as `TestRecoveryWithStandardTools`, stays off the list, so that a missing tool fails the run instead of hiding.

## CI Run of 15 November 2026

The workflow `.github/workflows/ci.yml` ran on GitHub Actions after the commit `7d13507`. The maintainer reports that all four jobs passed: `test` on `ubuntu-24.04`, `macos-26` and `windows-2025`, and `checks` on `ubuntu-24.04`. A passing `test` job means that vet, the tests with the skip report and the race tests all passed on that runner, and that every skip was on the list of expected skips. The first run on Windows failed in four tests, which were fixed in the tests and not in product code, see the change repository-ci-setup.

Evidence level: mock, on three platforms. The runner image versions, the Go and age versions, the durations and the runner minutes were not recorded, because the maintainer did not need them. This page therefore names the platforms by runner label only.

CI covers the tests on Linux amd64, macOS arm64 and Windows amd64 with the file systems of the runners (ext4, APFS and NTFS, as far as the images use them). It does not cover Linux arm64, which stays with the dev container, nor FAT or exFAT media, network shares, the manual offline exercise on a second system, any live capture or the real `bw` binary. CI passing is not a statement of platform support.

The run on FAT or exFAT media was deferred on 15 November 2026 (maintainer decision) and is now item D of the [roadmap](architecture.md#roadmap). Since 18 November 2026 `bw-takeout backup` can write to such a target. A failure there would show as an error with a partial generation left behind, not as a backup that only looks successful. The weak guarantees of these file systems after a power loss are stated in the [limitations](../user/limitations.md) and are beyond what a test run shows. The run must pass before a first release.

## CI Run of 15 November 2026, bw-process-adapter

The workflow ran on the branch `bw-process-adapter` after the commit `e522570`. It was the first run with the tests of `internal/bwcli`, `internal/profile` and `internal/tools/loginprobe`, and with the fake `bw` built on each runner. The maintainer reports that it passed on all three platforms, `ubuntu-24.04`, `macos-26` and `windows-2025`.

The run before it, on the commit `2ff6abb`, passed on Linux and failed in two tests, which were fixed in the tests and not in product code:

- `TestUnrelatedEntriesInTheProfileLocation` failed on macOS and Windows. It created a file and a directory whose names differ only in case, and these collide on the case-insensitive file systems of both runners. The directory now has another random part.
- `TestLoginWithATerminal` failed on macOS. It compared the working directory as a string, while the temporary directory on macOS is reached through the symbolic link `/var` and the fake reports the resolved path. The test now compares the directories by identity.

Both failures were reproduced in the dev container with `TMPDIR` on a symbolic link into the case-insensitive bind mount of the macOS host. The fixed tests and the whole suite with the skip report passed there.

Evidence level: mock, on three platforms, against the fake `bw`. Runner image versions and durations were not recorded. The interactive login is not covered by CI. It was exercised by hand on Linux and macOS, see the [login exercise](#login-exercise-of-15-november-2026).

## CI Run of 16 November 2026, archived-item-list

The workflow ran on the branch `archived-item-list` after the commit `0c78002`. The maintainer reports that it passed on all three platforms, `ubuntu-24.04`, `macos-26` and `windows-2025`. The skip report passed on each runner, so every skip was one that `.github/expected-skips.txt` allows. The change added no skip, and the file was not changed. `TestRecoveryWithStandardTools` is not on the list, so it ran on every runner with the four documents of the new layout.

Evidence level: mock, on three platforms. Runner image versions and durations were not recorded. No test ran against a real capture, an account that may not archive, the trash or an archived item with an attachment.

After this run the workflow was split to save runner minutes: `ci.yml` keeps the test matrix and runs only on changes to Go code, the module files, the list of expected skips or itself, and on pushes to `main` only; the new `checks.yml` runs formatting, module tidiness and the key-material search on every change. The first run after the split failed in `TestWorkflowStructure`, which still expected the checks in `ci.yml`. The test now covers both workflows and the path filters. After the commit `005b30f` the maintainer started both workflows by hand on the branch, and both passed.

## CI Run of 18 November 2026, capture-collection

The workflows ran on the pull request of the branch `capture-collection` at the commit `d9c9dca`: [CI](https://github.com/sercxanto/bw-takeout/actions/runs/44276489342) and [Checks](https://github.com/sercxanto/bw-takeout/actions/runs/44276489264). Both passed. The test matrix passed on `ubuntu-24.04`, `macos-26` and `windows-2025`, and the race tests ran on Linux only, as intended. The skip report passed on each runner, so every skip was one that `.github/expected-skips.txt` allows. The change added no skip, and the file was not changed. The integration tests of `internal/collect` built and ran the fake `bw` on all three platforms.

Evidence level: mock, on three platforms. No test ran against the real `bw`, a live vault, a premium failure from a real server, or an archived item with an attachment.

## CI Run of 18 November 2026, interactive-backup-run

The workflows ran on the pull request of the branch `interactive-backup-run`. At the commit `740b936` [Checks](https://github.com/sercxanto/bw-takeout/actions/runs/44390779214) passed, and in [CI](https://github.com/sercxanto/bw-takeout/actions/runs/44390779163) the test matrix passed on `ubuntu-24.04` and failed on `windows-2025`. The run was cancelled before `macos-26` had finished. The skip report named `TestUsagePageMatchesBackupFlags` and `TestUsagePageRecipientsExample` in `cmd/bw-takeout`: Git on the Windows runner checks text files out with CRLF line endings, and the tests did not find the section "Making a Backup" of the usage page. The commit `4bf19fa` normalizes the line endings when the tests read the page, as the workflow tests already do. A check in the dev container with the page converted to CRLF failed before the fix and passed after it.

At `4bf19fa` [CI](https://github.com/sercxanto/bw-takeout/actions/runs/44391305498) and [Checks](https://github.com/sercxanto/bw-takeout/actions/runs/44391305582) passed. The test matrix passed on `ubuntu-24.04`, `macos-26` and `windows-2025`, and the race tests ran on Linux only, as intended. The skip report passed on each runner. The change added no skip and moved the Windows skip of `TestPartialGenerationByAnotherPath` to `internal/offline`. The run tests of `internal/run`, including the interrupt tests and the profile that cannot be removed because a file in it is held open, ran against the fake `bw` on all three platforms for the first time.

Evidence level: mock, on three platforms. On Windows no test ran against the real `bw`, and no interrupt came from a console.

## CI Run of 21 November 2026, vaultwarden-test-setup

The maintainer started `vaultwarden.yml` by hand on `main` after the merge of the change ([pull request 5](https://github.com/sercxanto/bw-takeout/pull/5), commit `999c82b` on `main`). It was the first run of the workflow, and the first run of the Vaultwarden tests on Linux amd64. `workflow_dispatch` offers a workflow only once it is on the default branch, so it could not be started on the branch before the merge. The job built the dev container image on `ubuntu-24.04` and ran `go test -count=1 -tags vaultwarden -v ./internal/e2e/` inside it with the runner's user and group. It passed.

- All tests of the package passed, `ok` in 216 seconds, the same time as on Linux arm64. The empty module cache was filled from the Go module proxy at the start.
- `TestVaultwardenFromDockerHub` got the linux/amd64 server binary with the SHA-256 `392bc9afa7de1821e372a6d93369c87c1070644c68e26057017a2bf1b9cac3be` of the table, fetched from Docker Hub without a rate limit. This was the first run of the amd64 binary: the server started, registered the accounts and served `bw`.
- `TestCipherPutReplacesKeyValue` passed, so the `PUT` of a changed `keyValue` works on amd64 as well.
- Tampered passkey: exit status 1, verdict `failed`, `failed passkey_count_mismatch` with `expected=1 found=0` as the only failed finding, and `unverified document_decryption_errors` with `count=3` for the plaintext export, the item list and the archived item list, as on Linux arm64. No generation, logout ok (2.7 s), profile removed.
- Intact vault: exit status 0 after 37 seconds, verdict `verified`, 0 findings, 2 of 2 attachments ok, generation published, logout ok (2.7 s), profile removed. The report names the same `bw` 2026.10.1 with the SHA-256 of `bw.js` `8a443d1190643330826e8cc0b27381fba5af5a06c6c3d7c7254033913a51ee9b` as in the dev container, and `Crash dumps: core limit 0, process not dumpable` inside the container.
- Seeding took 47 seconds, `TestServerStartsAndStops` stopped the server in 1 ms.
- The log check found none of the 16 recorded values in 5768 bytes of test output, and the excerpt shows the account as `<address>`.

The whole run took 4 minutes 24 seconds, well below the limit of 30 minutes: about 3 seconds for the checkout of commit `999c82b889db9590349776c3c216cfe5bf313fb4`, 28 seconds for the build of the dev container image and 216 seconds for the tests. The runner image was `ubuntu-24.04` version 20261116.133.1 with runner 2.338.2. The raw log holds no address under `example.invalid` and no warning of the workflow itself; the image build printed one deprecation notice of npm for a dependency of the pinned packages. The link to the run was not recorded. The results of `CI` and `Checks` on the pull request were not recorded. Evidence level: automated end-to-end, Vaultwarden only, on Linux amd64.

## CI Run of 21 November 2026, vaultwarden-totp-login

The maintainer started `vaultwarden.yml` by hand on the branch `vaultwarden-totp-login` at commit `5ee06141303f5a39029acdf016126e6fcddbc005`, the commit of the change ([run](https://github.com/sercxanto/bw-takeout/actions/runs/44907229965)). The run used the trigger `workflow_dispatch` and passed on `ubuntu-24.04` (Linux amd64). The job started at 13:07:01 UTC and ended at 13:11:42 UTC, so it took 4 minutes 41 seconds, well below the limit of 30 minutes. All steps succeeded: the checkout, the build of the dev container image and `go test -count=1 -tags vaultwarden -v ./internal/e2e/`, which includes the log check of `TestMain`.

This is the first run of the two-step login scenario and of both login failure scenarios on Linux amd64. The maintainer reported that the tests passed. The per-test output, the class and the `Logout:` line of the failure scenarios on amd64, and the results of `CI` and `Checks` were not recorded here. Evidence level: automated end-to-end, Vaultwarden only, on Linux amd64.

## CI Run of 21 November 2026, organization-export

The workflows ran on [pull request 7](https://github.com/sercxanto/bw-takeout/pull/7) of the branch `organization-export` at commit `e9e6510`, the commit of the change. [Checks](https://github.com/sercxanto/bw-takeout/actions/runs/44953133623) passed in 35 seconds: format, vet with the tag `vaultwarden`, module tidiness and the key-material search. In [CI](https://github.com/sercxanto/bw-takeout/actions/runs/44953133628) the test matrix passed on `ubuntu-24.04`, `macos-26` and `windows-2025`, each with vet and the tests with the skip report, and on `ubuntu-24.04` also with the race detector.

The maintainer started `vaultwarden.yml` by hand on the branch at the same commit ([run](https://github.com/sercxanto/bw-takeout/actions/runs/44953246870)). It passed on `ubuntu-24.04` (Linux amd64). The job started at 21:46:15 UTC and ended at 21:54:23 UTC, so it took 8 minutes 8 seconds, below the limit of 30 minutes: 5 seconds for the checkout, 30 seconds for the build of the dev container image and 7 minutes 27 seconds for `go test -count=1 -tags vaultwarden -v ./internal/e2e/`, which includes the log check of `TestMain`. This is the first run of the organization scenario on Linux amd64: an admin backup that is verified and a user backup that is refused before any export.

The per-test output was not recorded here. Evidence level: mock on three platforms for the regular suite, automated end-to-end against Vaultwarden 1.37.4 on Linux amd64 for `internal/e2e`.

## CI Run of 24 November 2026, bw-version-2026-11

The workflows ran on [pull request 8](https://github.com/sercxanto/bw-takeout/pull/8) of the branch `bw-version-2026-11` at commit `eedd8b6`, the commit of the change. [Checks](https://github.com/sercxanto/bw-takeout/actions/runs/45490804765) passed in 30 seconds: format, vet with the tag `vaultwarden`, module tidiness and the key-material search. In [CI](https://github.com/sercxanto/bw-takeout/actions/runs/45490804929) the test matrix passed on `ubuntu-24.04`, `macos-26` and `windows-2025`.

`vaultwarden.yml` was started by hand on the branch at the same commit ([run](https://github.com/sercxanto/bw-takeout/actions/runs/45490800218)). It passed on `ubuntu-24.04` (Linux amd64) with the dev container image built from the new pin: `bw` 2026.11.1 with the SHA-256 of `bw.js` `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3`, the same as on Linux arm64, and the Vaultwarden 1.37.4 binary for linux/amd64 with SHA-256 `392bc9afa7de1821e372a6d93369c87c1070644c68e26057017a2bf1b9cac3be`. The job took 2 minutes 9 seconds: 4 seconds for the checkout, 27 seconds for the build of the image and 1 minute 33 seconds for `go test -count=1 -tags vaultwarden -v ./internal/e2e/`, of which the package took 80.8 seconds. All 38 tests passed. The findings equal those on Linux arm64: the intact and the organization backup verified, and the tampered passkey failed with `passkey_count_mismatch` and `document_decryption_errors` with `count=3` for the plaintext export, the item list and the archived item list. The log check found none of the 60 recorded values. The earlier run of the organization-export change took 7 minutes 27 seconds for the same step with `bw` 2026.10.1.

Evidence level: mock on three platforms for the regular suite, automated end-to-end against Vaultwarden 1.37.4 on Linux amd64 for `internal/e2e`.

## CI Run of 6 December 2026, reuse-cli-profile

The workflows ran on [pull request 17](https://github.com/sercxanto/bw-takeout/pull/17) of the branch `reuse-cli-profile` at commit `3e6a645`, the commit of the code of the change with the fixes of both review rounds. [Checks](https://github.com/sercxanto/bw-takeout/actions/runs/47688397553) passed. In [CI](https://github.com/sercxanto/bw-takeout/actions/runs/47688397509) the test matrix passed on `ubuntu-24.04`, `macos-26` and `windows-2025`. This is the first run of the profile lock on macOS (`flock`) and Windows (`LockFileEx`): the lock tests with a second lock in the same process and in a child process, a lock held by a killed child and the locks of two servers passed on all three systems, as did `profile.TestDefaultLocationOnMacOS` and `profile.TestDefaultLocationOnWindows`. On macOS the checks of a reused profile, `profile.TestReusedProfileIsReadableByTheOwnerOnly` and `profile.TestReusedProfileWithAForeignEntry`, passed; on Windows they are skipped as expected. The [run of `vaultwarden.yml`](#vaultwarden-ci-run-of-6-december-2026-reuse-cli-profile) on the same commit is recorded above.

Evidence level: mock on three platforms for the regular suite, automated end-to-end against Vaultwarden 1.37.4 on Linux amd64 for `internal/e2e`.

## CI Run of 19 November 2026, memory-hardening

The workflows ran on [pull request 4](https://github.com/sercxanto/bw-takeout/pull/4) of the branch `memory-hardening`. At the commit `d606198` [Checks](https://github.com/sercxanto/bw-takeout/actions/runs/44612109126) passed, and in [CI](https://github.com/sercxanto/bw-takeout/actions/runs/44612109122) the test matrix passed on `ubuntu-24.04`, `macos-26` and `windows-2025`. The skip report passed on each runner. The maintainer checked the test output of the macOS and the Windows job:

- On `macos-26`, `crashdump.TestRealLimit`, `TestBWInheritsTheLimit` and `TestLimitSetBeforeTheFirstBWProcess` passed, so the real core limit was set, read back and inherited by the fake `bw` on macOS. `TestRunProcessNotDumpable` and `TestRunOnWindows` were skipped, as expected.
- On `windows-2025`, `crashdump.TestLimitOnWindows` and `TestRunOnWindows` passed, so the stub changes nothing and the run goes on to its profile. `TestBWInheritsTheLimit` and `TestLimitSetBeforeTheFirstBWProcess` were skipped, as expected.

Evidence level: mock, on three platforms, with the real system calls on Linux and macOS. No pipe handler of `core_pattern` was involved, and no test crashed a process.

## Race Tests on Linux Only, 17 November 2026

From 17 November 2026 the step with the race detector in `ci.yml` runs on `ubuntu-24.04` only; vet and the tests with the skip report still run on all three runners. A passing `test` job on macOS or Windows therefore no longer includes race tests. `TestWorkflowStructure` checks the condition.

Reason: the platform-specific code holds no concurrency of its own. It is the process group and the interrupt signals in `internal/bwcli`, the directory flush and the rename retry in `internal/publish`, and the name comparison of environment variables in the fake `bw`. All of it runs sequentially. The goroutines and the shared state are in code that is the same on every platform, and the race detector judges happens-before relations, not the memory model of the hardware. Running it on macOS and Windows as well would repeat the Linux check at a higher cost. The remaining gap: a race that only a platform-specific timing makes visible is no longer looked for there. Before a review, `go test -race ./...` in the dev container stays the rule, see [getting started](getting-started.md).

## age 1.3.2, 17 November 2026

The library `filippo.io/age` and the age CLI in the Dockerfile and in `ci.yml` moved from v1.2.1 to v1.3.2. From now on the library is updated through Dependabot and the CLI by hand, so their versions may differ ([integrations](integrations.md)). The update was made to leave behind the old `golang.org/x/crypto` v0.24.0 and other old modules that age 1.2.1 required and that Dependabot reported. `golang.org/x/crypto` is now v0.55.0, and `filippo.io/hpke` v0.4.0 is new in the build. The project still parsed only X25519 recipients and identities then ([ADR 0003](../decisions/0003-age.md)), until the change hybrid-age-recipients of 19 December 2026.

In the dev container on Debian 12, Linux 6.8 aarch64, with Go 1.27.3, before the image was rebuilt, so with the age CLI v1.2.1: `gofmt -l .` printed nothing, `go vet ./...` passed, `go test -count=1 -json ./... | go run ./internal/tools/skipreport` passed in all packages with only expected skips, and `go test -race ./...` passed. `TestRecoveryWithStandardTools` ran, so the age CLI v1.2.1 opened archives written by the library v1.3.2. `GOOS=darwin` and `GOOS=windows` `go vet ./...` passed. Evidence level: mock. The CLI v1.3.2 against the library v1.3.2 is shown by the next CI run and by the dev container after a rebuild.

## Offline Exercise of 15 November 2026

The maintainer opened a synthetic generation on macOS 26.7.3 on Apple Silicon, following a checklist that repeats the steps of the [recovery page](../user/recovery.md). The generation was left by `TestLeaveGenerationForOfflineExercise` in the dev container, encrypted to a key pair made only for this exercise. `bw-takeout` was built for darwin/arm64 from commit `8b353f4`, and age v1.2.1 for darwin/arm64 from the pinned module. Both were copied with the generation into a folder outside the project. The identity was kept in a separate folder outside the project and outside that folder.

Results, as reported by the maintainer:

- macOS ran both programs without blocking them. `age --version` printed v1.2.1, and `bw-takeout` without arguments ended with status 2.
- `bw-takeout verify` printed the expected generation, source, counts and the verdict verified, and ended with status 0.
- `age -d … | tar -tvf -` listed seven entries, starting with `RECOVERY.txt` and ending with `manifest.json`.
- Unpacking with age and tar produced the documented layout. `RECOVERY.txt` was understandable without further help.
- `sha256sum` exists on this macOS version. The hash of `documents/export.json` matched the manifest.
- Both attachments matched a reference list computed from the fixed attachment contents in the fixture source, not from the archive.
- Nothing was installed or looked up beyond what the exercise folder held.

Evidence level: mock, synthetic data only. Limits of this exercise:

- The Mac is the host of the dev container that wrote the generation. It is a second operating system, not an independent machine.
- The identity was in a separate folder on the same disk, not on removable media.
- The network stayed on, by maintainer decision. The maintainer reports that nothing was fetched.
- The recovery page has shell commands for Unix-like systems only. Recovery on Windows was not exercised.

## Bootstrap Check of 13 November 2026

Docker build and start as user vscode on Linux/arm64 succeeded. Go 1.27.3, bw 2026.10.1, age 1.2.1 and OpenSpec 2.0.0 were run in the image. A synthetic age round trip succeeded without network access. SHA-256 of bw's installed npm entry point (build/bw.js): `8a443d1190643330826e8cc0b27381fba5af5a06c6c3d7c7254033913a51ee9b`. Package integrity is recorded separately in the npm lockfile.

OpenSpec init generated six shared skills. The Claude reference for Explore is readable in the container. openspec list reported no active changes. For a temporary change, the proposal instructions contained the project-specific documentation rule. The VS Code UI, the personal Claude feature, Linux/amd64 and authenticated vaults were not tested.

## CI Runs of the mise Setup, 6 December 2026

The change moves tool versions and tasks to `mise.toml` and `mise.lock`, see [ADR 0009](../decisions/0009-mise.md). It changes no product code and no test content except the workflow test.

On the branch `mise-setup` at commit `103fc2b`: `CI` passed on `ubuntu-24.04`, `macos-26` and `windows-2025` ([run](https://github.com/sercxanto/bw-takeout/actions/runs/47634142725)), `Checks` passed ([run](https://github.com/sercxanto/bw-takeout/actions/runs/47634142604)), and `Vaultwarden`, started by hand, passed on `ubuntu-24.04` in 2 minutes 44 seconds ([run](https://github.com/sercxanto/bw-takeout/actions/runs/47634259939)). The same three workflows passed on the first push at commit `b9d5d28`, before the fixes of the branch review ([CI](https://github.com/sercxanto/bw-takeout/actions/runs/47633185242), [Checks](https://github.com/sercxanto/bw-takeout/actions/runs/47633185277), [Vaultwarden](https://github.com/sercxanto/bw-takeout/actions/runs/47633348773)).

In the dev container on Debian 12, Linux 6.8 aarch64, `mise run check` passed. `.devcontainer/setup.sh` was run there with a temporary data directory: with an empty directory and no network it failed with its message, with network it passed, and with no network again it passed and downloaded nothing. The machine had no Docker, so the image was built by the new workflow `devcontainer.yml` instead: on commit `46116da` it built the image and ran `setup.sh` in it as the runner's user on `ubuntu-24.04` ([run](https://github.com/sercxanto/bw-takeout/actions/runs/47636429430)), which installed Go 1.27.3, Node 24.23.0, age 1.3.2, `bw` 2026.11.1 and OpenSpec 2.0.0 and ran each of them from another directory with a minimal environment. The maintainer rebuilt the dev container locally and ran the tests there with the same result; the versions were not recorded. A start of the container through VS Code, with the volume and `postCreateCommand`, is not separately recorded. The setup on macOS and Windows was not tried by hand; only these CI runs cover those systems. Evidence level: mock for the regular suite, automated end-to-end against Vaultwarden for `Vaultwarden`.
