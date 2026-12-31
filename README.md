<p align="center">
  <img src="assets/banner.jpg" alt="Boat factory harbor workshop" width="100%" />
</p>

<h1 align="center">boatfactory</h1>

<p align="center">
  <strong>Boat factory is your low-maintenance, affordable BFF</strong>
</p>

<p align="center">
  <a href="https://github.com/zozo123/boat-factory/actions/workflows/ci.yml"><img src="https://github.com/zozo123/boat-factory/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="https://github.com/zozo123/boat-factory/releases/latest"><img src="https://img.shields.io/github/v/release/zozo123/boat-factory?color=1F7A8C&label=release" alt="Latest Release" /></a>
  <img src="https://img.shields.io/badge/platforms-macOS%20%7C%20Windows%20%7C%20Linux-C97A36" alt="macOS, Windows, Linux" />
  <img src="https://img.shields.io/badge/language-Blood%200.0.23-3A2618" alt="Blood 0.0.23" />
</p>

`boatfactory` is one command-line program for Mac, Windows, and Linux. It is written in [Blood](https://blood-lang.org/). You do not need Blood, the Boat CLI, or Python on your computer.

A **Boat** is a small, disposable Linux virtual machine on [boat.dev](https://boat.dev).

1. A **writer Boat** writes a small program or a **patch** (proposed changes to your files).
2. Separate **compute Boats** check it. Each checker starts with `noEnv=true`, which means it gets no account secrets and no AI keys. In `run`, `loop`, and `relay`, two distinct checker Boats must both pass.
3. A person decides whether the result moves forward.

The separate check is enforced. If the check is missing, skipped, or runs on the same Boat that wrote the work, the result cannot pass. **CrystalFab** ([zozo123/crystalfab](https://github.com/zozo123/crystalfab), Apache-2.0) is the default engine. It is pinned in `engine.lock.json` and is not copied into this repo.

<p align="center">
  <a href="#use-cases">Use cases</a> ·
  <a href="#install">Install</a> ·
  <a href="#change-a-local-repo">Change a repo</a> ·
  <a href="#a-person-approves">Approve</a> ·
  <a href="#all-commands">Commands</a>
</p>

## Start here: `boatfactory run`

`boatfactory run` is the main front-door command for changing a repository:

```bash
boatfactory run "Fix normalize_price in pricing.py" --workspace . --effort normal
```

- **Auto-detects `--verify-cmd`** when the repo has one unambiguous test runner (and prints what it chose; otherwise asks you to pass `--verify-cmd "<cmd>"`).
- **`--effort low|normal|max`** sets Boat caps only; it never weakens the final gate.
- **First pass (small):** runs 1 writer Boat + 1 check Boat. If it passes, it goes straight to the final gate (4 Boats total, no extra agent). If it hits an infrastructure/environment error (such as `exit=127` command not found or a dead worker), it stops without escalating.
- **Back to the plan on task failure:** for `normal` and `max`, when a check fails, each retry starts from the **clean base commit** unless the failed patch made measurable progress (more checks passed or a score). Before editing code, the retry writes a short **handoff note** (up to 600 characters in `.boatfactory/handoff.md`, automatically stripped from the patch and treated as untrusted text) naming the goal, what the failed attempt missed, one rule that fixes it, and the exact broken case. Those notes pass to parallel retries (**Liquid** and **Fleets**) and to the combine step (**Crystal**), which gets the leading patch plus the best other note and is skipped when the leader already passed the full check. Handoff notes never reach the final checkers and never count as evidence. Agents still cannot edit tests; any broken case is listed in the evidence summary as a suggested test for a person to add.
- **Unchanged final gate:** prints one short plain-English line per handoff (`plan -> write -> check failed -> back to plan: <rule>`), checks changed files via `git` in a scratch tree, runs **two distinct `noEnv=true` checker Boats** on the base snapshot, sweeps and confirms every Boat deleted via the API, and shows the original goal beside the changed files and notes in the evidence summary so a person can decide whether the goal still holds before running `boatfactory promote --receipt <receipt.json> --human-ok`.

The failure-back-to-plan and maker/breaker handoff flow was inspired by [this post](https://x.com/stackedlol/status/2138379320444039187), which sketches a multi-role software loop using the ten *sefirot* (attributes) of the Kabbalah tree — a classical Jewish mystical framework borrowed here purely as a naming map for existing parts, not as an extra agent scheduler or a claim of better results:

| Role (inspiration) | What exists in `boatfactory run` | Done by |
| --- | --- | --- |
| **Keter** (goal) | Original task prompt shown again in the evidence summary | Person |
| **Chokhmah** (ideas) | Parallel Liquid approaches (`yolo_approach_for`) | Writer Boats |
| **Binah** (plan) | Handoff note (`Goal / Missed / Rule / Broken case`) on retry | Writer Boat (stripped before gate) |
| **Chesed** (build) | Writer Boat editing production code | Writer Boat |
| **Gevurah** (break) | Check Boat (`--verify-cmd` and optional `--break-cmd`) | `noEnv=true` check Boat |
| **Tiferet** (combine) | Crystal step (leading patch + best other note; skipped if leader already passes full check) | Writer Boat (when needed) |
| **Netzach** (long jobs) | Background detached runs (`--detach`, `ps`, `logs`, `stop`) — no separate long-job agent | CLI / code |
| **Hod** (review changes) | Protected-file check, added/changed file list, and evidence summary | Code + Person |
| **Yesod** (staging) | Held patch + receipt in `~/.boatfactory` before `apply` — no separate staging environment | CLI / code |
| **Malkhut** (ship) | `boatfactory promote --human-ok` / `apply` | Person |
- **Background runs:** add `--detach`, then use `boatfactory ps`, `boatfactory logs <run-id>`, `boatfactory stop <run-id>`, and `boatfactory gc`.

### Check-file protection and what remains unprotected

Enforced in `boatfactory run`, `boatfactory yolo`, and `boatfactory loop`. Before final checking, `boatfactory` applies the candidate patch in a scratch git tree and reads the actual changed paths from `git` itself (so C-quoted paths and diff-header tricks cannot bypass it). It refuses patches that touch CI workflows, `.gitattributes`, `.pth` startup hooks, test directories/files (`tests/`, `test.py`, `tests.py`, `test_*`, `*_test.*`, `*_spec.*`, `*.spec.*`), test/build configs at any depth (`pyproject.toml`, `.pytest.ini`, `package.json`, `Makefile`, `sitecustomize.py`, `vite.config.*`, `vitest.config.*`, etc.), modules or packages shadowing Python stdlib or check-runner modules (such as `unittest.py` or `unittest/__main__.py`; under `src/` or `lib/` only when the check command or pytest config puts that directory on the import path), any repo file or module name referenced in the check command (tokenized across all whitespace and shell separators), or any `--protect <glob>` pattern you pass. Legitimate config changes end in an explicit refusal for a human decision rather than a silent revert. In `run` and `yolo` final `noEnv=true` checkers, base protected files are also verified against and restored from the base commit before running `verify_cmd`. The evidence summary also lists all **added files** separately so the approving person sees every new file before approving.

**What remains unprotected:** no path rule can catch everything, because the code under test runs in the same process as the tests (so an ordinary production file imported by the tests can still misbehave at runtime). Check commands whose targets are constructed dynamically outside the literal command string also cannot be resolved statically — pass `--protect <glob>` for repo-specific check helpers, and review the evidence summary's added/changed file list before approving.

### Receipt verification and what it does not protect against

`boatfactory promote --receipt <receipt.json> --human-ok` recomputes the patch file's SHA-256 on disk (refusing missing or modified patch files), checks that `boats_created` and `boats_stopped` match as sets, requires two distinct checker Boat IDs present in `boats_created` and different from `writer_boat`, refuses non-empty `error` or `breaker_ok=false`, and verifies `run_id` against the local run ledger (`~/.boatfactory`), failing closed on unknown runs.

**What this does not protect against:** someone who has write access to your local machine and can also edit `~/.boatfactory`. This is a local integrity check, not tamper-proof cryptographic attestation.

## Advanced commands & use cases

<p align="center">
  <img src="assets/use-cases.png" alt="Nine use cases: one task, local repo, race several writers, background runs, several folders, ensemble, compute only, grid, and approval." width="100%" />
</p>

| Use case | Command |
| --- | --- |
| Write one small program and check it | `boatfactory run --task "sum of 1 to 3" --expect 6` |
| Change a local repo or worktree (a separate checked-out folder of a repo) | `boatfactory loop --workspace . --prompt task.md --verify-cmd "pytest"` |
| Let several writers try the same task | `boatfactory loop --workspace . --prompt task.md --verify-cmd "pytest" --harnesses codex,claude,kimi` |
| Start a run in the background | `boatfactory spawn --detach --workspace . --prompt task.md --verify-cmd "pytest"` |
| Run one loop per folder | `boatfactory fanout --workspaces ../a,../b --prompt task.md --verify-cmd "pytest"` |
| Several tries for one job, sharing one Store Boat (a Boat that keeps files in memory) | `boatfactory fleet --mode hybrid --scenario logo --live` |
| Compute only, no model and no AI keys | `boatfactory fleet --mode compute --live` |
| Several ensembles that share one Store Boat | `boatfactory autocaptain --mode hybrid --lanes logo,math --live` |
| Run a cooling search from broad exploration to focused repair | `boatfactory yolo --workspace . --prompt task.md --fast-cmd "pytest -q" --verify-cmd "pytest"` |
| Hand a hard scored task from one fresh agent to the next | `boatfactory relay --workspace . --prompt task.md --score-cmd "sh score.sh" --legs 3` |
| Run a recursive (fractal) tree of Boat jobs with hard caps | `boatfactory fractal --workspace . --spec tree.json --verify-cmd "pytest" --max-depth 2 --max-fanout 2` |
| Approve a result | `boatfactory apply <run-id> --human-ok` or `boatfactory promote --receipt <receipt.json> --human-ok` |


## YOLO cooling search

`boatfactory yolo` runs a multi-walker cooling search over CrystalFab, printing real Boat counts per phase and keeping every attempt (failures included) in the run's ledger folder:

1. **Liquid** (default `4` parallel writer Boats from base with varied approaches, fast check labeled `lightly-checked`).
2. **Fleets** (promotes the best candidate plus one seeded random survivor from a different lineage as `2` parallel fleets; each continues from its actual parent patch, receives concise failure/result notes from the Liquid board, and shares fleet notes only within its fleet).
3. **Crystal** (`1` leader, small repairs from its actual patch, isolated full check, optional `--break-cmd` destructive pass on a separate `noEnv=true` Boat).

**YOLO is search-only.** It reserves final-checker Boats first and enforces the unchanged gate: **two distinct `noEnv=true` checker Boats** on your original repository snapshot (the shared board never reaches checkers, and patches editing check scripts, CI workflows, or bare test-runner suites like `pytest`/`tests/` are blocked), a 1-minute evidence summary with winner lineage, and a hold until a person runs `boatfactory promote --receipt <receipt.json> --human-ok`.

```bash
boatfactory yolo --workspace . --prompt task.md \
  --fast-cmd "pytest -q tests/smoke.py" \
  --fleet-cmd "pytest -q tests/core.py" \
  --verify-cmd "pytest" \
  --liquid-boats 4 --max-boats 16 --max-minutes 30
```

<p align="center">
  <img src="assets/yolo-cooling-run.png" alt="Left: Real live 4-writer boatfactory yolo run (16/16 Boats, lineage base -> liq-3 -> flt-1 -> cry-0). Right: Separate Python search-rule simulation across 5 test problems (60 fresh seeds)." width="100%" />
</p>

The table below shows a **separate Python simulation** of the cooling search rule on 5 mathematical/scientific test problems (60 fresh held-out seeds each, equal unified cost across 30 `noEnv=true` Boats — not live CLI coding runs):

| Held-out test problem (Python simulation, 60 seeds) | Parallel restarts | Standard relay | Cooling rule (sim) | Win rate vs relay |
| --- | --- | --- | --- | --- |
| Spin Glass 8×8 (physics) | `-0.203` | `-0.297` | **`-0.547`** | **100%** (60W/0L, `p_holm < 0.0001`) |
| TCR–pMHC Binding (biophysics) | `-0.274` | `-0.383` | **`-0.512`** | **78%** (47W/13L, `p_holm < 0.0001`) |
| NK Rugged N=24 (evolution) | `0.372` | `0.342` | **`0.330`** | **65%** (39W/21L) |
| Navier-Stokes 2D (fluid PDE) | `-0.225` | `-0.352` | **`-0.388`** | **62%** (37W/23L) |
| HP Protein Folding L=28 | `-2.000` | `-3.000` | **`-3.000`** (Q1 `-5.0`) | **60%** (25W/17L, 18 ties) |

<p align="center">
  <img src="assets/yolo-navier-stokes.png" alt="Top: 64x64 2D Navier-Stokes vorticity field under fixed representative forcing on a noEnv=true Boat. Bottom-right: Separate 60-seed Python forcing-search simulation." width="100%" />
</p>

Full ablation table, live 4-writer run details, dropped ideas, and references live in [docs/yolo-research.md](docs/yolo-research.md).

## Install

<p align="center">
  <img src="assets/install.png" alt="One download for Mac, Windows, or Linux, then three steps: download, check the version, add BOAT_API_KEY for live runs." width="100%" />
</p>

Download one file from the [latest release](https://github.com/zozo123/boat-factory/releases/latest). Live runs need `BOAT_API_KEY` from boat.dev. Offline plans need no key.

| System | File |
| --- | --- |
| macOS, Apple Silicon | [`boatfactory-darwin-arm64`](https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-darwin-arm64) |
| macOS, Intel | [`boatfactory-darwin-amd64`](https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-darwin-amd64) |
| Windows x64 | [`boatfactory-windows-amd64.exe`](https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-windows-amd64.exe) |
| Windows ARM64 | [`boatfactory-windows-arm64.exe`](https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-windows-arm64.exe) |
| Linux x86_64 | [`boatfactory-linux-amd64`](https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-linux-amd64) |
| Linux ARM64 | [`boatfactory-linux-arm64`](https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-linux-arm64) |

Linux binaries need glibc 2.34 or newer. Pick the file for your processor from the table. The commands below download the Apple Silicon build on macOS and Linux, and the Windows x64 build. Change the file name if your processor is different.

macOS and Linux, Apple Silicon example:

```bash
curl -fsSL -o boatfactory https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-darwin-arm64
chmod +x boatfactory
./boatfactory version
./boatfactory doctor
```

On Linux x86_64, use `boatfactory-linux-amd64` instead. On an Intel Mac, use `boatfactory-darwin-amd64`.

Windows (PowerShell), x64 example:

```powershell
curl.exe -fsSL -o boatfactory.exe https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-windows-amd64.exe
.\boatfactory.exe version
```

On Windows ARM64, use `boatfactory-windows-arm64.exe` instead.

### Self-update

Each time you run `boatfactory`, it asks GitHub for the latest release. If there is a newer one, it downloads the file for your system, checks its SHA-256 checksum (a fingerprint of the file) against the release `checksums.txt`, and replaces the installed program. The new version runs from the next start.

If you are offline, the checksum does not match, or the folder is not writable, nothing changes and your command runs as usual. Set `BOATFACTORY_NO_SELF_UPDATE=1` to turn this off.

### Use your own AI subscriptions

You do not need OpenAI, Anthropic, or other AI keys on your computer.

Sign in to your existing AI subscriptions (Claude Pro/Max, ChatGPT Plus/Pro, Kimi, Mistral, Google) or add API keys once on boat.dev under **Agents & Proxying**. Locally, `boatfactory` only needs `BOAT_API_KEY`.

- By default (`--harness auto`), writer Boats use whatever default harness and subscription you chose on boat.dev. A **harness** is the AI coding tool on the writer Boat.
- You can pick any of Boat's 8 harnesses: `claude`, `codex`, `pi`, `opencode`, `prime`, `kimi`, `mistral`, or `antigravity`.
- Pass `--model <model>` to pick a specific model, or `--model default` to let Boat choose the harness default.
- Checker Boats still run with `noEnv=true`, so they never see your subscriptions or keys.

## Change a local repo

<p align="center">
  <img src="assets/workspace-loop.png" alt="Local repo loop: your repo goes to a writer Boat, a separate checker Boat runs your test command, and a person decides whether to apply the patch." width="100%" />
</p>

Start in a Git repository with at least one commit, or in a worktree. `loop` packs your local folder, including uncommitted changes and new files Git does not ignore, and sends it to a writer Boat. Keep secrets out of those files.

The writer returns a git patch. A fresh checker Boat applies the patch and runs your `--verify-cmd`. If it passes, a second fresh checker Boat does the same check again. Both must pass, and they must be different Boats from each other and from the writer. If the second check fails, the run is not held for approval, and the writer can try again if `--max-iters` allows it. `apply` and `promote` refuse a loop receipt that does not record a passed second check. Your local files stay unchanged until you approve the patch. Runs are saved in the local ledger (the folder of run records), `~/.boatfactory/runs/<run-id>/`.

```bash
# Write, check, and allow up to 3 attempts in total if the check fails
boatfactory loop --workspace . --prompt task.md --verify-cmd "pytest" --max-iters 3

# Race writers in parallel
boatfactory loop --workspace . --prompt task.md --verify-cmd "pytest" --harnesses codex,claude,kimi

# Ask another model to review the checked patch
boatfactory loop --workspace . --prompt task.md --verify-cmd "pytest" --review claude

# Start the checker from a snapshot that already has dependencies installed
boatfactory base build --workspace . --setup-cmd "npm ci" --name myrepo-base
boatfactory loop --workspace . --prompt task.md --verify-cmd "npm test" --from myrepo-base
```

`--max-iters 3` allows three attempts in total. The default is one. A **snapshot** is a saved Boat. `--from` starts the checker from that snapshot. The writer still starts fresh.

Other options: `--harness auto|claude|codex|pi|opencode|prime|kimi|mistral|antigravity` picks one writer (default `auto`, your boat.dev default), `--model <model>` picks a specific model, `--size small|default|large|xlarge` sets the Boat size (default `small`), `--ttl <seconds>` sets how long a Boat may live (default 600), and `--idempotency-key <key|auto>` stops a retry from starting the same run twice.

### Background runs

```bash
boatfactory spawn --detach --workspace . --prompt task.md --verify-cmd "pytest"
boatfactory ps
boatfactory logs <run-id> -f
boatfactory status
boatfactory stop <run-id>
```

Detached starts work on Linux, Mac, and Windows. They use a small helper inside the same program, not `nohup` or a shell. `fanout --detach` and the parallel race starts use the same helper.

### Several folders at once

```bash
boatfactory fanout --workspaces ../a,../b --prompt task.md --verify-cmd "pytest" --max-parallel 2
boatfactory fanout --spec tracks.json --detach
```

`fanout` runs one loop per folder and writes one combined `wave-receipt.json`. `--max-parallel` limits how many loops run at once (default 4). Each checked patch still waits for a person. Use `--spec` when each folder has its own task.

### Look inside a running Boat

```bash
boatfactory attach <run-id>                 # interactive: :status, :diff, :events, :logs, :quit
boatfactory attach <run-id> --cmd "git status -s"
boatfactory attach <run-id> --follow
```

`attach` only connects to Boats labeled `managed-by=boatfactory`.

## Fleets

<p align="center">
  <img src="assets/overview.png" alt="How a fleet run works: your computer plans the run, Boats on boat.dev do the work and the checking, and a person approves." width="100%" />
</p>

<p align="center">
  <img src="assets/unit-ensemble-grid.png" alt="Unit, ensemble, grid: a unit is one task, an ensemble is several candidates for one job, a grid is several ensembles sharing one Store Boat." width="100%" />
</p>

<p align="center">
  <img src="assets/two-modes.png" alt="Two modes: compute only, where a second compute Boat checks the results again, and compute plus intelligence, where a writer Boat proposes and a compute Boat scores." width="100%" />
</p>

- **Unit** (`run`): one writer Boat and one separate compute Boat.
- **Ensemble** (`fleet`): several Boats share files through one **Store Boat**, a Boat that keeps files in memory. No Amazon S3 bucket is needed.
- **Grid** (`autocaptain`): several ensembles share one Store Boat. A large grid is a plan only. Live runs stay small.

In compute-only mode every Boat starts with `noEnv=true`. One compute Boat does the work, and a second compute Boat checks the results again.

Without `--live`, `fleet` and `autocaptain` only print the plan.

```bash
boatfactory fleet --mode compute                 # offline plan
boatfactory fleet --mode compute --live
boatfactory fleet --mode hybrid --scenario math --live
boatfactory autocaptain --mode compute           # offline plan
boatfactory store --live                         # timing test of the Store Boat
boatfactory limits                               # your boat.dev account limits
```

## A person approves

<p align="center">
  <img src="assets/shared-store-human-gate.png" alt="Where files go, and who approves them: a failed check is rejected, a passed check is held, and a passed check with human OK is promoted." width="100%" />
</p>

This step is the human gate: a person decides. A passing result is saved with a receipt (a JSON and Markdown record of the run) and held. It moves forward only when a person passes `--human-ok`. A failed check is rejected even with `--human-ok`.

```bash
boatfactory diff <run-id>                         # preview the patch before approval
boatfactory apply <run-id> --human-ok             # apply locally; never runs git push
boatfactory promote --receipt <receipt.json> --human-ok   # approve a saved receipt; starts no Boat
```

`apply` checks that the receipt matches the patch and that your folder is still at the commit the run started from.

## Relay

A **relay** is a sequence of fresh agents. Each fresh agent starts from only the best solution so far. It does not get the previous agent's conversation, notes, or leftover files. It is told the current best score and a target score to beat.

```bash
boatfactory relay --workspace . --prompt task.md --score-cmd "sh score.sh" --legs 3
boatfactory relay --workspace . --prompt task.md --score-cmd "sh score.sh" --legs 3 --swarm 2
boatfactory relay --dry
```

`--score-cmd` runs on two separate checker Boats. Both start with `noEnv=true`, and both must print the same score. A higher score is better unless you pass `--lower-is-better`. `--swarm K` runs K lanes in each round. Lanes in a round start from the same best solution, and only a better score replaces it.

`--dry` runs the same handoff locally and starts no Boats. The receipt records each leg's score, the solution handed on, and whether the leg improved. A relay result stays held until a person passes `--human-ok`.

This follows the relay idea in [Paradigm's Swarm Scaling Laws](https://www.paradigm.xyz/writing/swarm-scaling-laws). It does not mean relays always win. In one published run, a plain relay scored 877 and one agent that never handed off scored 879. The fresh agents were also told a score to beat, and the solo agent was not, so that target may explain part of the gap.

## Fractal (recursive) runs

A **fractal** run is a bounded tree of Boat jobs where a parent node can split work into child nodes up to a fixed depth (`--max-depth`, default 2, ceiling 4) and fan-out (`--max-fanout`, default 2, ceiling 4).

- **Scoped budgets and hard caps:** `--max-boats` (default 12, ceiling 32) and `--max-spend-cents` (default 200 cents / $2.00, ceiling 2500 cents) cap estimated Boat VM compute plus a nominal per-session allowance across the entire tree (excluding metered external model API usage). Each parent reserves budget for its own check and divides the rest across its children, failing closed if a child cannot afford a full check.
- **Tiered models:** `--lead-harness` runs the root/parent node; `--worker-harness` runs child nodes; `--review` runs a fresh adversarial reviewer Boat at every level.
- **Fault isolation and verification:** every live node runs a writer Boat, two distinct checker Boats started with `noEnv=true` (no account credentials or AI keys inside), and a fresh adversarial reviewer Boat. A failing child is rejected and contained without stopping its siblings; parents keep only verified child receipts and record short lessons in `memory.md` and `peers/<node>.md`.
- **Root-only human gate:** child receipts (`is_root=false`) can never be promoted directly. Only the root receipt (`is_root=true`) can be approved with `boatfactory promote --receipt <receipt.json> --human-ok`.

```bash
# Offline dry demo (0 Boats): shows 2-level recursion, child fault isolation, memory.md, and root-only gate
boatfactory fractal --dry

# Live fractal run with hard caps. The tree of tasks comes from --spec; --prompt alone runs one node.
boatfactory fractal --workspace . --spec tree.json --verify-cmd "pytest" --max-depth 2 --max-fanout 2 --max-boats 12
```

## Blind pairs and merge queue

These two commands adopt the build, review, and landing pattern from [@poteto's multi-agent setup](https://x.com/poteto/status/2137749795133354178): keep rules in code and tests rather than long prompt prose, separate building from reviewing across independent model families, and bisect failing batches instead of landing broken commits.

- **Blind pair (`blind`):** a **blind pair** runs two writer Boats from different model families on the exact same task and workspace snapshot. Neither writer sees the other's work or knows another writer exists. Each writer's patch is rebuilt locally from the snapshot, scanned for secrets and unsafe paths (including symlinks and submodules), and verified on two distinct `noEnv=true` Linux checker Boats. Surviving patches are anonymized as `Candidate 1` and `Candidate 2` (with no writer model, harness, or Boat ID) and judged by two fresh reviewer Boats from distinct model families that do not overlap either writer. It fails closed if neither writer passes checkers or if the reviewers disagree.
- **Merge queue (`queue`):** a **merge queue** is a one-shot landing gate (not a background scheduler; CrystalFab stays the only engine) that takes verified receipts, checks that every receipt passes `promote` rules and matches the current workspace commit and patch hash, and combines them in batches of up to 3 (`--batch-size 1..3`, or `--solo` for risky changes). Each batch is checked on two distinct `noEnv=true` Linux checker Boats. If a batch fails, the queue splits it in half (**bisect**) until every bad change — including two changes that pass alone but fail together — is isolated and evicted with a recorded reason, while the clean changes land into one combined patch held for `--human-ok`.
- **Reviewer availability:** a live blind pair needs four model families whose providers can answer on your Boat account. It has not yet completed a live run end to end. `blind` checks both reviewer providers first and stops with the provider's error if a reviewer cannot run.
- **OS coverage:** Boats run Linux only, so `blind` and `queue` verify patches on Linux. macOS and Windows coverage comes from this repo's GitHub Actions CI matrix, not from Boats.
- **What we skip:** we do not run a persistent 3-project daemon (use `fanout` or `fractal` when you want parallel tracks) or a live blind A/B prompt-eval harness (running dozens of Boats per prompt tweak does not fit a low-cost CLI; instead, mechanical rules live in Blood code and property tests).

```bash
# Offline dry demos (0 Boats; dry receipts can never be promoted)
boatfactory blind --dry
boatfactory queue --dry

# Live blind pair: 2 blind writers + 2 blind reviewers (4 distinct model families)
boatfactory blind --workspace . --prompt task.md --verify-cmd "pytest" --writers codex,claude --reviewers kimi,mistral

# Live merge queue: combine up to 3 verified runs per batch, bisect on failure, hold for --human-ok
boatfactory queue --workspace . --verify-cmd "pytest" --items run-1,run-2,run-3 --batch-size 3
```

## Clean up

Every Boat that `boatfactory` creates is labeled `managed-by=boatfactory`. `gc` and `stop` only touch Boats with that label.

```bash
boatfactory gc --dry-run
boatfactory gc
```

By default, `gc` skips active Boats. Add `--run <run-id>` to limit cleanup to one run.

## All commands

| Command | What it does |
| --- | --- |
| `loop` | Change a local repo or worktree, then check the patch on a separate Boat. |
| `spawn --detach` | Start a loop in the background. |
| `fanout` | Run loops on several folders and combine the results. |
| `ps`, `status`, `logs` | List runs, show a short overview, read a run log. |
| `attach` | Connect to a running managed Boat. |
| `diff`, `apply` | Preview a patch, then apply it locally with `--human-ok`. |
| `stop`, `gc` | Stop a run, or delete managed Boats. |
| `base build` | Save a snapshot with dependencies installed. |
| `run` | One task: writer Boat, two distinct compute Boats, human gate. |
| `fractal` | Recursive Boat tree: bounded depth, fan-out, and budget; per-level checkers + adversarial review; root-only human gate. |
| `blind` | Blind pair: 2 blind writers (distinct families) + 2 blind reviewers; fails closed on disagreement. |
| `queue` | Fail-closed merge queue (batches <= 3, O(log N) bisect on Linux Boats); holds clean combined patch for `--human-ok`. |
| `relay` | Fresh agents in sequence. Each starts from only the best solution so far. |
| `fleet`, `autocaptain` | One ensemble, or a grid of ensembles. |
| `store`, `limits` | Store Boat timing test, account limits. |
| `promote` | Approval gate, or approve a saved receipt offline. |
| `doctor` | Preflight check: `curl`, `git`, `BOAT_API_KEY`, live `/limits`, local ledger, and rules (starts 0 Boats). |
| `check`, `factory` | Pre-run audit, and an offline demo. |
| `context`, `crystalfab`, `sources` | Rules and skill, pinned engine, pinned source repos. |
| `version` | Print the version. |

## Repo layout

- `boatfactory/`: Blood source of the CLI.
- `engine.lock.json`, `sources.lock.json`: pinned CrystalFab engine and pinned source repos.
- `AGENTS.md`, `skills/boatfactory/SKILL.md`: factory rules and the skill for coding agents.
- `assets/`: diagrams. `assets/runs/` and `proof/`: receipts from live runs.
