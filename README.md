<p align="center">
  <img src="assets/banner.jpg" alt="Boat factory harbor workshop" width="100%" />
</p>

<h1 align="center">boatfactory v5.0.0</h1>

<p align="center">
  <strong>Boat factory is your low-maintenance, affordable BFF</strong>
</p>

<p align="center">
  <a href="https://github.com/zozo123/boat-factory/actions/workflows/ci.yml"><img src="https://github.com/zozo123/boat-factory/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="https://github.com/zozo123/boat-factory/releases/latest"><img src="https://img.shields.io/github/v/release/zozo123/boat-factory?color=1F7A8C&label=release" alt="Latest Release" /></a>
  <img src="https://img.shields.io/badge/platforms-macOS%20%7C%20Windows%20%7C%20Linux-C97A36" alt="macOS, Windows, Linux" />
  <img src="https://img.shields.io/badge/language-Blood%200.0.23-3A2618" alt="Blood 0.0.23" />
</p>

<p align="center">
  One standalone CLI binary for <strong>Mac, Windows, and Linux</strong> — no Boat CLI, no Blood toolchain, and no Python on your computer.<br/>
  Build and run ensembles of cloud Linux machines (<strong>Boats</strong>, from <a href="https://boat.dev">boat.dev</a>) in two modes: <strong>compute-only fleets</strong> (zero AI keys) or <strong>compute + intelligence fleets</strong> (writers propose, separate compute Boats check).
</p>

<p align="center">
  <img src="assets/overview-v3.png" alt="How a fleet run works: your computer plans the run, Boats on boat.dev do the work and the checking, and a person approves." width="100%" />
</p>

---

## What's new in v5.0.0

v5.0.0 finishes the local multi-fleet dev loop and adds wave orchestration while keeping the same single Blood binary, zero Python requirement, CrystalFab default engine, and human approval gate.

- **Interactive and one-shot `attach`**: `boatfactory attach <run-id>` connects to an active `managed-by=boatfactory` Boat (isolated Linux sandbox VM) without SSH or Python—supporting an interactive command loop (`:status`, `:diff`, `:events`, `:logs`, `:quit`), `--cmd "<command>"` for one-shot inspection, and `--follow` for live log/state streaming.
- **Idempotent launches and safe retries**: `--idempotency-key <key|auto>` (a unique key that prevents duplicate runs when retried) deduplicates active or verified runs in the local ledger (`~/.boatfactory`), and scoped `POST /sandboxes` calls carrying a run ID or explicit key send a deterministic `Idempotency-Key` header with safe retry on transient `429`, `502`, `503`, and `504` responses (unscoped one-off `run` calls make a single unkeyed attempt).
- **Limits-aware staggered starts**: preflight checks `canStart`, active concurrency, and remaining per-minute, per-hour, and per-day start budgets from `GET /limits`, automatically computing a safe stagger delay (with optional `--stagger <seconds>` and `--max-parallel <N>`).
- **Multi-track fan-out and fan-in (`fanout`)**: launch a wave of workspace loops across multiple Git worktrees (separate checked-out folders of a repo) via `--spec <tracks.json>` or `--workspaces d1,d2`, saving a combined `wave-receipt.json` while holding every verified patch for explicit `--human-ok`.
- **Cross-family patch review (`--review`)**: optionally run a read-only review Boat (`--review codex|claude|kimi`) after the `noEnv=true` (zero-secret) checker passes, saving `review.json` and `review.md` into the local ledger.
- **Pre-apply inspection (`diff`), compact fleet overview (`status`), per-iteration history, and confirmed teardown**: `boatfactory diff <run-id>` previews the patch and `git apply --check` result before approval; `boatfactory status [--json]` gives hub sessions one compact fleet summary; retry iterations are preserved in `iterations/iter-N.json`; and `boat_stop_and_delete` retries `409` and confirms teardown.
- **Roadmap**: see [ROADMAP.md](ROADMAP.md) for the next-hour (v5.0.0) and next-year (v5.x–v6.x) plan.

## Introduced in v4.0.0 — Local repo & worktree dev loop

`boatfactory` v4 turns the CLI into a daily local multi-fleet dev loop for real git repositories and worktrees:

- **Workspace loop (`boatfactory loop`):** Packages your local repo or worktree (including uncommitted changes), sends it to a writer Boat, strips agent scratch files (`.Codex/`, `.claude/`, `.kimi/`, etc.) from the returned git patch, and verifies it on a fresh `noEnv=true` checker Boat running your `--verify-cmd`.
- **Feedback iterations (`--max-iters N`):** Feeds checker test failures back to the writer Boat on the same conversation. Separates infrastructure errors (`infra_error`) from test failures (`test_failure`).
- **Parallel harness racing (`--harnesses codex,claude,kimi`):** Runs staggered parallel attempts with independent `noEnv=true` checkers, records unavailable harnesses honestly, and picks the best verified patch.
- **Background control plane & local ledger (`~/.boatfactory`):** `spawn --detach`, `ps`, `logs [-f]`, and `stop` track every run locally and copy patches and receipts to disk as they are produced.
- **Warm starts & sizing:** `boatfactory base build` saves a credential-free `noEnv=true` snapshot with dependencies installed; pass `--from <snapshot>`, `--size small|default|large|xlarge`, and `--ttl <seconds>`.
- **Labels & safe cleanup (`boatfactory gc`):** Every Boat created by `boatfactory` is labeled `managed-by=boatfactory`. `gc` and `stop` only ever touch Boats with that label.
- **Human-gated local apply (`boatfactory apply`):** Verifies receipt integrity, `base_sha` (HEAD must not have moved), and `patch_sha256` before applying to your local worktree with `--human-ok`. Never runs `git push`.
- **Agent bridges:** `--json` output across commands plus a built-in skill (`boatfactory context --skill`, `skills/boatfactory/SKILL.md`) for Codex and Antigravity.

```bash
# Run a verified loop on a local repo or worktree
./boatfactory loop --workspace . --prompt task.md --verify-cmd "pytest" --max-iters 3 --size default --ttl 900

# Race harnesses in parallel
./boatfactory loop --workspace . --prompt task.md --verify-cmd "pytest" --harnesses codex,claude,kimi --json

# Background fleet control
./boatfactory spawn --detach --workspace . --prompt task.md --verify-cmd "pytest" --json
./boatfactory ps --json
./boatfactory logs <run-id> -f
./boatfactory apply <run-id> --human-ok
./boatfactory gc --dry-run
```

---

## Plain-language glossary (every term defined once)

- **Boat (sandbox):** One disposable Ubuntu virtual machine on [boat.dev](https://boat.dev) with root access, Docker, and its own disk. You pay per second only while it runs; stopping it freezes the disk (kept at least 14 days) and stops billing immediately.
- **`noEnv=true` (compute-only isolation):** A Boat created with zero account secrets, zero AI provider keys, and no access to your other Boats. Used for every checker Boat and every Store Boat.
- **Unit (`boatfactory run`):** One task, one expected answer: a writer Boat writes a small program, a separate `noEnv=true` compute Boat runs it, and a person approves the receipt.
- **Ensemble (`boatfactory fleet`):** A small team of Boats working together through one shared RAM **Store Boat** (no Amazon S3), where separate compute Boats score the candidates or check the results again.
- **Grid (`boatfactory autocaptain`):** Multiple ensembles running as lanes that share one Store Boat per shard, and stops every worker Boat when its step ends. A large grid is a plan; live runs stay small. Use `boatfactory limits` to see your account limits before a live run.
- **Promotion Gate (`--human-ok`):** A fail-closed safety rule. Passing results are saved with receipts and **held** until a person reviews them. To approve a held result, run `boatfactory promote --receipt <receipt.json> --human-ok` on its receipt. This reads the saved file and starts no Boat. Adding `--human-ok` to a live fleet command starts a new run. Wrong outputs are always rejected, even with `--human-ok`.

---

## 1. The three building blocks: Unit &rarr; Ensemble &rarr; Grid

<p align="center">
  <img src="assets/paradigms-v3.png" alt="Unit, ensemble, grid: a unit is one task, an ensemble is several candidates for one job, a grid is several ensembles sharing one Store Boat." width="100%" />
</p>

Every workflow in `boatfactory` is built from the same simple idea: **never mix proposing and checking on the same machine, never run untrusted code on your laptop, and never pay for idle VMs.**

| Paradigm | Command | Boats used | When to use it |
| --- | --- | --- | --- |
| **Unit** | `boatfactory run --task "..." --expect "..."` | 2 (1 writer + 1 checker) | One small program with an exact expected output. |
| **Ensemble** | `boatfactory fleet --mode compute\|hybrid --live` | 3&ndash;4 (1 Store + workers) | Several candidates, or a second compute Boat that checks the results again. |
| **Grid** | `boatfactory autocaptain --mode compute\|hybrid --live` | 1 shared Store + N lanes | Running several ensembles together while sharing one Store Boat. |

---

## 2. Two fleet modes: Compute-Only vs. Compute + Intelligence

<p align="center">
  <img src="assets/modes-v3.png" alt="Two modes: compute only, where no model is used and a second Compute Boat checks the results again, and compute plus intelligence, where a Writer Boat proposes and a Compute Boat scores." width="100%" />
</p>

### Mode 1: Compute-only fleet (`--mode compute`)
Every Boat starts with `noEnv=true`. There is **no writer Boat**, **no AI provider key**, and **$0 inference cost**. Each compute Boat verifies that no Codex, Claude, or API keys exist on disk or in environment variables before running.

```bash
# Preview the compute-only plan offline (no API key needed)
./boatfactory fleet --mode compute
./boatfactory autocaptain --mode compute

# Run a real 3-Boat compute-only ensemble on boat.dev
./boatfactory fleet --mode compute --live --out out/compute
```

**Live proof (`assets/runs/compute/`):** Store Boat `bx_syazhqpk` (`noEnv=true`), Compute Boat 1 `bx_83h9ra95` (`no_creds=yes`), and Compute Boat 2 `bx_fx9mgkdf` (`no_creds=yes`) computed, and a second compute Boat checked Pell's equation `x^2 - 61*y^2 = 1` (`x = 1766319049, y = 226153980`), prime count `pi(10000) = 1229`, and SHA-256 integrity over the Store Boat. *(3 Boats created, 3 stopped, held for `--human-ok`.)*

### Mode 2: Compute + Intelligence fleet (`--mode hybrid`)
Writer Boats (`noEnv=false`) use Boat's built-in coding-agent harnesses — **Codex** (`gpt-6.3-astra`, default) or **Claude Code** (`opus-5-6`, via `--model opus`) — to propose candidates. Your machine scans every writer output for leaked keys, uploads clean candidates to the Store Boat (`noEnv=true`), and separate `noEnv=true` compute Boats execute, score, and cross-check them.

```bash
# Single hybrid ensemble (logo, evolution, or math)
./boatfactory fleet --mode hybrid --scenario logo --live
./boatfactory fleet --mode hybrid --scenario evolution --live
./boatfactory fleet --mode hybrid --scenario math --live

# Multi-lane AutoCaptain grid sharing ONE Store Boat
./boatfactory autocaptain --mode hybrid --live --lanes logo,math
```

---

## 3. How Boats share files without Amazon S3 (and how a person approves)

<p align="center">
  <img src="assets/fleet-architecture.png" alt="Where files go, and who approves them: writer text reaches the Store Boat by way of your computer, and a person promotes only results that passed the check." width="100%" />
</p>

Most cloud fleets force you to set up AWS IAM roles, S3 buckets, and billing alarms just to pass JSON and SVG files between workers. `boatfactory` skips all of that:

1. **One RAM Store Boat (`noEnv=true`):** Runs a tiny HTTP `PUT`/`GET`/`/_list` server in memory (`/dev/shm/bfstore`, port 8765) and exposes it on a stable HTTPS URL with `POST /sandboxes/{id}/host`.
2. **Per-run token boundary:** Protected by a random `X-Store-Token` header. Writer Boats (`noEnv=false`) never receive the token; only `noEnv=true` compute Boats pull and push artifacts.
3. **Measured live speed (`proof/STORE.md`):** **149 ms PUT / 118 ms GET** (1 KB) and **130 ms PUT / 186 ms GET** (64 KB, 65,536/65,536 bytes verified) directly Boat-to-Boat over HTTPS.
4. **Immediate stop, zero idle cost:** Every writer, compute, and Store Boat calls `POST /sandboxes/{id}/stop` the moment its step finishes.
5. **Fail-closed Human Gate:** Every run writes Markdown and JSON receipts (`receipt.md`, `receipt.json`). Passing results stay **held** (exit code 1) until a person inspects the saved files. To approve a held result, run `boatfactory promote --receipt <receipt.json> --human-ok` on its receipt. This starts no Boat. Adding `--human-ok` to `fleet --live`, `autocaptain --live`, or `run` starts a new run. A receipt whose compute check or security scan failed, whose Boat counts differ, or that lacks this evidence is rejected, even with `--human-ok`.

---

## 4. Install on Mac, Windows, and Linux

<p align="center">
  <img src="assets/platforms.png" alt="One download for Mac, Windows, or Linux, then three steps: download, check the version, add BOAT_API_KEY for live runs." width="100%" />
</p>

You only need **`BOAT_API_KEY`** (from [boat.dev](https://boat.dev)) and your OS's built-in **`curl`** (`curl.exe` on Windows 10/11). No repo checkout, no Boat CLI, no Blood, no Python, and no AWS/S3 account required.

### macOS (Apple Silicon & Intel)

```bash
# Apple Silicon (M1/M2/M3/M4):
curl -fsSL -o boatfactory https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-darwin-arm64
# Intel Mac:
# curl -fsSL -o boatfactory https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-darwin-amd64

chmod +x boatfactory
./boatfactory version
./boatfactory autocaptain --mode compute   # offline plan (no API key needed)
```

### Windows (x64 & ARM64 — PowerShell)

```powershell
# Windows x64:
curl.exe -fsSL -o boatfactory.exe https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-windows-amd64.exe
# Windows ARM64:
# curl.exe -fsSL -o boatfactory.exe https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-windows-arm64.exe

.\boatfactory.exe version
.\boatfactory.exe autocaptain --mode compute   # offline plan (no API key needed)
```

### Linux (amd64 & arm64 — needs glibc 2.34 or newer)

```bash
# Linux x86_64:
curl -fsSL -o boatfactory https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-linux-amd64
# Linux ARM64:
# curl -fsSL -o boatfactory https://github.com/zozo123/boat-factory/releases/latest/download/boatfactory-linux-arm64

chmod +x boatfactory
./boatfactory version
./boatfactory autocaptain --mode compute   # offline plan (no API key needed)
```

---

### Self-update

Each time you run `boatfactory`, it asks GitHub whether `zozo123/boat-factory` has a newer release. If there is one, it downloads the binary for your OS and CPU, checks its SHA-256 against the release `checksums.txt`, and replaces the installed binary. The new version is used from the next run.

If you are offline, GitHub cannot be reached, the download does not match its checksum, or the install folder is not writable, nothing changes and your command runs as usual.

On Windows, a running `.exe` cannot be overwritten, so the running file is renamed aside and the new file takes its place. Leftover old files are removed on a later run.

The hidden background helper `__detach-launch` does not update, so background starts are not interrupted.

To turn self-update off, set `BOATFACTORY_NO_SELF_UPDATE=1`.

Detached starts (`spawn --detach`, race children, `fanout --detach`) no longer use `nohup` or a POSIX shell. They use a small helper inside the same binary, on Linux, macOS, and Windows. Checking a workspace and packing it for upload also no longer need `sh` or the `base64` command.

## 5. What `boat.dev` actually supports (verified from docs.boat.dev)

`boatfactory` builds strictly on real `https://boat.dev/api/v1` primitives — no invented endpoints:

| Capability | Real `boat.dev` API / Limit | How `boatfactory` uses it |
| --- | --- | --- |
| **Machine sizes & pricing** | `small` (2 vCPU, 4 GB, **$0.018/h**), `default` (4 vCPU, 8 GB, $0.036/h), `large` ($0.072/h, $100+ plan), `xlarge` ($0.20/h, $250+ plan). Billed per second while running; stopped = $0 machine time, disk kept &ge; 14 days. | Defaults to `small` with `ttlSeconds: 600` and stops every Boat immediately when its step finishes. |
| **Zero-credential isolation** | `POST /sandboxes` with `"noEnv": true` removes account secrets, env vars, and credential files; forks stay `noEnv: true`. | Enforced on every Store Boat and every Compute Boat, double-checked inside the VM before running code. |
| **Built-in AI harnesses** | `POST /sandboxes/{id}/prompt` runs 7 harnesses (Codex, Claude Code, pi, OpenCode, Prime Agent, Kimi Code, Mistral Vibe) with `GET /sandboxes/{id}/events`. | Used on `noEnv=false` Writer Boats in `--mode hybrid` (`codex` default or `--model opus`). |
| **Public HTTPS port URLs** | `POST /sandboxes/{id}/host` exposes a port at `https://<sandbox>-<port>.on.boat.dev` (token-gated by default). | Powers the in-RAM Store Boat (`/dev/shm/bfstore`, port 8765) so Boats share files without S3. |
| **Commands & timeouts** | `POST /sandboxes/{id}/commands` (sync up to 600 s; `detached: true` for servers). | Runs the Store server detached and executes compute verification scripts synchronously. |
| **Batch scale & snapshots** | `POST /sandboxes` supports `from` (saved snapshot) + `count` (1&ndash;1000), `snapshots: false` (zero snapshot overhead), `failFast: true` (~1.5 s check), `Idempotency-Key`, and `labels`. | Documented scaling path when moving from small verified ensembles to larger shards. |
| **Account pacing** | `GET /limits` returns `canStart`, concurrent sandbox cap, and rolling minute/hour/day start limits ($20 plan: 100 concurrent / 12 starts/min; $500: 1,150 / 75/min; $2,000: 2,400 / 108/min). | Run `./boatfactory limits` anytime to inspect your live account capacity before launching a grid. |

---

## 6. Verified live fleet runs (real receipts in `assets/runs/`)

<p align="center">
  <img src="assets/scenarios.png" alt="Three live fleet scenarios verified end to end on boat.dev" width="100%" />
</p>

| Run | Mode | Boats created / stopped | Real artifacts saved |
| --- | --- | --- | --- |
| **Compute Suite (`--mode compute`)** | Compute-only (`noEnv=true`) | **3 / 3** | `assets/runs/compute/receipt.md`, `results.json`, `verify.json` |
| **Logo Ensemble (`--scenario logo`)** | Compute + Intelligence | **3 / 3** | `assets/runs/logo/logo-gallery.png`, `winner.svg`, `scores.json` |
| **Tree of Life (`--scenario evolution`)** | Compute + Intelligence | **4 / 4** | `assets/runs/evolution/tree_of_life.png`, `tree.nwk`, `lineage.json` *(small synthetic demo)* |
| **Pell's Equation (`--scenario math`)** | Compute + Intelligence | **4 / 4** | `assets/runs/math/receipt.md`, `results.json`, `verify.json` *(classical math check)* |
| **AutoCaptain Grid (`--lanes logo,math`)** | Compute + Intelligence | **6 / 6** | `assets/runs/autocaptain/grid-receipt.md` *(1 shared Store Boat)* |
| **Boat Store Benchmark (`store --live`)** | Compute-only (`noEnv=true`) | **2 / 2** | `proof/STORE.md`, `proof/STORE.json` |

<p align="center">
  <img src="assets/runs/logo/logo-gallery.png" alt="Three real SVG logo candidates from live fleet run" width="100%" />
</p>

<p align="center">
  <img src="assets/runs/evolution/tree_of_life.png" alt="Real 3-generation Tree of Life SVG from live fleet run" width="90%" />
</p>

---

## 7. Command reference & repo layout

| Command | What it does |
| --- | --- |
| `boatfactory autocaptain [--mode compute\|hybrid] [--lanes logo,math] [--live]` | Plan or run a multi-lane grid sharing one Store Boat. |
| `boatfactory fleet [--mode compute\|hybrid] [--scenario compute\|logo\|evolution\|math] [--live]` | Plan or run one multi-Boat ensemble. |
| `boatfactory run --task "..." --expect "..." [--out out/program.py] [--human-ok]` | Run a single custom task (writer Boat &rarr; separate compute Boat &rarr; human gate). |
| `boatfactory store [--live]` | Explain or benchmark the no-S3 Store Boat. |
| `boatfactory limits [--json]` | Query your live `boat.dev` account limits (`GET /limits`) or print plan caps offline. |
| `boatfactory check [--json]` | Pre-run audit: CrystalFab pin, 20 pinned sources, and secret scan. |
| `boatfactory factory` | Offline built-in demo (no API key needed). |
| `boatfactory promote --receipt <receipt.json> [--human-ok]` | Approve a saved receipt offline. Starts no Boat. Held without `--human-ok`; allowed only with `--human-ok`, and only if the receipt's own checks passed: the compute check (or `all_ok` for a grid), the security scan when the receipt records one, and equal counts of Boats created and stopped (more than 0). A receipt missing this evidence, or with a failed scan or unequal counts, is rejected even with `--human-ok`. The `allowed` field in the file is ignored. |
| `boatfactory promote --compute-ok --proof-present --human-ok --test-result JSON` | Fail-closed promotion gate CLI. |

**Clean repo layout:**
- `boatfactory/` — Blood source code for the standalone CLI (zero Python on the user's machine).
- `engine.lock.json` & `sources.lock.json` — Pinned single default engine (**CrystalFab** `ce48e61502e5`, Apache-2.0) and 20 pinned reference repos (10 `openai/*`).
- `AGENTS.md` & `skills/boatfactory/SKILL.md` — Factory rules and coding-agent harness skill.
- `assets/runs/` & `proof/` — Saved receipts and artifacts from real live runs on `boat.dev`.
