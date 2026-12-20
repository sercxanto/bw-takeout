## ADDED Requirements

### Requirement: Format version 1 is fixed from the first release version
From the first version without a pre-release part, `v0.1.0`, every generation that a program writes with format version 1 SHALL have the layout this capability states. A different layout SHALL carry a new format version and SHALL NOT reuse version 1. Generations of a pre-release are test backups, but `v0.1.0-rc.1` wrote the layout of version 1 as stated here.

#### Scenario: Generation written by the current version
- **WHEN** a generation is written and its entry names, their order, their attributes and the keys of its manifest are compared with the reference description of format version 1
- **THEN** they are equal

#### Scenario: Layout that differs from version 1
- **WHEN** an archive whose manifest states format version 1 has another entry name, entry order, entry attribute or manifest key than the reference description
- **THEN** the comparison with the reference description fails and names the difference

### Requirement: The container and the entry names of version 1
A generation of format version 1 SHALL be one tar stream encrypted with age in the file `vault.tar.age`. Its entries SHALL be, in this order: `RECOVERY.txt`, the four documents `documents/export.json`, `documents/export.encrypted.json`, `documents/items.json` and `documents/items.archived.json`, the two documents of each chosen organization under `documents/organizations/<org-id>/`, the attachments as `attachments/<item-id>/<attachment-id>`, and `manifest.json` last.

#### Scenario: Entry names and order
- **WHEN** an archive is written from a capture with one chosen organization and two attachments
- **THEN** the entry names are exactly `RECOVERY.txt`, the four documents, `export.json` and `export.encrypted.json` of the organization, the two attachments and `manifest.json`, in this order
- **AND** no entry name contains an item name, an organization name or an attachment file name

#### Scenario: Archive without an organization
- **WHEN** an archive is written from a capture without a chosen organization
- **THEN** it holds no entry under `documents/organizations/`

### Requirement: The entry attributes of version 1
Every entry of a generation of format version 1 SHALL be a regular file with mode 0600, owner and group 0, empty owner and group names and the creation time of the generation.

#### Scenario: Entry attributes
- **WHEN** an archive is written and its entries are listed with the tar command
- **THEN** every entry is a regular file with mode 0600, owner and group 0 and empty owner and group names
- **AND** every entry carries the creation time of the generation

### Requirement: The manifest of version 1
The manifest of a generation of format version 1 SHALL be a JSON object with the keys `format`, `format_version`, `created`, `source`, `tool`, `bw`, `counts`, `organizations`, `verification` and `entries`, in this order. `format` SHALL be `bw-takeout-generation` and `format_version` SHALL be 1. The meaning of a key SHALL NOT change.

#### Scenario: Keys of the manifest
- **WHEN** an archive is written and its manifest is read
- **THEN** the top-level keys are exactly the ten keys of this requirement, in this order
- **AND** `format` is `bw-takeout-generation` and `format_version` is 1

#### Scenario: Format name
- **WHEN** a manifest names another format than `bw-takeout-generation`
- **THEN** reading it fails and says that the format is not this one

### Requirement: Compatible additions need no new version
A later version of the program MAY add optional keys to the manifest and MAY reword `RECOVERY.txt` without a new format version. A reader of format version 1 SHALL ignore a manifest key it does not know. A change that removes, renames or reinterprets a key, adds or removes an entry, changes a required key into an optional one or the reverse, or changes any part fixed by this capability and by `generation-publishing` SHALL be a new format version.

#### Scenario: Additional manifest key
- **WHEN** a manifest of version 1 holds one more key that this version does not know
- **THEN** the archive is read and the key is ignored

#### Scenario: Reworded recovery instructions
- **WHEN** the text of `RECOVERY.txt` of an otherwise consistent archive differs from the text this version writes
- **THEN** the archive is read and verified, because the manifest holds the size and hash of the text that is in the archive

### Requirement: The embedded verification result keeps the keys readers use
The `verification` value of the manifest of format version 1 SHALL be a JSON object with the keys `verdict`, a string, and `findings` and `warnings`, arrays. The program SHALL NOT remove them, rename them or change their meaning. The value `verified` or `unverified` of `verdict` SHALL keep its meaning (ADR 0004). Other keys MAY be added.

#### Scenario: Keys of the embedded result
- **WHEN** an archive is written and the `verification` value of its manifest is read
- **THEN** it is an object with the string `verdict` and the arrays `findings` and `warnings`

#### Scenario: Additional key in the embedded result
- **WHEN** the verification result in a manifest of version 1 holds one more key
- **THEN** the offline check reads the archive and reports the stored verdict
