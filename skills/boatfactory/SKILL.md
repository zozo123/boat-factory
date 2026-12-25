---
name: boatfactory
description: Run the Boat factory end to end from any coding harness. One compute+inference Boat writes a small program for your task, a separate compute-only Boat checks it, a receipt is saved, and a person decides whether to allow it.
---

# Boat factory harness skill

**Boat factory is your low-maintenance, affordable BFF.**

Use `boatfactory` when you want a cloud Linux machine (a **Boat**, from boat.dev) to write a small verifiable program for a clear task, have a separate compute-only Boat check it, and leave a receipt for a person to review.

## Main command

```bash
boatfactory run --task "the sum of cubes from 1 to 5" --expect "225"
```

Options:

- `--task "..."` — what the program should compute and print (required).
- `--expect "..."` — exact printed output the compute Boat checks against (required; missing `--expect` fails closed).
- `--out path` — where to save the checked program (default: `out/program.py`). Receipts are written beside it as `<out>.receipt.md` and `<out>.receipt.json`.
- `--model codex|opus` — writer model on the inference Boat (default: Codex `gpt-6.3-astra`; `opus` uses Opus 5.6 `opus-5-6`).
- `--human-ok` — pass only after a person has reviewed the saved program and receipt and explicitly approved it.

## Built-in demo (no key needed)

```bash
boatfactory factory
```

Inspect the loaded rules and contracts at any time:

```bash
boatfactory context
boatfactory check
```

## Enforced rules

1. **Pre-run audit fails closed.** `boatfactory run` checks the pinned CrystalFab commit (`ce48e61502e5e88cb57483df5eacae41c02d31fb`), all 20 pinned source repos, and scans for leaked keys before starting any Boat.
2. **CrystalFab is the default engine.** Do not add a second lifecycle scheduler. `boatfactory` verifies the CrystalFab pin and runs `swf phase` (search-only reporting) when `swf` is built.
3. **Context is loaded into the writer.** The writer Boat receives the factory rules (`AGENTS.md`), the short CrystalFab contract, and the five OpenAI stage rules (`rules -> split -> build -> review -> ship`).
4. **Separate compute check is enforced, not requested.** The writer Boat (`noEnv=false`) never checks its own code, and model-written code never runs on your machine. A separate compute-only Boat (`noEnv=true`, zero model credentials) runs the program and verifies the output. A missing, skipped, or same-Boat check cannot pass the gate.
5. **Post-write security scan.** Generated code and output are scanned for leaked keys before saving.
6. **Receipt on every stop.** Even if a run stops early, fails, or is held, `<out>.receipt.md` and `<out>.receipt.json` record the task, loaded context, what was written, what the compute Boat printed, Boat cleanup counts, and what is still held for a person.
7. **A person decides.** Correct programs without `--human-ok` are saved and **held** (exit code 1). Wrong answers are **rejected** even with `--human-ok`. Never pass `--human-ok` on a person's behalf.
