# Releases

The license is settled: MIT, with Georg Lutz as copyright holder, see [LICENSE](../../LICENSE).

## Third-Party Notices

Every binary contains the Go standard library and runtime and the modules it links, each under its own license. [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md) holds the name, the version and the full license text of each: the Go standard library (three-clause BSD license of the Go authors), age (`filippo.io/age`), `filippo.io/hpke`, `github.com/BurntSushi/toml`, `github.com/adrg/xdg`, `golang.org/x/crypto`, `golang.org/x/sys` and `golang.org/x/term`. The Go standard library and the five `filippo.io` and `golang.org/x` modules are under three-clause BSD licenses, `github.com/BurntSushi/toml` and `github.com/adrg/xdg` under the MIT license. `filippo.io/hpke` came with age 1.3. `golang.org/x/term` is a direct dependency for terminal detection and for restoring the terminal state around the login. `github.com/BurntSushi/toml` reads the configuration file, and `github.com/adrg/xdg` finds the user directories of the platform.

The file is generated, never edited: `mise run notices` writes it from the modules that `go list -deps` names for the command on `linux/amd64`, `linux/arm64`, `darwin/arm64` and `windows/amd64`, and the Go license from the toolchain that builds. `mise run notices-check`, part of `mise run lint`, fails and names the module when a linked module is missing, its version differs from `go.mod` or its license text differs. A pull request that changes a dependency, also one of Dependabot, therefore fails the `Checks` workflow until `mise run notices` ran and its result was committed. Every release archive ships the file next to the executable and [LICENSE](../../LICENSE).

No product artifacts exist yet. Before a first release, document platform tests, the offline read test, known limitations and the verified bw version. Distribution and signing are open.

Before a release, start the workflow `Vaultwarden` ([`vaultwarden.yml`](../../.github/workflows/vaultwarden.yml)) by hand on the release commit and require it to pass. It runs the [Vaultwarden tests](testing.md#vaultwarden-tests) against a live server on Linux amd64. Record the run in the test strategy with the commit, the duration and both scenarios. The workflow never runs on its own, so a passing `CI` and `Checks` do not cover it.
