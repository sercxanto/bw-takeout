## MODIFIED Requirements

### Requirement: Encryption to recipient keys
An archive SHALL be encrypted to one or more age recipient keys, each a native X25519 recipient or a hybrid post-quantum recipient. All recipients of one archive SHALL be of the same kind. Writing SHALL require only the public recipient keys. Each matching identity alone SHALL open the archive. Writing without a recipient SHALL be refused.

#### Scenario: Two recipients
- **WHEN** an archive is written for two native X25519 recipients
- **THEN** the identity of the first recipient alone opens it
- **AND** the identity of the second recipient alone opens it

#### Scenario: Two hybrid recipients
- **WHEN** an archive is written for two hybrid post-quantum recipients
- **THEN** the identity of the first recipient alone opens it
- **AND** the identity of the second recipient alone opens it

#### Scenario: Both kinds
- **WHEN** writing is requested for one native X25519 recipient and one hybrid post-quantum recipient
- **THEN** the request is refused and names the positions of the first recipient of each kind, not their values
- **AND** nothing is created in the target

#### Scenario: No recipient
- **WHEN** writing is requested without any recipient
- **THEN** the request is refused
- **AND** nothing is created in the target

#### Scenario: Unsupported recipient
- **WHEN** a recipient string is neither a native X25519 recipient nor a hybrid post-quantum recipient
- **THEN** the request is refused and names the position of the rejected recipient, not its value
