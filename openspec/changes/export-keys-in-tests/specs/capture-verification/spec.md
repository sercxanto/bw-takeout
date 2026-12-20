# Spec Delta

## REMOVED Requirements

### Requirement: Export keys unknown to this project are reported
**Reason**: The warning is no use to a person who runs the program: the export is stored as `bw` wrote it, the verdict does not depend on the key, and the warning stays until a release adds the key. The signal that matters, a new field after the pinned `bw` moved, now comes from the Vaultwarden suite (ADR 0007).
**Migration**: None for users. Read the verdict and its findings; a key that matters to a check is judged by that check. A maintainer who moves the pin of `bw` runs the Vaultwarden suite, which fails on an export key that it does not know.

### Requirement: Item types unknown to this project are reported
**Reason**: Same as for unknown keys. An item of an unknown type is stored as `bw` wrote it and stays unverified through "Unverifiable item formats", where its format is not recognized, so the verdict already carries the effect.
**Migration**: None for users. The unverified finding of such an item names its format as not recognized.

### Requirement: Reported key paths hold no content
**Reason**: With no warning that names a key path, no key text reaches the report or the result, so the identifier rule, the placeholder and the cap of 32 paths have nothing left to govern.
**Migration**: None. The report holds no key names; the rule "Report holds no vault content and no bw text" of `backup-run` no longer needs an exception.
