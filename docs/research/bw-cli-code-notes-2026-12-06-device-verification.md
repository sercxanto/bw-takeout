# Code Notes: New Device Verification in the Login of bw 2026.11.1

Date: code reading on 6 December 2026 (UTC). These notes answer a question raised in the explore session of the same day, which prepared a first run against Bitwarden Cloud: every run of `bw-takeout backup` logs in from a fresh CLI profile and so from a new device. Bitwarden Cloud may ask such a login for a one-time code sent to the login email (new device verification). The question was whether `bw` handles that request and whether `bw-takeout` lets the user answer it, or whether the login would fail. No account, no server and no secret was involved, and no `bw` process was started for this note.

## Versions and artifacts

| Component | Value |
|---|---|
| Bundle | `build/bw.js` of npm `@bitwarden/cli` 2026.11.1 in the dev container (`.devcontainer/node_modules/@bitwarden/cli/build/bw.js`), 104580 lines, SHA-256 `5fdd56c7497a68ef3ec782f709df6409eae9167e5babdd65747cf02e394068d3` (the same file as in the [code notes of 24 November 2026](bw-cli-code-notes-2026-11-24.md) and the [code notes of 6 December 2026](bw-cli-code-notes-2026-12-06.md)) |
| bw-takeout | `internal/bwcli/login.go` and `internal/bwcli/env.go` at commit `bdfe035` |
| Host | Dev container, Debian 12, Linux amd64 |

## Method

The bundle was searched with `grep -n -iE` for `newdeviceverification`, `DeviceVerification`, `newDeviceOtp` and `device_verification`. The functions around each hit were read in full, as well as the setting of `canInteract` in the login command. Line numbers refer to `build/bw.js` of the bundle above. On the side of `bw-takeout`, the start of `bw login` in `internal/bwcli/login.go` and the environment rule in `internal/bwcli/env.go` were read.

Code reading shows what the code would do. It does not show when the server asks for the code.

## Findings

1. **The server's request is recognized.** The identity token request answers with status 400 and the error message `new device verification required` (constant `ApiService.NEW_DEVICE_VERIFICATION_REQUIRED_MESSAGE`, `bw.js:103903`). The API service turns that answer into an `IdentityDeviceVerificationResponse` (`bw.js:102864` to `:102866`). The login strategy turns that response into a result with `requiresDeviceVerification` set (`bw.js:37556` to `:37557`, `processDeviceVerificationResponse` at `:37761` to `:37766`).
2. **The login command prompts for the code after the password and the two-step code.** In the login command, the check `if (response.requiresDeviceVerification)` (`bw.js:39793`) follows the two-step branch (`:39723` to `:39790`). When `canInteract` is true, it asks on standard error with an `inquirer` input prompt whose message is `New device verification required. Enter OTP sent to login email:` (`:39794` to `:39804`). An empty or missing answer ends the login with `Code is required.` (`:39805` to `:39807`). Otherwise it sends the code (`:39808`). A comment at `:39791` to `:39792` states that the server sends this request only when its feature flag is on.
3. **The code is sent with the token request again.** `logInNewDeviceVerification` of the login strategy service (`bw.js:38772` to `:38795`) checks that the login session is still valid and that the strategy supports the step. The password strategy (`:38034` to `:38043`) puts the code into the field `newDeviceOtp` of the token request (`:36925` to `:36939`) and starts the login again.
4. **`canInteract` depends only on `BW_NOINTERACTION`.** The login command sets `this.canInteract = process.env.BW_NOINTERACTION !== "true"` (`bw.js:39579`). With `BW_NOINTERACTION=true` the prompt is skipped and the login ends with `Code is required.`.
5. **`bw-takeout` lets the prompt through.** `Client.Login` starts `bw login --raw` without `BW_NOINTERACTION` (`internal/bwcli/env.go`, the variable is set unless the command is interactive; `internal/bwcli/login.go`, `c.environ(true, false)`), with standard input and standard error connected to the terminal of the user, and only standard output going to a pipe. So the prompt of finding 2 appears on the terminal and the user can type the code, as for the master password and the two-step code.

## What is and is not established

- **Established by code reading:** `bw` 2026.11.1 recognizes a request for new device verification, prompts for the emailed code in an interactive login and sends it. `bw-takeout backup` runs the login interactively, so a request for the code does not make the login fail; the user is asked once more.
- **Not established:** when Bitwarden Cloud asks for the code. Whether it applies to accounts with two-step login, to new accounts or to self-hosted servers is decided by the server and does not appear in the bundle. A common account of the server's rule is that accounts with two-step login are exempt; this was not checked.
- **Consequence for the design, not observed:** where the server asks for the code, a user would get one more prompt and one email per run, because each run is a new device. Reusing one profile across runs, a follow-up in the [roadmap](../development/architecture.md#roadmap), would avoid this together with the device entry per run.
- **Not affected:** the [Vaultwarden tests](../development/testing.md#vaultwarden-tests) answer only the prompts for email address, master password and two-step code. Vaultwarden 1.37.4 was not seen to ask for the code in any of their runs.
- **Not tested:** Bitwarden Cloud, the single-file `bw` on macOS and Windows, and other versions of `bw`.
