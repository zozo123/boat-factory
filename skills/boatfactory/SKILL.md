---
name: boatfactory
description: Run Boat ensembles on boat.dev in two modes: compute-only fleets (noEnv=true, zero model credentials) or compute+intelligence fleets (writers propose, separate compute Boats verify), with a shared no-S3 Store Boat and a human promotion gate.
---

# Boat factory harness skill (v3.0.3)

**Boat factory is your low-maintenance, affordable BFF**

Use `boatfactory` to run single tasks, multi-Boat ensembles, or AutoCaptain grids on [boat.dev](https://boat.dev) without installing the Boat CLI, Blood, or Python on your machine.

## Two fleet modes

### 1. Compute-only fleet (`--mode compute`)
Zero model credentials. Every Boat runs with `noEnv=true` (isolated, no AI keys, no account secrets).

```bash
boatfactory fleet --mode compute --live --out out/compute
boatfactory autocaptain --mode compute --live --out out/autocaptain-compute
```

### 2. Compute + Intelligence fleet (`--mode hybrid`)
Writer Boats (`noEnv=false`, Codex `gpt-6.3-astra` or Opus 5.6 `opus-5-6`) propose candidates, a shared Store Boat (`noEnv=true`, no S3) holds them in RAM, and separate compute-only Boats (`noEnv=true`, zero model credentials) verify them.

```bash
boatfactory fleet --mode hybrid --scenario logo --live
boatfactory fleet --mode hybrid --scenario math --live
boatfactory autocaptain --mode hybrid --live --lanes logo,math
```

### 3. Single custom task (`run`)

```bash
boatfactory run --task "the sum of cubes from 1 to 5" --expect "225"
```

### 4. Account limits & offline checks

```bash
boatfactory limits        # queries GET /limits when BOAT_API_KEY is set
boatfactory check         # pre-run pin & security audit
boatfactory factory       # offline demo (no key needed)
```

## Enforced rules

1. **Pre-run audit fails closed.** Checks the pinned CrystalFab commit (`ce48e61502e5e88cb57483df5eacae41c02d31fb`), all 20 pinned source repos, and scans for leaked keys before starting any Boat.
2. **CrystalFab is the single default engine.** Do not add a second lifecycle scheduler.
3. **Separate compute check is enforced.** Writer Boats (`noEnv=false`) never get the Store token and never check their own work. Compute Boats (`noEnv=true`) have zero model credentials.
4. **Immediate stop, zero idle fleet.** Every Boat stops as soon as its step finishes.
5. **A person decides.** Passing results are saved with receipts and **held** (exit code 1) until a person reviews them and approves the saved receipt with `boatfactory promote --receipt <receipt.json> --human-ok`. Adding `--human-ok` to a live fleet command starts a new run. Wrong results, a failed security scan, unequal Boat counts, or missing check evidence are always rejected, even with `--human-ok`. Never pass `--human-ok` on a person's behalf.
