# Tasks

## Recommended apply setup

Model `claude-sonnet-5-5` at effort `medium`: the change edits Markdown and test comments only and changes no behavior; the one risk is a rewording of the user pages that drops evidence, which the link count of task 3.7 and the doc tests catch, so a higher effort adds little.

## 1. Spec deltas

- [x] 1.1 Compare each removed requirement of the three deltas with the requirement that takes it over (design D1, D3): every scenario of a removed block reappears with the same name and the same lines in an added block, except "Address without HTTPS", "Address that bw stores as no address", "Valid address", "Versions out of order" and "Version twice", and every sentence of a removed description reappears word for word, except the two of design D1 and the changelog text of design D4. Verify: a throwaway script in the session's scratchpad lists the scenario names of `openspec/specs/{backup-run,bw-invocation,release-distribution}/spec.md` that are missing from the result of task 1.2; the output is exactly those five names.
- [x] 1.2 Validate and try the archive on a copy: `openspec validate consolidate-specs --strict`; then copy `openspec/` into the scratchpad, run `openspec archive consolidate-specs -y` there and `openspec validate --specs --strict` on the copy. Verify: all three pass, the copy's `backup-run` holds 37 requirements, and the copy is removed afterwards. Never archive in the repository in this task.

## 2. Test comments

- [x] 2.1 Update the comments that cite a removed requirement or scenario, without changing any test (design D2, D6): `internal/report/report_test.go` (the comments over the crash dump table test and `TestProfileLines` name "Setup lines name the crash dump protection, the profile and a certificate authority file" and "Last lines name the login attempts and the profile"), `cmd/bw-takeout/account_test.go` (`TestEmailFlag`: scenario "Flags without an email address" of "The email flag is checked before the first bw process", and that the accepted address belongs to that requirement's text), `internal/bwcli/email_test.go` (the new email requirement, without the change name and design reference), `internal/bwcli/ops_test.go` ("Requirement: Only a checked server address reaches bw."), and `internal/tools/repocheck/changelog_test.go` (the comment names "The changelog starts with Unreleased and uses six headings", and the case "unreleased not first" names the scenario "Unreleased not first"). Verify: `go vet ./...` and `go test ./internal/report/... ./cmd/bw-takeout/... ./internal/bwcli/... ./internal/tools/repocheck/...` pass, and `git diff --stat -- '*.go'` lists only these five files.
- [x] 2.2 Search for old names: `grep -rn 'Report names the crash dump protection\|Report names the state of the profile\|Report names the login attempts\|Report names a failed check of a run\|Report names the certificate authority file\|Report names a failed account check\|The email flag names the login address\|Server address is checked before use\|The changelog keeps one form\|"Valid address"\|Address without HTTPS\|Address that bw stores as no address\|Versions out of order\|Version twice' --include=*.go --include=*.md --include=*.yml --include=*.yaml . | grep -v 'openspec/changes/\|docs/research/\|docs/superpowers/'`. Verify: the output is empty; name the command and its result in the pull request description.

## 3. User pages (D3)

Rules and the places found so far: design D5. Before the first edit, record the links into `docs/research/` per page with `grep -o '](\.\./research/[^)]*)' docs/user/<page>.md | sort` into the scratchpad.

- [x] 3.1 [installation](../../../docs/user/installation.md): the install of 11 December, the first macOS install and the exercise of 19 December become statements without a date, with their links. Verify: the search of task 3.7 finds no date in its running text.
- [x] 3.2 [usage](../../../docs/user/usage.md): the first paragraph names the backup exercise, the Cloud spike and the Cloud and Windows exercise without dates, and replaces "Windows is untested" with what [limitations](../../../docs/user/limitations.md#interrupting-a-backup) says about the one Windows exercise. Verify: `go test ./cmd/bw-takeout/ -run 'UsagePage|UserPages|HybridRecipients'` passes.
- [x] 3.3 [recovery](../../../docs/user/recovery.md): the age versions tested are stated without "before 17 November 2026" and without the earlier version. Verify: `go test ./cmd/bw-takeout/ -run UserPages` passes.
- [x] 3.4 [security](../../../docs/user/security.md): the first paragraph links the backup exercise under a label that names it, and no date or history remains in the running text. Verify: `go test ./cmd/bw-takeout/ -run 'SecurityPage|UserPages'` passes.
- [x] 3.5 [limitations](../../../docs/user/limitations.md): apply the rules of design D5 to every hit of the search, among them "since 21 November 2026", "Versions before the kept profile added one entry per run.", the link labels with dates ("code notes of …", "exercise of …", "run of …", "spike of …"), and dates in statements of evidence; keep the versions of `bw`, Vaultwarden and age and every link. Verify: `go test ./cmd/bw-takeout/ -run UserPages` passes and the search of task 3.7 finds no date in its running text.
- [x] 3.6 [configuration](../../../docs/user/configuration.md): run the search and change a hit, if any, by the same rules. Verify: `go test ./internal/config/ -run ExampleOfTheConfigurationPage` passes.
- [x] 3.7 Check all six pages: `grep -n -E '20(25|26)|[Ss]ince |[Ee]arlier|[Bb]efore the kept|before [0-9]|[Oo]lder version' docs/user/*.md` shows only examples (generation names, `--version` output, pseudo-versions) and the requirement for age 1.3.0 or later, which design D5 keeps; the links into `docs/research/` per page equal those recorded before the first edit; every relative link of the six pages points to an existing file, checked with a throwaway script in the scratchpad. Verify: name the three results in the pull request description.

## 4. Integration checks

- [x] 4.1 Run `mise run check` (or `gofmt -l .`, `go vet ./...`, `go vet -tags vaultwarden ./...`, `GOOS=windows go vet ./...`, `go test -race ./...`, the repocheck commands of `mise run lint`) and `openspec validate consolidate-specs --strict`. Verify: all pass; put the commands and their results into the pull request description, not into `docs/development/testing.md`. No line in `CHANGELOG.md`: nothing users see changes.

## Workflow follow-up

- After the two independent reviews of the apply session, the maintainer reviews the result; then `/openspec-archive-change consolidate-specs` merges the deltas into `openspec/specs/`.
- After archiving, `openspec validate --specs --strict` passes and `openspec/specs/backup-run/spec.md` holds 37 requirements.
