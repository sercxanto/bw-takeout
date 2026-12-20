# offline-verification Specification

## Purpose

Lets a user confirm that a published generation can be opened with a separately stored key and is internally consistent, on a system without network access and without the Bitwarden CLI, and shows which verdict the generation carries.

## Requirements

### Requirement: Verification works offline and without bw
The verify command SHALL need only a generation and an age identity file. It SHALL NOT use the network and SHALL NOT start `bw` or any other program.

#### Scenario: System without bw
- **WHEN** the verify command runs with an empty program search path on an intact generation
- **THEN** it succeeds

### Requirement: Entries are checked against the manifest
The verify command SHALL compare the size and SHA-256 of every archive entry with the manifest. An entry that differs, an entry the manifest does not list and a listed entry that is missing SHALL each make the verification fail and SHALL be named by its entry name. The item and attachment counts of the manifest SHALL match the plaintext export and the listed attachments.

#### Scenario: Intact generation
- **WHEN** an intact generation is verified with a matching identity
- **THEN** the verification succeeds

#### Scenario: Entry differs from the manifest
- **WHEN** an archive holds an attachment whose content does not match the manifest
- **THEN** the verification fails and names the entry

#### Scenario: Entry not listed
- **WHEN** an archive holds an entry that the manifest does not list
- **THEN** the verification fails and names the entry

#### Scenario: Listed entry missing
- **WHEN** the manifest lists an entry that the archive does not hold
- **THEN** the verification fails and names the entry

#### Scenario: Item count differs from the export
- **WHEN** the manifest counts a different number of items than the plaintext export holds
- **THEN** the verification fails

### Requirement: Damaged archives fail as a whole
A truncated or altered archive file SHALL make the verification fail. The command SHALL NOT report a partial success.

#### Scenario: Truncated archive file
- **WHEN** the archive file was cut off before its end
- **THEN** the verification fails

#### Scenario: Altered byte
- **WHEN** one byte of the archive file was changed
- **THEN** the verification fails

### Requirement: Wrong identity is reported clearly
When no supplied identity matches a recipient of the archive, the verification SHALL fail and say that the identity does not match.

#### Scenario: Identity of another key pair
- **WHEN** a generation is verified with an identity it was not encrypted to
- **THEN** the verification fails with the reason that no identity matches

### Requirement: Incomplete generations are refused
The verify command SHALL refuse a generation that carries the partial marker or holds no archive file, and SHALL report it as incomplete.

#### Scenario: Partial generation
- **WHEN** the verify command is pointed at a directory with the `.partial` marker
- **THEN** it fails and reports the generation as incomplete

#### Scenario: Partial generation reached through another path
- **WHEN** the verify command is given `.` from inside a partial generation, or a symbolic link to one
- **THEN** it fails and reports the generation as incomplete

### Requirement: Unsafe or unknown archive structure is rejected
The verify command SHALL accept only regular file entries with the names the format defines. Any other entry type, an unexpected name, a duplicate entry, recovery instructions that are not the first entry, a manifest that is not the last entry, a missing required entry and an unknown format version SHALL each make the verification fail. Required are the recovery instructions, both exports and both item lists.

#### Scenario: Symbolic link entry
- **WHEN** an archive contains a symbolic link entry
- **THEN** the verification fails

#### Scenario: Recovery instructions not first
- **WHEN** the recovery instructions are not the first entry of the archive
- **THEN** the verification fails and names the entry

#### Scenario: Newer format version
- **WHEN** the manifest states a format version the command does not know
- **THEN** the verification fails and states that the version is not supported

#### Scenario: Archive without the archived item list
- **WHEN** an otherwise consistent archive holds no archived item list and its manifest lists none
- **THEN** the verification fails and names the missing entry

### Requirement: The stored verdict is reported
The verify command SHALL print the creation time, the source server and account, the number of items and attachments, the ID and the number of items of each listed organization, and the stored verdict with the number of findings and warnings. Its exit status SHALL distinguish an intact generation with a verified capture, an intact generation with an unverified capture, and a failed verification.

#### Scenario: Verified capture
- **WHEN** an intact generation with the stored verdict verified is checked
- **THEN** the output shows the verdict verified and the exit status is 0

#### Scenario: Unverified capture
- **WHEN** an intact generation with the stored verdict unverified is checked
- **THEN** the output shows the verdict unverified and the number of findings
- **AND** the exit status is 3

#### Scenario: Failed verification
- **WHEN** the verification fails for any reason
- **THEN** the exit status is 1

#### Scenario: Generation with an organization
- **WHEN** an intact generation with one organization of three items is checked
- **THEN** the output shows the organization ID and the count three
- **AND** the output does not show the organization name

### Requirement: No plaintext files and no vault content in output
The verify command SHALL NOT write any file. Its output SHALL NOT contain item names, user names or passwords of items, key material, notes, field values or attachment file names. The source server and account of the generation are not vault content.

#### Scenario: Generation with sentinel values
- **WHEN** a generation whose sensitive fields carry sentinel values is verified, once intact and once with a damaged entry
- **THEN** neither output contains a sentinel value
- **AND** the temporary directory of the process and the target are unchanged

### Requirement: Organization entries follow the manifest
For each organization the manifest lists, the archive SHALL hold its plaintext and its encrypted organization export, and the item count the manifest states for it SHALL match its plaintext organization export. A missing organization document, a document of an organization the manifest does not list and a count that differs SHALL each make the verification fail and SHALL be named by the entry name or the organization ID.

#### Scenario: Intact generation with an organization
- **WHEN** an intact generation with one organization is verified with a matching identity
- **THEN** the verification succeeds

#### Scenario: Organization document missing
- **WHEN** the manifest lists an organization and the archive holds no encrypted export for it
- **THEN** the verification fails and names the missing entry

#### Scenario: Document of an organization that is not listed
- **WHEN** the archive holds an organization document whose organization the manifest does not list
- **THEN** the verification fails and names the entry

#### Scenario: Organization item count differs
- **WHEN** the manifest states two items for an organization whose plaintext organization export holds three
- **THEN** the verification fails and names the organization ID

### Requirement: The manifest lists the organizations
The verify command SHALL require the manifest to hold an organization list, which is empty when no organization was chosen. A manifest without it, such as one written before organizations were supported, SHALL make the verification fail.

#### Scenario: Generation without an organization
- **WHEN** an intact generation whose manifest holds an empty organization list is verified with a matching identity
- **THEN** the verification succeeds
- **AND** the output shows no organization

#### Scenario: Manifest without an organization list
- **WHEN** a generation whose manifest holds no organization list is verified
- **THEN** the verification fails and states that the manifest is invalid

### Requirement: Hybrid identities open an archive
The verify command SHALL accept an identity file whose lines are native X25519 identities or hybrid post-quantum identities, in any mix, and SHALL open an archive with the one identity that matches a recipient of the archive. A line that is neither an identity nor skipped SHALL be refused with its line number and never its content.

#### Scenario: Archive written to a hybrid recipient
- **WHEN** a generation encrypted to a hybrid post-quantum recipient is verified with an identity file that holds its hybrid identity
- **THEN** the verification succeeds

#### Scenario: Mixed identity file
- **WHEN** a generation encrypted to a hybrid post-quantum recipient is verified with an identity file that holds a native X25519 identity on line 1 and the matching hybrid identity on line 2
- **THEN** the verification succeeds

#### Scenario: Line that is no identity
- **WHEN** the second line of the identity file is neither an identity, an empty line nor a comment
- **THEN** the verification fails, names line 2 and does not print the line

### Requirement: Every later version opens format version 1
From `v0.1.0` on, every version of the program SHALL open, verify and report a generation of format version 1, whichever version wrote it. A version that writes a newer format version SHALL still read version 1. A generation of `v0.1.0-rc.1` has the layout of version 1 and SHALL be read the same way, with the note that it comes from a pre-release.

#### Scenario: Reference generation of format version 1
- **WHEN** the committed reference generation of format version 1, encrypted at test time to a new key, is verified with the matching identity
- **THEN** the verification succeeds and the output shows the creation time, the source, the counts and the verdict stored in the reference
- **AND** the exit status is the one of the stored verdict

#### Scenario: Reference generation read by the library
- **WHEN** the reference generation is read with the archive reader and its documents are compared with the bytes the reference states
- **THEN** every document and attachment is byte-identical to the stated bytes

#### Scenario: Reference generation recovered with standard tools
- **WHEN** the reference generation is decrypted with the age command and unpacked with the tar command
- **THEN** every unpacked file is byte-identical to the stated bytes

#### Scenario: Generation of a release candidate
- **WHEN** a generation whose manifest names `v0.1.0-rc.1` and holds the layout of format version 1 is verified
- **THEN** the verification succeeds
- **AND** the output holds the note that the generation comes from a pre-release
