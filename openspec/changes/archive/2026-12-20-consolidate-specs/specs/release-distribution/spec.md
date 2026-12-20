## ADDED Requirements

### Requirement: The changelog starts with Unreleased and uses six headings
`CHANGELOG.md` SHALL start with the section `## [Unreleased]`, before any other section of the second level, and SHALL list every entry under one of the headings `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` or `Security`. A repository check SHALL fail when another section comes first, when a section holds another heading, or when an entry stands outside these headings.

#### Scenario: Well-formed file
- **WHEN** the file holds `Unreleased`, then `0.1.0-rc.2`, then `0.1.0-rc.1`, each dated and with entries under `Added`
- **THEN** the check passes

#### Scenario: Unreleased not first
- **WHEN** the section `0.1.0` stands above `## [Unreleased]`
- **THEN** the check fails and states that `## [Unreleased]` must be the first section

#### Scenario: Unknown heading
- **WHEN** a section holds entries under the heading `Misc`
- **THEN** the check fails and names the heading

## REMOVED Requirements

### Requirement: The changelog keeps one form
**Reason**: The repository check keeps two rules: `## [Unreleased]` comes first, and entries stand under the six headings (consolidation C10, carried out in session 6). The version order and the rule that a version appears once are no longer checked, so the scenarios "Versions out of order" and "Version twice" go. A delta cannot drop scenarios from a requirement it modifies, so the requirement continues under a new name.
**Migration**: "The changelog starts with Unreleased and uses six headings" states the two checks, with the scenarios "Well-formed file" and "Unknown heading" unchanged and the scenario "Unreleased not first" for a case the check already tests. The release process in [releases](../../../../../docs/development/releases.md) still names each section `## [<version>] - <YYYY-MM-DD>`, and "The release text is the changelog section" still needs the section of the version.
