# Code Notes: The Guard of bw logout in 2026.11.1

Date: code reading on 6 December 2026 (UTC). These notes collect the finding that the change `logout-when-logged-out` builds on: what `bw logout` does when no account is logged in, read from the installed bundle of 2026.11.1. No account, no server of the project and no secret was involved, and no `bw` process was started for this note.

## Versions and artifacts

| Component | Value |
|---|---|
| Bundle | `build/bw.js` of npm `@bitwarden/cli` 2026.11.1 in the dev container (`.devcontainer/node_modules/@bitwarden/cli/build/bw.js`), 104580 lines, SHA-256 `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3` (the same file as in the [code notes of 24 November 2026](bw-cli-code-notes-2026-11-24.md)) |
| Host | Dev container, Debian 12, Linux aarch64 |

## Method

The bundle was searched with `grep -n` for `exitIfNotAuthed`, `LogoutCommand` and the texts "You are not logged in." and "You have logged out.". The functions around each hit were read in full. Line numbers refer to `build/bw.js` of the bundle above.

Code reading shows what the code would do. It does not show what `bw` stores after a refused login, or what happens at run time.

## Findings

1. **The `logout` command checks the login before it runs.** The command `logout` (`bw.js:46453`) has an action (`:46461` to `:46466`) that calls `yield this.exitIfNotAuthed()` first (`:46462`) and creates `LogoutCommand` only after it returned (`:46463`).
2. **`exitIfNotAuthed()` refuses in two cases** (`bw.js:33463` to `:33477`). It reads the active account and fails when there is none (`:33468` to `:33470`). It then asks the token service whether the active account has an access token (`hasAccessToken$`, `:33471`) and fails when it has none (`:33472` to `:33474`). Both cases call the same `fail` function (`:33466`).
3. **The refusal is a failed response with exit code 1.** `fail` calls `processResponse(Response.error("You are not logged in."), true)`. `processResponse` (`bw.js:33365` to `:33382`) writes the message to standard error unless `BW_QUIET` is `true`, and ends the process at once with exit code 1, or 0 when `BW_CLEANEXIT` is set to any non-empty value (finding 2 of the [code notes of 15 November 2026](bw-cli-code-notes-2026-11-15.md)). The text is "You are not logged in."; the guard has no error code.
4. **`LogoutCommand` cannot fail.** It runs the logout callback, calls `authService.logOut`, and always answers the message "You have logged out." as a success (`bw.js:40093` to `:40109`). So `bw logout` ends with a non-zero exit code only through the guard (or through an error thrown inside the callback, which this note did not follow).
5. **`bw status` reads the same token.** The status command (`bw.js:40299` to `:40321`) asks `authService.getAuthStatus()`, which combines the user key and `hasAccessToken$` (`:71913` to `:71929`). Without an access token the result is `LoggedOut` (`:71921` to `:71922`), which the status command reports as `unauthenticated`, because only `Unlocked` and `Locked` get their own text (`:40312` to `:40318`). With an access token and without a user key, which a run without `BW_SESSION` has, the result is `Locked` (`:71924`). Without an active account the user ID is empty, which is not a GUID, and the result is `LoggedOut` as well (`:71914` to `:71916`). So both conditions of the guard are followed by `unauthenticated`, and a logout that the guard did not refuse leaves an account with a token, which a run without `BW_SESSION` reports as `locked`. This is a reading of the code and was not observed.

## What is and is not established

- **Established by code reading:** the guard, its two conditions, its text and its exit code, and that the guard runs before `LogoutCommand`.
- **Expected, not observed:** after a login that the server refused, no account holds an access token, so `bw logout` is refused and `bw status` without a session key reports unauthenticated. The Vaultwarden run of the change `logout-when-logged-out` observes it.
- **Not tested:** Bitwarden Cloud, the single-file `bw` on macOS and Windows, and other versions of `bw`.
