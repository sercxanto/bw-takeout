# tool-version Specification

## Purpose

Defines how the program names its own version: the version command, the version string in the manifest, in the report of a run and in the output of the offline check, and the note for a version that is not a release, so that a user can tell which build wrote a backup and whether its format is final.

## Requirements

### Requirement: The version command
The command `bw-takeout --version` SHALL print one line with the program name, the version, the commit it was built from or `unknown` when the build recorded none, the Go version and the operating system and architecture, and exit with status 0. It SHALL start no other program, read no file, open no network connection and need no terminal.

#### Scenario: Build from a tagged commit
- **WHEN** the program was built from a clean checkout that carries the tag `v0.1.0-rc.1` and `--version` runs
- **THEN** the line starts with `bw-takeout v0.1.0-rc.1`
- **AND** it names the commit, the Go version and the platform
- **AND** the exit status is 0

#### Scenario: Build without a commit
- **WHEN** the program was installed from the module cache with a tagged version and `--version` runs
- **THEN** the line names the version and shows `unknown` as the commit

#### Scenario: Development build
- **WHEN** the program carries no module version and `--version` runs
- **THEN** the line shows the version `(devel)`
- **AND** the exit status is 0

#### Scenario: Nothing else runs
- **WHEN** `--version` runs with an empty program search path and a working directory without files
- **THEN** it prints the line and exits with status 0

#### Scenario: Further arguments
- **WHEN** `--version` is followed by another argument
- **THEN** the command exits with the usage status and prints the usage text

### Requirement: One version string everywhere
The version the program prints, the tool version in the manifest of a generation and the version named in the report SHALL be the same string, the one recorded in the binary.

#### Scenario: Manifest agrees with the command
- **WHEN** a generation is written by a build and the same build prints its version
- **THEN** the tool version in the manifest equals the version in the printed line

### Requirement: Only a plain version is a release version
A version SHALL be a release version only if it is the letter `v`, a major, a minor and a patch number without leading zeros and nothing after them. Every other string SHALL count as not a release version: a pre-release such as `v0.1.0-rc.1`, a pseudo-version that Go forms for an untagged commit, a version with build metadata or the mark of a modified tree, `(devel)` and an empty string.

#### Scenario: Plain version
- **WHEN** the version is `v0.1.0`
- **THEN** it is a release version

#### Scenario: Pre-release
- **WHEN** the version is `v0.1.0-rc.1`
- **THEN** it is not a release version

#### Scenario: Untagged commit
- **WHEN** the version is a pseudo-version such as `v0.1.1-0.20261210213011-361ec08299f0`
- **THEN** it is not a release version

#### Scenario: Modified tree and development build
- **WHEN** the version is `v0.1.0+dirty` or `(devel)`
- **THEN** it is not a release version

### Requirement: The report names the version and warns about a pre-release
Before the login, the report of the backup command and of the standalone backup command SHALL name the version of the program. When the version is not a release version, it SHALL also say that the archive format may still change and that the backup is a test backup to be made again after an update. A release version SHALL get no such note. The exit status SHALL NOT depend on the version.

#### Scenario: Run by a pre-release
- **WHEN** a backup runs with a program whose version is `v0.1.0-rc.1`
- **THEN** the setup lines of the report name `v0.1.0-rc.1`
- **AND** a note says that the archive format may still change and that the backup is a test backup

#### Scenario: Run by a release
- **WHEN** a backup runs with a program whose version is `v0.1.0`
- **THEN** the setup lines name `v0.1.0`
- **AND** the report holds no note about the format

#### Scenario: Each account of a call
- **WHEN** the backup command runs over two accounts with a pre-release
- **THEN** the report of each account names the version and holds the note

### Requirement: The offline check names the version that wrote a generation
The verify command SHALL print the tool version from the manifest of the generation. When that version is not a release version, it SHALL also say that the generation comes from a pre-release or development build, that its format may still change, and that a later version may not open it. The version text from the manifest SHALL be printed without control characters. The exit status SHALL NOT depend on the version.

#### Scenario: Generation written by a pre-release
- **WHEN** an intact generation whose manifest names `v0.1.0-rc.1` is verified
- **THEN** the output names `v0.1.0-rc.1` and holds the note
- **AND** the exit status is the one the stored verdict gives

#### Scenario: Generation written by a release
- **WHEN** an intact generation whose manifest names `v0.1.0` is verified
- **THEN** the output names `v0.1.0` and holds no note

#### Scenario: Version text with control characters
- **WHEN** the manifest holds a tool version that contains a newline and an escape character
- **THEN** the output shows neither character
