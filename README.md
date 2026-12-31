# Boatfactory

![Boatfactory banner](assets/banner.jpg)

**Boat factory is your low-maintenance, affordable BFF**

Boatfactory is a single command-line tool written entirely in Blood (a systems language that compiles to a standalone native binary) for [Boat](https://boat.dev) (hosted Linux sandboxes with instant snapshots and API-managed lifecycle). It runs on Windows, Mac, and Linux. Give it a repository, a task, and a test command. It runs an AI coding harness inside disposable Boat sandboxes, checks the resulting patch with two separate checker sandboxes that have no secrets, and holds the verified patch until a human approves it.

## How a run works

```text
goal → write → check → pass? → 2 checks → human OK
                 │
                 └─ fail → back to plan → next round
```

Terms used below:

- **Boat**: a disposable Linux sandbox hosted at `boat.dev`. Every Boat a run creates is labeled with the run ID and deleted when the run finishes.
- **Harness**: an AI coding agent CLI running inside a Boat (such as `codex`, `claude`, `opencode`, or `pi`).
- **Effort**: how wide the search loop goes when a first attempt fails (`low`, `normal`, or `max`).
- **Final gate**: two separate, freshly booted checker Boats (`noEnv=true`, no API keys or secrets injected, and neither is the writer Boat) that apply the patch to a clean checkout and run your test command. Both must pass and execute at least one real test.
- **Receipt**: a SHA-256 receipt, a JSON record (`kind=run`) of the exact patch, the commit it applies to, the two checker verdicts, and the test command. `promote` and `apply` refuse any tampered, legacy, or single-checker receipt.
- **Conviction**: a `high`, `medium`, or `low` diagnostic label, written by the AI harness, shown next to `Original goal` in the run summary. It is informational only and never approves or blocks a patch.

## Install

Download one binary from the [latest release](https://github.com/zozo123/boat-factory/releases/latest), rename it to `boatfactory` (`boatfactory.exe` on Windows), and put it on your `PATH`. Check it against `checksums.txt` from the same release. Live runs need `git` and a `BOAT_API_KEY` from [boat.dev](https://boat.dev); `--dry` and `doctor --offline` need no key.

| System | File |
| --- | --- |
| macOS, Apple Silicon | `boatfactory-darwin-arm64` |
| macOS, Intel | `boatfactory-darwin-amd64` |
| Windows x64 | `boatfactory-windows-amd64.exe` |
| Windows ARM64 | `boatfactory-windows-arm64.exe` |
| Linux x86_64 | `boatfactory-linux-amd64` |
| Linux ARM64 | `boatfactory-linux-arm64` |

```sh
boatfactory version
boatfactory doctor
```

## Quick start

```sh
# Single task (normal effort: 1 -> 2 -> 1 rounds, 4 Boats on a clean first pass)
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

## Commands

| Command | What it does |
| --- | --- |
| `help` | Print command list and usage. |
| `run` | Run one or more tasks in isolated Boat sandboxes through the unified loop and 2-checker final gate. |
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
| `version` | Print the Boatfactory version (`v10.0.0`). |

## How research ideas map to settings

| Idea (credit) | Where it lives in Boatfactory |
| --- | --- |
| Width schedule and multi-round search (AlphaCode, Tree-of-Thoughts) | `--effort low` (`[1]`), `normal` (`[1,2,1]`), `max` (`[1,4,2,1]`) in one unified loop. |
| Cross-attempt handoff board (Reflexion, SWE-Search) | Capped, sanitized handoff notes shared across rounds inside the same run; treated as untrusted text. |
| Diverse agent ensemble (Multi-Agent Debate) | `--harnesses codex,claude,...` rotates harnesses across parallel slots and across width-1 rounds; unavailable harnesses count as infra errors, not task failures. |
| Separate secret-free verification (Hermetic CI, Google TAP) | Mandatory 2-checker `noEnv=true` final gate, zero-test guard, and git-level protected-file guard (blocks edits to tests and CI). |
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

Proven: Boatfactory compiles to a single native Blood binary on Windows, Mac, and Linux, enforces its 2-checker `noEnv=true` final gate, zero-test guard, protected-file guard, tamper-evident receipts, and Blood-only/CLI-only/Boat-only invariants in CI, passes 73 unit tests without a prior build, and cleans up every Boat it creates (verified HTTP 404 after runs) on real multi-file Python repos (`mistune`, `bottle`). Not yet proven: large-scale pass-rate benchmarks across dozens of languages and repos, long-horizon multi-PR orchestration, and automated cost-per-merge curves across `low`/`normal`/`max` effort levels—those are tracked with explicit evidence gates in [ROADMAP.md](ROADMAP.md).
