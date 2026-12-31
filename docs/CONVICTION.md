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
