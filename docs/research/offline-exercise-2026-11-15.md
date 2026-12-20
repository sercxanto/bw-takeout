# Offline Exercise of 15 November 2026

Moved unchanged from the test strategy when the test strategy was cut to the strategy alone ([consolidation design](../superpowers/specs/2026-12-20-consolidation-design.md), D1).

The maintainer opened a synthetic generation on macOS 26.7.3 on Apple Silicon, following a checklist that repeats the steps of the [recovery page](../user/recovery.md). The generation was left by `TestLeaveGenerationForOfflineExercise` in the dev container, encrypted to a key pair made only for this exercise. `bw-takeout` was built for darwin/arm64 from commit `8b353f4`, and age v1.2.1 for darwin/arm64 from the pinned module. Both were copied with the generation into a folder outside the project. The identity was kept in a separate folder outside the project and outside that folder.

Results, as reported by the maintainer:

- macOS ran both programs without blocking them. `age --version` printed v1.2.1, and `bw-takeout` without arguments ended with status 2.
- `bw-takeout verify` printed the expected generation, source, counts and the verdict verified, and ended with status 0.
- `age -d … | tar -tvf -` listed seven entries, starting with `RECOVERY.txt` and ending with `manifest.json`.
- Unpacking with age and tar produced the documented layout. `RECOVERY.txt` was understandable without further help.
- `sha256sum` exists on this macOS version. The hash of `documents/export.json` matched the manifest.
- Both attachments matched a reference list computed from the fixed attachment contents in the fixture source, not from the archive.
- Nothing was installed or looked up beyond what the exercise folder held.

Evidence level: mock, synthetic data only. Limits of this exercise:

- The Mac is the host of the dev container that wrote the generation. It is a second operating system, not an independent machine.
- The identity was in a separate folder on the same disk, not on removable media.
- The network stayed on, by maintainer decision. The maintainer reports that nothing was fetched.
- The recovery page has shell commands for Unix-like systems only. Recovery on Windows was not exercised.
