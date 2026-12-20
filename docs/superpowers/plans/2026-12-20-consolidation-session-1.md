# Consolidation Session 1: Test Strategy and Architecture Page Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Cut [testing](../../development/testing.md) down to the test strategy and [architecture](../../development/architecture.md) down to the current state (decisions D1 and D2), and move the cited evidence into dated notes under `docs/research/` with every link updated.

**Architecture:** Documents only. First the cited records move word for word into new research notes and every page that cites them is relinked. Then `testing.md` is rewritten section by section, keeping the headings that other pages link to. Then `architecture.md` is rewritten. A throwaway link checker and a check that moved text is unchanged run after each task. No Go code, no spec and no changelog line changes.

**Tech Stack:** Markdown, `git`, `python3` (3.11 in the dev container) for the throwaway checks, `mise run check`.

**Spec:** [2026-12-20-consolidation-design.md](../specs/2026-12-20-consolidation-design.md), decisions D1 and D2, session 1.

## Global Constraints

- Repository content in English. Commit messages end with the co-author line of the session's attribution reminder.
- Infrastructure plan, no OpenSpec change, no line in `CHANGELOG.md`. No Go file changes. `.claude/agents/`, `openspec/config.yaml` and `CONTRIBUTING.md` stay as they are: the code reviewer already checks "a spec scenario without a test of the same name", and test runs already go into the PR.
- Do not touch `openspec/changes/archive/` (history), or the three original sources `bitwarden-cli-analysis-2026-10-31.md`, `completeness-decision-2026-10-31.md` and `kdbx-converter-audit-2026-10-31.txt`. Other notes under `docs/research/` get link fixes only, never other wording.
- Moved records keep their wording. Only link targets change, by this rule for a move from `docs/development/` to `docs/research/`: `../research/X` becomes `X`; `../user/`, `../decisions/`, `../product/`, `../superpowers/` and `../../` stay; `testing.md#a` and a same-page `#a` become `../development/testing.md#a`, or the new note when section `a` moved; `integrations.md`, `releases.md`, `getting-started.md` and `architecture.md` get `../development/`.
- `testing.md` keeps these headings with their exact text, because other pages link to them: `## Archive and Publishing Tests`, `## Format Version 1 Tests`, `## bw Process and Profile Tests`, `### Manual Login Exercise`, `### Manual Backup Exercise`, `## Crash Dump Tests`, `## Vaultwarden Tests`, `## Cloud and Windows Exercise`, `## Skip Report`. `architecture.md` keeps `## Roadmap`.
- `testing.md` without its section `### Manual Login Exercise` has at most 300 lines. That section stays until session 6 (C10) removes it with `loginprobe`, so this session only trims its history.
- Neither page contains a test or CI run record, a scenario coverage table, a change name used as history ("the change X added", "(change X; before …)"), "review fix" or a date, except a date inside the text of a link into `docs/research/`.
- The page `docs/development/testing.md` must keep naming the key-search patterns: `repocheck keys` excludes this page for that reason (`internal/tools/repocheck/main.go:50`), and the tool does not change in this session.
- `cmd/bw-takeout/docs_test.go` forbids two phrases in `architecture.md`: "ADR 0003 on age stays proposed until archives can be encrypted to hybrid post-quantum recipients" and "the recipients file yields a recipient,".

## Review Focus

- A page that cited a moved record still links to `testing.md#<old anchor>`; GitHub then opens the top of the page without an error. The link checker of Task 1 finds it; it runs in every task.
- A moved record changes in wording on the way, which alters evidence. The move check of Task 1 compares every paragraph of each note with the old `testing.md`.
- A rule that only a record stated is lost with it, such as the reason why race tests run on Linux only (cited by `ci.yml`), the `-count=20` interrupt test command, or the opt-in variables of the manual tests. Task 2 greps the new page for a fixed list of such facts.
- `architecture.md` loses a current fact while losing its history: a component row, a rule, the third-party library paragraph, or an open item of the old roadmap. Task 3 checks every component name and every open item.
- `releases.md` and the exercise instructions still tell people to record results "in the test strategy", which D1 forbids. Task 1 and Task 2 change these sentences, and Task 4 greps for them.

---

### Task 1: Move the cited records into research notes and relink

**Files:**
- Create: `docs/research/offline-exercise-2026-11-15.md`, `docs/research/backup-exercise-2026-11-18.md`, `docs/research/vaultwarden-runs-2026-11-24.md`, `docs/research/release-candidate-2026-12-11.md`, `docs/research/vaultwarden-runs-2026-12-19.md`, `docs/research/cloud-windows-exercise-2026-12-19.md`, `docs/research/format-v1-reference-2026-12-20.md`
- Modify: `docs/research/research-summary.md`, `docs/research/vaultwarden-registration-spike-2026-11-21.md` (one link), `docs/user/installation.md`, `docs/user/limitations.md`, `docs/user/security.md`, `docs/user/usage.md`, `docs/decisions/0002-go.md`, `docs/development/integrations.md`, `docs/development/releases.md`, `internal/archive/testdata/format-v1/README.md`
- Throwaway, outside the repository in the session's scratchpad: `linkcheck.py`, `movecheck.py`, `links-before.txt`

**Interfaces:**
- Produces: the seven notes and their headings below, which Task 2 links to instead of the records it deletes.

- [ ] **Step 1: Branch.** `git switch consolidate-test-strategy`, the branch that holds this plan, with a clean working tree.

- [ ] **Step 2: Write the link checker** `linkcheck.py`. It checks every relative Markdown link in the tracked and untracked `.md` files outside `openspec/changes/archive/` and `docs/superpowers/plans/` (plans quote links meant for other pages): the target file exists, and an anchor names a heading of the target. Anchors follow GitHub: lowercase, every character other than a letter, a digit, `_`, `-` or a space removed, spaces turned into `-`; headings inside fenced code are ignored.

```python
import re, subprocess, sys, pathlib
root = pathlib.Path(subprocess.check_output(["git", "rev-parse", "--show-toplevel"], text=True).strip())
files = subprocess.check_output(["git", "ls-files", "--cached", "--others", "--exclude-standard", "*.md"], cwd=root, text=True).split()
def slug(h): return re.sub(r"[^\w\- ]", "", h.strip().lower()).replace(" ", "-")
def anchors(p):
    out, fence = set(), False
    for line in p.read_text().splitlines():
        if line.startswith("```"): fence = not fence
        elif not fence and (m := re.match(r"#+ (.*)", line)): out.add(slug(m.group(1)))
    return out
bad = 0
for f in files:
    if f.startswith(("openspec/changes/archive/", "docs/superpowers/plans/")): continue
    p = root / f
    for target in re.findall(r"\]\(([^)\s]+)\)", p.read_text()):
        if re.match(r"[a-z]+:", target): continue
        path, _, frag = target.partition("#")
        t = (p.parent / path).resolve() if path else p
        if not t.exists(): print(f"{f}: missing {target}"); bad += 1
        elif frag and t.suffix == ".md" and frag not in anchors(t): print(f"{f}: no anchor {target}"); bad += 1
sys.exit(1 if bad else 0)
```

- [ ] **Step 3: Record the baseline.** `python3 <scratchpad>/linkcheck.py > <scratchpad>/links-before.txt`; keep the output. From here on "the link check passes" means: no line that is not in `links-before.txt`.

- [ ] **Step 4: Write the move check** `movecheck.py <note>...`. It takes `git show main:docs/development/testing.md`, replaces every `](…)` with `]()` in it and in each note, and prints every non-empty, non-heading paragraph of a note that does not occur in the old page. A note's first paragraph after its title (the provenance line of Step 5) is exempt. Exit 1 when it printed anything.

- [ ] **Step 5: Create the seven notes.** Each starts with `# <title>`, then the line `Moved unchanged from the test strategy when the test strategy was cut to the strategy alone ([consolidation design](../superpowers/specs/2026-12-20-consolidation-design.md), D1).`, then the records below as `##` sections with their old heading text, copied word for word with links rewritten by the rule of the Global Constraints.

| Note | Title | Records from `testing.md` on `main` |
|---|---|---|
| `offline-exercise-2026-11-15.md` | Offline Exercise of 15 November 2026 | `## Offline Exercise of 15 November 2026` (body only, the title is the heading) |
| `backup-exercise-2026-11-18.md` | Backup Exercise of 18 November 2026 | `### Backup Exercise of 18 November 2026` (body only) |
| `vaultwarden-runs-2026-11-24.md` | Vaultwarden Runs with bw 2026.11.1, 24 November 2026 | `### Vaultwarden Test Run of 24 November 2026, bw-version-2026-11`, `## CI Run of 24 November 2026, bw-version-2026-11` |
| `release-candidate-2026-12-11.md` | Release of v0.1.0-rc.1 | `### Release of v0.1.0-rc.1, 11 December 2026`, `### Install from the Release, 11 December 2026`, `### macOS Check of v0.1.0-rc.1, 13 December 2026` |
| `vaultwarden-runs-2026-12-19.md` | Vaultwarden Runs with bw 2026.11.2, 19 December 2026 | `### Vaultwarden Test Run of 19 December 2026, bw-version-2026-11-2`, `### Vaultwarden CI Run of 19 December 2026, bw-version-2026-11-2`, `### Vaultwarden CI Run of 19 December 2026 on main, bw-version-2026-11-2` |
| `cloud-windows-exercise-2026-12-19.md` | Cloud and Windows Exercise of 19 December 2026 | `### Cloud and Windows Exercise of 19 December 2026` (body only) |
| `format-v1-reference-2026-12-20.md` | Reference Generation of Format Version 1, 20 December 2026 | from `### Test Run of 20 December 2026, freeze-format-version-1` the bullet that starts `**The reference generation (task 3.1).**`, and from `## Format Version 1 Tests` the bullet that starts `The key search above uses` |

- [ ] **Step 6: Add one row per note to the table of `research-summary.md`,** in date order with the existing rows: topic, then one to three sentences with version, method and scope, written for this table (the notes themselves are not reworded).

- [ ] **Step 7: Relink the citing pages.** Replace exactly these targets; the link texts stay unless the table says otherwise.

| File | Old target | New target |
|---|---|---|
| `docs/user/security.md`, `docs/user/usage.md` (from `docs/user/`), `docs/research/vaultwarden-registration-spike-2026-11-21.md` (from `docs/research/`) | `…testing.md#backup-exercise-of-18-november-2026` | `backup-exercise-2026-11-18.md` under `docs/research/` |
| `docs/user/installation.md`, `docs/user/limitations.md`, `docs/decisions/0002-go.md`, `docs/development/integrations.md`, `docs/development/releases.md` | `…testing.md#cloud-and-windows-exercise-of-19-december-2026` | `cloud-windows-exercise-2026-12-19.md` |
| `docs/user/installation.md`, `docs/development/releases.md` | `…#install-from-the-release-11-december-2026`, `…#macos-check-of-v010-rc1-13-december-2026`, `…#release-of-v010-rc1-11-december-2026` | `release-candidate-2026-12-11.md#` plus the same anchor |
| `docs/development/releases.md` | `testing.md#offline-exercise-of-15-november-2026` | `../research/offline-exercise-2026-11-15.md` |
| `docs/user/limitations.md`, `docs/development/integrations.md`, `docs/development/releases.md` | `…#vaultwarden-test-run-of-19-december-2026-bw-version-2026-11-2`, `…#vaultwarden-ci-run-of-19-december-2026-bw-version-2026-11-2`, `…#vaultwarden-ci-run-of-19-december-2026-on-main-bw-version-2026-11-2` | `vaultwarden-runs-2026-12-19.md#` plus the same anchor |
| `docs/development/integrations.md` | `testing.md#vaultwarden-test-run-of-24-november-2026-bw-version-2026-11`, `testing.md#ci-run-of-24-november-2026-bw-version-2026-11` | `../research/vaultwarden-runs-2026-11-24.md#` plus the same anchor |
| `docs/development/integrations.md` | `testing.md#ci-run-of-21-november-2026-organization-export` | `https://github.com/sercxanto/bw-takeout/actions/runs/44953246870` (the `vaultwarden.yml` run of that record) |
| `docs/development/integrations.md` | ` ([CI run](testing.md#ci-run-of-21-november-2026-vaultwarden-test-setup))` | removed; the record names no run URL, and the sentence keeps its claim |
| `docs/decisions/0002-go.md` | ` ([CI run](../development/testing.md#ci-run-of-15-november-2026-bw-process-adapter))` | removed, for the same reason |
| `internal/archive/testdata/format-v1/README.md` | `[testing](../../../../docs/development/testing.md)` in "The steps are in the record of the change in …" | `[the note of 20 December 2026](../../../../docs/research/format-v1-reference-2026-12-20.md)`, and the sentence reads "The steps are in …" |

- [ ] **Step 8: Change the recording rule in `releases.md`.** Step 2 of the release steps: "Record the run in the test strategy with the commit, the duration and the scenarios." becomes "Record the run with its link, the commit, the duration and the scenarios in the release note under `docs/research/`, as the [note of `v0.1.0-rc.1`](../research/release-candidate-2026-12-11.md) does." In the criteria, "recorded in the test strategy;" becomes "recorded in a dated note under `docs/research/`;". The sentence "The records are in the test strategy: …" becomes "The records are in the [note of `v0.1.0-rc.1`](../research/release-candidate-2026-12-11.md): …" with its three links from Step 7.

- [ ] **Step 9: Run the checks.** `python3 <scratchpad>/movecheck.py docs/research/{offline-exercise-2026-11-15,backup-exercise-2026-11-18,vaultwarden-runs-2026-11-24,release-candidate-2026-12-11,vaultwarden-runs-2026-12-19,cloud-windows-exercise-2026-12-19,format-v1-reference-2026-12-20}.md` prints nothing. The link check passes. `git grep -n 'testing.md#\(backup-exercise-of\|cloud-and-windows-exercise-of\|install-from\|macos-check\|release-of\|offline-exercise\|vaultwarden-test-run\|vaultwarden-ci-run\|ci-run-of\)' -- ':!openspec/changes/archive' ':!docs/development/testing.md' ':!docs/development/architecture.md'` prints nothing.

- [ ] **Step 10: Commit** `git add docs internal/archive/testdata/format-v1/README.md && git commit -m "Move the cited test records into research notes (consolidation session 1)"`.

### Task 2: Cut testing.md to the test strategy

**Files:**
- Modify: `docs/development/testing.md`

**Interfaces:**
- Consumes: the notes of Task 1, for links from the exercise instructions to their results.

- [ ] **Step 1: Write the fact check** `facts.txt` in the scratchpad, one string per line, and check it with `while IFS= read -r s; do grep -qF -- "$s" docs/development/testing.md || echo "missing: $s"; done < facts.txt`. Run it now; it prints nothing on the old page.

```text
BW_TAKEOUT_REAL_BW
BW_TAKEOUT_EXERCISE_TARGET
BW_TAKEOUT_EXERCISE_RECIPIENT
TestLeaveGenerationForOfflineExercise
TestRecoveryWithStandardTools
TestProcessKilledWhileWriting
(the hybrid age identity pattern, the last of the seven patterns in internal/tools/repocheck/main.go)
(the P-521 pattern, the fourth of the seven patterns in internal/tools/repocheck/main.go)
Fixture.Sensitive
go test -race -count=20 -run 'Interrupt|Terminate|BWEnds' ./internal/run/
go test -count=1 -tags vaultwarden -v ./internal/e2e/
loginFailureLimit
LOGIN_RATELIMIT_MAX_BURST
.local/vaultwarden-cache/
expected-skips.txt
pipefail
ubuntu-24.04
cloudcheck -takeout
version.Replace
TestFormatVersion1Layout
TestReferenceGenerationOfFormatVersion1
core_pattern
```

- [ ] **Step 2: Rewrite the page,** section by section in the present order, keeping every heading named in the Global Constraints. A sentence that keeps its content but carries a date outside a research link, such as "wrote once, on 20 December 2026" or "(maintainer decision of 20 December 2026)" in the reference generation bullet, or "(read on 19 December 2026)" in step 8 of the login exercise, loses the date.

| Section | Keeps | Goes |
|---|---|---|
| Intro under `# Test Strategy` | Three short paragraphs instead of the two now: the evidence levels (mock, automated end-to-end against Vaultwarden, manual); each test of a spec scenario carries the scenario's name; test runs go into the PR, and results of manual exercises into a dated note under `docs/research/`. | The plan for "the first change", the list of further cases. |
| `## Synthetic Capture Fixtures` | What the fixture holds, the evidence level with its research links, the four items, the fixture rules, the variants as one paragraph per fixture, the organization fixture. The key-search rule says the search is `go run ./internal/tools/repocheck keys` (in `mise run lint`), lists the seven patterns and what they match, and says this page is excluded because it names them. | The `git grep` command line, `checks.yml`, the dates when patterns were added, "printed nothing on …", which change added which variant. |
| `## Verification Tests` | The first paragraph without its last sentence's history. | The table row left from the coverage tables. |
| `## Archive and Publishing Tests` | The four package bullets, the offline exercise instructions with its command block, and one sentence that its result of 15 November 2026 is in the [note](../research/offline-exercise-2026-11-15.md). | "(change hybrid-age-recipients)", the paragraph on the rows that change added. |
| `## Format Version 1 Tests` | The layout test bullet, the reference generation bullet with a link to [the note on how it was made](../research/format-v1-reference-2026-12-20.md), the names bullet. | The first sentence's "The change … adds", the moved key-search bullet, the table row. |
| `## bw Process and Profile Tests` | The two package bullets, the paragraph on `TestRealBW…` with its command and table. | The run of 15 November 2026. |
| `### Manual Login Exercise` | Steps 1 to 9 as they are, with the current pin of step 8. | The sentence on the review of 15 November 2026, the pins of 2026.11.1 and 2026.10.1 and the `bw-bit-` history in step 8, "until the change reuse-cli-profile …" in "What to record"; the subsection on the exercise of 15 November 2026 (its [report](../research/login-exercise-2026-11-15.md) stays the evidence, linked once from this section). |
| `## Collection Tests` | Both bullets and the evidence level; the retry sentence says what the fake can do now (`Behavior.First`) and that the collection tests do not use it. | "(design D11 of that change)", coverage table, run record. |
| `## Backup Run Tests` | The three test-layer bullets with their sub-bullets in the present tense, the `-count=20` command, the two sentences on the fake and the Windows interrupt path, the evidence level. | "(change …; until then …)" notes, coverage tables of backup-run, named-accounts and multiple-accounts, the list of renamed tests, the run record. |
| `### Manual Backup Exercise` | Steps 1 to 7. "What to record" ends with: the result goes into a dated note under `docs/research/`, as the [backup exercise of 18 November 2026](../research/backup-exercise-2026-11-18.md). | "design D11 of the change interactive-backup-run", the history of the profile location in step 5. |
| `## Crash Dump Tests` | The five bullets and the evidence level. The manual check of a pipe handler as two sentences of instruction: what to run on a host whose `core_pattern` pipes to systemd-coredump, and that it has not run, so the [security page](../user/security.md#swap-hibernation-and-core-dumps) makes no claim about such handlers. | "(design D6 of that change)", coverage table, the run record. |
| `## Vaultwarden Tests` | The intro, the command, what the suite needs, "What the suite does", the test table with one row per test or test family and its assertion in the present tense, the organization scenario, failure scenarios, output hygiene, evidence level, "Not covered". | Every "(change …)", "(before …)", "Review fixes of …", "Until that change …" note, the run and CI records. |
| `## Version and Release Tests` | The paragraph on `version.Replace`, and one sentence that `internal/tools/repocheck` tests the changelog form, the release tag, the release notes and the notices. | Both coverage tables, the build, dry-run, release, install and macOS records (the cited ones are in the notes). |
| `## Cloud and Windows Exercise` | The instructions up to "Preparation". The last paragraph becomes: a result goes into a dated note under `docs/research/` with the record that `cloudcheck` printed, the version of `bw`, the system and the device counts, as the [exercise of 19 December 2026](../research/cloud-windows-exercise-2026-12-19.md). | The record of 19 December 2026. |
| `## Skip Report` | All three paragraphs. | — |
| New `## Race Tests` | The rule and reason of "Race Tests on Linux Only" in the present tense, without its date. `ci.yml` points to this page for it. | — |
| Everything after it | — | CI runs, age 1.3.2, the moved offline exercise, the bootstrap check, the CI runs of the mise setup. |

- [ ] **Step 3: Run the checks.** The fact check of Step 1 passes. `awk '/^### Manual Login Exercise$/{s=1;next} s&&/^##/{s=0} !s' docs/development/testing.md | wc -l` prints at most 300. `grep -nE 'Test Run of|CI Run of|Spec Scenario Coverage|[Rr]eview fix|the change [a-z0-9-]+ (add|move|chang|turn|split)' docs/development/testing.md` prints nothing. `python3 -c "import re,sys; t=re.sub(r'\[[^\]]*\]\(\.\./research/[^)]*\)','',open('docs/development/testing.md').read()); [print(m) for m in re.findall(r'[^\n]{0,40}\d{1,2} (?:November|December) 2026[^\n]{0,20}',t)]"` prints nothing. The link check passes. `mise run lint` passes, which runs `repocheck keys`.

- [ ] **Step 4: Commit** `git add docs/development/testing.md && git commit -m "Cut the test page to the test strategy (consolidation session 1)"`.

### Task 3: Rewrite architecture.md to the current state

**Files:**
- Modify: `docs/development/architecture.md`

- [ ] **Step 1: Rewrite the page** in this structure:
  - `# Architecture`, then two sentences: the fixed integration boundary is the unmodified official `bw`, and decisions are in the [decision index](../decisions/README.md). The paragraph that lists which change added which package goes.
  - `## Flow` (was "Planned flow"): the two paragraphs on the commands and the flow of one run, the two phases of collection and the paragraph after them, in the present tense. The sentences "Every step exists and is tested …" and on the manual backup exercise go.
  - `## Rules`: the four rules as they are.
  - `## Components`: the table with the columns Component, Responsibility, Status. A status names the current test evidence only, such as "tested against the fake `bw`; CI on Linux, macOS and Windows" (CI runs the whole suite on `ubuntu-24.04`, `macos-26` and `windows-2025`), with Vaultwarden or a manual exercise where they apply; no change name, no date, no former behavior. Every responsibility of the 13 rows stays. The library paragraph after the table stays without "came with the change `named-accounts`".
  - `## Roadmap`: one sentence that these are the open items, then a list of one or two sentences each: `v0.1.0` after the decision on a Windows archive in `rc.2` and the [criteria](releases.md#criteria-for-v010), Homebrew and signing deferred; organizations on Bitwarden Cloud and with custom roles, on which ADR 0008 waits; a machine-readable report such as `--json`, and whether progress moves to standard error; progress per attachment while the downloads run; an exit status that tells an aborted run from a failed verdict; the run of `publish` on FAT and exFAT; the Windows experiment (crash dumps through Windows Error Reporting, a job object, stopping the process tree, `bw.cmd`); comparing two generations offline, such as passkey counters; Vaultwarden scenarios for a deleted or corrupted attachment file and an interrupt during a live backup, and a server for blob items, a lapsed premium and the archive filter; publishing failed captures under a marker; settings for the attachment time limit, the download attempts and the logout limit; platform hardening, starting with an experiment on locking memory; batch operation and a KDBX derivative. Then one line: capturing the trash is not planned, a [non-goal](../product/non-goals.md).
  - "Expected decisions" and the sentence on the live probe go.

- [ ] **Step 2: Run the checks.** `grep -nE '20[0-9]{2}|the change |review|finding|explore session|Done|archived on' docs/development/architecture.md` prints nothing. For each of `bwcli profile capture collect verify manifest archive publish crashdump run report offline printable config`, `grep -c "^| \`$c\` |" docs/development/architecture.md` prints 1. For each of `--json`, `FAT`, `bw.cmd`, `KDBX`, `marker`, `rc.2`, `ADR 0008`, `non-goal`, `grep -c` on the page prints at least 1. `go test -count=1 -run TestPagesAboutHybridRecipients ./cmd/bw-takeout/` passes. The link check passes.

- [ ] **Step 3: Commit** `git add docs/development/architecture.md && git commit -m "Show the current state on the architecture page (consolidation session 1)"`.

### Task 4: Whole-branch check and pull request

**Files:** none new.

- [ ] **Step 1: Run** `mise run check`; it passes, with only the expected skips in the skip report.
- [ ] **Step 2: Run** the link check; it passes. `git grep -n 'in the test strategy' -- docs CONTRIBUTING.md ':!docs/research'` prints no sentence that asks to record a run or result there.
- [ ] **Step 3: Compare sizes** with `git diff --stat main` and `wc -l -w docs/development/testing.md docs/development/architecture.md` against `main` (1,642 lines and 34,115 words; 103 lines and 4,727 words) for the PR text.
- [ ] **Step 4: Ask the maintainer** before pushing. Then push the branch and open a PR titled "Cut the test strategy and the architecture page to the current state (consolidation session 1)". Its body names D1 and D2, the seven new notes, the relinked pages, the checks that ran (`mise run check`, link check, move check) and the remaining gap: the section Manual Login Exercise stays until session 6.
