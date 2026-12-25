---
name: boatfactory
description: Run verified local repo/worktree dev loops, parallel harness races (codex, claude, kimi), background fleets, and safe managed cleanup on boat.dev with a local ledger (~/.boatfactory) and a human approval gate.
---

# Boat factory skill (v4.0.0)

**Boat factory is your low-maintenance, affordable BFF**

Use `boatfactory` from Codex, Antigravity, or your terminal to run real repo/worktree dev loops and multi-Boat ensembles on [boat.dev](https://boat.dev) without installing Python or the Boat CLI.

## 1. Local repo / worktree dev loop (primary workflow)

Sends your local tree (including uncommitted changes) to a writer Boat, strips agent scratch files from the returned git patch, and verifies it on a fresh `noEnv=true` checker Boat (zero model credentials). Receipts and patches are saved to `~/.boatfactory/runs/<run-id>/` as they are produced.

```bash
# Foreground loop with feedback iterations
boatfactory loop --workspace . --prompt task.md --verify-cmd "npm test" \
  --max-iters 3 --size default --ttl 900 --json

# Parallel harness race (records unavailable harnesses honestly, picks best verified patch)
boatfactory loop --workspace . --prompt task.md --verify-cmd "pytest" \
  --harnesses codex,claude,kimi --max-iters 2 --json

# Warm-start snapshot (dependencies pre-installed, noEnv=true so checkers stay credential-free)
boatfactory base build --workspace . --setup-cmd "npm ci" --name myrepo-base --json
boatfactory loop --workspace . --prompt task.md --verify-cmd "npm test" --from myrepo-base --json
```

## 2. Background control plane (for Codex & Antigravity hub sessions)

```bash
boatfactory spawn --detach --workspace . --prompt task.md --verify-cmd "pytest" --json
boatfactory ps --json                  # one compact view of all runs in ~/.boatfactory
boatfactory logs <run-id> -f           # tail live run logs
boatfactory stop <run-id> --json       # stop run & clean only its managed-by=boatfactory Boats
boatfactory gc --dry-run --json        # preview managed Boats to delete (never touches others)
boatfactory gc --json                  # delete stopped managed-by=boatfactory Boats
```

## 3. Human-gated local apply (never pushes to git)

```bash
boatfactory apply <run-id> --json             # verifies receipt, base SHA, patch SHA-256 -> held
boatfactory apply <run-id> --human-ok --json  # applies patch to local worktree only (no commit/push)
```

## 4. Fleet, single-task, and offline commands

```bash
boatfactory fleet --mode compute --live --out out/compute
boatfactory autocaptain --mode hybrid --live --lanes logo,math
boatfactory run --task "sum of cubes 1..5" --expect "225"
boatfactory promote --receipt <receipt.json> --human-ok
boatfactory limits --json
boatfactory check --json
```

## Enforced rules

1. **Managed labels & safe GC.** Every Boat carries `managed-by=boatfactory`. `gc` and `stop` never touch any Boat without that label.
2. **Honest receipts.** Every workspace loop receipt binds `base_sha` and `patch_sha256`, strips agent scratch files (`.Codex/`, `.claude/`, `.kimi/`, etc.), and separates `infra_error` from `test_failure`.
3. **Separate `noEnv=true` checker.** Writers never verify their own work; checkers prove zero credentials before running `--verify-cmd`.
4. **CrystalFab stays the default engine.** Do not add a second scheduler.
5. **A person decides.** Never pass `--human-ok` on a person's behalf. `apply` never runs `git push`.
