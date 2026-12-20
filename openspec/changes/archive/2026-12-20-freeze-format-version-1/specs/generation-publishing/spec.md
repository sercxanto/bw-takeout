## ADDED Requirements

### Requirement: Names and markers of format version 1 are fixed
From `v0.1.0` on, the directory of a generation of format version 1 SHALL be named `bw-takeout-<YYYYMMDD>T<HHMMSS>Z-<8 lowercase hex digits>`, with the creation time in UTC, optionally followed by `.partial` or `.unverified`, and SHALL hold its archive in the file `vault.tar.age`. No other marker and no other file name SHALL be used for version 1. A change of one of them SHALL be a new format version.

#### Scenario: Name of a verified generation
- **WHEN** a verified generation is published at 14 November 2026, 17:00:00 UTC with the random part `1a2b3c4d`
- **THEN** the target holds a directory `bw-takeout-20261114T170000Z-1a2b3c4d` with the single file `vault.tar.age`

#### Scenario: Name of an unverified generation
- **WHEN** an unverified generation is published with the same time and random part
- **THEN** the directory is named `bw-takeout-20261114T170000Z-1a2b3c4d.unverified`

#### Scenario: Name while writing
- **WHEN** a generation is being written with the same time and random part
- **THEN** its directory is named `bw-takeout-20261114T170000Z-1a2b3c4d.partial` until it is finished
