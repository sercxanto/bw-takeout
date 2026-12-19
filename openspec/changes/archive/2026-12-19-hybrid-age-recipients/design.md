# Design

## Context

See [proposal.md](proposal.md) for the motivation and scope. This is the state the design builds on, checked on 19 December 2026:

- **The three places that refuse hybrid keys.** `internal/archive/archive.go` holds `ParseRecipients` (strings to `age.Recipient`, used by `NewWriter`), `ParseRecipientFile` (the recipients file, with line numbers, used by the run's input check in `internal/run/run.go`) and `ParseIdentityFile` (the identity file of `verify`). Each calls the X25519 parser only. Nothing else in the code names a recipient kind. `age.Encrypt` and `age.Decrypt` in `writer.go` and `reader.go` take any recipient or identity, so the writer and the reader need no change.
- **What age 1.3.2 offers.** `age.ParseHybridRecipient` reads `age1pq1...`, `age.ParseHybridIdentity` reads the identity that `age-keygen -pq` writes. The hybrid recipient wraps the file key with ML-KEM-768 and X25519 in one HPKE stanza `mlkem768x25519`. Its `WrapWithLabels` returns the label `postquantum`, and `age.Encrypt` succeeds only when all recipients return the same labels. A native X25519 recipient returns none. Therefore one archive cannot carry both kinds. `filippo.io/hpke`, which the hybrid code needs, is already an indirect dependency and already in `THIRD_PARTY_NOTICES.md`.
- **What the age command does** (1.3.2, dev container, checked with `age-keygen -pq`): the recipient printed by `age-keygen -y` is 1,960 characters, the identity file about 2 KB. `age -r <hybrid> -r <x25519>` fails with `incompatible recipients: can't mix post-quantum and classic recipients`. `age -d -i identity.txt` opens an archive that was encrypted to the hybrid recipient. Both limits (1 MiB per key file and one line of about 2 KB) leave room: `readKeyLines` allows a line up to 1 MiB.
- **Where the failure would come late.** A mixed file passes every parser line by line. The error would arise in `NewWriter`, after the login, the sync and the whole capture, as a failed run with no generation. The input check before the first `bw` process is the place for it ([spec "Inputs are checked before the first bw process"](../../../specs/backup-run/spec.md)).
- **What the format fixes.** ADR 0005 describes `vault.tar.age` as a tar stream encrypted with age and says nothing about the recipient kind. The manifest does not name the recipients. A hybrid recipient adds an age header stanza of about 1.5 KB. The layout, the manifest and the format version stay as they are.

## Goals / Non-Goals

**Goals:**

- A user can encrypt the archives to hybrid post-quantum recipients, open them with the age command 1.3.0 or later without this project, and check them with `bw-takeout verify`.
- A recipients file that cannot work is refused before the first `bw` process, with the line numbers and without a key.
- Existing recipients files and identity files with native X25519 keys behave as before.

**Non-Goals:**

- Mixing the two kinds, which age does not allow without defeating its post-quantum label.
- Making hybrid the default, generating keys or showing the kind in the report or the manifest (D5).
- Passphrase recipients, SSH recipients and age plugins.
- Updating age to v1.4.0.

## Decisions

### D1: The kind comes from the key itself

`ParseRecipients` and `ParseRecipientFile` try the X25519 parser and then the hybrid parser, and keep the kind that parsed. There is no flag, no setting and no prefix convention of ours. The strings begin with `age1` and `age1pq1`, which is how age tells them apart, and one line cannot be both.

*Alternative considered:* a setting `recipient-kind`. Rejected: it can disagree with the file, adds a key to the configuration file and ADR 0010, and tells the program nothing that the key does not already say.

### D2: A file holds one kind, checked with the other inputs

`ParseRecipientFile` records the line number of the first recipient of each kind. When both occur, it refuses the file with `recipients file: line <a> is a native age X25519 recipient and line <b> is a hybrid post-quantum recipient; a file holds one kind`, where the lower number comes first and no key is printed. `ParseRecipients`, the function of the writer, refuses the same mix with the one-based positions. The run's input check calls `ParseRecipientFile` already, so the refusal is an input error with no generation, before `bw` starts and before a profile is touched. `NewWriter` keeps its own check, because other callers pass strings directly, and age would otherwise answer with its own English text.

*Alternative considered:* let `age.Encrypt` refuse. Rejected: the failure comes after the login, the two-step code and the capture, and costs a whole run.

*Alternative considered:* wrap the hybrid recipient in a type that hides `WrapWithLabels`, as the age documentation says, to allow a mix. Rejected: with one classic recipient in the list, an attacker who breaks X25519 opens the archive, so the file would look post-quantum and not be. This is the one thing the user chose the hybrid kind for.

*Review of 19 December 2026 (code review C3, also named by the security review):* the usage page appended a new hybrid recipient with `>>`, which leads a user whose file holds native recipients into the refusal of a mixed file. The page now writes a new file with `>`, keeps `>>` for a second hybrid key pair and says that hybrid recipients replace native ones (task 7.2). *Code review C4:* the scenario "Both kinds in one file" asks for the refusal before `bw`, but the requirement "Inputs are checked before the first bw process" named only "at least one recipient". The delta of `backup-run` now modifies that requirement to name the rules of "Recipients come from a file", one kind included (task 7.3). Behavior is unchanged.

*Consequence for key loss:* the protection against losing one key (ADR 0003) works within a kind. A user who wants post-quantum protection and two keys makes two hybrid key pairs. A user who has an old X25519 key stays with X25519 recipients, and new generations stay readable with that key. Existing archives are not rewritten.

### D3: Identity files accept both kinds, in any mix

`ParseIdentityFile` tries `age.ParseX25519Identity` and `age.ParseHybridIdentity` per line. There is no rule against a mix: decrypting needs only one matching identity, and a user may keep the old and the new identity in one file after changing the recipients. The error for a line that is neither is `identity file: line <n> is not an unencrypted age identity` and never quotes the line, as before. An encrypted identity file or a plugin identity stays refused.

*Review of 19 December 2026 (code review C5):* no test read an archive with a hybrid identity that does not match. `archive.TestHybridIdentityOfAnotherKeyPair` and the run test now show `ErrNoIdentityMatch` and the report "no identity in the identity file matches the archive" for it (task 7.4). The code was already right: age's hybrid identity returns `ErrIncorrectIdentity`, which the reader maps.

### D4: Reading and recovery stay with standard age

Nothing in the reader changes. Two texts change, because an age before 1.3.0 reads no hybrid stanza and a user may meet that years later: `RECOVERY.txt` inside the archive gets one sentence, and the recovery page says it and shows the commands `age-keygen -pq -o identity.txt` and `age-keygen -y identity.txt`. The sentence in `RECOVERY.txt` is written for every archive, not only for a hybrid one, because the entry is the same text in every generation and the reader of one has no reason to learn which kind it was. It reads: "An identity made with age-keygen -pq needs age 1.3.0 or later." Existing tests of the text change with it. The text of `RECOVERY.txt` is part of the archive but not of the format; format version 1 is not touched by it.

*Alternative considered:* name the kind in the manifest. Rejected: a manifest sits inside the encryption, so the user who needs the hint cannot read it before the archive is open, and the age header shows the stanza type to anyone (`age-inspect`).

### D5: The report and the manifest do not name the kind

The report names the number of recipients, as before. Showing the kind would add a report line, a spec requirement and a test per path for a rule that the recipients file already enforces: a file holds one kind, and the key says which. A user who wants to know can read the first characters of the recipient. This can be added later without a format change.

### D6: The recovery test runs the real age command for both kinds

`TestRecoveryWithStandardTools` stays as it is for X25519. A second test writes an archive to a hybrid recipient, decrypts it with the age command and compares the files with the captured bytes, the check that this project's claim "recoverable with standard tools" rests on. It skips when `age` is not in the search path, like the first, and it needs age 1.3.0 or later, which the pin of the dev container (1.3.2) and CI give. Test keys come from `age.GenerateHybridIdentity`, so no key is stored in the repository.

### D7: ADR 0003 is updated, not replaced

The recipient model of ADR 0003 becomes "native X25519 recipients or hybrid post-quantum recipients, one kind per archive". The open point on hybrid recipients is rewritten as settled, with the reason for D2. The ADR keeps its second open point, no sender authentication, and stays proposed: acceptance needs an explicit decision of the maintainer, which this change asks for after its review (task 6.3). No new ADR: CONTRIBUTING asks for one when a decision is hard to reverse, and this one is not. A later release can add or drop a kind, and generations written with either kind stay readable with age.

*Review of 19 December 2026 (code review C2):* ADR 0003 still said in the present tense that the code accepts native recipients only, and that a list with both kinds is refused before `bw`; the architecture page still named hybrid recipients as what the ADR waits for. The note is now written in the past tense, the recipient model says that a file is refused before `bw` and a list when writing, and the architecture page names the remaining open point (task 7.1).

*Review of 19 December 2026, second round (code review C1 and C2 of that round):* the maintainer's note in ADR 0003 and the bullet "Done, the ADRs" of `releases.md` still named hybrid recipients as the condition, with age v1.4.0, and three lists of the checks before `bw` (usage page, architecture page, `internal/run/doc.go`) left out the one-kind rule. The maintainer chose to fix both without a third round: the note is in the past tense and names v1.3.2, the bullet points to the current state, and the lists say "all of one kind" (tasks 7.5 and 7.6). The security review of the second round reported no finding.

*Maintainer decision of 19 December 2026 (task 6.3):* ADR 0003 is accepted, with no sender authentication as a known limit. The ADR, the decision index, `releases.md` and `architecture.md` say so.

### D8: The key search learns the hybrid identity

`keyPatterns` in `internal/tools/repocheck/main.go` finds the start of a native age identity, built from pieces so that the tool does not find itself, and does not match a hybrid identity, whose start differs. A fixture or a document with a real hybrid identity would pass `mise run lint` and the `Checks` workflow. The pattern for the start of a hybrid identity is added the same way, and the sentence in `docs/development/testing.md` that lists the search is extended. Test keys are generated on every run, as the passkey keys are, so no hybrid identity enters the repository. This also means that no artifact or page may write the start of a hybrid identity out; they describe it as "the identity that `age-keygen -pq` writes".

**Findings of the first review round that were not fixed here:**

- *Code review C1 (uncommitted ADR acceptances and status texts in the working tree):* those edits are the maintainer's decisions of 19 December 2026 and were in the working tree before this change was applied. They are not part of the change; how they are committed is the maintainer's decision.
- *Security review, side note (the search command on the testing page excludes `checks.yml`, the tool does not):* it predates this change and is harmless, because CI runs the tool. Left for a separate edit.

## Risks / Trade-offs

- **Older age versions cannot read hybrid archives.** Distribution packages of age before 1.3.0 do not know the stanza. → The recovery page, `RECOVERY.txt` and the usage say so, and the age command is a static binary that can be downloaded. The user who needs the widest compatibility keeps X25519 recipients; both stay supported.
- **A hybrid recipient is 1,960 characters.** Copying it by hand is error-prone. → The recipients file holds it, `age-keygen -y` prints it, and a damaged line is refused with its line number. The usage page says that a copy by hand is not the way.
- **One kind per file takes the mixed backup of keys away.** A user cannot hold one old X25519 key and one new hybrid key for the same archive. → The refusal names both lines and says what to do. The alternative would give a false claim of post-quantum security.
- **ML-KEM-768 is a young scheme.** → The hybrid recipient also contains X25519, so an archive is at least as hard to open as with X25519 alone. The security page says that the post-quantum protection is the one that age 1.3 gives and is not tested here beyond the library.
- **A user who believes that an archive is post-quantum but wrote X25519 recipients** is not told by the report (D5). → The usage page says which prefix is which, and the report names the number of recipients only. A later change can add the kind.
- **Larger header.** About 1.5 KB per hybrid recipient, negligible next to a vault.

## Migration Plan

None. Existing recipients files, identity files and generations work as before. A user who wants hybrid recipients creates a new key pair, replaces the recipients file and keeps the old identity for the old generations. Rolling back means going back to the X25519 recipient; a generation written to a hybrid recipient keeps needing its hybrid identity and age 1.3.0 or later.

## Open Questions

- Whether `verify` should say that it opened an archive with a hybrid identity. The age library does not report which identity matched, and the text of the report is not part of the specs. Left out; it can come with D5.
