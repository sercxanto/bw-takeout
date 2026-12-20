# Spec Delta

## ADDED Requirements

### Requirement: Result states its scope
Every result SHALL state the scope its verdict refers to: the personal items present in the captured local snapshot and, for each chosen organization by its ID, the items of its organization exports. A result SHALL NOT claim that all items on the server are covered.

#### Scenario: Scope without an organization
- **WHEN** a capture without a chosen organization is verified
- **THEN** the scope names the personal items only

#### Scenario: Scope with a chosen organization
- **WHEN** a capture with one chosen organization is verified
- **THEN** the scope names the personal items and the ID of that organization

### Requirement: Result lists the standing limits
Every result SHALL list the checks that were not possible for this capture, among them that credential identity and attachment content are not checked independently. A result with a chosen organization SHALL list as a limit that the organization exports are separate reads from the server.

#### Scenario: Verified result and its limits
- **WHEN** a capture is verified
- **THEN** the result states that credential identity and attachment content were not checked independently

#### Scenario: Swapped credential
- **WHEN** an item's passkey was replaced by a different valid passkey and the count is unchanged
- **THEN** no finding is reported for the swap
- **AND** the result lists credential identity as not checked independently

#### Scenario: Limit with a chosen organization
- **WHEN** a capture with one chosen organization is verified
- **THEN** the result lists the limit that the organization exports are separate reads from the server

#### Scenario: No organization chosen
- **WHEN** a capture without a chosen organization is verified
- **THEN** the result does not list the limit about organization exports

## REMOVED Requirements

### Requirement: Scope statement and standing limits
**Reason**: The requirement spoke of a supplied reference inventory and held two behaviors. It is split into "Result states its scope" and "Result lists the standing limits", without the reference inventory.
**Migration**: None. The behavior of the result is unchanged: production never supplied a reference inventory, so every result already listed credential identity and attachment content as not checked independently.

### Requirement: Reference inventory comparison
**Reason**: The verification never received a reference inventory in production, so no user reaches the comparison, and a reference inventory that is known from outside the CLI does not exist for a real vault. The limits that it would have closed stay in every result.
**Migration**: None. The scenario "Swapped credential without reference" continues as "Swapped credential" of "Result lists the standing limits".
