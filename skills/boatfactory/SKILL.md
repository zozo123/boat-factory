---
name: boatfactory
description: Run coding tasks in disposable Boat sandboxes through Boatfactory v12.3.0 with a 2-checker secret-free final gate and human-approved patch application.
---

# Boatfactory (v12.3.0)

**Boat factory is your low-maintenance, affordable BFF**

Boatfactory is a Blood-only CLI for [Boat](https://boat.dev). Every task runs inside disposable Boat sandboxes, passes a 2-checker `noEnv=true` final gate, and holds its patch until a human approves it.

## Commands

- `boatfactory run "<task>" --workspace <dir> --verify-cmd "<cmd>" [--effort low|normal|max] [--harnesses a,b] [--swarm] [--best-of N]`
- `boatfactory run "<task A>" "<task B>" --workspace <dir> --verify-cmd "<cmd>" [--parallel N]`
- `boatfactory run --tasks <file> --workspace <dir> --verify-cmd "<cmd>" [--parallel N]`
- `boatfactory diff <run-id>` — inspect held patch, `Original goal`, and `Conviction:` score
- `boatfactory promote <run-id> --human-ok` — approve a held `kind=run` receipt (never invent `--human-ok`)
- `boatfactory apply <run-id> --human-ok` — apply an approved patch without committing
- `boatfactory ps` / `logs <run-id>` / `stop <run-id>` / `gc` / `doctor` / `engine` / `crystalfab` / `version` / `help`

## Rules

1. Never invent `--human-ok` without explicit human approval.
2. Check `boatfactory doctor` before live runs to confirm `BOAT_API_KEY` and wallet balance.
3. Every Boat created by a run is cleaned up automatically; use `boatfactory gc` if a process was interrupted.
