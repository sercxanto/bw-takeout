# Spec Delta

## ADDED Requirements

### Requirement: The login receives a given email address
When the run has an email address, the login SHALL pass it to `bw login` as the only argument besides the options of the login, so that `bw` does not prompt for it. The master password, the choice of a two-step method, the two-step code and any code of a new device verification SHALL still be prompted by `bw` at the terminal. Without an address the login SHALL pass none.

#### Scenario: Login with an address
- **WHEN** the run logs in with the address `alice@example.org`
- **THEN** the `bw` process receives `alice@example.org` as an argument of the login
- **AND** it receives no master password, method or code as an argument

#### Scenario: Login without an address
- **WHEN** the run logs in without an address
- **THEN** the `bw` process receives no address as an argument

#### Scenario: Second attempt with an address
- **WHEN** the first login with the address `alice@example.org` is refused and the answer to the question is yes
- **THEN** the second login receives the same address
