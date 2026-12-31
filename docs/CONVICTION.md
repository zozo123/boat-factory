# Conviction Score

Boatfactory prints a `Conviction: high|medium|low - main risk: <reason>` line next to `Original goal` in the evidence summary of every run.

## What it is

Conviction is a lightweight diagnostic score computed from observable run facts:

- Whether the test command passed on both independent `noEnv=true` checker Boats.
- Whether the diff stayed focused (reasonable file count and line churn relative to the task).
- Whether the patch passed cleanly on the first round or required multiple rounds.

## What it is NOT

- It is **never a gate**. A high conviction score cannot approve a failing patch, and a low conviction score cannot block a patch that passed both independent checkers and all guards.
- Human review (`boatfactory diff <run-id>`) and explicit approval (`--human-ok`) remain the sole authority to promote and apply any patch.

## Retry-round benchmark (v10.1.0)

We benchmarked 15 real upstream bug-fix commits across 7 Python repositories (`bottle`, `markdown`, `pyparsing`, `lark`, `dulwich`, `distlib`, `simplejson`) using `--effort normal` (pre-change `[1,2,1]`) and visible upstream tests (no staging, no hidden tests). Every Boat created across all runs (62 total including 9 Boats from 1 shadowing-guard reject and 5 aborted setup runs; wallet `$69.32` unchanged throughout) was deleted and verified HTTP 404.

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
| `simplejson@825100a7fc` (7 files) | `run-1798701320-839364` | FAIL (720s writer timeout) | No (no retry on infra/timeout) | r1 (width=1) | 1 | rejected |

**Occam's razor decision:** 11/15 tasks passed on round 1 (`r1-1`), 4/15 failed round 1 (1 genuine check failure plus 3 writer prompt timeouts). Only one task, `bottle@3b9e865`, had a genuine check failure and received a retry. That retry did not fix it (0/1 retried tasks rescued); the run hit cooling stop after round 2 (width=2). The other 3 tasks had writer timeouts after 720 seconds, which were classified as infrastructure errors, so they stopped at round 1 and were never retried. In `v10.1.0`, `--effort normal` defaults to `[1]` (4 Boats total on a clean pass). The multi-round shrinking-width loop (`[1,4,2,1]`) is kept only under `--effort max` and is explicitly marked **unproven**.
