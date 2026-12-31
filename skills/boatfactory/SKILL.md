---
name: boatfactory
description: Run a coding task on a local git repo with boatfactory run, check it on separate Boats, and promote or apply the verified patch only after a person approves with --human-ok.
---

# Boat factory skill (v7.0.0)

**Boat factory is your low-maintenance, affordable BFF**

A **Boat** is a small, disposable Linux virtual machine on [boat.dev](https://boat.dev). `boatfactory` is one standalone binary; it needs no Python, Blood, or Boat CLI on your machine. Live runs need `BOAT_API_KEY`.

## Run a task

```bash
boatfactory run "Fix normalize_price in pricing.py" --workspace . --verify-cmd "pytest -q"
boatfactory run "Fix normalize_price in pricing.py" --workspace . --detach --json
```

- 1 writer Boat writes a patch; 1 separate checker Boat (`noEnv=true`, no secrets) tests it.
- If the task check genuinely fails, at most 1 retry starts a fresh writer from the clean base commit with a short handoff note. Infrastructure errors and checks that ran 0 tests are not retried.
- The final gate checks protected files (tests, CI, configs) with git and runs 2 distinct `noEnv=true` checker Boats. A checker that ran 0 tests fails.
- The run writes a receipt to `~/.boatfactory/runs/<run-id>/receipt.json` and holds the patch for a person.

## Manage runs

```bash
boatfactory ps --json
boatfactory logs <run-id> -f
boatfactory stop <run-id>      # stops the run and deletes only the Boats it created
boatfactory gc --run <run-id>
```

## Review, promote, apply (never pushes)

```bash
boatfactory diff <run-id>
boatfactory promote --receipt ~/.boatfactory/runs/<run-id>/receipt.json --human-ok
boatfactory apply <run-id> --human-ok
```

Only `kind=run` receipts pass. Never pass `--human-ok` unless a person approved the patch.

Removed in v7.0.0: `yolo`, `loop`, `spawn`, `fanout`, `fleet`, `store`, `relay`, `fractal`, `blind`, `queue`, `factory`, `status`, `attach`, `base`. Use `run` (with `--detach`) and `ps` / `logs` / `stop` / `gc`.
