# Test Strategy

Each test names its evidence level, and results of different levels are reported apart. **Mock** means synthetic fixtures and the fake `bw`, which run in `go test` and in CI on Linux, macOS and Windows. **Automated end-to-end** means the built `bw-takeout` and the official `bw` against a live Vaultwarden server with a synthetic account, run by hand or by the workflow `vaultwarden.yml`. **Manual** means an exercise that needs a person at a terminal or a private account, such as the login, the backup against Bitwarden Cloud and the recovery on a second system.

Each test of a spec scenario carries the scenario's name, for example `TestOneDownloadFails`. Concurrent runs, interrupted writing and offline decryption are tested with synthetic data, see [archive and publishing tests](#archive-and-publishing-tests). Stale local state is tested against the fake `bw`. Organization roles are tested against the fake `bw` for owner, admin, user and the other roles, and for admin and user against Vaultwarden 1.37.4 in the [organization scenario](#vaultwarden-tests), which is also the live vault test; an owner run against Vaultwarden is not part of it, and Bitwarden Cloud is not tested.

The results of test runs go into the pull request. The results of manual exercises go into a dated note under [docs/research/](../research/research-summary.md), with version, method and scope. This page holds neither.

## Synthetic Capture Fixtures

The package `internal/capture/capturetest` builds one capture of a personal vault in memory: the plaintext export, the account-bound encrypted export, the default item list, the archived item list and the content of each attachment. The tests read no file and start no process.

**Evidence level: mock.** The document shapes were derived from the source of `bitwarden/clients` at commit `91214c3b978edb5496a32a946451960fe7d44531` (CLI 2026.10.1) and compared with the installed 2026.10.1 bundle. The [code notes of 24 November 2026](../research/bw-cli-code-notes-2026-11-24.md) found the same shapes and keys in the source and the bundle of 2026.11.1, and the [code notes of 19 December 2026](../research/bw-cli-code-notes-2026-12-19.md#export-keys) found one more key of a login, `httpAuthenticationEnabled`, and passkeys on P-384 in 2026.11.2. The fixtures are not taken from a live capture, and no test runs against one. The package documentation of `internal/capture` lists every recognized field with a link to its source, and it names what the code does not settle, for example whether an empty key is left out or written as null. The legacy shapes of the account-bound encrypted export, the plaintext export and the item list match the [Vaultwarden live probe of 14 November 2026](../research/vaultwarden-live-probe-2026-11-14.md), by comparison of the report with the parser; blob items, Bitwarden Cloud and partial items remain unconfirmed.

The intact fixture holds four personal items: a login with two passkeys (counters 0 and 6) and two attachments that share one file name and differ in ID and content; a login without passkeys, in a folder, with its empty optional keys written as null; a secure note; and an archived login with one attachment, which both exports hold with an archive date, and which only the archived item list shows. The first three items are in the default item list, so every test runs with two non-empty lists.

Rules the fixtures follow:

- Passkey keys are generated with the Go standard library on every test run. The repository contains no key material. The search for it is `go run ./internal/tools/repocheck keys`, which `mise run lint` and `checks.yml` run. It runs `git grep --untracked -I -E` over the repository for these seven patterns: `BEGIN [A-Z ]*PRIVATE KEY`, the start of a PEM private key; `MIGHAgEAMBMGByqGSM49`, `MIG2AgEAMBAGByqGSM49AgEGBSuBBAAiBIGe`, `MIHuAgEAMBAGByqGSM49AgEGBSuBBAAjBIHW` and `MC4CAQAwBQYDK2Vw`, the fixed first bytes of a P-256, a P-384, a P-521 and an Ed25519 key in PKCS#8, checked against `x509.MarshalPKCS8PrivateKey` of fresh keys; `AGE-SECRET-KEY-1`, the start of a native age identity; and `AGE-SECRET-KEY-PQ-1`, the start of a hybrid post-quantum age identity as `age-keygen -pq` writes it, which the native pattern does not match. This page is excluded because it names the patterns (`internal/tools/repocheck/main.go`). `git grep -I` skips binary files, such as the reference generation of format version 1, which was searched with `grep -a` for every pattern instead, see [the note on how it was made](../research/format-v1-reference-2026-12-20.md).
- Every sensitive field of the decrypted documents carries a value that contains the word `sentinel`. Key value, credential ID and user handle have a fixed format and are tracked by value instead. `Fixture.Sensitive` returns all of them, the encrypted placeholder strings and the attachment contents, so that a test can search a result for leaks.
- Encrypted fields are opaque placeholders in the CLI's encrypted-string notation. They are not ciphertext.

Twenty-three variants each break the intact fixture in one place: missing item, duplicate ID, one passkey missing, all passkeys dropped, blob login item, unrecognized item form, empty key, unparsable key, non-numeric counter, unknown key algorithm, swapped credential with equal count, organization items, listed item not exported, exported item not listed (removed from both lists), and eight variants of the archived item list: archive filter ignored with the archived item in neither list, archive filter ignored in a vault without archived items, an item in both lists with different attachment IDs, an item in both lists with a different organization, a duplicate ID within the archived list, an archived list that is not valid JSON, an absent archived list, and a missing download for the attachment of the archived item. The twenty-third variant has three decryption error lines on the plaintext export and three on the download of the first attachment; it changes only the counts, not the documents. The variants of an invalid and an absent archived list replace the rendered archived list with a byte override. Every variant declares the places it changes, and a test compares that list with the actual difference to the intact fixture. The plaintext export and the item lists render the same decrypted view, so a variant that changes decrypted content changes both.

The intact organization fixture is the intact fixture plus one chosen organization with a login (one passkey, one attachment) and a secure note. Both items are in the plaintext and the encrypted organization export, with collections in place of folders and the same revision date, and in the default item list. Every sensitive field of the organization exports carries a sentinel. Fourteen variants each break it in one place: an item missing from the plaintext organization export, an item of another organization in the export, an organization item listed as personal, a revision that differs between the two exports, a revision that differs between the list and the export, a listed organization item that is not exported, an exported organization item that is not listed, a blob login item in the encrypted organization export, an empty passkey key in the plaintext organization export, a password-protected organization export, an absent organization document, two decryption error lines on the plaintext organization export, a missing download of the organization attachment, and items of two organizations that are not chosen. The organization exports are server reads, not renderings of the snapshot, so a variant that changes an organization export leaves the item list as it is.

## Verification Tests

`internal/capture` tests the parsers: format recognition, rejected document forms, duplicate detection, and the archived item list as a document of its own. `internal/verify` tests the verdict rules. Each test of a spec scenario carries the scenario's name, for example `TestOneDownloadFails`. The cross-cutting tests run every fixture variant and every additional failure case and check that the serialized result contains no sensitive value, that every finding carries a severity, a known reason code and the IDs it refers to, and that two runs produce byte-identical output.

## Archive and Publishing Tests

Four packages test the archive and its publishing. All of them use the synthetic fixtures above and age key pairs generated at test time. No key is committed.

- `internal/manifest`: serialization, the byte-identical embedded verification result, format version and entry validation.
- `internal/archive`: the encrypted tar stream. Malformed archives are built for the purpose by re-encrypting changed tar entries. Truncation and altered bytes are tested at several positions of an archive whose payload spans several age chunks. `TestRecoveryWithStandardTools` decrypts with the `age` command and unpacks with the `tar` command from the search path. It is skipped with a message where either is missing, and it is the only test that writes synthetic plaintext to a test directory on purpose. `TestRecoveryWithStandardToolsHybrid` does the same for an archive written to a hybrid post-quantum recipient and needs the age command 1.3.0 or later.
- `internal/publish`: the target directory. A fault-injecting file system fails each step of the publishing in turn, and every pre-existing file in the target is hashed before and after. Eight publishers run concurrently with the same clock value and the same first random value. `TestProcessKilledWhileWriting` starts the test binary as a helper process, lets it write more than one age chunk into a new generation and kills it. `TestKillHelper` is that helper and reports a skip when run on its own.
- `cmd/bw-takeout`: the command is built once and run as a separate process against generations made from the fixtures, including runs with an empty search path. `TestEndToEnd` runs the whole chain from fixture capture to the verify command.

`TestLeaveGenerationForOfflineExercise` in `cmd/bw-takeout` writes one synthetic generation for the manual offline exercise on a second system. It runs only when both environment variables are set, otherwise it reports a skip:

```sh
age-keygen -o identity.txt
BW_TAKEOUT_EXERCISE_TARGET=/path/to/target \
BW_TAKEOUT_EXERCISE_RECIPIENT="$(age-keygen -y identity.txt)" \
go test -count=1 -run TestLeaveGenerationForOfflineExercise -v ./cmd/bw-takeout/
```

Copy the generation and the identity to the second system separately and follow [recovery](../user/recovery.md) there. The result is in the [offline exercise of 15 November 2026](../research/offline-exercise-2026-11-15.md).

## Format Version 1 Tests

Format version 1 is fixed from `v0.1.0` on ([ADR 0005](../decisions/0005-archive-format.md)), and these tests hold it.

- `TestFormatVersion1Layout` in `internal/archive` writes the archive of the intact organization fixture with two attachments and compares, with literal expectations in the test code, the entry names and their order, the tar type, mode, owner and group numbers and names and the modification time of every entry, the ten top-level manifest keys in order with `format` and `format_version`, and the keys `verdict`, `findings` and `warnings` of the embedded result. `TestFormatVersion1LayoutWithoutAnOrganization` does the same without an organization. Every failure message names the part and ends with "a change of this part needs a new format version (ADR 0005)". There is no golden file and no update flag.
- **The reference generation.** `internal/archive/testdata/format-v1/generation.tar` is the plaintext tar stream of a generation that the code of `v0.1.0-rc.1` wrote once, from the intact organization fixture with its four attachments and the tool version `v0.1.0-rc.1`; [the note on how it was made](../research/format-v1-reference-2026-12-20.md) has the steps. It holds synthetic data only and no key: before the candidate's writer stored the documents, each plaintext passkey key value was replaced by `sentinel-passkey-key-value-<n>`. The tests encrypt it to a key made at test time. `TestReferenceGenerationOfFormatVersion1` checks the tar attributes of its entries, reads it with `archive.Read` and compares every entry, the counts, the organization and the verdict with literal values, `TestReferenceGenerationRecoveredWithStandardTools` decrypts it with the age command and unpacks it with the tar command (skipped with the usual text where one is missing), and `offline.TestReferenceGenerationVerifies` verifies it and expects the whole output of the stored verdict, with the note about a pre-release, and exit status 0. The file is never regenerated, see its [README](../../internal/archive/testdata/format-v1/README.md): a failing test means the code broke format version 1.
- `TestNamesOfFormatVersion1` and `TestParseNameRefusesOtherForms` in `internal/publish` hold the directory names, the two markers and the file name `vault.tar.age`.

## bw Process and Profile Tests

Two packages test the process adapter and the profile. Neither needs a network, an account or a `bw` installation in its default run.

- `internal/bwcli`: the client runs against a fake `bw`, the `main` package `internal/bwcli/fakebw`. `TestMain` builds it once per package run into a temporary directory, so it works on Linux, macOS and Windows without a shell or Node. The fake reads a scenario file from the data directory it receives in `BITWARDENCLI_APPDATA_DIR` and appends one record per start: arguments, the full environment, the working directory and whether standard input was empty. Tests check the allowlist, the session key rule and the arguments from these records. Each behavior of the fake names its evidence in the package comment: the [code notes](../research/bw-cli-code-notes-2026-11-15.md), the [live probe](../research/vaultwarden-live-probe-2026-11-14.md) or an unauthenticated run. The login tests use a fake terminal, because `go test` has none.
- `internal/profile`: temporary directories as profile location, an injected removal function, and a logout function supplied by the test. A profile that a test expects unchanged is hashed before and after.

The fake can drift from the real `bw`. The tests `TestRealBW…` in `internal/bwcli` compare the cases that need no login with the real program. They run only when `BW_TAKEOUT_REAL_BW` holds the absolute path of a `bw` executable, and report a skip otherwise. Run them by hand in the dev container:

```sh
BW_TAKEOUT_REAL_BW="$(command -v bw)" go test -count=1 -run TestRealBW -v ./internal/bwcli/
```

They are not offline. Each test creates a fresh profile, and the first start of a fresh profile sends one anonymous configuration request to `https://api.bitwarden.com` (finding 12 of the code notes). `bw` has no switch to turn this off. CI does not run them, because CI has no `bw`. Cases with a login run in the [Vaultwarden tests](#vaultwarden-tests): the interactive login through the built `bw-takeout backup`, with the address and the password typed at a pseudo-terminal. The login failure cases against a server, a wrong password and a wrong two-step code, are automated in the Vaultwarden tests; the interrupt cases are not.

| Test | Real behavior checked | Fake behavior it corresponds to |
|---|---|---|
| `TestRealBWVersionAndHash` | version line, SHA-256 of the resolved file, `data.json` created in the given directory | version line and `data.json` |
| `TestRealBWStatusWithoutLogin` | status `unauthenticated` without `lastSync` | status `unauthenticated` without `lastSync` |
| `TestRealBWNotLoggedIn` | class `not_logged_in` for sync, item list and plaintext export | failure followed by an unauthenticated status |
| `TestRealBWCleanExitInCallingEnvironment` | `BW_CLEANEXIT=true` in the calling environment does not reach `bw`, the sync still fails | exit code 0 when `BW_CLEANEXIT` is present |
| `TestRealBWLoginWithoutTerminal` | the real terminal check refuses the login with `/dev/null` on standard input | login refused by the fake terminal |

### Manual Login Exercise

The login cannot run in `go test`, because it needs a terminal and a person who types. The development tool `internal/tools/loginprobe` runs it by hand against a Vaultwarden instance with a synthetic account. It creates a profile, queries the version, sets the server, logs in, reads the status, syncs, reads the status again, logs out and tears down. It prints each step with ok or the failure class, the form of the session key, the status values, whether `lastSync` is later than the start, and the number of `user_` entries left in the data file after the logout. It never prints the session key or any text of `bw`. The logout runs after every login attempt, also a failed one, because `bw` can be logged in although the client refused its session key.

The procedure follows the [live probe](../research/vaultwarden-live-probe-2026-11-14.md). Vaultwarden runs inside the dev container on loopback, and the port is forwarded to the host. All files go to the ignored `.local/` directory. Run every command from the repository root.

**1. Fetch Vaultwarden 1.37.4.** The image index is pinned by digest. The manifest for the architecture of the container is taken from the index, and every blob is checked against its digest before it is used. Only the server binary `vaultwarden` and the directory `web-vault/` are unpacked, not the Alpine system around them. Docker is not needed.

```sh
VW="$PWD/.local/vaultwarden"
mkdir -p "$VW/blobs" "$VW/root" "$VW/data"
REPO=vaultwarden/server
INDEX=sha256:19ea2b669945d842dadc3d500f2d6a795866a003330f59a47b9634658bae98bb
ARCH=$(go env GOARCH)
TOKEN=$(curl -fsS "https://auth.docker.io/token?service=registry.docker.io&scope=repository:$REPO:pull" | jq -r .token)
fetch() {
  curl -fsSL -H "Authorization: Bearer $TOKEN" -H "Accept: $3" \
    -o "$VW/blobs/${2#sha256:}" "https://registry-1.docker.io/v2/$REPO/$1/$2" &&
  echo "${2#sha256:}  $VW/blobs/${2#sha256:}" | sha256sum -c --quiet
}
fetch manifests "$INDEX" application/vnd.oci.image.index.v1+json
MANIFEST=$(jq -r --arg a "$ARCH" '.manifests[] | select(.platform.os == "linux" and .platform.architecture == $a) | .digest' "$VW/blobs/${INDEX#sha256:}")
fetch manifests "$MANIFEST" application/vnd.oci.image.manifest.v1+json
for d in $(jq -r '.config.digest, .layers[].digest' "$VW/blobs/${MANIFEST#sha256:}"); do fetch blobs "$d" '*/*'; done
for d in $(jq -r '.layers[].digest' "$VW/blobs/${MANIFEST#sha256:}"); do
  tar -tzf "$VW/blobs/${d#sha256:}" | grep -E '^(vaultwarden$|web-vault/)' >"$VW/members" || continue
  tar -xzf "$VW/blobs/${d#sha256:}" -C "$VW/root" --no-recursion -T "$VW/members"
done
"$VW/root/vaultwarden" --version
sha256sum "$VW/root/vaultwarden"
cat "$VW/root/web-vault/vw-version.json"
```

On Linux arm64 the manifest is `sha256:c82bc74bb0a88821fd3fbce48e7867e8aca4e492e512970a309d02a629ab91d4`, the binary prints `Vaultwarden 1.37.4` and has the SHA-256 of the live probe, `ae658947f85964e934d7673d9cab4c0edbce8e6167422d6ff3b10008e125421d`, and the web vault file names version 2026.7.0. A different value stops the exercise. The line `Web-Vault Version file missing` after the version is expected, because the binary looks for the web vault in its default place.

**2. Create a certificate for `localhost`,** valid for seven days. `bw` refuses servers without HTTPS and trusts this certificate through `NODE_EXTRA_CA_CERTS`, which the tool sets from `-ca`.

```sh
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 7 \
  -subj /CN=localhost -addext subjectAltName=DNS:localhost,IP:127.0.0.1 \
  -keyout "$VW/key.pem" -out "$VW/cert.pem"
chmod 600 "$VW/key.pem"
```

**3. Start the server** in its own terminal of the dev container. Sign-ups are open, SMTP is not configured and icon downloads are off. Stop it later with Ctrl-C.

```sh
VW="$PWD/.local/vaultwarden"
DATA_FOLDER="$VW/data" WEB_VAULT_FOLDER="$VW/root/web-vault" \
ROCKET_ADDRESS=127.0.0.1 ROCKET_PORT=8087 \
ROCKET_TLS="{certs=\"$VW/cert.pem\",key=\"$VW/key.pem\"}" \
DOMAIN=https://localhost:8087 SIGNUPS_ALLOWED=true DISABLE_ICON_DOWNLOAD=true \
"$VW/root/vaultwarden"
```

Check it from another terminal with `curl -fsS --cacert "$VW/cert.pem" https://localhost:8087/alive`, which prints a time.

**4. Forward the port.** VS Code forwards port 8087 to the host when the server starts listening. Otherwise add it in the Ports view. The local address must be `localhost:8087`, because the certificate and `DOMAIN` name it. The instance is then reachable from the host only.

**5. Register the account.** The maintainer opens `https://localhost:8087` in a browser on the host, accepts the self-signed certificate, registers a synthetic account with an address under `example.invalid` and a password used nowhere else, and enables two-step login with an authenticator app. Nothing else goes into the vault. The password and the TOTP seed never go into the repository, a file or the chat.

**6. Build the tool** for the dev container and for macOS:

```sh
go build -o .local/bin/loginprobe ./internal/tools/loginprobe
GOOS=darwin GOARCH=arm64 go build -o .local/bin/loginprobe-darwin-arm64 ./internal/tools/loginprobe
```

**7. Run the five cases in a terminal of the dev container** (Linux arm64, `bw` in the npm layout). The terminal must be a real one, not the output panel of a task. Use a second terminal, because the server runs in the first. Define the call once from the repository root, then run the cases one after the other:

```sh
VW="$PWD/.local/vaultwarden"
probe() { .local/bin/loginprobe -bw "$(command -v bw)" -server https://localhost:8087 -ca "$VW/cert.pem"; }
echoed() { stty -a | tr ' ;' '\n\n' | grep -x -- '-\{0,1\}echo'; }
```

| Case | Command | What the person does |
|---|---|---|
| 1. Successful login with TOTP | `probe; echo "exit $?"; echoed` | Enter address, password and code |
| 2. Wrong password | `probe; echo "exit $?"; echoed` | Enter address and a wrong password |
| 3. Interrupt at the password prompt | `probe; echo "exit $?"; echoed` | Enter the address, then press Ctrl-C at the password prompt |
| 4. Standard input from `/dev/null` | `probe </dev/null; echo "exit $?"; echoed` | Nothing. No prompt may appear |
| 5. Standard output of the tool to a file | `probe >"$VW/probe-out.txt"; echo "exit $?"; echoed; cat "$VW/probe-out.txt"; grep -cE '[A-Za-z0-9+/]{80,}' "$VW/probe-out.txt"` | As in case 1. The prompts still appear, because they go to standard error |

`echoed` prints `echo` when the terminal echoes typed characters and `-echo` when it does not. In case 5 the `grep` counts lines that could hold a session key and must print 0.

**8. Run the two terminal-dependent cases on macOS** with the official single-file `bw`, which is not the npm package under Node, and with the tool built for darwin/arm64. Saving and restoring the terminal state uses other system calls there. In a folder outside the project, in Terminal on the Mac:

```sh
curl -fLO https://github.com/bitwarden/clients/releases/download/cli-v2026.11.2/bw-bit-macos-arm64-2026.11.2.zip
shasum -a 256 bw-bit-macos-arm64-2026.11.2.zip
unzip bw-bit-macos-arm64-2026.11.2.zip
./bw --version
```

The hash must be `845b659c61251c2b6ac88c2f9ddfe72f7d17f28a27cd4c424f0893a6aea9cbc9`, the digest that GitHub lists for this asset of the release `cli-v2026.11.2`. The single-file zips carry `bw-bit-` (with the Bitwarden-licensed additions) or `bw-oss-` in their name; the exercise uses the `bw-bit-` build. Copy `.local/bin/loginprobe-darwin-arm64` and `.local/vaultwarden/cert.pem` from the dev container into the same folder. Then check the forwarded port with `curl -fsS --cacert cert.pem https://localhost:8087/alive` and define the call:

```sh
probe() { ./loginprobe-darwin-arm64 -bw "$PWD/bw" -server https://localhost:8087 -ca "$PWD/cert.pem"; }
echoed() { stty -a | tr ' ;' '\n\n' | grep -x -- '-\{0,1\}echo'; }
```

Run case 1 and case 3 of the table above. The other three cases do not depend on the platform and are not repeated. Do not run the macOS cases when the login fails in the dev container.

**What to record.** For each run: the system, the case, every line the tool printed, the exit status, the output of `echoed`, which prompts appeared, and anything unexpected on the terminal. Once per system: the output of `bw --version`, the SHA-256 of the resolved `bw` file (`sha256sum "$(readlink -f "$(command -v bw)")"` in the dev container, `shasum -a 256 bw` on macOS), `go version`, the operating system version (`uname -a`, `sw_vers` on macOS), and whether the probe left its profile behind (`ls -d "${TMPDIR:-/tmp}"/bw-takeout-loginprobe-*` should find nothing). Once for the server: the Vaultwarden version, the web vault version and, if the web vault shows them, the number of device entries of the account after all runs. Never record the session key, the password, the code, the TOTP seed or text that `bw` wrote to the terminal beyond the prompt names.

**9. Clean up.** Stop the server with Ctrl-C, remove `.local/vaultwarden` and `.local/bin/loginprobe*` in the dev container, remove the folder on the Mac, and delete the entry of the synthetic account from the authenticator app.

The result is in the [login exercise of 15 November 2026](../research/login-exercise-2026-11-15.md).

## Collection Tests

`internal/collect` has two layers of tests:

- **Unit tests** run the collection against an in-memory vault. It answers each call from a queue per method, records the calls, and reports a call without a queued answer as a test failure. The clock is fixed with a sub-millisecond part, and the wait before a retry records its duration and returns at once. They cover every scenario of the spec, every row of the failure classification table, the millisecond precision of the freshness check, a failure of each of the four document commands, and the clearing of documents and attachment content.
- **Integration tests** named `TestIntegration…` start the real `bwcli.Client` against the fake `bw` of `internal/bwcli/bwclitest`, with the documents and attachments of the intact `capturetest` fixture as answers. `TestMain` builds the fake once per package run. They log in through a fake terminal, run the snapshot, `archive.NewWriter`, the attachments, `verify` and `publish.Publish` to a published generation, and open it again with `archive` and the test identity.

A retry of a download with a later success is covered at unit level only. The fake can answer a command differently per start (`Behavior.First`), which the collection tests do not use.

Evidence level: mock. That `list`, `export` and `get` start no sync of their own comes from the [code notes of 17 November 2026](../research/bw-cli-code-notes-2026-11-17.md), not from a run.

## Backup Run Tests

`internal/run`, `internal/report`, `internal/offline`, `internal/printable` and the `backup` subcommand of `cmd/bw-takeout` are tested in three layers.

- **Run tests** in `internal/run` start `run.Run` with the real `bwcli.Client` against the fake `bw` of `internal/bwcli/bwclitest`, which `TestMain` builds once per package run. The tests are in the external package `run_test`, so that they can wire the run through `report` as the command does. `export_test.go` exposes a few internals: a hook that sees the snapshot, to check that its four documents are wiped, the logout limit a run uses, and the logout of a run with the causes that end its context, to check each reason of a failed logout.
  - A `profile.Store` on a temporary location opens the profile. Its `Created` hook writes the scenario into each new or replaced data directory, and a reused one gets the scenario of its run. Its `RemoveAll` hook moves the record file of the fake out of a profile before the removal, so that the records of all runs survive. The tests check whether the profile directory is kept or removed.
  - The terminal is a fake `bwcli.Terminal`, the login reads from the null device, and its standard error is a file. A test of the question after a refused login gives a pipe with the answers as standard input instead, and counts the questions in that file.
  - Signals are a channel that the test writes to. A test sends a signal once the record file shows that the command it wants to interrupt started, or from a hook in the progress recorder or in a publisher that wraps `publish.Publisher`. The hooks place a signal after a failed version query, after the downloads, between the write function and the commit, and between `Publish` and teardown.
  - The clock is fixed, waits between download attempts return at once, and the logout limit is injected: 200 ms in the test of a hanging logout, with a separate test that the default is 10 s.
  - Documents and attachments come from `capturetest`. Every fake command except the login writes a sentinel to standard error.
  - The target is hashed before and after where it must stay untouched. `TMPDIR`, `TMP` and `TEMP` point at an empty directory that must stay empty.
  - A profile directory that cannot be removed is made with a missing write permission on Unix and a file held open inside it on Windows.
- **Report tests** in `internal/report` render synthetic outcomes: a golden test of the example report, the ending lines of each kind of run, and a table test of `ExitStatus` over every row of the exit status table.
- **Command tests** in `cmd/bw-takeout` run the built binary with a search path that holds no `bw`, user cache directories that must stay empty and a user configuration directory of their own. They cover the usage errors of `backup` and `backup-standalone`, the checks before the first process, the header and the summary of a call, the signals the command subscribes to, and a comparison of the flags in the usage texts with the [usage page](../user/usage.md).

The command `go test -race -count=20 -run 'Interrupt|Terminate|BWEnds' ./internal/run/` repeats the interrupt tests twenty times with the race detector; they pass in the dev container.

The fake ends a command only when it is stopped or when its answer is written, so a `bw` that ends on its own while the run handles an interrupt is placed by a hook, not by timing. The interrupt path of the real `bw` on Windows, where the console sends the interrupt to `bw` as well, is untested.

Evidence level: mock.

### Manual Backup Exercise

The backup needs a terminal and a person who types, so it cannot run in `go test`. This exercise runs `bw-takeout backup` by hand against the Vaultwarden instance of the [login exercise](#manual-login-exercise), with a synthetic account. It runs the whole backup against a real server, measures how long the logout takes and checks whether an archived item with an attachment reaches the generation. All files go to the ignored `.local/` directory. Run every command from the repository root in a real terminal of the dev container.

**1. Start the server.** Follow steps 1 to 4 of the login exercise: fetch Vaultwarden 1.37.4, create the certificate, start the server and forward port 8087.

**2. Prepare the account** in the web vault at `https://localhost:8087` on the host. Use a synthetic account with an address under `example.invalid`, a password used nowhere else, and two-step login with an authenticator app. The account of the login exercise can be reused. The vault holds exactly:

- a login item with a passkey,
- a login item with one attachment,
- an archived login item with one attachment.

The web vault cannot create a passkey by hand, so the first item is imported. The following commands write an import file in the Bitwarden JSON format with one login item and one passkey. The key is generated on the spot and exists only in `.local/` and in the synthetic vault:

```sh
EX="$PWD/.local/backup-exercise"
mkdir -p "$EX"
KEY=$(openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 | openssl pkcs8 -topk8 -nocrypt -outform DER | basenc --base64url -w0 | tr -d =)
CRED=$(cat /proc/sys/kernel/random/uuid)
HANDLE=$(head -c 16 /dev/urandom | basenc --base64url -w0 | tr -d =)
jq -n --arg key "$KEY" --arg cred "$CRED" --arg handle "$HANDLE" '{encrypted: false, folders: [], items: [{
  type: 1, name: "exercise passkey", favorite: false, reprompt: 0,
  login: {username: "exercise", password: null, totp: null, uris: [{uri: "https://passkey.example.invalid", match: null}],
    fido2Credentials: [{credentialId: $cred, keyType: "public-key", keyAlgorithm: "ECDSA", keyCurve: "P-256",
      keyValue: $key, rpId: "passkey.example.invalid", userHandle: $handle, userName: "exercise", counter: "0",
      rpName: "Exercise", userDisplayName: "Exercise", discoverable: "true", creationDate: "2026-11-18T00:00:00.000Z"}]}}]}' \
  >"$EX/import.json"
head -c 20000000 /dev/urandom >"$EX/attachment-personal.bin"
head -c 20000000 /dev/urandom >"$EX/attachment-archived.bin"
```

In the web vault, import `import.json` with the format "Bitwarden (json)" and check that the item shows a passkey. Create the second and the third login item by hand and add `attachment-personal.bin` to the second and `attachment-archived.bin` to the third. Then archive the third item. The attachments are random bytes of 20 MB each, so that a download takes long enough to be interrupted. Record whether the import kept the passkey and whether the web vault offered the archive action. Then delete `import.json`.

**3. Create the key pair and build the command:**

```sh
EX="$PWD/.local/backup-exercise"
mkdir -p "$EX/target" "$EX/target-redirected" "$EX/target-interrupted"
age-keygen -o "$EX/identity.txt"
age-keygen -y "$EX/identity.txt" >"$EX/recipients.txt"
go build -o .local/bin/bw-takeout ./cmd/bw-takeout
GOOS=darwin GOARCH=arm64 go build -o .local/bin/bw-takeout-darwin-arm64 ./cmd/bw-takeout
backup() { .local/bin/bw-takeout backup-standalone --server https://localhost:8087 --ca "$PWD/.local/vaultwarden/cert.pem" --recipients-file "$EX/recipients.txt" --target "$1"; }
```

**4. Run the three backups** one after the other. Each run asks for the address, the master password and the code at the terminal.

| Run | Command | What the person does |
|---|---|---|
| 1. Output on the terminal | `backup "$EX/target"; echo "exit $?"` | Enter address, password and code |
| 2. Output redirected | `backup "$EX/target-redirected" >"$EX/report.txt"; echo "exit $?"; cat "$EX/report.txt"` | As in run 1. The prompts still appear, because they go to standard error |
| 3. Interrupt during the attachments | `backup "$EX/target-interrupted"; echo "exit $?"; ls -A "$EX/target-interrupted"` | As in run 1, then press Ctrl-C once after the line `Attachments: 2 planned` and before the report ends |

Run 3 must end with exit status 1, print the interrupt message on standard error and leave `target-interrupted` empty. If the downloads finish before Ctrl-C, record that and repeat the run with larger attachments.

**5. Check the generations offline:**

```sh
for g in "$EX"/target/bw-takeout-* "$EX"/target-redirected/bw-takeout-*; do
  .local/bin/bw-takeout verify --identity "$EX/identity.txt" "$g"; echo "exit $?"
  age -d -i "$EX/identity.txt" "$g/vault.tar.age" | tar -t | grep '^attachments/'
done
ls -A ~/.local/state/bw-takeout/profiles
```

The `tar -t` line lists entry names only, which hold IDs, and writes nothing to disk. It shows whether the attachment of the archived item is in the generation. The profile location holds the kept profile of the server and its lock file and nothing else; on macOS it is `~/Library/Application Support/bw-takeout/profiles`.

**6. On macOS, if possible,** repeat runs 1 and 3 with the official single-file `bw` of the pin, 2026.11.2, and `bw-takeout-darwin-arm64`, as in step 8 of the login exercise, with `--bw "$PWD/bw"`, and the generation of run 1 checked with `verify`.

**What to record.** For each run: the system, the run, the full report (it holds no vault content), the exit status, the messages on standard error other than the prompts of `bw`, and anything unexpected on the terminal. Once per system: the `bw` line and the `bw version` line of the report, `go version` and the operating system version. From the report of each run: the logout line with its duration. From step 5: the output of `verify`, the attachment entries, and whether the attachment of the archived item is among them. From the web vault after all runs: the number of device entries of the account. Never record the password, the code, the TOTP seed, the identity, the session key, the archive or text that `bw` wrote beyond the prompt names. The result goes into a dated note under `docs/research/`, as the [backup exercise of 18 November 2026](../research/backup-exercise-2026-11-18.md).

**7. Clean up.** Stop the server, remove `.local/backup-exercise` and `.local/bin/bw-takeout*`, remove the folder on the Mac, and delete the entry of the synthetic account from the authenticator app.

## Crash Dump Tests

`internal/crashdump` is called first in the checks of `internal/run`.

- **Seams of `crashdump`.** Unexported variables hold the system calls: setting and reading the core file size limit on Unix, and setting and reading the dumpable mark on Linux. The unit tests replace them and cover a failed set, a failed read, a soft or a hard limit that reads back as 1, a failed dumpable set and a dumpable read-back of 1, each mapped to its error, and check that no error text holds a number or a path. No unit test calls the real functions in the test process.
- **Re-executed children.** The real `crashdump.Limit` runs only in a child of the test binary, as in `internal/publish/kill_test.go`, so that the test process keeps its own limits. `TestRealLimit` starts `TestRealLimitHelper`, which calls `Limit` and prints the core limits and, on Linux, the dumpable value it reads afterwards. The parent checks `core 0 0` and `dumpable 0` and that its own limits did not change. In `internal/run`, `TestBWInheritsTheLimit`, `TestRunProcessNotDumpable` and `TestLimitSetBeforeTheFirstBWProcess` start `TestCrashDumpHelper`, which runs one backup with a nil `LimitCrashDumps`, so with the real function, against the fake `bw` of the parent. The helper prints the core limit of each record of the fake and its own limits after the run, and returns so that its temporary directories are removed. The parent gives it a temporary directory of its own and checks that it is empty afterwards.
- **In-process run tests.** `newEnv` injects a recording `LimitCrashDumps`, which returns the protection of the platform or an injected error, so that no in-process test lowers the limits of the test binary. `cmd/bw-takeout` runs the built binary in its own process.
- **Record of the fake.** `bwclitest.Record.CoreLimit` holds the soft and the hard core limit the fake saw at its start. It is nil on Windows.
- **Windows.** `crashdump.TestLimitOnWindows` and `run.TestRunOnWindows` check the stub in the Windows CI job. The real-path tests skip there with a reason, and `.github/expected-skips.txt` lists them.

Evidence level: mock, with the real system calls on Linux in the dev container. macOS and Windows run in CI only.

**Manual check of a pipe handler.** On a Linux host whose `core_pattern` pipes to systemd-coredump, run a helper that lowers the limits like the run, aborts with SIGABRT, and then `coredumpctl list`: it shows whether a core was stored, once with only the core limit and once with the dumpable mark as well. This check has not run, because no such host was available, so the [security page](../user/security.md#swap-hibernation-and-core-dumps) says only that such a handler decides on its own and that the common handlers were not checked.

## Vaultwarden Tests

`internal/e2e` is an end-to-end suite that runs the built `bw-takeout` against a live Vaultwarden server with a synthetic account. No person is needed. Every file is a test file behind the build tag `vaultwarden` and builds on Linux only, so `go test ./...`, `go vet ./...` and the skip report do not see the package. `checks.yml` runs `go vet -tags vaultwarden ./...` on every change, so that the tagged code still compiles.

Run it in the dev container from the repository root:

```sh
go test -count=1 -tags vaultwarden -v ./internal/e2e/
```

The suite needs the tools of `mise.toml` and the npm `bw` of `mise run setup`, as installed in the dev container, and network access, and nothing else. A run contacts Docker Hub to fetch the pinned Vaultwarden image, and `https://api.bitwarden.com` once for each new `bw` profile (finding 12 of the [code notes](../research/bw-cli-code-notes-2026-11-15.md)). The workflow `vaultwarden.yml` runs the same task, `mise run vaultwarden`, with the tools of `mise.toml` on a Linux amd64 runner (`ubuntu-24.04`), started by hand ([integration notes](integrations.md#continuous-integration)).

**What the suite does.** It fetches the image index by its pinned digest from the Docker Hub registry with an anonymous token, checks the SHA-256 of every blob it downloads, selects the manifest of the running architecture and compares it and the server binary with the table in `fetch_test.go` ([pins](integrations.md#vaultwarden-test-server)). Only the file `vaultwarden` is unpacked. Downloads are cached by digest under `.local/vaultwarden-cache/sha256/` and checked again on every use, so a damaged file is fetched anew. Remove the directory to force a new download. Each scenario then starts its own server on loopback with TLS, a certificate created in Go and the web vault off, registers an account over the HTTP API with keys the test derives itself, seeds the vault through the official `bw` in a separate seed profile (four items: a login with a P-256 passkey, a login "e2e passkey P-384" with a P-384 passkey and `"httpAuthenticationEnabled": true`, both from one import file, a login with an attachment and an archived login with an attachment; the seed logs, by key names and counts only, how many logins of each export carry `httpAuthenticationEnabled` and how many passkeys of the plaintext export declare P-384), enables two-step login through the API where the scenario needs it (after seeding, with the secret recorded for the log check), and runs `bw-takeout backup` under a pseudo-terminal whose reader answers the prompts `Email address`, `Master password` and, for an account with two-step login, `Two-step login code`. It also knows the question of `bw-takeout` after a failed login, `Login failed. Try again?`, which it answers each time it appears; the prompts of `bw` that follow the question are then answered again. The answer `ctrlC` presses the interrupt key: it is typed alone, without a carriage return. An answer is a function that the reader calls once, when the prompt first appears, so a code is computed at that moment and never stored. The code follows the replay rule of the server: it is the code of the step `max(current step, last used step + 1)`, because the server accepts a code only for a step later than the last used one, the code of the activation included, and allows one step of drift. When the prompt appears in the step of the activation, the code of the next step is typed. The test never waits for a step boundary. An error of an answer function fails the run and names only the prompt.

**Key check of the exports.** The product does not compare export keys ([ADR 0007](../decisions/0007-bw-versions.md)); the suite does. After the backups of `TestIntactVaultIsVerified`, `TestOrganizationBackupIsVerified` and `TestTwoAccountsInOneCall`, `wantKnownExportKeys` in `exportkeys_test.go` decrypts the generation and walks the plaintext and the encrypted export and, in the organization scenario, the two exports of the organization. It fails with the entry, the key path and the number of items, folders or collections that carry it for every key that its known sets do not hold. The sets are the union of the keys of the export models of `bw` 2026.10.1, 2026.11.1 and 2026.11.2 ([code notes of 19 December 2026](../research/bw-cli-code-notes-2026-12-19.md#export-keys)). A new key of a pinned `bw` therefore fails the suite when the pin moves, and the change that moves the pin extends the sets after reading the code notes of the new version. The value of an unknown key is not walked, a known key with a value of another type is not walked, and an absent known key is no failure. Limit: only the keys that the seeded items write are exercised, that is logins with uris and passkeys, one archived item and the organization items. The sets of cards, identities, notes, SSH keys, bank accounts, licenses, passports, custom fields and password history are never met by a live export, so a new key there is found by the code notes, not by the suite.

| Test | What it asserts |
|---|---|
| `TestFetch…`, `TestVaultwardenFromDockerHub` | On a test registry: the binary of each architecture is unpacked; a blob with a wrong digest fails and is not cached; a manifest or a binary that differs from the table fails with a message naming the architecture; an unknown architecture fails without a request; a damaged cache is fetched anew; a valid cache needs no request. The binary from Docker Hub, or the cache, has the SHA-256 of the table for the running architecture |
| `TestExportKeys…` | The walk of the key check: an unknown key at document level, on an item, in a passkey, in a folder and in a collection is reported with its path and count; every known key of each document form passes, also `data` of a blob item and `key` of a legacy item; the value of an unknown key and a known key with a value of another type are not walked; an absent known key is no failure |
| `TestServerStartsAndStops` | `/alive` answers over TLS with the test certificate; after the stop the process is gone and the port is free |
| `TestEncStringForm`, `TestAccountKeysDecryptWithDerivedKeys` | The EncString has the form `2.<iv>\|<ct>\|<mac>` with a 16-byte IV, a wrong MAC key fails, and the wrapped user key and private key decrypt with the derived keys |
| `TestKnownAnswer…` | PBKDF2, HKDF and the master password hash give the values of the unit tests of the Bitwarden SDK (`bitwarden/sdk-internal`, commit `c5c08aeb`) |
| `TestRegistrationRequestBody`, `TestRegistrationOnServer` | The fields of both registration calls, no field holds the password, and both calls succeed on the server |
| `TestCipherPutReplacesKeyValue` | Vaultwarden accepts a `PUT` of a cipher with a replaced `keyValue`, and a second `GET` returns the new value |
| `TestTOTPKnownAnswers`, `TestTOTPKeyDecoding` | The test's TOTP function gives the SHA-1 vectors of RFC 6238, Appendix B, reduced to their last 6 digits; a key of 32 base32 characters without padding decodes to 20 bytes, and a key of another length is refused |
| `TestTwoStepEnrollment` | On a started server, `get-authenticator` and `authenticator` enable two-step login with a code for the current step, and a password grant without a code fails with "Two factor required." and lists exactly provider `0`, the authenticator |
| `TestSeedVault` | The seed `bw` shows 3 items in `list items`, 1 in `list items --archived` (the fourth seeded item), 4 items with 2 passkeys in the plaintext export, and the seed profile and the import file are gone afterwards |
| `TestPrompts…` (with `TestPromptsAnsweredAgainAfterAHeader`: the header of the next account is recorded and the prompts of its login are answered again), `TestCodeAnswerComputedWhenPromptAppears`, `TestFailedAnswerNamesOnlyThePrompt`, `TestUnknownPromptFails`, `TestPromptTimeLimitFails` | With a child program built in the test: both prompts are answered; the answer function of a third prompt `Two-step login code` runs once, only after the first two prompts were answered, and its text arrives in the child; an answer function that returns an error fails the run and the message names the prompt but not the error or any answer; an unknown prompt (`Security question`) and the time limit fail; the message names the prompts but no answer; the question after a failed login is answered by its name, and the prompts that follow it are answered again |
| `TestNextCodeFollowsReplayRule` | With a fixed clock: in the step of the activation the code of the next step is typed, in a later step the current one, and two calls in the same step give two different, increasing steps |
| `TestRedactAddressInVerifyOutput`, `TestProfileLocationHoldsTheKeptProfile`, `TestPackageFilesAreTaggedTests` | The address in the output of `verify` is replaced before it is logged; the profile location under the temporary `XDG_STATE_HOME` must exist after a run and hold exactly the kept profile of the server and its lock file, and nothing may be created under the temporary `XDG_CACHE_HOME`; every Go file of the package outside `testdata` is a test file with the build constraint. The pseudo-terminal tests build the prompt child from `testdata/promptchild` |
| `TestWrongPasswordFailsLogin` | An account with two-step login, no seeded vault, a wrong master password of the same form as the right one: `bw` shows exactly `Email address` and `Master password`, then the question appears once and is answered with `n`, no `Login:` line, exit status 1, `Generation:  none published`, a `Failed:` line that starts with `login:`, a `Logout:` line that starts with `not needed (`, the last line `Profile:     kept`, an empty target and the kept profile in the profile location, within `loginFailureLimit` of 90 seconds |
| `TestWrongTwoStepCodeFailsLogin`, `TestWrongCodeIsWrongByConstruction` | The same assertions with the right password and a wrong code, with `bw` showing the three prompts in order before the question. The wrong code is the code of a step 100 steps before the current one, moved back while it equals the code of one of the three steps the server accepts or of the last used step. The unit test checks this for 2000 clock positions |
| `TestCtrlCAtAPromptEndsTheRun` | An account with two-step login, no seeded vault, Ctrl-C at `Email address`, at `Master password` and at `Two-step login code`, one run each. No question follows, `Failed:      login: bw login failed: exit` without an exit code, no `Login:` line, and otherwise the assertions of `TestWrongPasswordFailsLogin` |
| `TestSecondLoginAttemptSucceeds` | A seeded account with two-step login, a wrong master password, an empty line at the question, then the right password and code. The prompts are `Email address`, `Master password`, the question, `Email address`, `Master password`, `Two-step login code`, in this order. Exit status 0, the verdict `verified`, `Login:       2 attempts`, exactly one generation in the target, the last line `Profile:     kept`, the kept profile in the profile location, and one device more on the server than before the run |
| `TestIntactVaultThroughTheConfigurationFile` | The intact scenario through the configuration file, as `backup --config <file> home`. The file holds `server`, `ca`, `bw` and a relative `recipients-file` in `[defaults]`, and the address of the test account and the target in the account section. `bw` shows only `Master password` and `Two-step login code`, no prompt for the address. The report names the file in `Config:`, the account name in `Account:` and the resolved recipients file, then the address after the sync. Otherwise the assertions of `TestIntactVaultIsVerified`, and `bw-takeout verify` names the address of the file |
| `TestIntactVaultIsVerified` | Two-step login is enabled through the API after seeding, `bw` shows exactly the prompts `Email address`, `Master password` and `Two-step login code`, in this order. Exit status 0, the verdict `verified`, exactly one generation in the target and no partial one, `bw-takeout verify` exits with 0, the generation holds both seeded attachments with their SHA-256, the archived item's attachment among them, and exactly the two passkeys with the seeded credential IDs, P-256 and P-384, no export key outside the known sets, and the profile location holds the kept profile |
| `TestTamperedPasskeyFails` | The account has no two-step login, and `bw` shows only `Email address` and `Master password`. After the encrypted `keyValue` of the P-256 passkey is replaced through the API with a well-formed ciphertext under a foreign key, while the P-384 login stays intact: exit status 1, `Generation:  none published, the verdict is failed`, the finding `failed passkey_count_mismatch` for the passkey item with `expected=1 found=0` as the only failed finding, the finding `unverified document_decryption_errors` for the plaintext export with a count of at least 1, an empty target and the kept profile in the profile location |
| `TestOrganizationSetup` | The organization setup below: as the admin, assigned to C1 only, `bw list items` shows the items of C1 and C2 and not the item in the trash, and `bw list organizations` shows the organization with type 1 (admin) and status 2 (confirmed) |
| `TestOrganizationBackupIsVerified` | The admin backs up with `--organization`: exit status 0, the verdict `verified`, the setup line `Organizations:` with the ID, `verify` exits with 0 and prints the organization with 2 items, both organization documents in the generation, each holding exactly the two seeded items and not the item in the trash, an empty personal export, both attachments with their SHA-256, no key of the personal or the organization exports outside the known sets, and the kept profile in the profile location |
| `TestOrganizationRoleIsRefused` | The user backs up with `--organization`: exit status 1, the line `Failed:      snapshot: organization <id>: the account is neither owner nor admin`, an empty target and the kept profile in the profile location. A shim around `bw` records every argument list: `list organizations --raw` is started and no `export --organizationid` |
| `TestTwoBackupsKeepOneDevice` | Two backups of one seeded account without two-step login, the second in the state directory of the first. Both exit with status 0 and the verdict `verified`; the first report names the profile as `new`, the second as `reused`, and the last line of the second is `Profile:     kept`. The device list of the account, read over the API with `GET /api/devices`, holds after each run exactly one device more than before the first run, the same one, and not that of the seed profile or of the API login, which were listed before. The profile location holds the kept profile and its lock file |
| `TestProfileLeftLoggedInByAKilledRun` | A first backup of one seeded account keeps its profile; the test then logs in with the real `bw` in the data directory of that profile (`BITWARDENCLI_APPDATA_DIR`, the password from an environment variable, the session key never printed) and leaves it logged in, as a killed run would. A second backup in the same state directory exits with status 0 and the verdict `verified`, its setup line ends in `(replaced, the kept profile could not be used, the server will list a new device)`, its last line is `Profile:     kept`, the profile location holds the kept profile and its lock file, and the device list over `GET /api/devices` holds exactly one device more than after the first run |
| `TestTwoAccountsInOneCall` | Two seeded accounts of one server, both with two-step login, in one call of `backup --config <file>` without names, from a file with `[account.home]` before `[account.club]`. The terminal shows `Account 1 of 2`, `Master password`, `Two-step login code`, `Account 2 of 2`, `Master password`, `Two-step login code`, in this order, and no prompt for an address. Each header precedes the setup lines of its account in the report, the second account names the profile as `reused`, the summary names both as `verified` with a generation in their own target, and the call exits with status 0. Each target holds one verified generation with every seeded attachment and both seeded passkeys, and `verify` names the address of its account, and no export key outside the known sets. The device list of each account, read over an API session taken before two-step login was enabled, holds one device more after the call than before it. This server allows a burst of 100 logins (`LOGIN_RATELIMIT_MAX_BURST`), because the preparation of two accounts and the call exceed the default of 10 per minute; the other scenarios keep the default |
| `TestCtrlCAtAPromptEndsTheCall` | Two registered accounts of one server without a vault, in one call of `backup --config <file>`, and Ctrl-C at the `Master password` prompt of the first. The terminal shows `Account 1 of 2` and `Master password` only, the call exits with status 1, the report names `Failed:      login: bw login failed: exit`, holds no header of the second account and names it `not started` in the summary, standard error holds no line `Interrupted.`, both targets stay empty and the profile is kept |

**Organization scenario.** Three tests rebuild the setup of the [organization spike](../research/organization-export-spike-2026-11-21.md). Each registers an owner, an admin and a user. As the owner, the test creates an organization over the API with a new 64-byte organization key, wrapped for the owner's public key as an EncString of type 4 (RSA-OAEP with SHA-1), a new RSA key pair of the organization and the default collection C1, then creates C2, invites the admin (type 1) and the user (type 2) with `accessAll: false` and C1 as their only collection, and confirms both with the organization key wrapped for each. Without SMTP the invited accounts are accepted at once. Through the owner's `bw` it then creates one login in C1 and one in C2, each with an attachment of 64 KiB of random bytes, and a third login in C1 that it deletes to the trash. The organization key and the organization's private key are recorded for the log check, like every password and session key.

**Failure scenarios.** The two login failure scenarios register an account, enable two-step login and run the backup without seeding, because the run ends before the first document. They answer the question after the failed login with `n`. They assert what the `backup-run` spec promises after a refused login. The class after `login:` is logged, not asserted. The `Logout:` line must start with `not needed (`: `bw` holds no access token after a refused login, so it refuses the logout, and the status query that follows reports unauthenticated, as the [code notes of 6 December 2026](../research/bw-cli-code-notes-2026-12-06.md) show. A limit of 90 seconds (`loginFailureLimit`) ends a run in which `bw` would ask again after a wrong answer. If that happens, the test is not changed to answer twice, because a product that waits for a person who is not there is a question for the product.

**Output hygiene.** The password, the wrong password, the TOTP secret, the addresses and the seed session key live in memory and in temporary files with mode 0600. `TestMain` copies the test log on its way to standard output and searches it after the run for every recorded password, address, TOTP secret and session key and for any text of the session key form, which also covers the session key of the product that the test never sees. A hit fails the run and names only the kind of value; `TestLogCheckFindsRecordedValues` checks that the log check finds a recorded value and text of the session key form. No output of `bw` is printed. The report is logged with the address replaced by `<address>`, because the report names the account.

**Evidence level:** automated end-to-end, Vaultwarden only. It is the first test of the verdict rules against a live capture whose inventory is known from outside the CLI.

**Not covered:** macOS and Windows (Vaultwarden publishes Linux images only), Bitwarden Cloud, a second two-step login inside one run, the remember token, recovery codes, blob-format items (`bw` 2026.10.1 wrote legacy items against Vaultwarden), a lapsed premium and the archive filter (Vaultwarden 1.37.4 reports premium for every user), a deleted or corrupted attachment file on the server, an interrupt during a live backup, including one at the question after a failed login, and of organizations: custom roles, organization items in blob format or with passkeys, decryption error lines on an organization export, an organization that changes during a run, and the managed-collections export. The [manual login exercise](#manual-login-exercise) and the [manual backup exercise](#manual-backup-exercise) stay for macOS and the interrupt cases.

## Version and Release Tests

`internal/version` reads the version from the build information of the binary. Its function `version.Replace` swaps that information in tests of other packages, so that a run, the report and `--version` can be tested with a tagged version, a pre-release, a development build and a build without a commit. No test runs in parallel, which this swap needs. `internal/tools/repocheck` tests the form of the changelog, the release tag, the release notes and the notices.

## Cloud and Windows Exercise

The exercise answers two criteria for `v0.1.0` in [releases](releases.md#criteria-for-v010): a backup run against Bitwarden Cloud with a release candidate, and a test with the real `bw` on Windows. It is manual because the account is the maintainer's private one and stays out of CI, and because the master password and the two-step code are typed at the prompts of `bw`. The development tool `internal/tools/cloudcheck` does everything else ([design](../superpowers/specs/2026-12-14-cloudcheck-design.md)).

It runs `bw-takeout backup-standalone` twice against the server with a throwaway age key, then `bw-takeout verify` on both generations, and prints a record with a table of checks on standard output. The reports of the runs appear on standard error. The record holds no account address, account ID, path or item ID, and `cloudcheck` stores and types no credential. The generations, which hold the whole vault, are removed at the end unless `-keep` is given.

```sh
cloudcheck -takeout <bw-takeout> -bw <bw> -email <address> [-expect-items 4 -expect-attachments 2] [-interrupt]
```

- `-expect-items` and `-expect-attachments` name the counts of the vault. The vault of the [Cloud spike](../research/bitwarden-cloud-spike-2026-12-06.md) held four items and two attachments. Without them the run still checks that both rounds agree.
- `-interrupt` adds a third round: type the password and the code, then press Ctrl-C right after the code, while the run works. The check expects exit status 1, the interrupt message, a logout line and no published generation.
- `-server` names another server, for example `https://vault.bitwarden.eu`. The default is `https://vault.bitwarden.com`.

**What is checked.** For each round: exit status 0, verdict verified with no finding, all attachment downloads ok, logout ok, and `verify` intact with the same version and counts. Warnings are listed in the record and do not fail a check, because they never change the verdict ([ADR 0007](../decisions/0007-bw-versions.md)). Across the rounds: round 2 reports the profile as `reused`, both rounds agree on the counts, the version is a release candidate, and the expected counts hold.

**What stays manual.** Typing the password and the code in each round. Counting the device entries of the account in the web vault under Settings, Security, Devices before and after: one new entry is expected for the whole exercise, none for round 2. Pressing Ctrl-C in the optional round.

**Preparation.** Build `bw-takeout` from the tag of the candidate with `CGO_ENABLED=0` for the system under test, because no Windows archive exists yet, and `cloudcheck` from the same branch. Use the official single-file `bw` of the version in [integrations](integrations.md#tested-bw-versions); it is the case that [limitations](../user/limitations.md#using-bw) call untested on Windows. The system needs no Go and no `age`.

A result goes into a dated note under `docs/research/` with the record that `cloudcheck` printed, the version of `bw`, the system and the device counts that the maintainer read, as the [exercise of 19 December 2026](../research/cloud-windows-exercise-2026-12-19.md).

## Skip Report

A skipped test is not a passed test. The program `internal/tools/skipreport` reads the output of `go test -json`, echoes it, and lists every skipped test with its reason. It exits with status 1 when a test failed or when a test was skipped that the list of expected skips does not allow for the platform. Run it the same way locally and in CI:

```sh
go test -count=1 -json ./... | go run ./internal/tools/skipreport
```

Use `bash` with `-o pipefail`, so that a failing `go test` fails the pipe. The table goes to the job summary when `GITHUB_STEP_SUMMARY` is set and to standard output otherwise. Only the standard library is used, and no other package imports the program.

`.github/expected-skips.txt` lists the allowed skips, one per line: platform (`linux`, `darwin`, `windows` or `*`), package, test name, then `#` and the reason. An entry allows a skip and does not require it; entries that did not skip are shown as information. An entry also covers the subtests of its test. A malformed line or a line without reason stops the program with status 2.

Rule for a new entry: it needs a reason that holds in review, for example a platform limit named in a spec or a non-goal. A test that should run, such as `TestRecoveryWithStandardTools`, stays off the list, so that a missing tool fails the run instead of hiding.

## Race Tests

The step with the race detector in `ci.yml` runs on `ubuntu-24.04` only; vet and the tests with the skip report run on all three runners. A passing `test` job on macOS or Windows therefore includes no race tests. `TestWorkflowStructure` checks the condition.

Reason: the platform-specific code holds no concurrency of its own. It is the process group and the interrupt signals in `internal/bwcli`, the directory flush and the rename retry in `internal/publish`, and the name comparison of environment variables in the fake `bw`. All of it runs sequentially. The goroutines and the shared state are in code that is the same on every platform, and the race detector judges happens-before relations, not the memory model of the hardware. Running it on macOS and Windows as well would repeat the Linux check at a higher cost. The remaining gap: a race that only a platform-specific timing makes visible is not looked for there. Before a review, `go test -race ./...` in the dev container stays the rule, see [getting started](getting-started.md).
