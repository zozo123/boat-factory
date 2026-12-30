# Boatfactory Roadmap

Boat factory is your low-maintenance, affordable BFF.

This roadmap covers two horizons:
- **Shipped (v5.0 – v6.0)**: local multi-fleet dev loop, relay mode, bounded recursive `fractal` orchestration with scoped budgets, per-level adversarial checkers, compounding memory, and root-only human promotion gates, two-checker verification across `run`/`loop`/`relay`/`fractal`, property tests, hardened verify-command and receipt gates, and `doctor` preflight checks.
- **Next Year (v5.x – v6.x — later direction)**: scaling from a single developer's machine to long-lived autonomous engineering fleets while keeping the same simple binary, zero external dependencies, and human-gated safety core.

Terms used below:
- **Boat**: an isolated Linux sandbox VM hosted on `boat.dev`.
- **noEnv**: a Boat started with no API keys or environment secrets (`noEnv=true`), used for untrusted code execution and verification.
- **Worktree**: a separate checked-out folder of a Git repository (`git worktree`) so parallel tasks do not overwrite each other's files.
- **Harness**: an AI coding agent runner (such as Codex, Claude Code, or Kimi) invoked inside a writer Boat.
- **Ledger**: the local folder (`~/.boatfactory`) where boatfactory saves run metadata, logs, patches, and receipts on your own disk.
- **Receipt**: a JSON and Markdown record tying a verified Git patch to its exact base commit hash, patch SHA-256 hash, checker output, security scan, and Boat cleanup count.
- **Idempotency key**: a unique string attached to a launch or API request so retrying the same request reuses the existing run or sandbox instead of creating duplicates.

---

## Shipped — v5.0 to v6.0

1. **Interactive and One-Shot `attach`**
   - `boatfactory attach <run-id>` connects to a running managed Boat without requiring SSH or a separate CLI.
   - Supports an interactive command loop (REPL) with built-in `:status`, `:diff`, `:events`, `:logs`, and `:quit`.
   - Supports `--cmd "<command>"` for non-interactive one-shot inspection (with `--json`) and `--follow` to stream local logs alongside live Boat state.
   - Honestly reports when a run has already finished and its Boats have been cleaned up.

2. **Idempotent Launches and Safe Retries**
   - Deterministic `Idempotency-Key` headers on scoped Boat creation requests (`POST /sandboxes` carrying a run ID or explicit key), with automatic retry on transient `429`, `502`, `503`, and `504` responses using the same key so retries never leak orphan Boats (unscoped one-off `run` calls make a single unkeyed attempt).
   - Ledger-level deduplication in `spawn` and `loop`: reusing `--idempotency-key <key>` (or `--idempotency-key auto`, hashed from workspace, base commit, prompt, verify command, and harnesses) returns an active or already-verified run instead of launching duplicate sandboxes.

3. **Limits-Aware Staggered Starts and Pacing**
   - Preflight checks `canStart`, active concurrency cap, and remaining per-minute, per-hour, and per-day start budgets from `GET /limits`.
   - Automatically computes a safe stagger delay between parallel Boat starts from live remaining per-minute quota, with optional `--stagger <seconds>` and `--max-parallel <N>` overrides.

4. **Multi-Track Fan-Out and Fan-In (`fanout`)**
   - `boatfactory fanout` launches a wave of workspace loops across multiple worktrees or prompts from a JSON spec file (`--spec`) or comma-separated `--workspaces`.
   - Respects `--max-parallel`, limits-aware staggered starts, and per-track idempotency keys.
   - Saves wave state and a combined fan-in receipt (`wave-receipt.json` and `wave-receipt.md`) in `~/.boatfactory/waves/<wave-id>/`. Every winning patch still requires explicit `--human-ok` to apply.

5. **Cross-Family Patch Review (`--review`)**
   - Optional `--review <codex|claude|kimi>` flag on `loop` and `spawn`.
   - After the isolated `noEnv=true` checker verifies a patch, a separate review Boat from a chosen harness inspects the diff and checker output, writing `review.json` and `review.md` to the local ledger and linking them in the receipt.

6. **Durable Per-Iteration History, Confirmed Teardown, and Patch Inspection (`diff`, `status`)**
   - Every retry iteration writes its own record (`iterations/iter-N.json`) in the local ledger so first-attempt failures are preserved instead of overwritten.
   - Confirmed teardown: after stopping and deleting a Boat, boatfactory confirms it is gone and records teardown status in the receipt.
   - `boatfactory diff <run-id>` prints the receipt summary and clean Git patch before human approval.
   - `boatfactory status [--json]` prints one compact fleet overview (active runs, recent waves, pending approvals, live limits, and managed Boat count) for hub sessions.

7. **50-Session Parallel Codex Review and Hardening**
   - Fan out 50 parallel Codex sessions on `boat.dev` across distinct review slices of the codebase, fan in their findings, fix real bugs and edge cases, and confirm zero leftover managed Boats.

---

## Next Year — v5.x to v6.x (Later Direction)

### Q1 (Months 1–3): Stacked PRs and Smarter Warm Pools
- **Stacked worktree dependencies**: define parent/child tracks in `fanout` specs so track B automatically starts from track A's verified patch without touching local branches until human approval.
- **Warm snapshot pool manager**: `boatfactory base list`, `base prune`, and automatic snapshot rebuild when lockfiles (`Cargo.lock`, `pnpm-lock.yaml`, `package-lock.json`, `go.sum`) change.
- **Structured test-runner parsers**: native JUnit / Cargo / Jest / pytest JSON summary extraction in checker Boats so receipts record per-test pass/fail counts and flaky-test detection alongside raw exit codes.

### Q2 (Months 4–6): Multi-Round Evolutionary Search on Real Repos
- **CrystalFab-driven repo search**: connect the CrystalFab evolutionary engine directly to `loop` and `fanout` so multi-round candidate trees (like CI speed optimization or benchmark tuning) run on real Git repos with warm snapshots and automatic survivor selection.
- **Adaptive model routing**: start cheap/fast harnesses on early iterations and escalate to stronger harnesses only when checker failures persist, with per-run cost and VM-second budgets (`--max-vm-seconds`, `--max-dollars`).
- **Deterministic replay**: `boatfactory replay <run-id>` re-runs a historical receipt's exact base commit, prompt, and verify command to check regressions or compare a new harness release.

### Q3 (Months 7–9): Team-Safe Fleet Operations
- **Signed receipts and policy packs**: optional repository-level `.boatfactory.toml` defining allowed verify commands, blocked file globs, required cross-family review rules, and default machine sizes/TTLs.
- **Lease-based reaper**: automatic background or cron-safe `gc --older-than <duration>` that respects active run heartbeats in the ledger and confirms zero leaked disks across machines.
- **Event stream hooks**: optional local webhook or JSONL event log (`~/.boatfactory/events.jsonl`) so external editors, terminal multiplexers, and hub agents get push updates instead of polling.

### Q4 (Months 10–12): Fleet-Scale Local Engineering
- **Multi-machine ledger sync (optional, git-backed)**: share read-only receipts and wave summaries across a developer's laptop and cloud workstation via a plain Git repo—still zero external database or web dashboard required.
- **Streaming TTY attach**: upgrade `attach` to full raw-terminal streaming when `boat.dev` exposes native WebSocket/PTY endpoints, keeping the zero-dependency `curl` REPL as the universal fallback.
- **100+ track autonomous release trains**: run full repo-wide migration or bug-hunt waves with automatic per-track verification, cross-family review panels, conflict detection across winning patches, and a single human-approved batch apply queue.
