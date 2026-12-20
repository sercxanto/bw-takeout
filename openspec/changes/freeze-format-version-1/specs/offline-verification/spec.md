## ADDED Requirements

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
