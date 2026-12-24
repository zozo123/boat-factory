# Proof

This file records commands that actually ran and the outputs they produced.
It does not invent timings, scores, or Boat results.

- Written at: 2026-12-24T20:46:25Z
- Factory commit: 5d2ab9657c07c59ea59a0772802f8a19f970a63f
- CrystalFab pin: `ce48e61502e5e88cb57483df5eacae41c02d31fb`
- Source lock: `20 repos`

## Claims

- CrystalFab local demo run 7f558e9f finished with tests_passed=True.
- GitHub is the landing place: this private repository and its pull request hold the work.
- A human still decides whether to merge. The factory does not merge.

## Commands

### `uv run crystalfab demo --brief`

- Exit code: 0
- Executed: True

```
scripted replay 7f558e9f: passed
.factory/7f558e9f/report.json
```

### `uv run crystalfab demo --brief --sandbox boat`

- Exit code: None
- Executed: False
- Blocked: BOAT_API_KEY is not set

### `Boat prompt on an inference sandbox`

- Exit code: None
- Executed: False
- Blocked: BOAT_API_KEY is not set

### `create and stop a noEnv compute Boat`

- Exit code: None
- Executed: False
- Blocked: BOAT_API_KEY is not set

## Not executed

- Boat-only CrystalFab demo (`--sandbox boat`) was not executed: BOAT_API_KEY is not set.
- Boat-with-inference prompt was not executed: BOAT_API_KEY is not set.
- Live compute Boat create/stop was not executed: BOAT_API_KEY is not set.

## Evidence files

- `proof/crystalfab-report.json`
- `proof/crystalfab-pr.md`
- `proof/PROOF.md`
- `proof/PROOF.json`
