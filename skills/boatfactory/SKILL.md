---
name: boatfactory
description: Run verified local repo/worktree dev loops, multi-track fan-out waves, parallel harness races (auto, claude, codex, pi, opencode, prime, kimi, mistral, antigravity), cross-family reviews, interactive attach, and safe managed cleanup on boat.dev with a local ledger (~/.boatfactory) and a human approval gate.
---

# Boat factory skill (v5.1.0)

**Boat factory is your low-maintenance, affordable BFF**

Use `boatfactory` from Codex, Claude Code, Antigravity, or your terminal to run real repo/worktree dev loops, multi-track waves, and multi-Boat ensembles on [boat.dev](https://boat.dev) without installing Python or the Boat CLI. Connect your existing AI subscriptions (Claude Pro/Max, ChatGPT Plus/Pro, Kimi, Mistral, Google) or API keys once on boat.dev -> Agents & Proxying; by default (`--harness auto`), writer Boats use your configured default harness.

## 1. Local repo / worktree dev loop (primary workflow)

Sends your local tree (including uncommitted changes) to a writer Boat, strips agent scratch files and unsafe paths from the returned git patch, and verifies it on a fresh `noEnv=true` checker Boat (zero model credentials). Every iteration, receipt, review, and patch is saved to `~/.boatfactory/runs/<run-id>/` as it is produced.

```bash
# Foreground loop with feedback iterations, auto idempotency, and cross-family review
boatfactory loop --workspace . --prompt task.md --verify-cmd "npm test" \
  --max-iters 3 --idempotency-key auto --review claude --size default --ttl 900 --json

# Parallel harness race with limits-aware staggered starts
boatfactory loop --workspace . --prompt task.md --verify-cmd "pytest" \
  --harnesses codex,claude,kimi --max-iters 2 --stagger 2 --json

# Warm-start snapshot (dependencies pre-installed, noEnv=true so checkers stay credential-free)
boatfactory base build --workspace . --setup-cmd "npm ci" --name myrepo-base --json
boatfactory loop --workspace . --prompt task.md --verify-cmd "npm test" --from myrepo-base --json
```

## 2. Multi-track fan-out and fan-in (`fanout`)

```bash
# Fan out across multiple worktrees with bounded concurrency and limits-aware pacing
boatfactory fanout --workspaces ../wt-a,../wt-b --prompt task.md --verify-cmd "pytest" \
  --max-parallel 4 --harnesses codex,claude --json

# Or drive from a JSON spec file: {"tracks": [{"name": "a", "workspace": ".", "prompt": "p.md", "verify_cmd": "npm test"}]}
boatfactory fanout --spec tracks.json --max-parallel 4 --detach --json
```

## 3. Background control plane & attach (for Codex & Antigravity hub sessions)

```bash
boatfactory spawn --detach --workspace . --prompt task.md --verify-cmd "pytest" --idempotency-key auto --json
boatfactory status --json              # one compact fleet overview (runs, pending approvals, waves, limits)
boatfactory ps --json                  # list all runs in ~/.boatfactory
boatfactory attach <run-id>            # interactive REPL (:status, :diff, :events, :logs, :quit)
boatfactory attach <run-id> --cmd "git -C /home/user/bf-repo status -s" --json
boatfactory logs <run-id> -f           # tail live run logs
boatfactory stop <run-id> --json       # stop run & clean only its managed-by=boatfactory Boats
boatfactory gc --dry-run --json        # preview managed Boats to delete (never touches others)
boatfactory gc --run <run-id> --json   # delete managed Boats for one run with confirmed teardown
```

## 4. Human-gated local inspection & apply (never pushes to git)

```bash
boatfactory diff <run-id>              # preview patch, SHA-256 hash, path safety, and git apply --check
boatfactory apply <run-id>             # held (no --human-ok): never mutates workspace
boatfactory apply <run-id> --human-ok  # verifies base_sha + patch_sha256, applies locally, never pushes
boatfactory promote --receipt ~/.boatfactory/runs/<run-id>/receipt.json --human-ok
```

## 5. Safety invariants

- **Managed labels only**: every Boat created by `boatfactory` carries `managed-by=boatfactory`. `gc`, `stop`, and `attach` never touch Boats without that label.
- **Idempotent launches**: `--idempotency-key <key|auto>` deduplicates active/verified runs in the ledger and sends deterministic `Idempotency-Key` headers on `POST /sandboxes` retries.
- **Credential-free verification**: checker Boats and `base build` snapshots always run with `noEnv=true`.
- **Human gate**: `apply` and `promote` never run without `--human-ok`, and `apply` never runs `git push`.
