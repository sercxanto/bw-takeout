# Spec Delta

## ADDED Requirements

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
