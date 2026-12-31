<p align="center">
  <img src="assets/banner.jpg" alt="Boat factory harbor workshop" width="100%" />
</p>

<h1 align="center">boatfactory</h1>

<p align="center">
  <strong>Boat factory is your low-maintenance, affordable BFF</strong>
</p>

<p align="center">
  <a href="https://github.com/zozo123/boat-factory/actions/workflows/ci.yml"><img src="https://github.com/zozo123/boat-factory/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="https://github.com/zozo123/boat-factory/releases/latest"><img src="https://github.com/zozo123/boat-factory/releases/latest"><img src="https://img.shields.io/github/v/release/zozo123/boat-factory?color=1F7A8C&label=release" alt="Latest Release" /></a>
  <img src="https://img.shields.io/badge/platforms-macOS%20%7C%20Windows%20%7C%20Linux-C97A36" alt="macOS, Windows, Linux" />
  <img src="https://img.shields.io/badge/language-Blood%200.0.23-3A2618" alt="Blood 0.0.23" />
</p>

`boatfactory` is one standalone command-line program for macOS, Windows, and Linux, written in [Blood](https://blood-lang.org/). You do not need Blood, the Boat CLI, or Python installed on your computer.

A **Boat** is a small, disposable Linux virtual machine on [boat.dev](https://boat.dev). A **patch** is a unified `git diff` of proposed changes to your repository.

1. A **writer Boat** edits production code in a copy of your repo and produces a patch.
2. Separate **checker Boats** test that patch. Every checker starts with `noEnv=true`, meaning it has no account secrets and no AI API keys. The final gate requires **two distinct `noEnv=true` checker Boats** to both pass.
3. A person reviews the evidence summary and decides whether to approve with `--human-ok`.

**CrystalFab** ([zozo123/crystalfab](https://github.com/zozo123/crystalfab), Apache-2.0) is pinned as the default engine in `engine.lock.json` and is not vendored into this repo.

## Quick start: `boatfactory run`

```bash
boatfactory run "Fix normalize_price in pricing.py" --workspace .
```

What `run` does:

- **Auto-detects `--verify-cmd`** (the test command) when the repo has one unambiguous test runner, or asks you to pass `--verify-cmd "<cmd>"`.
- **Attempt 1 (4 Boats on pass):** runs 1 writer Boat + 1 `noEnv=true` check Boat. If it passes, it goes straight to the final gate (4 Boats total). If it hits an infrastructure error (for example `exit=127` command not found or a dead worker), it stops immediately.
- **At most 1 retry on genuine task failure (6 Boats max):** if Attempt 1 fails the task check, Attempt 2 starts a fresh writer Boat from the **clean base commit** carrying a short **handoff note** (up to 600 characters in `.boatfactory/handoff.md` with `Goal`, `Missed`, `Rule`, and `Broken case`). The note is automatically stripped from the patch, treated as untrusted text, never sent to checkers, and never counted as evidence. Agents still cannot edit tests; any broken case is listed in the evidence summary as a suggested test for a person to add.
- **Final gate (unchanged):** applies the patch in a scratch `git` tree to verify that no protected files (tests, CI workflows, check scripts, build/test configs, or `--protect <glob>` paths) were modified, runs **two distinct `noEnv=true` checker Boats** on the base snapshot with base protected files restored, confirms every Boat is deleted via the Boat API (HTTP 404), writes a **receipt** (a JSON record of hashes, Boat IDs, and check results) to `~/.boatfactory/runs/<run-id>/receipt.json`, and holds the patch until you approve it.

## Approve and apply

```bash
boatfactory diff <run-id>
boatfactory promote --receipt ~/.boatfactory/runs/<run-id>/receipt.json --human-ok
boatfactory apply <run-id> --human-ok
```

- `promote` recomputes the patch SHA-256 on disk, checks that `boats_created` and `boats_stopped` match, checks two distinct checker IDs different from the writer, verifies the run exists in your local ledger (`~/.boatfactory`), and requires `--human-ok`.
- `apply` applies the verified patch locally to your working tree and never commits or pushes.

## Commands

| Command | Purpose |
| --- | --- |
| `boatfactory run "<task>" --workspace <dir>` | Run a task with 1 writer + 1 check, at most 1 clean-base retry, and the 2-checker final gate (`--verify-cmd`, `--protect`, `--harness`, `--model`, `--detach`, `--dry`, `--json`) |
| `boatfactory diff <run-id>` | Preview the verified patch, file hashes, and `git apply --check` |
| `boatfactory promote --receipt <file> --human-ok` | Verify a receipt against disk and local ledger and approve promotion |
| `boatfactory apply <run-id> --human-ok` | Apply a verified patch locally (never commits or pushes) |
| `boatfactory ps [--active] [--json]` | List recorded runs (dead PIDs are reconciled to `exited`) |
| `boatfactory logs <run-id> [-f]` | Read or follow a run's log |
| `boatfactory stop <run-id>` | Stop a run and delete only the Boats that run created |
| `boatfactory gc [--run <id>]` | Clean up managed `boatfactory` Boats |
| `boatfactory doctor` | Check local tools, ledger permissions, CrystalFab pin, and Boat API |
| `boatfactory engine [install]` | Inspect or install the pinned CrystalFab commit from `engine.lock.json` |
| `boatfactory version` | Print the CLI version |

## What was removed in v7.0.0

In v7.0.0 we audited every command, flag, phase, and module against live evidence (see [docs/CONVICTION.md](docs/CONVICTION.md)) and deleted everything unproven or overlapping:

- Multi-phase Liquid/Fleets/Crystal search (`yolo`, `--effort`, `--max-boats`, `--fast-cmd`, `--fleet-cmd`, `--break-cmd`, `--liquid-boats`, `--seed`) — replaced by `run` with at most 1 clean-base retry.
- Overlapping or unproven commands: `loop`, `spawn`, `fanout`, `fleet`, `autocaptain`, `store`, `relay`, `fractal`, `blind`, `queue`, `factory`, `status`, `attach`, `base`, `limits`, `context`, `sources`, `check`, and startup self-update. Use `run --detach` + `ps` / `logs` / `stop` / `gc` instead.

## Install

Download one binary from the [latest release](https://github.com/zozo123/boat-factory/releases/latest). Live runs need `BOAT_API_KEY` from [boat.dev](https://boat.dev); `--dry` and `doctor --offline` need no key.

| System | File |
| --- | --- |
| macOS, Apple Silicon | `boatfactory-darwin-arm64` |
| macOS, Intel | `boatfactory-darwin-amd64` |
| Windows x64 | `boatfactory-windows-amd64.exe` |
| Windows ARM64 | `boatfactory-windows-arm64.exe` |
| Linux x86_64 | `boatfactory-linux-amd64` |
| Linux ARM64 | `boatfactory-linux-arm64` |
