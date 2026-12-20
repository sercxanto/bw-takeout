# Spec Delta

## REMOVED Requirements

### Requirement: A failed logout is classified by the status
**Reason**: Decision B5 of the consolidation. The run decides one question after the logout, whether `bw` is logged out, and asks `bw status` itself after a failed logout ("Logout after every login attempt" in `backup-run`). A class for the failed logout has no reader any more.
**Migration**: None for a person who runs the program. The status query after a failed logout, without the session key and within the logout limit, and its scenarios move to `backup-run`; "Session key stays in the child environment" still requires that the status after the logout receives no session key.
