## ADDED Requirements

### Requirement: Only a checked server address reaches bw
The server address SHALL be an HTTPS URL with a host and without user information, and SHALL NOT normalize to `https://bitwarden.com`, which `bw` stores as no address. Any other address SHALL be refused before any process is started.

#### Scenario: HTTPS address
- **WHEN** an HTTPS address is configured in a profile without login
- **THEN** `bw` is given this address
- **AND** the status afterwards reports it as the server

## REMOVED Requirements

### Requirement: Server address is checked before use
**Reason**: Its scenarios "Address without HTTPS" and "Address that bw stores as no address" repeat "Server address not HTTPS" and "Address of the Cloud without a host" of `backup-run`, which also state the usage status and the usage text (consolidation D5). A delta cannot drop scenarios from a requirement it modifies, so the requirement continues under a new name. No behavior changes.
**Migration**: "Only a checked server address reaches bw" holds the same text and the scenario "HTTPS address". The refused addresses are stated by "Backup inputs are flags" of `backup-run`.
