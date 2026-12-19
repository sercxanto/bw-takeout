## MODIFIED Requirements

### Requirement: Passkey structure validation
The verification SHALL check every passkey in the plaintext export for the required fields, a private key that parses for its declared algorithm and curve, and a counter that is a non-negative integer. A violation SHALL produce a failed finding. The known key forms SHALL be the key type public-key with the algorithm ECDSA on the curve P-256 or on the curve P-384. A declared key form the verification does not know SHALL produce an unverified finding.

#### Scenario: Two valid passkeys with different keys and counters
- **WHEN** an item holds two passkeys with different valid keys and the counters 0 and 6
- **THEN** no finding is reported for these passkeys

#### Scenario: Empty key
- **WHEN** a passkey in the plaintext export has an empty private key
- **THEN** the verdict is failed

#### Scenario: Key does not parse
- **WHEN** a passkey declares a P-256 key but its private key cannot be parsed
- **THEN** the verdict is failed

#### Scenario: Unknown key form
- **WHEN** a passkey declares an algorithm the verification does not know
- **THEN** the verdict is unverified

#### Scenario: Valid P-384 passkey
- **WHEN** an otherwise intact capture holds a passkey that declares ECDSA on the curve P-384 with a valid P-384 private key
- **THEN** no finding is reported for this passkey
- **AND** the verdict is verified

#### Scenario: P-384 key does not parse
- **WHEN** a passkey declares a P-384 key but its private key cannot be parsed
- **THEN** the verdict is failed

#### Scenario: Key on another curve than declared
- **WHEN** a passkey declares the curve P-256 and its private key is a valid key on the curve P-384, or the other way round
- **THEN** the verdict is failed

#### Scenario: Unknown curve
- **WHEN** a passkey declares ECDSA on a curve other than P-256 and P-384
- **THEN** the verdict is unverified
