# Boat factory

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme-hero-dark.svg">
  <img src="assets/readme-hero-light.svg" alt="Boat factory: a small boat at a harbor workshop, with the product name." width="1200" height="360">
</picture>

**Boat factory is your low-maintenance, affordable BFF**

[![Release](https://img.shields.io/github/v/release/zozo123/boat-factory)](https://github.com/zozo123/boat-factory/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/zozo123/boat-factory/ci.yml?branch=main&label=CI)](https://github.com/zozo123/boat-factory/actions/workflows/ci.yml)
[![npm](https://img.shields.io/npm/v/boatfactory)](https://www.npmjs.com/package/boatfactory)
[![Homebrew](https://img.shields.io/badge/Homebrew-zozo123%2Ftap-FBB040?logo=homebrew&logoColor=white)](https://github.com/zozo123/homebrew-tap)
[![License](https://img.shields.io/github/license/zozo123/boat-factory)](https://github.com/zozo123/boat-factory)

Website: [https://zozo123.github.io/boat-factory/](https://zozo123.github.io/boat-factory/)

Boat factory is a command-line tool written in Blood, a systems language that compiles to a standalone native binary. It runs coding tasks in [Boat](https://boat.dev) sandboxes: disposable Linux machines with an API lifecycle. A **harness** is an AI coding agent CLI that runs inside a Boat. Boat factory has the harness write a patch in one Boat, checks that patch in separate Boats, and holds it until a person approves the exact version that passed.

## Website

- [Home](https://zozo123.github.io/boat-factory/)
- [Demos](https://zozo123.github.io/boat-factory/demos/)
- [How it works](https://zozo123.github.io/boat-factory/how-it-works/)
- [Results](https://zozo123.github.io/boat-factory/results/)
- [Cost](https://zozo123.github.io/boat-factory/cost/)
- [Compare](https://zozo123.github.io/boat-factory/compare/)
- [Paradigms](https://zozo123.github.io/boat-factory/paradigms/)
- [Grid](https://zozo123.github.io/boat-factory/grid/)
- [Why it is worth it](https://zozo123.github.io/boat-factory/why/)

## Install

Homebrew, on macOS and Linux:

```sh
brew install zozo123/tap/boatfactory
```

npm:

```sh
npx boatfactory
```

Scoop, on Windows:

```powershell
scoop bucket add zozo123 https://github.com/zozo123/scoop-bucket
scoop install boatfactory
```

Nix:

```sh
nix run --no-write-lock-file github:zozo123/boat-factory -- version
```

macOS and Linux one-line installer:

```sh
curl -fsSL https://raw.githubusercontent.com/zozo123/boat-factory/main/install.sh | sh
```

Windows PowerShell one-line installer:

```powershell
irm https://raw.githubusercontent.com/zozo123/boat-factory/main/install.ps1 | iex
```

winget is pending Microsoft review. The AUR package is prepared and not published yet.

## 30-second quickstart

In a git repository, replace `pytest -q` with that project's test command. `--dry` prints the plan and starts no Boats. A live run needs `git` and a `BOAT_API_KEY` from [boat.dev](https://boat.dev).

```sh
boatfactory doctor --offline
boatfactory run "fix null handling in parser" --verify-cmd "pytest -q" --dry
```

## How a run works

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="site/diagrams/svg/core-loop-desktop-dark.svg">
  <img src="site/diagrams/svg/core-loop-desktop-light.svg" alt="Task, then a writer Boat, then a separate checker Boat, then two final checks, then a person approves." width="1100">
</picture>

Terms used below:

- **Boat**: a disposable Linux sandbox hosted at `boat.dev`. Every Boat a run creates is labeled with the run ID and deleted when the run finishes.
- **Harness**: an AI coding agent CLI running inside a Boat (such as `codex`, `claude`, `opencode`, or `pi`).
- **Effort**: how wide the search loop goes when a first attempt fails (`low`, `normal`, or `max`).
- **Final gate**: two separate, freshly booted checker Boats (`noEnv=true`, no API keys or secrets injected, and neither is the writer Boat) that apply the patch to a clean checkout and run your test command. Both must pass and execute at least one real test.
- **Receipt**: a SHA-256 receipt, a JSON record (`kind=run`) of the exact patch, the commit it applies to, the two checker verdicts, and the test command. `promote` and `apply` refuse any tampered, legacy, or single-checker receipt.
- **Conviction**: a `high`, `medium`, or `low` diagnostic label, written by the AI harness, shown next to `Original goal` in the run summary. It is informational only and never approves or blocks a patch.
- **Typed failure**: every writer turn ends as `ok` or one of four failure types—`limit` (rate or quota hit), `stall` (no output or progress), `crash` (non-zero error or server failure), or `timeout` (wall-clock limit)—recorded in the receipt.
- **Stall detection**: if a writer has no output or progress for `--stall-seconds` (default `480` seconds), or has run for 840 seconds, Boatfactory starts one backup writer on a fresh Boat. The original keeps running up to its 900-second wall timeout.
- **Infra retry**: on `limit`, `stall`, `crash`, or `timeout` (never on missing-key or 401/403 auth errors), Boatfactory retries the same writer on the same Boat up to 3 times with backoff, continuing its existing session where the harness supports it (or restarting with the handoff note). Infra retries never count as a quality round.
- **Structured result**: the writer ends with a small JSON object (`summary`, `files`, `why`). If it is missing, Boatfactory sends one reminder. It is display-only and never gates a patch.
- **Cost line**: every receipt records input/output tokens (when the harness API reports them), wall seconds, Boat-seconds (total time Boats were alive), and infra retries, summarized on one `Cost:` line in the evidence.

## Manual download

The one-line installer picks the right file for your system, checks it against `checksums.txt` (a list of file fingerprints that detect damaged or changed downloads), and installs it to `~/.local/bin` on macOS and Linux or `%LOCALAPPDATA%\boatfactory` on Windows, where it also adds that folder to your user `PATH`. It needs no administrator rights. On macOS and Linux, it tells you how to add `~/.local/bin` to your `PATH` if needed.

Or install manually: download one binary from the [latest release](https://github.com/zozo123/boat-factory/releases/latest), check it against `checksums.txt`, rename it to `boatfactory` (`boatfactory.exe` on Windows), and put it on your `PATH`.

| System | File |
| --- | --- |
| macOS, Apple Silicon | `boatfactory-darwin-arm64` |
| macOS, Intel | `boatfactory-darwin-amd64` |
| Windows x64 | `boatfactory-windows-amd64.exe` |
| Windows ARM64 | `boatfactory-windows-arm64.exe` |
| Linux x86_64 | `boatfactory-linux-amd64` |
| Linux ARM64 | `boatfactory-linux-arm64` |

### First run

In your git repository, replace `pytest -q` with your project's test command:

```sh
boatfactory doctor
boatfactory run "fix null handling in parser" --verify-cmd "pytest -q" --dry
boatfactory run "fix null handling in parser" --verify-cmd "pytest -q"
```

A `--dry` run shows the plan without starting any Boats. Live runs need `git` and a `BOAT_API_KEY` from [boat.dev](https://boat.dev); `--dry` and `doctor --offline` need no key.

## Quick start

```sh
# Single task (normal effort: [1], 4 Boats on a clean pass; --effort max runs [1,4,2,1], unproven)
boatfactory run "fix null handling in parser" --workspace . --verify-cmd "pytest -q"

# Review the held patch, then approve and apply (never commits for you)
boatfactory diff <run-id>
boatfactory promote <run-id> --human-ok
boatfactory apply <run-id> --human-ok

# Multiple tasks in one command (independent runs, default 2 in parallel, cap 4)
boatfactory run "fix parser crash" "tighten timeout" --workspace . --verify-cmd "pytest -q"
boatfactory run --tasks tasks.txt --parallel 2 --workspace . --verify-cmd "pytest -q"

# Rotate harnesses across parallel slots and choose search width
boatfactory run "refactor cache" --effort max --harnesses codex,claude --workspace . --verify-cmd "pytest -q"
```

`run` tries once by default (`--effort low` and `normal`: `[1]`, meaning one attempt in one round). `--effort max` uses `[1,4,2,1]` (up to four rounds with that many attempts each; unproven). Attempts share a handoff board of short notes, a cooling stop ends the search when progress flattens, tests and CI files are protected through git, and two separate final checkers with no secrets must pass the patch before a person can approve it.

## Commands

| Command | What it does |
| --- | --- |
| `help` | Print command list and usage. |
| `run` | Fix a task in Boats. Writers and checkers run in separate Boats, and a person approves the result. |
| `diff` | Print the held patch and evidence summary for a run. |
| `promote` | Mark a held receipt as human-approved (requires `--human-ok`). |
| `apply` | Apply an approved patch cleanly to the workspace without committing (requires `--human-ok`). |
| `ps` | List recent runs and their states. |
| `logs` | Show logs and round handoffs for a run. |
| `stop` | Stop a run: kill its process and its detached child processes (parallel attempts, or every task of a multi-task batch), then delete only its Boats. |
| `gc` | Delete orphaned Boats labeled `managed-by=boatfactory`. |
| `doctor` | Check local tools, Boat API reachability, and wallet balance (`--offline` skips API checks). |
| `engine` | Inspect or install the pinned CrystalFab engine (`engine.lock.json`). |
| `crystalfab` | Same as `engine`: show the pinned CrystalFab commit, or clone it with `crystalfab install`. It does not run CrystalFab. |
| `version` | Print the Boatfactory version (`v12.3.0`). |

Inspired by [poteto/brainmaxxing](https://github.com/poteto/brainmaxxing) (MIT, unproven here), a successful `promote <run-id> --human-ok` appends one lesson line to `~/.boatfactory/brain/<repo-key>.md`, and later writer prompts for that repo include the newest lessons up to 1,500 characters, fenced as untrusted notes; the oldest lines drop off past the cap, and deleting the file clears the saved lessons.

## Benchmark (15 real Python bug-fix commits)

v12.3.0 held 14 of 15 tasks. 14 passed on the first try. The run used 58 Boats and 1,042 seconds of total elapsed time. One real failure remains.

| Metric | v12.0 | v12.3.0 |
| --- | --- | --- |
| Passed | 14 | 14 / 15 |
| First-try passes | 4 | 14 |
| Boats | 58 | 58 |
| Total elapsed | 1,612 s | 1,042 s |

Earlier comparison, v10.1.0 against v12.0.0:

| Metric | v10.1.0 | v12.0.0 |
| --- | --- | --- |
| Passed (held by 2-checker gate) | 11 / 15 (73.3%) | **14 / 15 (93.3%)** |
| First-try passes | 11 | 4 |
| Passes after infra retry | 0 | **10** (rescued all 3 v10.1 720s timeouts) |
| Real failures | 1 (`bottle` UTF-8) + 3 timeouts | **1** (`bottle` UTF-8, `check_failed`) |
| Boats created / cleaned | 53 / 53 | 58 / 58 (all verified HTTP 404) |
| Structured result captured | — | 14 / 15 (100% of passes) |

## Boat as a grid

Many Boats, run in parallel, can act as a compute grid: each sandbox takes one independent job, such as a batch of prompts, a test shard, or one setting in a parameter sweep. Boat factory already schedules, retries, checks, and deletes the Boats for coding tasks. It has no `grid` command in v12.3.0. That use is a pattern, not a shipped feature. Details: [Grid](https://zozo123.github.io/boat-factory/grid/).

## How research ideas map to settings

| Idea (credit) | Where it lives in Boatfactory |
| --- | --- |
| Width schedule and multi-round search (AlphaCode, Tree-of-Thoughts) | `--effort low` / `normal` (`[1]`); `--effort max` (`[1,4,2,1]`, unproven) in one unified loop. |
| Cross-attempt handoff board (Reflexion, SWE-Search) | Capped, sanitized handoff notes shared across rounds inside the same run; treated as untrusted text. |
| Diverse agent ensemble (Multi-Agent Debate) | `--harnesses codex,claude,...` rotates harnesses across parallel slots and across width-1 rounds; unavailable harnesses count as infra errors, not task failures. |
| Separate secret-free verification (Hermetic CI, Google TAP) | Mandatory 2-checker `noEnv=true` final gate, zero-test guard, and git-level protected-file guard (blocks edits to tests and CI). |
| Speculative execution (Apache Spark speculative tasks) | One backup writer per writer, started on a fresh Boat after 840 seconds or --stall-seconds (default 480s) of silence. The first to pass checks wins; the other is stopped and its Boats are deleted. |
| Action cache (Bazel) | Initial checks are cached in ~/.boatfactory/cache, keyed by base commit, patch, verify command, and engine pin. Evidence marks reused results as cached; both final checkers always run fresh. |
| Hermetic inputs (Bazel) | Each receipt records the base commit, verify command, engine pin, harness, and model under inputs. |
| Cooling stop on flat progress (Simulated Annealing / early stopping) | Stops early when two consecutive rounds show no test-score improvement and no new passing candidate. |

## What we removed and where it went

| Removed feature | Where it went |
| --- | --- |
| `fanout` and `queue` subcommands | Replaced by passing multiple tasks directly to `boatfactory run "A" "B"` or `--tasks file --parallel N`. |
| Legacy `promote` flag-only bypass | Removed; `promote` now always validates a `kind=run` receipt and requires `--human-ok`. |
| Separate retry path vs multi-round path | Unified into one loop in `run.blood` driven by `--effort`. |
| Unused `sources`, `limits`, wave/review helpers, and old SVG/run assets | Deleted from the repo; `doctor` reports wallet balance and `assets/banner.jpg` is the sole media asset. |
| Non-Blood product scripts, UIs, or non-Boat backends | Enforced out by CI (`scripts/verify-invariants.sh`): product code is 100% Blood, CLI-only, and Boat-only. |

## What is proven and what is not

Proven: Boatfactory compiles to a single native Blood binary on Windows, Mac, and Linux, enforces its 2-checker `noEnv=true` final gate, zero-test guard, protected-file guard, tamper-evident receipts, unknown-flag exit-2 rejection across all commands, and Blood-only/CLI-only/Boat-only invariants in CI, passes its unit test suite without a prior build, and cleans up every Boat it creates (verified HTTP 404 after runs). In our v10.1.0 benchmark across 15 real upstream bug-fix commits in 7 Python repos (`bottle`, `markdown`, `pyparsing`, `lark`, `dulwich`, `distlib`, `simplejson`; 62 Boats total including aborted setup runs, all verified 404), 11/15 passed on round 1 (`r1-1`), 4/15 failed round 1. Only one task, `bottle@3b9e865`, had a genuine check failure, and its retry did not fix it (0/1 retried tasks rescued). The other 3 had writer timeouts after 720 seconds, which were classified as infrastructure errors, so they were not retried. Because 11/15 tasks succeeded on the first try, `--effort normal` is now `[1]`.

| Task | Run ID | First-try (r1-1) | Rescued? | Round width | Boats | Outcome |
| --- | --- | --- | --- | --- | --- | --- |
| `bottle@3b9e865` | `run-1798693886-923103` | FAIL (check failed) | No (cooling stop) | r2 (width=2) | 6 | rejected |
| `markdown@6f825aa7` | `run-1798697653-331879` | PASS | — | r1 (width=1) | 4 | held |
| `pyparsing@ebe7bb9b` | `run-1798698379-943951` | PASS | — | r1 (width=1) | 4 | held |
| `lark@9ce40fea` | `run-1798698673-418484` | PASS | — | r1 (width=1) | 4 | held |
| `dulwich@3cf451b5` (5 files) | `run-1798700153-474040` | PASS | — | r1 (width=1) | 4 | held |
| `dulwich@a3b21447` (5 files) | `run-1798700153-499581` | PASS | — | r1 (width=1) | 4 | held |
| `dulwich@56d88c6b` (2 files) | `run-1798700153-528161` | PASS | — | r1 (width=1) | 4 | held |
| `distlib@7d2829354b` | `run-1798700610-542226` | PASS | — | r1 (width=1) | 4 | held |
| `dulwich@811512935c` (5 files, 353L) | `run-1798701044-361911` | PASS | — | r1 (width=1) | 4 | held |
| `dulwich@7897df75ee` (4 files, 410L) | `run-1798701044-378507` | PASS | — | r1 (width=1) | 4 | held |
| `distlib@c6270e3702` | `run-1798702225-362707` | PASS | — | r1 (width=1) | 4 | held |
| `simplejson@b0fe1ef4cb` | `run-1798702225-379738` | PASS | — | r1 (width=1) | 4 | held |
| `pyparsing@e2660437` | `run-1798698673-434188` | FAIL (720s writer timeout) | No (no retry on infra/timeout) | r1 (width=1) | 1 | rejected |
| `simplejson@342cf5d027` (375L) | `run-1798700610-559996` | FAIL (720s writer timeout) | No (no retry on infra/timeout) | r1 (width=1) | 1 | rejected |
| `simplejson@825100a7fc` (7 files) | `run-1798701320-839364` | FAIL (720s writer timeout) | No (no retry on infra/timeout) | r1 (width=1) | 1 | rejected |

Not yet proven: multi-round retry rescue (`--effort max` `[1,4,2,1]` is kept as opt-in and marked unproven), large-scale pass-rate benchmarks across dozens of languages, and long-horizon multi-PR orchestration—tracked with explicit evidence gates in [docs/ROADMAP.md](docs/ROADMAP.md) and [docs/CONVICTION.md](docs/CONVICTION.md).
