# capture-collection Specification

## Purpose

Collects one capture of a personal vault from a logged-in official CLI: a fresh local snapshot, the four captured documents and the attachments of personal items, handed on one at a time, with download results and decryption error counts the verification can judge.

## Requirements

### Requirement: Collection starts with a forced sync
The collection SHALL start with a forced sync before any document is requested. A failure of the sync SHALL end the collection without a capture.

#### Scenario: Sync fails
- **WHEN** the forced sync exits with a non-zero exit code
- **THEN** the collection ends with a failure that names the sync
- **AND** no document is requested

### Requirement: Snapshot must be fresh
After the sync, the collection SHALL query the status and SHALL accept it only when the state is unlocked and the last sync time is at or after the moment the sync was started, compared at millisecond precision. Any other status SHALL end the collection without a capture.

#### Scenario: Fresh snapshot
- **WHEN** the status after the sync reports unlocked and a last sync time 40 milliseconds after the sync was started
- **THEN** the collection goes on to the documents

#### Scenario: Stale snapshot
- **WHEN** the sync exits with code 0 and the status reports a last sync time before the sync was started
- **THEN** the collection ends with a failure that states the snapshot is not fresh
- **AND** no document is requested

#### Scenario: No last sync time
- **WHEN** the status reports no last sync time
- **THEN** the collection ends without a capture

#### Scenario: Vault not unlocked
- **WHEN** the status after the sync reports the state locked
- **THEN** the collection ends without a capture

### Requirement: Source comes from the status
The collection SHALL report the server URL, the account e-mail address and the account ID from the accepted status as the source of the capture. A value the status does not hold SHALL be reported as empty.

#### Scenario: Source of a capture
- **WHEN** the accepted status names a server URL, an e-mail address and a user ID
- **THEN** the collection reports these three values as the source

### Requirement: Four documents are collected
The collection SHALL request the plaintext export, the account-bound encrypted export, the default item list and the archived item list, each once, and SHALL pass each on byte for byte. A failure of any of these commands SHALL end the collection without a capture.

#### Scenario: All documents collected
- **WHEN** all four commands succeed
- **THEN** the capture holds the four outputs unchanged

#### Scenario: Export fails
- **WHEN** the encrypted export exits with a non-zero exit code
- **THEN** the collection ends with a failure that names the encrypted export
- **AND** no attachment is requested

### Requirement: Attachments are handed on one at a time
The collection SHALL hand each successfully downloaded attachment, with its IDs and its file name from the item list, to the receiver before it requests the next one, and SHALL NOT keep the content after the receiver returns. The collection SHALL NOT write attachment content to a file. A failure of the receiver SHALL end the collection with a failure that keeps the receiver's failure as its cause and does not repeat its text.

#### Scenario: Two attachments
- **WHEN** two attachments are downloaded
- **THEN** the receiver gets the first before the second is requested

#### Scenario: Receiver fails
- **WHEN** the receiver refuses an attachment
- **THEN** the collection ends with that failure
- **AND** no further attachment is requested

### Requirement: Download results record hash and size
For each requested attachment, the collection SHALL record exactly one download result. A successful result SHALL carry the SHA-256 and the size of the content. A failed result SHALL carry a download error class and no CLI text.

#### Scenario: Successful download
- **WHEN** an attachment is downloaded with 12 bytes of content
- **THEN** its result carries the SHA-256 of these bytes and the size 12

#### Scenario: Error text with a sentinel
- **WHEN** a download fails and the CLI writes a sentinel value to standard error
- **THEN** the download result and the collection failure do not contain the sentinel

### Requirement: Transient download failures are retried
A download that fails with a timeout or a non-zero exit code without a more specific class SHALL be retried up to a fixed number of attempts. A download that succeeds on a later attempt SHALL count as successful. When the last attempt fails, the result SHALL be a failed download. A download whose output passes the output limit SHALL NOT be retried and SHALL be recorded as a failed download.

#### Scenario: Second attempt succeeds
- **WHEN** the first attempt of a download times out and the second succeeds
- **THEN** the download result is successful

#### Scenario: Every attempt fails
- **WHEN** every attempt of a download exits with a non-zero exit code
- **THEN** the download result is failed
- **AND** the collection goes on with the next attachment

#### Scenario: Output limit exceeded
- **WHEN** a download fails because its output passes the output limit
- **THEN** the download is requested once
- **AND** its result is a failed download
- **AND** the collection goes on with the next attachment

### Requirement: Premium failure is a failed download
A download that fails because the CLI requires premium SHALL NOT be retried and SHALL be recorded as a failed download. It SHALL NOT lead to a result more favorable than any other failed download.

#### Scenario: Premium required
- **WHEN** a download fails with the premium sentence of the CLI
- **THEN** the download is requested once
- **AND** its result is a failed download
- **AND** the collection goes on with the next attachment

### Requirement: Run-level failures end the collection
A download that fails because the client is not logged in, the vault is locked, the run was cancelled, the CLI could not be started, the CLI did not use the run's data directory, or a file appeared in the working directory SHALL end the collection without a capture. Such a download SHALL NOT be retried.

#### Scenario: Session lost during the downloads
- **WHEN** the second of three downloads fails and the status reports the vault as locked
- **THEN** the collection ends with a failure that names the attachment download
- **AND** the third attachment is not requested

#### Scenario: Cancelled run
- **WHEN** the run is cancelled during a download
- **THEN** the collection ends without a capture
- **AND** the collection starts no further process

### Requirement: Decryption error counts are passed on
The collection SHALL pass on the number of decryption error lines of each of the four documents, of each organization document and of each successful download together with the capture. A count SHALL NOT turn a successful command into a failed one.

#### Scenario: Plaintext export with decryption errors
- **WHEN** the plaintext export exits with code 0 and writes three decryption error lines
- **THEN** the capture carries the count three for the plaintext export

#### Scenario: Organization export with decryption errors
- **WHEN** the plaintext export of a chosen organization exits with code 0 and writes two decryption error lines
- **THEN** the capture carries the count two for the plaintext export of that organization

#### Scenario: Download with decryption errors
- **WHEN** an attachment download succeeds and writes three decryption error lines
- **THEN** its download result is successful and carries the count three

### Requirement: Chosen organizations are checked before the documents
When organizations are chosen, the collection SHALL read the organization list after the status was accepted and before the first document. Each chosen organization SHALL be in the list with a confirmed membership and the role owner or admin. Otherwise, or when the list cannot be read, the collection SHALL end without a capture. Without chosen organizations the list SHALL NOT be read.

#### Scenario: Admin of the chosen organization
- **WHEN** one organization is chosen and the list shows it with a confirmed membership and the role admin
- **THEN** the collection goes on to the documents

#### Scenario: Member without the role
- **WHEN** one organization is chosen and the list shows it with a confirmed membership and the role user
- **THEN** the collection ends with a failure that names the organization ID and the missing role
- **AND** no document is requested

#### Scenario: Chosen organization not in the list
- **WHEN** one of two chosen organizations is not in the list
- **THEN** the collection ends with a failure that names the ID of that organization and states that the account is not a member
- **AND** no document is requested

#### Scenario: Membership not confirmed
- **WHEN** the list shows the chosen organization with the role owner and a membership that is not confirmed
- **THEN** the collection ends with a failure that names the organization ID and the unconfirmed membership

#### Scenario: Custom role
- **WHEN** the list shows the chosen organization with a custom role
- **THEN** the collection ends with a failure that names the organization ID and the missing role

#### Scenario: No organization chosen
- **WHEN** no organization is chosen
- **THEN** the organization list is not read

#### Scenario: Organization list fails
- **WHEN** the organization list exits with a non-zero exit code
- **THEN** the collection ends with a failure that names the organization list
- **AND** no document is requested

### Requirement: Organization source comes from the organization list
For each chosen organization, the collection SHALL report its ID and the name that the accepted organization list gives as part of the source of the capture, in the order the organizations were chosen. A name the list does not hold SHALL be reported as empty.

#### Scenario: Source with two organizations
- **WHEN** two organizations are chosen and the list gives a name for each
- **THEN** the source names both IDs with their names in the order they were chosen

### Requirement: Two documents per chosen organization are collected
After the four documents, the collection SHALL request for each chosen organization, in the order they were chosen, its plaintext organization export and then its encrypted organization export, each once, and SHALL pass each on byte for byte. A failure of either command SHALL end the collection without a capture with a failure that names the organization ID.

#### Scenario: Two organizations
- **WHEN** two organizations are chosen and every command succeeds
- **THEN** the capture holds the four documents and two documents per organization, unchanged
- **AND** the documents of the first organization were requested before those of the second

#### Scenario: Organization export fails
- **WHEN** the encrypted export of the second chosen organization exits with a non-zero exit code
- **THEN** the collection ends with a failure that names the encrypted organization export and the ID of that organization
- **AND** no attachment is requested

#### Scenario: Session lost on an organization export
- **WHEN** the plaintext export of a chosen organization exits with a non-zero exit code and the status then reports that the client is not logged in
- **THEN** the collection ends with a failure that names the plaintext organization export, the organization ID and the class not logged in
- **AND** no further command on the vault is started

### Requirement: Attachments in scope are downloaded once
The collection SHALL request one download for each attachment that the default or the archived item list shows on a personal item or on an item of a chosen organization, by item ID and attachment ID. An ID pair that both lists show SHALL be requested once. Attachments of items of other organizations SHALL NOT be requested. When an item list is rejected as a document, no attachment SHALL be requested.

#### Scenario: Attachment shown by both lists
- **WHEN** the default and the archived item list both show one personal item with one attachment
- **THEN** that attachment is requested exactly once

#### Scenario: Attachment of a chosen organization
- **WHEN** the item list shows an attachment on an item of a chosen organization
- **THEN** that attachment is requested once

#### Scenario: Attachment of an organization that is not chosen
- **WHEN** the item list shows an attachment on an item of an organization that is not chosen
- **THEN** that attachment is not requested
- **AND** no download result exists for it

#### Scenario: Unparsable item list
- **WHEN** the archived item list is not valid JSON
- **THEN** no attachment is requested
- **AND** the capture is still passed to the verification

### Requirement: The account is confirmed after the status
When the run has an email address, the collection SHALL accept the status only when it reports that address, compared without regard to case. A status that reports another address or none SHALL end the collection without a capture, before the organization list is read and before any document is requested. Without an address the collection SHALL NOT compare.

#### Scenario: Same address in another case
- **WHEN** the expected address is `Alice@Example.org` and the accepted status reports `alice@example.org`
- **THEN** the collection goes on with the organization list or the first document

#### Scenario: Another account
- **WHEN** the expected address is `alice@example.org` and the status reports `bob@example.org`
- **THEN** the collection ends without a capture
- **AND** neither the organization list nor any document was requested

#### Scenario: Status without an address
- **WHEN** the expected address is `alice@example.org` and the status reports no address
- **THEN** the collection ends without a capture

#### Scenario: No expected address
- **WHEN** the run has no email address and the status reports `bob@example.org`
- **THEN** the collection goes on as before
