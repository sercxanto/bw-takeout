# Spec Delta

## REMOVED Requirements

### Requirement: Leftover profiles are reported and never removed
**Reason**: Only development builds between 18 November and 6 December 2026 created a profile per run. `v0.1.0-rc.1` already used the kept profile of a server, so no release left such a directory, and the maintainer checks their own systems once.
**Migration**: None for a release. A person who ran such a development build deletes `profile-<time>-<random>` under the user cache directory by hand.
