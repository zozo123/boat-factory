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
[![License: MIT](https://img.shields.io/github/license/zozo123/boat-factory)](LICENSE)

Website: [https://zozo123.github.io/boat-factory/](https://zozo123.github.io/boat-factory/)

Boat factory v12.5.0 runs coding tasks from your terminal. A **Boat** is a temporary Linux virtual machine (VM) on [boat.dev](https://boat.dev). A **writer** proposes a patch, a set of changes to your files. A **checker** tests the patch in a separate Boat. Two fresh final checkers must pass before the patch is **held**, meaning it waits for a person to review and approve it.

A **grid** runs independent tasks in parallel using the same `boatfactory run` command. **Shift-left preflight** means checking your setup before starting a Boat. See the [changelog](CHANGELOG.md) for release notes.


![Boat factory v12.5.0 real terminal run: install, doctor, init, dry run, live small run passing in 41s on 4 Boats for $0.000195](docs/launch/demo.gif)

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
- [Launch blog post (v12.5.0)](https://zozo123.github.io/boat-factory/blog/launch/)

## Install

Every channel below installs the latest release. Run `boatfactory version` to check.

| Channel | Command | Status |
| --- | --- | --- |
| Homebrew (macOS, Linux) | `brew install zozo123/tap/boatfactory` | Live |
| npm | `npx boatfactory` | Live |
| Scoop (Windows) | `scoop bucket add zozo123 https://github.com/zozo123/scoop-bucket` then `scoop install boatfactory` | Live |
| Nix | `nix run --no-write-lock-file github:zozo123/boat-factory -- version` | Live |
| [NUR](https://github.com/zozo123/nur-packages) (Nix User Repository) | `nix profile install --no-write-lock-file 'github:nix-community/NUR#repos.zozo123.boatfactory'` | Waiting for review |
| macOS and Linux installer | `curl -fsSL https://raw.githubusercontent.com/zozo123/boat-factory/main/install.sh \| sh` | Live |
| Windows PowerShell installer | `irm https://raw.githubusercontent.com/zozo123/boat-factory/main/install.ps1 \| iex` | Live |
| Docker | `docker run --rm ghcr.io/zozo123/boatfactory version` | Live |
| mise | `mise use -g github:zozo123/boat-factory` | Live |
| GitHub Actions | `uses: zozo123/setup-boatfactory@v1` | Live |
| GitHub release | Download a binary from the [latest release](https://github.com/zozo123/boat-factory/releases/latest) | Live |
| Chocolatey (Windows) | `choco install boatfactory` | Waiting for Chocolatey moderation |
| winget (Windows) | `winget install --id Zozo123.Boatfactory --exact` | Waiting for Microsoft review |
| aqua | Add `zozo123/boat-factory` to `aqua.yaml` ([aqua-registry#67302](https://github.com/aquaproj/aqua-registry/pull/67302)) | Waiting for review |
| AUR (Arch Linux) | `boatfactory-bin` | Prepared, not published yet |

mise holds back releases published in the last 24 hours by default. To get a brand-new release right away, pin it, for example `mise use -g github:zozo123/boat-factory@12.5.1`.

In Docker, mount your repository at `/workspace`:

```sh
docker run --rm -v "$PWD:/workspace" -e BOAT_API_KEY ghcr.io/zozo123/boatfactory run "fix a bug" --verify-cmd "npm test" --dry
```

In GitHub Actions:

```yaml
- uses: zozo123/setup-boatfactory@v1
  with:
    version: latest # or a release such as v12.5.1
- run: boatfactory version
```

## Check your setup and estimate cost

Run `boatfactory` for the three-step quickstart. To try it without a project or API key, run `boatfactory init`, then `boatfactory run --workspace ./boatfactory-demo --dry "Fix add in math.sh"`. The demo's `sh test.sh` fails on purpose. The preview starts no Boats and spends nothing.

Use a Git project with at least one commit (a saved version of the project). Install Git, `curl` for contacting Boat, and `sh` for checking shell syntax. On Windows, use Git Bash. Replace `npm test` with the project's test command or omit `--verify-cmd` if there is one clear test runner.

```sh
boatfactory doctor --offline --workspace . --verify-cmd "npm test" --size small --parallel 8
boatfactory run "Fix the parser" --workspace . --verify-cmd "npm test" --dry
```

`doctor` checks your tools, local run records (the ledger), and the fixed version of CrystalFab, the default engine. With `--workspace`, it checks the current Git commit (`HEAD`) and test command syntax. You can also check a task, the writer's coding tool (its **harness**), Boat size, and how many tasks can run at once. Each failed check includes a fix. Add `--json` for a structured report that scripts can read.

```sh
boatfactory doctor --workspace . --task "Fix the parser" --harness codex --wallet-floor 2.50
```

For online checks and live runs, set `BOAT_API_KEY` to your key from [boat.dev](https://boat.dev). Keep the key out of Git. `doctor --offline` skips account checks. A dry run without a key works offline. With a key, the plan checks whether Boat allows starts and shows your wallet balance.

The **wallet floor** is the minimum balance required before starting a Boat. Set `BOATFACTORY_WALLET_FLOOR` in US dollars or override it with `--wallet-floor 2.50`. This checks the current balance before each start. It does not reserve funds or cap spending.

By default, preflight checks syntax with `sh -n -c` without running your command. **`--smoke` runs the command locally** in your workspace once, even for a dry run. Use it only with a command you trust. It reports the starting result after up to 30 seconds. Exit 126 or 127 means the command could not run. That stops the run with exit 2 and a suggested fix. Other test failures and timeouts provide a baseline and allow work to continue. Live checks must test something real and report failures.

## Run one task or a grid

```sh
boatfactory run "Fix the parser" --workspace . --verify-cmd "npm test" --smoke
boatfactory run "Fix the parser" "Handle empty input" --workspace . --verify-cmd "npm test" --dry
```

For a grid, put one task per line in `jobs.txt`. Blank lines and lines starting with `#` are ignored. This example creates the list and previews it. Remove `--dry` to start the tasks.

```sh
printf '%s\\n' 'Fix the parser' 'Handle empty input' > jobs.txt && boatfactory run --tasks jobs.txt --parallel 8 --dry
```

`--parallel` sets how many tasks can run at once. It defaults to 2 and stays between 1 and 20. An online grid lowers this number when Boat reports a smaller positive limit through `GET /limits`, its account status request. Each task has its own run ID, log, checks, and decision. The grid prints each start and finish, then lists costs and next commands in task order. Use `--detach` to run a single task in the background.

### Swarm and best-of-N

A **swarm** splits one large task into independent subtasks, runs those writers on parallel Boats, merges the patches into one change, then runs the independent check on the merged result. Use `--swarm`. If the task already lists numbered or bulleted items, those lines are the subtasks. Otherwise a planner Boat proposes 2 to 5 subtasks. A swarm uses one task, not a grid.

**Best-of-N** runs N candidate writers on the same task. Each candidate still gets a separate checker. Boat factory keeps a passing candidate, preferring the higher test score. If none pass, the run is rejected. It does not graft pieces from losing patches. Use `--best-of N` with N from 2 to 8.

Both flags stay on `boatfactory run`. A single run starts at most 20 Boats. Cleanup deletes only the Boats that run created. Two fresh final checkers still have to pass, and a person still approves with `--human-ok`.

```sh
boatfactory run "Fix add, mul, and greet" --swarm --workspace . --verify-cmd "npm test" --dry
boatfactory run "Fix the parser" --best-of 3 --workspace . --verify-cmd "npm test" --dry
```

Measured live grid proof (v12.4.0): 6 independent Python tasks with `--parallel 6 --size small --effort low --smoke` held 6/6 patches for human review in 52s wall time (264 Boat-seconds, 24 Boats created and 24 deleted, est. `$0.00132` VM cost at `$0.018/hr` for `small`; model charges separate).

### Read the estimate

**Wall time** is elapsed time from start to finish. **Boat-seconds** add up each Boat's running time. Two Boats running together for 60 seconds use 120 Boat-seconds in 60 seconds of wall time. Multiply Boat-seconds by the hourly rate and divide by 3,600 to estimate VM cost. Model charges are separate.

| Boat size | USD per hour |
| --- | ---: |
| small (used when omitted) | $0.018 |
| default | $0.036 |
| large | $0.072 |
| xlarge | $0.144 |

The low estimate assumes a clean first pass with four Boats per task for 60 seconds each, or less if the Boat lifetime (`--ttl`) is shorter. The high estimate uses the full lifetime (600 seconds by default) for every planned Boat, including backups and up to two extra tries per final checker after service errors. A cached initial check can save one Boat. An early failure can also use fewer. These are planning estimates. The dry summary shows actual usage of zero.

## How a run works

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="site/diagrams/svg/core-loop-desktop-dark.svg">
  <img src="site/diagrams/svg/core-loop-desktop-light.svg" alt="Task, then a writer Boat, then a separate checker Boat, then two final checks, then a person approves." width="1100">
</picture>

- **Effort** controls how many writers try each round. `low` and `normal` (the default) try one writer. Experimental `max` tries up to four rounds with 1, 4, 2, then 1 writer. It stops early if progress stalls. Use `--harnesses codex,claude` to rotate tools.
- A **backup** is a second writer on a fresh Boat. It can start after 480 seconds of silence (`--stall-seconds`) or 840 seconds of work. The first passing result wins. Service failures can trigger up to three retries on the same Boat.
- The **final gate** requires two fresh checker Boats. Neither is the writer. Both run without injected credentials (`noEnv=true`). Both must pass. Changes to protected files such as tests are refused.
- A **receipt** records the starting commit, test command, patch fingerprint (SHA-256), checker results, cleanup, and time. The writer's confidence and notes are for review only.

### Review a held patch

Replace `<run-id>` with the ID printed by the run. Inspect the patch first.

```sh
boatfactory diff <run-id>
```

Only a person who approves the exact change should run the following commands. Applying a patch leaves the changes uncommitted.

```sh
boatfactory promote <run-id> --human-ok
boatfactory apply <run-id> --human-ok
```

## Manual download

The one-line installer picks the right file for your system, checks it against `checksums.txt` (a list of file fingerprints that detect damaged or changed downloads), and installs it to ``/.local/bin` on macOS and Linux or `%LOCALAPPDATA%\boatfactory` on Windows, where it also adds that folder to your user `PATH`. It needs no administrator rights. On macOS and Linux, it tells you how to add ``/.local/bin` to your `PATH` if needed.

To install manually, download one binary from the [latest release](https://github.com/zozo123/boat-factory/releases/latest), check it against `checksums.txt`, rename it to `boatfactory` (`boatfactory.exe` on Windows), and put it on your `PATH`.

| System | File |
| --- | --- |
| macOS, Apple Silicon | `boatfactory-darwin-arm64` |
| macOS, Intel | `boatfactory-darwin-amd64` |
| Windows x64 | `boatfactory-windows-amd64.exe` |
| Windows ARM64 | `boatfactory-windows-arm64.exe` |
| Linux x86_64 | `boatfactory-linux-amd64` |
| Linux ARM64 | `boatfactory-linux-arm64` |

## Verify a download

Each release is built by GitHub Actions from its Git tag, and each binary gets a build provenance attestation: a signed statement from GitHub that names the workflow, commit, and tag that built the file.

```sh
# Check the checksum (a SHA-256 fingerprint of the file) against the release list
sha256sum -c checksums.txt --ignore-missing      # macOS: shasum -a 256 -c checksums.txt

# Check that GitHub built this exact file from this repository
gh attestation verify boatfactory-linux-amd64 --repo zozo123/boat-factory
```

`checksums.txt` and `SHA256SUMS` hold the same list. The installers, npm, Homebrew, Scoop, and the GitHub Action already check `checksums.txt` before installing. On Windows, the `.exe` file properties show Product name "Boat factory" and the release version. The Windows binaries are not code-signed, so a few antivirus engines on VirusTotal (a site that scans files with many antivirus engines) may flag them by guesswork. The checksum and attestation show the file is the one this repository built.

## Commands

| Command | What it does |
| --- | --- |
| `help` | Print command list and usage. |
| `init` | Create a tiny Git demo in `./boatfactory-demo` or an empty directory selected with `--dir`. Use `--json` to get the preview and live commands. |
| `run` | Fix a task in Boats. Writers and checkers run in separate Boats, and a person approves the result. |
| `diff` | Print the held patch and evidence summary for a run. |
| `promote` | Mark a held receipt as human-approved (requires `--human-ok`). Use `--json` for approval status and suggested fixes. |
| `apply` | Apply an approved patch cleanly to the workspace without committing (requires `--human-ok`). |
| `ps` | List recent runs and their states. |
| `logs` | Show logs and round handoffs for a run. |
| `stop` | Stop a run: kill its process and its detached child processes (parallel attempts, or every task of a multi-task batch), then delete only its Boats. |
| `gc` | Delete orphaned Boats labeled `managed-by=boatfactory`. |
| `doctor` | Check local tools, Boat API reachability, and wallet balance (`--offline` skips API checks). |
| `engine` | Inspect or install the pinned CrystalFab engine (`engine.lock.json`). |
| `crystalfab` | Same as `engine`: show the pinned CrystalFab commit, or clone it with `crystalfab install`. It does not run CrystalFab. |
| `version` | Print the Boatfactory version (`v12.6.0`), or the version and tagline with `--json`. |

Inspired by [poteto/brainmaxxing](https://github.com/poteto/brainmaxxing) (MIT, unproven here), a successful `promote <run-id> --human-ok` appends one lesson line to ``/.boatfactory/brain/<repo-key>.md`, and later writer prompts for that repo include the newest lessons up to 1,500 characters, fenced as untrusted notes; the oldest lines drop off past the cap, and deleting the file clears the saved lessons.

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

## How research ideas map to settings

| Idea (credit) | Where it lives in Boatfactory |
| --- | --- |
| Width schedule and multi-round search (AlphaCode, Tree-of-Thoughts) | `--effort low` / `normal` (`[1]`); `--effort max` (`[1,4,2,1]`, unproven) in one unified loop. |
| Cross-attempt handoff board (Reflexion, SWE-Search) | Capped, sanitized handoff notes shared across rounds inside the same run; treated as untrusted text. |
| Diverse agent ensemble (Multi-Agent Debate) | `--harnesses codex,claude,...` rotates harnesses across parallel slots and across width-1 rounds; unavailable harnesses count as infra errors, not task failures. |
| Swarm split-and-merge | `--swarm` splits one task into independent subtasks, runs them on parallel Boats, merges the patches, then checks the merged result. |
| Best-of-N selection | `--best-of N` runs N writers on the same task and keeps the candidate chosen by the independent check (pass/fail plus a simple score). |
| Separate secret-free verification (Hermetic CI, Google TAP) | Mandatory 2-checker `noEnv=true` final gate, zero-test guard, and git-level protected-file guard (blocks edits to tests and CI). |
| Speculative execution (Apache Spark speculative tasks) | One backup writer per writer, started on a fresh Boat after 840 seconds or --stall-seconds (default 480s) of silence. The first to pass checks wins; the other is stopped and its Boats are deleted. |
| Action cache (Bazel) | Initial checks are cached in `/.boatfactory/cache, keyed by base commit, patch, verify command, and engine pin. Evidence marks reused results as cached; both final checkers always run fresh. |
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